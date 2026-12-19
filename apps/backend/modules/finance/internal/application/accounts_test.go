package application_test

import (
	"context"
	"errors"
	"testing"

	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
	"github.com/cendekia-app/platform/apps/backend/modules/people"
)

type enrolment struct {
	application.AccountStore
	info   people.StudentInfo
	group  value.ID
	opened bool
}

func (f *enrolment) Student(context.Context, value.ID) (people.StudentInfo, error) {
	if f.info.ID == (value.ID{}) {
		return people.StudentInfo{}, people.ErrNotFound
	}
	return f.info, nil
}
func (f *enrolment) ClassGroupOf(context.Context, value.ID, value.Date) (value.ID, error) {
	return f.group, nil
}
func (f *enrolment) Open(context.Context, value.ID, value.Date, string) (domain.Account, error) {
	if f.opened {
		return domain.Account{}, domain.ErrAccountExists
	}
	f.opened = true
	return domain.Account{}, nil
}
func TestRegisteredStudentsOnly(t *testing.T) {
	t.Parallel()
	student, unit := value.NewID(), value.NewID()
	ctx := tenancy.With(t.Context(), tenancy.Scope{Unit: unit, Write: true})
	f := &enrolment{}
	s := application.Accounts{Store: f, People: f, Roster: f, Clock: value.SystemClock{}}
	for _, tc := range []struct {
		id, unit, group value.ID
		want            error
	}{
		{value.ID{}, unit, value.ID{}, domain.ErrStudentNotRegistered},
		{student, value.NewID(), value.NewID(), domain.ErrStudentNotRegistered},
		{student, unit, value.ID{}, domain.ErrStudentNotRegistered},
		{student, unit, value.NewID(), nil},
		{student, unit, value.NewID(), domain.ErrAccountExists},
	} {
		f.info = people.StudentInfo{ID: tc.id, UnitID: tc.unit, Status: "active"}
		f.group = tc.group
		if _, err := s.Create(ctx, student, "key"); !errors.Is(err, tc.want) {
			t.Errorf("got %v want %v", err, tc.want)
		}
	}
}
