//go:build integration

package postgres_test

import (
	"context"
	"errors"
	"testing"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/access"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/adapters/postgres"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
	"github.com/cendekia-app/platform/apps/backend/modules/people"
	"github.com/cendekia-app/platform/apps/backend/modules/roster"
)

type placementFailure struct {
	*school
	err error
}

func (p placementFailure) ClassGroupOf(context.Context, value.ID, value.Date) (value.ID, error) {
	return value.ID{}, p.err
}

type pupilDirectory struct {
	*school
	status string
	unit   value.ID
	err    error
}

func (p pupilDirectory) Student(_ context.Context, id value.ID) (people.StudentInfo, error) {
	if p.err != nil {
		return people.StudentInfo{}, p.err
	}
	unit := p.unit
	if unit == (value.ID{}) {
		unit = p.school.unit
	}
	status := p.status
	if status == "" {
		status = "active"
	}
	return people.StudentInfo{ID: id, UnitID: unit, FullName: p.names[id], Status: status}, nil
}

func classlessReceiptNames(_ context.Context, staff, class value.ID, _ value.Date) (string, string, error) {
	name := ""
	if class != (value.ID{}) {
		name = "7A"
	}
	return "Petugas", name, nil
}

func TestTellerDepositWithoutClassStore(t *testing.T) {
	t.Parallel()
	ctx, store, s, accounts, owner := seed(t, 1)
	a, _ := classes(s)
	s.filter = access.Filter{All: true}
	store.ReceiptNames = classlessReceiptNames
	store.Directory = postgres.ClassDirectory{Access: s, Roster: placementFailure{s, roster.ErrNotFound}, People: s}
	account := accounts[a][0]
	d := domain.Submission{CollectiveDeposit: deposit("classless", []value.ID{account}), Teller: true}
	saved, err := store.Submit(ctx, d)
	if err != nil {
		t.Fatal(err)
	}
	if saved.Class != (value.ID{}) {
		t.Fatalf("class %s, want none", saved.Class)
	}
	var noClass, noName bool
	if err := owner.QueryRow(ctx, `SELECT d.class_group_id IS NULL, l.class_name IS NULL
 FROM finance.deposit d JOIN finance.deposit_line l ON l.deposit_id=d.id WHERE d.id=$1`, saved.ID).Scan(&noClass, &noName); err != nil || !noClass || !noName {
		t.Fatalf("classless=%v noName=%v (%v)", noClass, noName, err)
	}
	store.Directory = postgres.ClassDirectory{Access: s, Roster: placementFailure{s, roster.ErrNotFound}, People: pupilDirectory{school: s, err: errors.New("people offline after commit")}}
	again, err := store.Submit(ctx, d)
	if err != nil || !again.Replayed || again.ID != saved.ID || len(again.Lines) != 1 {
		t.Fatalf("replay: %+v %v", again, err)
	}
	if journals, lines := recorded(t, owner); journals != 1 || lines != 1 {
		t.Fatalf("after replay: %d journals, %d lines", journals, lines)
	}

	depositID := saved.ID
	receipts, err := store.Repo.Receipts(ctx, application.ReceiptFilter{All: true, Deposit: &depositID})
	if err != nil || len(receipts) != 1 || receipts[0].Class != (value.ID{}) || receipts[0].ClassName != "" {
		t.Fatalf("receipts: %+v %v", receipts, err)
	}
	page, err := store.Repo.DepositPage(ctx, application.DepositFilter{Scope: access.Filter{All: true}, Limit: 1})
	if err != nil || len(page) != 1 || page[0].Class != (value.ID{}) {
		t.Fatalf("deposit history: %+v %v", page, err)
	}
}

func TestTellerDepositWithoutClassRefusesUnconfirmedPupil(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		people func(*school) postgres.ClassDirectory
		target error
	}{
		{"inactive pupil", func(s *school) postgres.ClassDirectory {
			return postgres.ClassDirectory{Access: s, Roster: placementFailure{s, roster.ErrNotFound}, People: pupilDirectory{school: s, status: "withdrawn"}}
		}, domain.ErrNotRegistered},
		{"cross-unit pupil", func(s *school) postgres.ClassDirectory {
			return postgres.ClassDirectory{Access: s, Roster: placementFailure{s, roster.ErrNotFound}, People: pupilDirectory{school: s, unit: value.NewID()}}
		}, domain.ErrNotRegistered},
		{"missing pupil", func(s *school) postgres.ClassDirectory {
			return postgres.ClassDirectory{Access: s, Roster: placementFailure{s, roster.ErrNotFound}, People: pupilDirectory{school: s, err: people.ErrNotFound}}
		}, domain.ErrNotRegistered},
		{"roster lookup fault", func(s *school) postgres.ClassDirectory {
			return postgres.ClassDirectory{Access: s, Roster: placementFailure{s, errors.New("roster lookup down")}, People: s}
		}, nil},
		{"people lookup fault", func(s *school) postgres.ClassDirectory {
			return postgres.ClassDirectory{Access: s, Roster: placementFailure{s, roster.ErrNotFound}, People: pupilDirectory{school: s, err: errors.New("people lookup down")}}
		}, domain.ErrStudentLookup},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ctx, store, s, accounts, owner := seed(t, 1)
			a, _ := classes(s)
			s.filter = access.Filter{All: true}
			store.ReceiptNames = classlessReceiptNames
			store.Directory = tc.people(s)
			account := accounts[a][0]
			_, err := store.Submit(ctx, domain.Submission{CollectiveDeposit: deposit("refused", []value.ID{account}), Teller: true})
			if err == nil {
				t.Fatal("deposit accepted")
			}
			if tc.target != nil {
				if !errors.Is(err, tc.target) {
					t.Fatalf("error %v, want %v", err, tc.target)
				}
			} else if errors.Is(err, domain.ErrNotRegistered) {
				t.Fatalf("lookup fault reported as an unconfirmed pupil: %v", err)
			}
			if journals, lines := recorded(t, owner); journals != 0 || lines != 0 {
				t.Fatalf("refused deposit stored %d journals, %d lines", journals, lines)
			}
		})
	}
}
