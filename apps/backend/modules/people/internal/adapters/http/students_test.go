package http

import (
	"context"
	"errors"
	"testing"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
)

type auditProbe struct {
	fail  bool
	reads []audit.Read
}

func (a *auditProbe) Record(context.Context, pgx.Tx, audit.Entry) error { return nil }
func (a *auditProbe) RecordRead(_ context.Context, r audit.Read) error {
	if a.fail {
		return errors.New("offline")
	}
	a.reads = append(a.reads, r)
	return nil
}
func TestSensitiveStudentAudit(t *testing.T) {
	id := value.NewID()
	for _, op := range []string{"getStudent", "revealStudentNik"} {
		for _, svc := range []audit.Service{nil, &auditProbe{fail: true}} {
			h := Students{Audit: svc}
			err := h.recordRead(t.Context(), op, id)
			var p *app.ProblemDetails
			if !errors.As(err, &p) || p.Status != 503 || p.Type != "https://cendekia.app/problems/audit-unavailable" || p.Detail != "" {
				t.Fatal("sensitive read did not fail closed")
			}
		}
		a := &auditProbe{}
		h := Students{Audit: a}
		if err := h.recordRead(t.Context(), op, id); err != nil || len(a.reads) != 1 || a.reads[0].Purpose != "view" || a.reads[0].TargetType != "people.student" || a.reads[0].TargetCount != 1 || a.reads[0].Operation != op || a.reads[0].TargetIDs[0] != id {
			t.Fatal("missing read audit")
		}
	}
}
