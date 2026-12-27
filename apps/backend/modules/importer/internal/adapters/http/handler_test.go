package http

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"testing"

	"github.com/cendekia-app/platform/apps/backend/kernel/job"

	"github.com/cendekia-app/platform/apps/backend/modules/people"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/authz"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	a "github.com/cendekia-app/platform/apps/backend/modules/importer/internal/application"
)

type units struct{ unit value.ID }

func (u units) ImportGradeLevels(ctx context.Context) ([]string, error) {
	scope, _ := tenancy.From(ctx)
	if scope.Unit != u.unit {
		return nil, errors.New("wrong unit")
	}
	return []string{"7", "8", "9"}, nil
}
func TestDownload(t *testing.T) {
	unit := value.NewID()
	ctx := tenancy.With(t.Context(), tenancy.Scope{Unit: unit})
	h := Handler{Grades: units{unit: unit}}
	x, e := h.download(ctx, &downloadTemplateInput{Kind: "workbook", Accept: xlsxType})
	if e != nil || x.ContentType != xlsxType {
		t.Fatalf("workbook %v", e)
	}
	if _, e = a.Parse(bytes.NewReader(x.Body), "test.xlsx", "workbook"); e != nil {
		t.Fatal(e)
	}
	c, e := h.download(ctx, &downloadTemplateInput{Kind: "students", Accept: csvType})
	if e != nil || c.ContentType != csvType || !bytes.Contains(c.Body, []byte("NISN")) {
		t.Fatalf("csv %v", e)
	}
	var problem *app.ProblemDetails
	if _, e = h.download(ctx, &downloadTemplateInput{Kind: "workbook", Accept: csvType}); !errors.As(e, &problem) || problem.Status != 406 {
		t.Fatalf("expected 406 got %v", e)
	}
}

type rejected struct{ a.Repository }

func (rejected) Create(context.Context, a.Submission) (a.Import, error) {
	return a.Import{}, a.ErrUpload
}

func TestInvalidUploadResponse(t *testing.T) {
	h := Handler{Validation: &a.Validation{Repository: rejected{}, Clock: value.FixedClock{}}}
	in := &createImportInput{}
	in.Body.SemesterID.Value = new(value.NewID())
	_, e := h.create(t.Context(), in)
	var p *app.ProblemDetails
	if !errors.As(e, &p) || p.Status != 422 || !strings.HasSuffix(p.Type, "/upload-invalid") {
		t.Fatalf("expected 422 upload-invalid, got %v", e)
	}
}

type replayedSubmission struct{ a.Repository }

func (replayedSubmission) Create(_ context.Context, s a.Submission) (a.Import, error) {
	return a.Import{Submission: s, Replayed: true, Status: "validating", Version: 1}, nil
}

func TestRetrySkipsQueue(t *testing.T) {
	// A replay succeeds even when the queue is unavailable.
	h := Handler{Validation: &a.Validation{Repository: replayedSubmission{}, Clock: value.FixedClock{}}}
	in := &createImportInput{}
	in.Body.SemesterID.Value = new(value.NewID())
	r, err := h.create(t.Context(), in)
	if err != nil || r.Replayed != "true" || r.Body.Status != "validating" {
		t.Fatal("missing first response")
	}
	var p *app.ProblemDetails
	if !errors.As(problem(a.ErrKeyReused), &p) || p.Status != 422 || !strings.HasSuffix(p.Type, "/idempotency-key-reused") {
		t.Fatal("key reuse problem")
	}
}

func TestOriginalName(t *testing.T) {
	for input, want := range map[string]string{
		"C:\\folder\\siswa.xlsx": "siswa.xlsx", "../kelas/daftar\n\u202e.csv": "daftar.csv",
		strings.Repeat("a", 197) + ".csv": "invalid", "  ": "invalid", "../": "invalid", " Siswa 7.xlsx ": "Siswa 7.xlsx",
	} {
		if actual := originalName(input, "workbook"); actual != want {
			t.Errorf("unexpected sanitized file name")
		}
	}
}

func TestWideRowIssues(t *testing.T) {
	var o a.Outcome
	for i := range 40 {
		o.Issues = append(o.Issues, people.RowIssue{Column: fmt.Sprintf("Kolom %d", i+1), Code: []string{"unknown-column", "cell-too-long", "formula-not-allowed"}[i%3]})
	}
	got := rowIssues(o)
	if len(got) > 30 {
		t.Fatal("response exceeds issue limit")
	}
	seen := map[string]string{}
	for _, issue := range got {
		if len(issue.Column) > 60 {
			t.Fatal("column label exceeds limit")
		}
		for _, column := range strings.Split(issue.Column, ", ") {
			seen[column] = issue.Code
		}
	}
	for _, issue := range o.Issues {
		if seen[issue.Column] != issue.Code {
			t.Fatal("missing diagnostic")
		}
	}
}

