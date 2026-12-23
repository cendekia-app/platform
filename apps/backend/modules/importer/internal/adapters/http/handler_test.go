package http

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/cendekia-app/platform/apps/backend/modules/people"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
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
