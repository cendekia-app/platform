// Package application runs memorisation circles over the facts of other modules and the module's own store.
package application

import (
	"context"
	"slices"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/tahfizh/internal/domain"
)

// Permissions decide which circles and classes a caller reaches.
const (
	ReadHalaqah    = "tahfizh.halaqah.read"
	ManageHalaqah  = "tahfizh.halaqah.update"
	ReadProgress   = "tahfizh.progress.read"
	UpdateProgress = "tahfizh.progress.update"
)

type (
	// Named is a class, a pupil or a circle.
	Named struct {
		ID   value.ID
		Name string
	}
	// Caller is the signed-in person with what a permission reaches: everything, or the classes they lead besides the
	// circles they teach. Staff is zero without a staff record.
	Caller struct {
		Account, Staff value.ID
		At             time.Time
		Today          value.Date
		All            bool
		Classes        []value.ID
	}
)

func (c Caller) teaches(h d.Halaqah) bool {
	return c.All || c.Staff != (value.ID{}) && c.Staff == h.Staff
}

func (c Caller) leads(class value.ID) bool { return c.All || slices.Contains(c.Classes, class) }

// School answers what other modules know. It refuses a unit without the flag.
type School interface {
	Principal(ctx context.Context, permission string) (Caller, error)
	Signer(ctx context.Context, on value.Date) (Signer, error)
	Caller(ctx context.Context, permission string) (Caller, error)
	// Led names the classes of the caller in the school year in progress.
	Led(ctx context.Context, me Caller) ([]Named, error)
	Pupils(ctx context.Context, class value.ID, on value.Date) ([]Named, error)
	// ClassOf is zero for a pupil without a class.
	ClassOf(ctx context.Context, student value.ID, on value.Date) (value.ID, error)
	// Students names pupils of this unit by name; an unknown one is left out.
	Students(ctx context.Context, ids []value.ID) ([]Named, error)
	// CanTeach answers ErrNotFound for staff who do not work here on the day.
	CanTeach(ctx context.Context, staff value.ID, on value.Date) error
	StaffNames(ctx context.Context, staff []value.ID) (map[value.ID]string, error)
	// Seen logs who was read about; an unlogged read shows nothing.
	Seen(ctx context.Context, operation string, pupils []value.ID) error
}

// Change is what a write leaves in the audit log. Fields never hold a name or a text.
type Change struct {
	Action, Target string
	ID             value.ID
	Fields         map[string]any
	Redacted       []string
}

type Store interface {
	Within(ctx context.Context, fn func(Session) error) error
}

// Session is one transaction in the caller's scope.
type Session interface {
	CertificateSession
	HalaqahSession
	BookSession
	ProgressSession
	Record(ctx context.Context, c Change) error
}

type HalaqahSession interface {
	Halaqahs(ctx context.Context) ([]d.Halaqah, error)
	// HalaqahOf answers ErrNoHalaqah for a pupil who is in no circle now.
	HalaqahOf(ctx context.Context, student value.ID) (d.Halaqah, error)
	// SaveHalaqah stores version h.Version over the one before it.
	SaveHalaqah(ctx context.Context, h d.Halaqah) error
	// SetPupils ends the memberships that no longer hold and starts the new ones, also those moved from another circle.
	SetPupils(ctx context.Context, halaqah value.ID, pupils []value.ID, by value.ID, at time.Time) error
}

type BookSession interface {
	// Books returns those of the school in their order, archived ones included.
	Books(ctx context.Context) ([]d.Book, error)
	// SaveBooks makes these the school's list; a book that is left out is archived.
	SaveBooks(ctx context.Context, books []d.Book) error
}

type ProgressSession interface {
	// Deposits returns those of the pupils, voided ones included, newest first.
	Deposits(ctx context.Context, students []value.ID) ([]d.Deposit, error)
	Deposit(ctx context.Context, id value.ID) (d.Deposit, error)
	DepositByKey(ctx context.Context, student value.ID, key string) (d.Deposit, error)
	// AddDeposit reports false when the key was used before.
	AddDeposit(ctx context.Context, r d.Deposit, by value.ID, key string) (bool, error)
	VoidDeposit(ctx context.Context, id value.ID, reason string, by value.ID, at time.Time) error

	// Exams returns those of the pupils, voided ones included, newest first.
	Exams(ctx context.Context, students []value.ID) ([]d.Exam, error)
	Exam(ctx context.Context, id value.ID) (d.Exam, error)
	ExamByKey(ctx context.Context, student value.ID, key string) (d.Exam, error)
	AddExam(ctx context.Context, e d.Exam, by value.ID, key string) (bool, error)
	VoidExam(ctx context.Context, id value.ID, reason string, by value.ID, at time.Time) error

	Goals(ctx context.Context, students []value.ID) (map[value.ID]d.Goal, error)
	// SaveGoals gives the pupils this goal, or none when it is nil.
	SaveGoals(ctx context.Context, students []value.ID, g *d.Goal, by value.ID, at time.Time) error
}
