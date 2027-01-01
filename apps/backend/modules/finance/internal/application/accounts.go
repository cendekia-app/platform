package application

import (
	"context"
	"errors"
	"slices"

	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
	"github.com/cendekia-app/platform/apps/backend/modules/people"
	"github.com/cendekia-app/platform/apps/backend/modules/roster"
)

// AccountStore opens accounts and serializes changes with deposits.
type AccountStore interface {
	Open(context.Context, value.ID, value.Date, string) (domain.Account, error)
	ChangeStatus(context.Context, domain.ChangeStatus) (domain.Account, error)
}

// AccountRoles resolves roles for the acting staff member in this unit.
type AccountRoles interface {
	CurrentStaff(context.Context) (value.ID, error)
	CurrentRoles(context.Context) ([]string, error)
	MembersWithRole(context.Context, string) ([]value.ID, error)
}

// StudentDirectory reads the scoped student through people.
type StudentDirectory interface {
	Student(context.Context, value.ID) (people.StudentInfo, error)
}

// Placements checks class membership on the opening day.
type Placements interface {
	ClassGroupOf(context.Context, value.ID, value.Date) (value.ID, error)
}

// Accounts coordinates the savings lifecycle.
type Accounts struct {
	Store  AccountStore
	Roles  AccountRoles
	People StudentDirectory
	Roster Placements
	Clock  value.Clock
}

// Create checks registration and enrolment before opening the ledger account.
func (s Accounts) Create(ctx context.Context, id value.ID, key string) (domain.Account, error) {
	scope, ok := tenancy.From(ctx)
	if !ok || !scope.Write {
		return domain.Account{}, domain.ErrAccountForbidden
	}
	day := value.Today(s.Clock)
	if err := VerifyActiveStudent(ctx, s.People, id, day); err != nil {
		return domain.Account{}, err
	}
	group, err := s.Roster.ClassGroupOf(ctx, id, day)
	if errors.Is(err, roster.ErrNotFound) || errors.Is(err, roster.ErrNoCurrentSemester) {
		return domain.Account{}, domain.ErrStudentNotRegistered
	}
	if err != nil {
		return domain.Account{}, err
	}
	if group == (value.ID{}) {
		return domain.Account{}, domain.ErrStudentNotRegistered
	}
	return s.Store.Open(ctx, id, day, key)
}

// Change resolves staff roles independently of the requested transition.
func (s Accounts) Change(ctx context.Context, c domain.ChangeStatus) (domain.Account, error) {
	scope, ok := tenancy.From(ctx)
	if !ok || !scope.Write {
		return domain.Account{}, domain.ErrAccountForbidden
	}
	actor, err := s.Roles.CurrentStaff(ctx)
	if err != nil {
		return domain.Account{}, err
	}
	held, err := s.Roles.CurrentRoles(ctx)
	if err != nil {
		return domain.Account{}, err
	}
	c.Actor, c.On = actor, value.Today(s.Clock)
	c.Principal, c.Treasurer = slices.Contains(held, "principal"), slices.Contains(held, "treasurer")
	return s.Store.ChangeStatus(ctx, c)
}

func VerifyActiveStudent(ctx context.Context, directory StudentDirectory, id value.ID, day value.Date) error {
	scope, ok := tenancy.From(ctx)
	if !ok || scope.Unit == (value.ID{}) {
		return domain.ErrForbidden
	}
	student, err := directory.Student(ctx, id)
	if errors.Is(err, people.ErrNotFound) {
		return domain.ErrStudentNotRegistered
	}
	if err != nil {
		return err
	}
	if student.ID != id || student.UnitID != scope.Unit || student.Status != "active" || student.StatusSince.After(day) {
		return domain.ErrStudentNotRegistered
	}
	return nil
}