type failedValidation struct{ a.Repository }

func (failedValidation) Create(_ context.Context, s a.Submission) (a.Import, error) {
	return a.Import{Submission: s, Status: "validating"}, nil
}
func (failedValidation) Validate(context.Context, value.ID) error {
	return errors.New("SyntheticName-001234567890")
}
func (failedValidation) Fail(context.Context, value.ID) error {
	return errors.New("SyntheticName-001234567890")
}

func TestPersonalValuesStayOutOfDiagnostics(t *testing.T) {
	var buf bytes.Buffer
	queue := job.NewLocalQueue(slog.New(slog.NewJSONHandler(&buf, nil)))
	v := a.Validation{Repository: failedValidation{}, Queue: queue, Clock: value.FixedClock{}}
	v.Register()
	if _, e := v.Start(t.Context(), a.Submission{Name: "SyntheticName-001234567890.csv"}); e != nil {
		t.Fatal(e)
	}
	queue.Wait()
	if !strings.Contains(buf.String(), "job failed") {
		t.Fatal("missing job failure log")
	}
	raw, e := json.Marshal(problem(errors.New("SyntheticName-001234567890")))
	if e != nil {
		t.Fatal(e)
	}
	rows, e := a.Parse(strings.NewReader("Nama Lengkap,NISN,Tanggal Lahir\nSyntheticName,001234567890,SyntheticName\n"), "data.csv", "students")
	if e != nil || len(rows) != 1 || len(rows[0].Problems) == 0 {
		t.Fatal("missing date issue")
	}
	details, e := json.Marshal(rows[0].Problems)
	if e != nil {
		t.Fatal(e)
	}
	for _, v := range []string{"SyntheticName", "001234567890"} {
		if strings.Contains(buf.String()+string(raw)+string(details), v) {
			t.Fatal("personal value in diagnostic")
		}
	}
}

type oneJob struct {
	a.Repository
	kind string
}

func (j oneJob) Job(context.Context, value.ID) (a.Job, error) {
	return a.Job{Kind: j.kind, Status: "running"}, nil
}

func TestJobMatchesGrant(t *testing.T) {
	for _, kind := range []string{"import_commit", "export"} {
		for _, grant := range []string{"importer.import.read", "importer.export.read"} {
			h := Handler{Validation: &a.Validation{Repository: oneJob{kind: kind}}, Exports: &a.Exports{Auth: authz.Func(func(_ context.Context, p string) error {
				if p == grant {
					return nil
				}
				return authz.ErrForbidden
			})}}
			got, e := h.job(t.Context(), &JobPath{})
			want := (kind == "export") == (grant == "importer.export.read")
			if (e == nil) != want || want && (got.Body.ExportID != nil) != (kind == "export") {
				t.Error(kind, grant, e)
			}
		}
	}
}

// When roles cannot be read, the caller is asked to try again, not told that access is missing.
func TestJobWithoutAnAnswerOnAccess(t *testing.T) {
	for _, kind := range []string{"import_commit", "export"} {
		h := Handler{Validation: &a.Validation{Repository: oneJob{kind: kind}}, Exports: &a.Exports{Auth: authz.Func(func(context.Context, string) error { return errors.New("roles unavailable") })}}
		_, e := h.job(t.Context(), &JobPath{})
		var p *app.ProblemDetails
		if !errors.As(e, &p) || p.Status != 503 {
			t.Error(kind, e)
		}
	}
}

// Spec 0008 AC-012, AC-017 and AC-033: why an import can no longer be read or saved.
func TestImportRefusals(t *testing.T) {
	for err, want := range map[error]struct {
		status int
		code   string
	}{
		a.ErrPurged:     {410, "import-purged"},
		a.ErrInProgress: {409, "import-in-progress"},
		a.ErrExpired:    {409, "import-expired"},
		a.ErrNotReady:   {409, "import-not-ready"},
		a.ErrWarnings:   {422, "warnings-not-acknowledged"},
	} {
		var p *app.ProblemDetails
		if !errors.As(problem(err), &p) || p.Status != want.status || !strings.HasSuffix(p.Type, "/"+want.code) {
			t.Errorf("%v: %+v", err, p)
		}
	}
}
