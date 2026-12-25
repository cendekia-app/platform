// Package application runs a kindergarten's day over the facts of other modules and the module's own store.
package application

import (
	"context"
	"slices"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/preschool/internal/domain"
)

// Permissions decide which classes a caller reaches.
const (
	ReadGate         = "preschool.gate_record.read"
	RecordGate       = "preschool.gate_record.create"
	VoidGate         = "preschool.gate_record.void"
	ReadCollectors   = "preschool.collector.read"
	GivePermit       = "preschool.collector.create"
	WithdrawPermit   = "preschool.collector.withdraw"
	ReadDiary        = "preschool.diary.read"
	WriteDiary       = "preschool.diary.update"
	ReadObservations = "preschool.observation.read"
	WriteObservation = "preschool.observation.update"
)

type (
	// Named is a class or a child.
	Named struct {
		ID   value.ID
		Name string
	}
	// Term is a semester.
	Term struct{ First, Last value.Date }
	// Caller is the signed-in person with the classes a permission reaches. Staff is zero without a staff record.
	Caller struct {
		Account, Staff value.ID
		At             time.Time
		Today          value.Date
		All            bool
		Classes        []value.ID
	}
)

func (c Caller) reaches(class value.ID) bool { return c.All || slices.Contains(c.Classes, class) }

// School answers what other modules know. It refuses a unit without the flag.
type School interface {
	Caller(ctx context.Context, permission string) (Caller, error)
	// Classes lists the classes of the school year in progress; none between school years.
	Classes(ctx context.Context, today value.Date) ([]Named, error)
	Pupils(ctx context.Context, class value.ID, on value.Date) ([]Named, error)
	// ClassOf answers ErrNotFound for a child without a class.
	ClassOf(ctx context.Context, student value.ID, on value.Date) (value.ID, error)
	// Guardians lists the linked guardians and which of them the school verified for this day.
	Guardians(ctx context.Context, student value.ID, on value.Date) ([]d.Guardian, error)
	Term(ctx context.Context, semester value.ID) (Term, error)
	StaffNames(ctx context.Context, staff []value.ID) (map[value.ID]string, error)
	// Seen logs who was read about; an unlogged read shows nothing.
	Seen(ctx context.Context, operation string, pupils []value.ID) error
}

// Change is what a write leaves in the audit log. Fields never hold a name or a text.
type Change struct {
	Action, Target string
	ID             value.ID
	Fields         map[string]any
}

type Store interface {
	Within(ctx context.Context, fn func(Session) error) error
}

// Session is one transaction in the caller's scope.
type Session interface {
	GateSession
	DiarySession
	ObservationSession
	Record(ctx context.Context, c Change) error
}

type GateSession interface {
	PermitSession
	// GateDay returns the records of these children on a day, voided ones included, oldest first.
	GateDay(ctx context.Context, students []value.ID, day value.Date) ([]d.GateRecord, error)
	GateRecord(ctx context.Context, id value.ID) (d.GateRecord, error)
	PickupByKey(ctx context.Context, student value.ID, key string) (d.GateRecord, error)
	// AddGateRecord reports false when the child already has one of this kind today.
	AddGateRecord(ctx context.Context, r d.GateRecord, by value.ID, key string) (bool, error)
	VoidGateRecord(ctx context.Context, r d.GateRecord, by value.ID, at time.Time) error
}

// PermitSession serves staff and guardians alike; the scope decides which permits exist for it.
type PermitSession interface {
	// HoldChild lets one write at a time decide about a child until the transaction ends.
	HoldChild(ctx context.Context, student value.ID) error
	// Permits returns those that have not ended before from, newest first.
	Permits(ctx context.Context, student value.ID, from value.Date) ([]d.Permit, error)
	Permit(ctx context.Context, id value.ID) (d.Permit, error)
	PermitByKey(ctx context.Context, student value.ID, key string) (d.Permit, error)
	AddPermit(ctx context.Context, p d.Permit, by value.ID, key string) error
	WithdrawPermit(ctx context.Context, id, by value.ID, at time.Time) error
}

type DiarySession interface {
	// ClassDay returns version 0 for a day nobody wrote.
	ClassDay(ctx context.Context, class value.ID, day value.Date) (d.ClassDay, error)
	SaveClassDay(ctx context.Context, day d.ClassDay, by value.ID) error
}

// AspectCount is how often a child was observed in one aspect.
type AspectCount struct {
	Student value.ID
	Aspect  string
	Count   int32
}

type ObservationSession interface {
	Counts(ctx context.Context, students []value.ID, t Term) ([]AspectCount, error)
	LastObserved(ctx context.Context, students []value.ID, t Term) (map[value.ID]value.Date, error)
	Observations(ctx context.Context, student value.ID, t Term) ([]d.Observation, error)
	Observation(ctx context.Context, id value.ID) (d.Observation, error)
	ObservationByKey(ctx context.Context, author value.ID, key string) (d.Observation, error)
	// AddObservation reports false when the key was used before.
	AddObservation(ctx context.Context, o d.Observation, key string) (bool, error)
	// SaveObservation stores version o.Version over the one before it.
	SaveObservation(ctx context.Context, o d.Observation) error
	DiscardObservation(ctx context.Context, id value.ID, version int32, at time.Time) error
}
