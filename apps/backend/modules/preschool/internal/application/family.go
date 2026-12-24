package application

import (
	"context"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/preschool/internal/domain"
)

const (
	gateDaysShown  = 14
	diaryDaysShown = 30
)

// Parent is the guardian of a family request and the child it names.
type Parent struct {
	Account, Guardian, Child value.ID
	At                       time.Time
	Today                    value.Date
}

// FamilySchool answers what a guardian's request needs from other modules.
type FamilySchool interface {
	// Open refuses a unit without the flag and a request that is not a guardian's.
	Open(ctx context.Context) (Parent, error)
	Seen(ctx context.Context, operation string) error
}

// FamilyStore reads through the family's own database role.
type FamilyStore interface {
	Store
	ChildGate(ctx context.Context, since value.Date) ([]d.GateRecord, error)
	ChildDiary(ctx context.Context, since value.Date) ([]d.SentDay, error)
}

// Family serves guardians, for the child of the request only.
type Family struct {
	School FamilySchool
	Store  FamilyStore
}

// ChildPickup is the gate as a guardian sees it (FR-009).
type ChildPickup struct {
	Me      Parent
	Records []d.GateRecord
	Permits []d.Permit
}

// Pickup lists the child's last arrivals and pickups, and the permits that have not ended.
func (f *Family) Pickup(ctx context.Context) (ChildPickup, error) {
	me, err := f.School.Open(ctx)
	if err != nil {
		return ChildPickup{}, err
	}
	out := ChildPickup{Me: me}
	if out.Records, err = f.Store.ChildGate(ctx, me.Today.AddDays(1-gateDaysShown)); err != nil {
		return out, err
	}
	if err := f.Store.Within(ctx, func(tx Session) (err error) {
		out.Permits, err = tx.Permits(ctx, me.Child, me.Today)
		return err
	}); err != nil {
		return out, err
	}
	return out, f.School.Seen(ctx, "getChildPickup")
}

// GivePermit names a collector in the guardian's own name (FR-005).
func (f *Family) GivePermit(ctx context.Context, p d.Permit, key string) (Parent, d.Permit, bool, error) {
	me, err := f.School.Open(ctx)
	if err != nil {
		return me, p, false, err
	}
	p.Student, p.Guardian, p.Via = me.Child, me.Guardian, d.ViaPortal
	p, replay, err := givePermit(ctx, f.Store, p, me.Account, me.At, me.Today, key)
	return me, p, replay, err
}

// WithdrawPermit stops a collector, whoever named them (BR-004).
func (f *Family) WithdrawPermit(ctx context.Context, id value.ID) error {
	me, err := f.School.Open(ctx)
	if err != nil {
		return err
	}
	return withdrawPermit(ctx, f.Store, me.Child, id, me.Account, me.At)
}

// Diary lists the days the teacher sent, newest first (FR-012).
func (f *Family) Diary(ctx context.Context) ([]d.SentDay, error) {
	me, err := f.School.Open(ctx)
	if err != nil {
		return nil, err
	}
	out, err := f.Store.ChildDiary(ctx, me.Today.AddDays(1-diaryDaysShown))
	if err != nil {
		return nil, err
	}
	return out, f.School.Seen(ctx, "listChildDiary")
}
