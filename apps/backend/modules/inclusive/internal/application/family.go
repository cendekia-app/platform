package application

import (
	"context"
	"strings"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/inclusive/internal/domain"
)

// endedDaysShown is how long a guardian reads a plan that ended (FR-010).
const endedDaysShown = 365

// Parent is the guardian of a family request.
type Parent struct {
	Account value.ID
	At      time.Time
	Today   value.Date
}

// FamilySchool answers what a family's request needs from other modules.
type FamilySchool interface {
	// Open refuses a unit without the flag and a pupil's own account.
	Open(ctx context.Context) (Parent, error)
	Seen(ctx context.Context, operation string) error
}

// FamilyStore reads and writes through the family's own database role, for the child of the request.
type FamilyStore interface {
	ChildPlans(ctx context.Context, since time.Time) ([]d.Plan, []d.Progress, error)
	WithinFamily(ctx context.Context, fn func(FamilySession) error) error
}

type FamilySession interface {
	Recorder
	// Answer answers ErrMovedOn for a plan that is not waiting for the guardian.
	Answer(ctx context.Context, plan value.ID, version int32, agreed bool, note string, by value.ID, at time.Time) error
}

// Family serves guardians.
type Family struct {
	School FamilySchool
	Store  FamilyStore
}

type ChildPlans struct {
	Plans    []d.Plan
	Progress []d.Progress
	Today    value.Date
}

func (f *Family) Plans(ctx context.Context) (ChildPlans, error) {
	me, err := f.School.Open(ctx)
	if err != nil {
		return ChildPlans{}, err
	}
	out := ChildPlans{Today: me.Today}
	if out.Plans, out.Progress, err = f.Store.ChildPlans(ctx, me.At.AddDate(0, 0, -endedDaysShown)); err != nil {
		return out, err
	}
	return out, f.School.Seen(ctx, "listChildPlans")
}

// Answer agrees to a shared plan, or sends it back with what the guardian wants to talk about (FR-006).
func (f *Family) Answer(ctx context.Context, plan value.ID, version int32, agreed bool, note string) error {
	me, err := f.School.Open(ctx)
	if err != nil {
		return err
	}
	taken := d.Agree
	if note = strings.TrimSpace(note); !agreed {
		if taken = d.Return; note == "" {
			return &d.FieldError{Field: "body.note", Message: "Tulis yang ingin dibicarakan"}
		}
	}
	return f.Store.WithinFamily(ctx, func(tx FamilySession) error {
		if err := tx.Answer(ctx, plan, version, agreed, note, me.Account, me.At); err != nil {
			return err
		}
		return tx.Record(ctx, stepped(plan, taken))
	})
}
