// Package application runs individual learning plans over the facts of other modules and the module's own store.
package application

import (
	"context"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/inclusive/internal/domain"
)

const (
	ReadTeachers       = "inclusive.support_teacher.read"
	NameTeachers       = "inclusive.support_teacher.update"
	ReadPlan           = "inclusive.plan.read"
	WritePlan          = "inclusive.plan.update"
	AnswerPlan         = "inclusive.plan.approve"
	ReadAccommodations = "inclusive.accommodation.read"
)

type (
	Named struct {
		ID   value.ID
		Name string
	}
	// Pupil is an active pupil with the class they are in today, empty without one.
	Pupil struct {
		Named
		Class string
	}
	// Caller is the signed-in person. All means the permission covers the whole unit. Staff is zero without a staff record.
	Caller struct {
		Account, Staff, Unit value.ID
		At                   time.Time
		Today                value.Date
		All                  bool
	}
	// Guardian is an adult linked to a pupil. Only one whose authority the school verified may agree to a plan.
	Guardian struct {
		ID       value.ID
		Name     string
		Verified bool
	}
)

// School answers what other modules know. It refuses a unit without the flag.
type School interface {
	Caller(ctx context.Context, permission string) (Caller, error)
	// Pupils lists the pupils who are in a class today, by name.
	Pupils(ctx context.Context, today value.Date) ([]Pupil, error)
	// TaughtBy lists the pupils of the classes this person leads or teaches today, by name.
	TaughtBy(ctx context.Context, staff value.ID, today value.Date) ([]Pupil, error)
	// Student answers ErrNotFound for a pupil the unit does not know.
	Student(ctx context.Context, id value.ID) (Named, error)
	Guardians(ctx context.Context, student value.ID, on value.Date) ([]Guardian, error)
	// Works answers ErrNotFound for staff who do not work here on the day.
	Works(ctx context.Context, staff value.ID, on value.Date) error
	StaffNames(ctx context.Context, staff []value.ID) (map[value.ID]string, error)
	// Seen logs who was read about; an unlogged read shows nothing.
	Seen(ctx context.Context, operation string, students []value.ID) error
}

// Change is what a write leaves in the audit log. Fields never hold a name or words of a plan.
type Change struct {
	Action, Target string
	ID             value.ID
	Fields         map[string]any
}

type Recorder interface {
	Record(ctx context.Context, c Change) error
}

type Store interface {
	Within(ctx context.Context, fn func(Session) error) error
	// AsTeacher runs fn with the plans open, or answers ErrTeachersOnly.
	AsTeacher(ctx context.Context, staff value.ID, fn func(PlanSession) error) error
}

// Session is one transaction in the caller's scope. It opens no plan.
type Session interface {
	Recorder
	Teachers(ctx context.Context) ([]value.ID, error)
	SetTeachers(ctx context.Context, staff []value.ID, by value.ID, at time.Time) error
	// Accommodations lists what was agreed for these pupils and has begun.
	Accommodations(ctx context.Context, students []value.ID, on value.Date) ([]Help, error)
}

// Help is what a teacher does for one pupil.
type Help struct {
	Student value.ID
	Items   []d.Accommodation
	Review  value.Date
}

// Mark is a step a plan takes and who took it.
type Mark struct {
	To       string
	By       value.ID
	At       time.Time
	Guardian *value.ID // who agreed
	Via      string
	Note     string // of the guardian who wants to talk first, or why the plan ends
}

// PlanSession exists only for a special support teacher.
type PlanSession interface {
	Recorder
	// Open lists the plans that have not ended.
	Open(ctx context.Context) ([]d.Plan, error)
	PlansOf(ctx context.Context, student value.ID) ([]d.Plan, error)
	// Plan holds the plan until the transaction ends.
	Plan(ctx context.Context, id value.ID) (d.Plan, error)
	// AddDraft answers a VersionError when the pupil has a plan in the making.
	AddDraft(ctx context.Context, p d.Plan, by value.ID, at time.Time) error
	// SaveDraft answers a VersionError unless a draft of that version is still there.
	SaveDraft(ctx context.Context, student, plan value.ID, version int32, c d.Content, by value.ID, at time.Time) error
	// Move writes the step at the next version.
	Move(ctx context.Context, id value.ID, m Mark) error
	// Replace ends the plan in use of a pupil, if there is one.
	Replace(ctx context.Context, student, by value.ID, at time.Time) error

	ProgressOf(ctx context.Context, plans []value.ID) ([]d.Progress, error)
	Progress(ctx context.Context, id value.ID) (d.Progress, error)
	// ProgressByKey answers an empty note for a new key.
	ProgressByKey(ctx context.Context, plan value.ID, key string) (d.Progress, error)
	AddProgress(ctx context.Context, p d.Progress, by value.ID, key string) error
	VoidProgress(ctx context.Context, id value.ID, reason string, by value.ID, at time.Time) error
}
