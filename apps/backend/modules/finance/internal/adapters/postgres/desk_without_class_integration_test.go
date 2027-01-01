//go:build integration

package postgres_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
	"github.com/cendekia-app/platform/apps/backend/modules/people"
	"github.com/cendekia-app/platform/apps/backend/modules/roster"
)

type rosterResult struct {
	class value.ID
	err   error
}

func (rosterResult) StudentsIn(context.Context, value.ID, value.Date) ([]value.ID, error) {
	return nil, nil
}
func (r rosterResult) ClassGroupOf(context.Context, value.ID, value.Date) (value.ID, error) {
	return r.class, r.err
}

type pupilStatus struct {
	*deskPeople
	status string
	unit   value.ID
	err    error
}

func (p pupilStatus) Student(ctx context.Context, id value.ID) (people.StudentInfo, error) {
	if p.err != nil {
		return people.StudentInfo{}, p.err
	}
	scope, _ := tenancy.From(ctx)
	unit := scope.Unit
	if p.unit != (value.ID{}) {
		unit = p.unit
	}
	status := p.status
	if status == "" {
		status = "active"
	}
	return people.StudentInfo{ID: id, UnitID: unit, FullName: "Murid Uji", Status: status}, nil
}

func debitRequestCount(t *testing.T, x deskFixture) int {
	t.Helper()
	var n int
	if err := x.owner.QueryRow(x.ctx, `SELECT count(*) FROM finance.debit_request WHERE account_id=$1`, x.account).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

// CDK-20 at the store: only a genuine roster absence stores a NULL class; lookup faults still fail.
func TestDeskWithdrawalWithoutClass(t *testing.T) {
	t.Parallel()
	x := deskSetup(t)
	x.store.Roster = rosterResult{err: roster.ErrNotFound}
	d, err := x.withdraw("classless", 1000)
	if err != nil {
		t.Fatal(err)
	}
	var class *value.ID
	var journal *value.ID
	if err := x.owner.QueryRow(x.ctx, `SELECT class_group_id,journal_id FROM finance.debit_request WHERE id=$1`, d.ID).Scan(&class, &journal); err != nil {
		t.Fatal(err)
	}
	if class != nil || journal != nil {
		t.Fatalf("class=%v journal=%v, want both NULL", class, journal)
	}
	want := value.Today(value.SystemClock{}).AddDays(1).MidnightUTC().Add(-7 * time.Hour)
	if !d.ExpiresAt.Equal(want) {
		t.Fatalf("expiry %v, want %v", d.ExpiresAt, want)
	}
}

func TestDeskWithdrawalKeepsClassWhenPlaced(t *testing.T) {
	t.Parallel()
	x := deskSetup(t)
	d, err := x.withdraw("placed", 1000)
	if err != nil {
		t.Fatal(err)
	}
	var class value.ID
	if err := x.owner.QueryRow(x.ctx, `SELECT class_group_id FROM finance.debit_request WHERE id=$1`, d.ID).Scan(&class); err != nil {
		t.Fatal(err)
	}
	if class != x.class {
		t.Fatalf("class %s, want %s", class, x.class)
	}
}

func TestDeskWithdrawalRefusesUnknownPupilOrLookupFault(t *testing.T) {
	t.Parallel()
	known := func(x deskFixture) *deskPeople { return x.store.People.(*deskPeople) }
	tests := []struct {
		name   string
		setup  func(*deskFixture)
		target error
	}{
		{"inactive pupil", func(x *deskFixture) {
			x.store.People = pupilStatus{deskPeople: known(*x), status: "withdrawn"}
		}, domain.ErrStudentNotRegistered},
		{"cross-unit pupil", func(x *deskFixture) {
			x.store.People = pupilStatus{deskPeople: known(*x), unit: value.NewID()}
		}, domain.ErrStudentNotRegistered},
		{"missing pupil", func(x *deskFixture) {
			x.store.People = pupilStatus{deskPeople: known(*x), err: people.ErrNotFound}
		}, domain.ErrStudentNotRegistered},
		{"zero class from roster", func(x *deskFixture) {
			x.store.Roster = rosterResult{}
		}, domain.ErrStudentNotRegistered},
		{"people fault", func(x *deskFixture) {
			x.store.People = pupilStatus{deskPeople: known(*x), err: errors.New("people lookup down")}
		}, nil},
		{"semester lookup fault", func(x *deskFixture) { x.store.Roster = rosterResult{err: roster.ErrNoCurrentSemester} }, roster.ErrNoCurrentSemester},
		{"roster fault", func(x *deskFixture) {
			x.store.Roster = rosterResult{err: errors.New("roster lookup down")}
		}, nil},
		{"missing people", func(x *deskFixture) {
			x.store.People = nil
		}, domain.ErrUnavailable},
		{"missing roster", func(x *deskFixture) {
			x.store.Roster = nil
		}, domain.ErrUnavailable},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			x := deskSetup(t)
			tc.setup(&x)
			_, err := x.withdraw("refused", 1000)
			if err == nil {
				t.Fatal("withdrawal accepted")
			}
			if tc.target != nil {
				if !errors.Is(err, tc.target) {
					t.Fatalf("error %v, want %v", err, tc.target)
				}
			} else if errors.Is(err, domain.ErrStudentNotRegistered) || errors.Is(err, domain.ErrNotRegistered) {
				t.Fatalf("lookup fault reported as an unregistered pupil: %v", err)
			}
			if n := debitRequestCount(t, x); n != 0 {
				t.Fatalf("refused withdrawal stored %d requests", n)
			}
		})
	}
}
