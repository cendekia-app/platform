// Package application runs life in the dormitories over the facts of other modules and the module's own store.
package application

import (
	"context"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/boarding/internal/domain"
)

// Permissions decide what a caller reaches: every dormitory, or those they take care of.
const (
	ReadDormitory   = "boarding.dormitory.read"
	ManageDormitory = "boarding.dormitory.update"
	MoveResident    = "boarding.resident.update"
	ReadLeave       = "boarding.leave.read"
	AskLeave        = "boarding.leave.create"
	DecideLeave     = "boarding.leave.approve"
	PassGate        = "boarding.leave.update"
	CancelLeave     = "boarding.leave.cancel"
	ReadKeepers     = "boarding.health_keeper.read"
	NameKeepers     = "boarding.health_keeper.update"
	ReadHealth      = "boarding.health_record.read"
	WriteHealth     = "boarding.health_record.update"
)

type (
	// Named is a pupil or a member of staff.
	Named struct {
		ID   value.ID
		Name string
		Left bool // the school, for a pupil
	}
	// Caller is the signed-in person. All means every dormitory. Staff is zero without a staff record.
	Caller struct {
		Account, Staff, Unit value.ID
		At                   time.Time
		Today                value.Date
		All                  bool
	}
	// Guardian is an adult linked to a pupil. Only one whose authority the school verified may agree to a leave.
	Guardian struct {
		ID                 value.ID
		Name, Relationship string
		Verified           bool
	}
)

func (c Caller) caresFor(staff value.ID) bool {
	return c.All || c.Staff != (value.ID{}) && c.Staff == staff
}

// School answers what other modules know. It refuses a unit without the flags of the permission.
type School interface {
	Caller(ctx context.Context, permission string) (Caller, error)
	// Students names pupils of this unit by name; an unknown one is left out.
	Students(ctx context.Context, ids []value.ID) ([]Named, error)
	// Gender answers ErrNotFound for a pupil who is not an active one of this unit.
	Gender(ctx context.Context, student value.ID) (string, error)
	Guardians(ctx context.Context, student value.ID, on value.Date) ([]Guardian, error)
	// Works answers ErrNotFound for staff who do not work here on the day.
	Works(ctx context.Context, staff value.ID, on value.Date) error
	StaffNames(ctx context.Context, staff []value.ID) (map[value.ID]string, error)
	// Seen logs who was read about; an unlogged read shows nothing.
	Seen(ctx context.Context, operation, target string, ids []value.ID) error
}

// Change is what a write leaves in the audit log. Fields never hold a name, a reason or health data.
type Change struct {
	Action, Target string
	ID             value.ID
	Fields         map[string]any
}

type Store interface {
	Within(ctx context.Context, fn func(Session) error) error
	// AsKeeper runs fn with the health records open, or answers ErrKeepersOnly.
	AsKeeper(ctx context.Context, staff value.ID, fn func(HealthSession) error) error
}

type Recorder interface {
	Record(ctx context.Context, c Change) error
}

// Session is one transaction in the caller's scope.
type Session interface {
	Recorder
	DormitorySession
	LeaveSession
	HolidaySession
	Keepers(ctx context.Context) ([]value.ID, error)
	SetKeepers(ctx context.Context, staff []value.ID, by value.ID, at time.Time) error
}

type DormitorySession interface {
	// Dormitories lists those in use by name.
	Dormitories(ctx context.Context) ([]d.Dormitory, error)
	// SaveDormitory stores version d.Version over the one before it.
	SaveDormitory(ctx context.Context, d d.Dormitory) error
	// HoldBeds lets one write at a time decide who sleeps where until the transaction ends.
	HoldBeds(ctx context.Context) error
	Stays(ctx context.Context) ([]d.Stay, error)
	// StayOf answers ErrNotResident for a pupil without a room.
	StayOf(ctx context.Context, student value.ID) (d.Stay, error)
	EndStay(ctx context.Context, student, by value.ID, at time.Time) error
	StartStay(ctx context.Context, student, room, by value.ID, at time.Time) error
	// Conditions lists who rests or was referred on the day, without why.
	Conditions(ctx context.Context, on value.Date) ([]d.Condition, error)
}

// Mark is a step a leave takes and who took it.
type Mark struct {
	To      string
	Note    string // of a decision
	Checked bool   // the identity card of the companion, on leaving
	By      value.ID
	At      time.Time
}

type LeaveSession interface {
	// Leaves lists the open ones and those that ended since, newest first.
	Leaves(ctx context.Context, since time.Time) ([]d.Leave, error)
	Leave(ctx context.Context, id value.ID) (d.Leave, error)
	// LeaveByKey answers ErrNotFound for a new key, and lets one request about the pupil go on at a time.
	LeaveByKey(ctx context.Context, student value.ID, key string) (d.Leave, error)
	// AddLeave answers ErrLeaveOpen when the pupil has one that waits, is approved or is used. It ends an unused one that is over.
	AddLeave(ctx context.Context, l d.Leave, by value.ID, key string) error
	// MoveLeave answers ErrMovedOn when the leave is no longer as l says, and ErrLeaveOpen when the pupil is outside with another.
	MoveLeave(ctx context.Context, l d.Leave, m Mark) error
}

type HolidaySession interface {
	// Holidays lists those that end after a moment and were not called off, the next one first.
	Holidays(ctx context.Context, after time.Time) ([]d.Holiday, error)
	// Holiday keeps the holiday as it is until the transaction ends.
	Holiday(ctx context.Context, id value.ID) (d.Holiday, error)
	// SaveHoliday stores version h.Version over the one before it, and gives every leave that is not over the new days. It
	// ends the pickups of a holiday that is called off, and answers ErrHolidayUsed when pupils are away on it.
	SaveHoliday(ctx context.Context, h d.Holiday, by value.ID, at time.Time) error
}

// HealthSession exists only for a keeper of the health post.
type HealthSession interface {
	Recorder
	StayOf(ctx context.Context, student value.ID) (d.Stay, error)
	Stays(ctx context.Context) ([]d.Stay, error)
	// Visits lists those since a moment, voided ones included, newest first.
	Visits(ctx context.Context, since time.Time) ([]d.Visit, error)
	VisitsOf(ctx context.Context, student value.ID) ([]d.Visit, error)
	Visit(ctx context.Context, id value.ID) (d.Visit, error)
	VisitByKey(ctx context.Context, student value.ID, key string) (d.Visit, error)
	// AddVisit reports false when the key was used before.
	AddVisit(ctx context.Context, v d.Visit, by value.ID, at time.Time, key string) (bool, error)
	VoidVisit(ctx context.Context, id value.ID, reason string, by value.ID, at time.Time) error
	// Note is empty with version 0 for a pupil about whom nothing is known.
	Note(ctx context.Context, student value.ID) (d.HealthNote, error)
	// SaveNote stores version n.Version over the one before it.
	SaveNote(ctx context.Context, student value.ID, n d.HealthNote, by value.ID, at time.Time) error
}
