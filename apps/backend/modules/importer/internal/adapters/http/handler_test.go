package http

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	a "github.com/cendekia-app/platform/apps/backend/modules/importer/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/org"
)

type units struct {
	org.Service
	unit value.ID
}

func (u units) Unit(_ context.Context, id value.ID) (org.UnitInfo, error) {
	if id != u.unit {
		return org.UnitInfo{}, org.ErrNotFound
	}
	return org.UnitInfo{Level: "mts"}, nil
}

func TestDownload(t *testing.T) {
	unit := value.NewID()
	ctx := tenancy.With(t.Context(), tenancy.Scope{Unit: unit})
	h := Handler{Units: units{unit: unit}}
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
