package application_test

import (
	"context"
	"errors"
	"testing"

	"github.com/cendekia-app/platform/apps/backend/engines/ledger"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/access"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
	"github.com/cendekia-app/platform/apps/backend/modules/people"
	"github.com/cendekia-app/platform/apps/backend/modules/roster"
)

type readPolicy struct {
	access.Service
	filter access.Filter
}

func (p *readPolicy) Filter(context.Context, string, value.Date) (access.Filter, error) {
	return p.filter, nil
}

type groups struct {
	roster.Service
	byID map[value.ID]value.ID
}

func (g groups) ClassGroupOf(_ context.Context, id value.ID, _ value.Date) (value.ID, error) {
	return g.byID[id], nil
}

type names struct {
	people.Service
	byID map[value.ID]string
}

func (n names) StudentsByIDs(ctx context.Context, ids []value.ID) ([]people.StudentInfo, error) {
	scope, _ := tenancy.From(ctx)
	out := make([]people.StudentInfo, len(ids))
	for i, id := range ids {
		out[i] = people.StudentInfo{ID: id, UnitID: scope.Unit, FullName: n.byID[id]}
	}
	return out, nil
}

type readAccounts struct {
	application.ReadStore
	rows []application.AccountView
}

func (s readAccounts) FindAccounts(_ context.Context, q application.AccountFilter) ([]application.AccountView, error) {
	var out []application.AccountView
	for _, a := range s.rows {
		if q.ID == (value.ID{}) || q.ID == a.ID {
			out = append(out, a)
		}
	}
	return out, nil
}

func TestClassScopedAccounts(t *testing.T) {
	t.Parallel()
	ctx := tenancy.With(t.Context(), tenancy.Scope{Unit: value.NewID()})
	a, b := value.NewID(), value.NewID()
	first, second := value.NewID(), value.NewID()
	accounts := []application.AccountView{{Account: domain.Account{ID: value.NewID(), StudentID: first}}, {Account: domain.Account{ID: value.NewID(), StudentID: second}}}
	policy := &readPolicy{filter: access.Filter{ClassGroups: []value.ID{a}}}
	s := application.AccountReads{Store: readAccounts{rows: accounts}, Access: policy, Roster: groups{byID: map[value.ID]value.ID{first: a, second: b}}, People: names{byID: map[value.ID]string{first: "B", second: "A"}}, Clock: value.SystemClock{}}
	const permission = "finance.account.read"
	rows, err := s.Visible(ctx, application.AccountFilter{}, permission)
	if err != nil || len(rows) != 1 || rows[0].StudentID != first {
		t.Fatalf("teacher rows %d %v", len(rows), err)
	}
	if _, err = s.Detail(ctx, accounts[1].ID, permission); !errors.Is(err, domain.ErrAccountNotFound) {
		t.Fatalf("foreign class: %v", err)
	}
	policy.filter = access.Filter{All: true}
	if _, err = s.Detail(ctx, accounts[1].ID, permission); err != nil {
		t.Fatal(err)
	}
	rows, err = s.Visible(ctx, application.AccountFilter{}, permission)
	if err != nil || len(rows) != 2 {
		t.Fatalf("board rows %d %v", len(rows), err)
	}
	page, next, err := application.AccountPage(rows, 1, "")
	if err != nil || len(page) != 1 || page[0].StudentID != second || next == "" {
		t.Fatalf("first page %v", err)
	}
	page, next, err = application.AccountPage(rows, 1, next)
	if err != nil || len(page) != 1 || page[0].StudentID != first || next != "" {
		t.Fatalf("second page %v", err)
	}
	if _, _, err = application.AccountPage(rows, 1, "invalid"); !errors.Is(err, ledger.ErrInvalidCursor) {
		t.Fatalf("cursor %v", err)
	}
}
