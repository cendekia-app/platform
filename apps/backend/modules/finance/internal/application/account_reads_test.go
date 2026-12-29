package application_test

import (
	"context"
	"errors"
	"testing"

	"github.com/cendekia-app/platform/apps/backend/engines/ledger"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/access"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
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

func (g groups) ClassGroupsOf(context.Context, []value.ID, value.Date) (map[value.ID]value.ID, error) {
	return g.byID, nil
}

func (g groups) StudentsIn(_ context.Context, group value.ID, _ value.Date) ([]value.ID, error) {
	var students []value.ID
	for id, class := range g.byID {
		if class == group {
			students = append(students, id)
		}
	}
	return students, nil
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
	for _, tc := range []struct {
		filter access.Filter
		class  value.ID
		want   int
	}{
		{access.Filter{}, value.ID{}, 0},
		{access.Filter{ClassGroups: []value.ID{a}}, b, 0},
		{access.Filter{ClassGroups: []value.ID{a}}, a, 1},
		{access.Filter{All: true}, b, 1},
	} {
		policy.filter = tc.filter
		got, err := s.Visible(ctx, application.AccountFilter{Class: tc.class}, permission)
		if err != nil || len(got) != tc.want {
			t.Fatalf("class filter returned %d, %v, want %d", len(got), err, tc.want)
		}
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

type readLog struct {
	audit.Service
	entry audit.Read
	err   error
}

func (l *readLog) RecordRead(_ context.Context, entry audit.Read) error {
	l.entry = entry
	return l.err
}

func TestAccountReadAudit(t *testing.T) {
	t.Parallel()
	rows := []application.AccountView{{Account: domain.Account{ID: value.NewID()}}}
	s := application.AccountReads{}
	if err := s.RecordView(t.Context(), "getSavingsAccount", rows); !errors.Is(err, domain.ErrAccountForbidden) {
		t.Fatalf("missing audit: %v", err)
	}
	log := &readLog{err: errors.New("read log unavailable")}
	s.Audit = log
	if err := s.RecordView(t.Context(), "getSavingsAccount", rows); !errors.Is(err, log.err) {
		t.Fatalf("audit failure: %v", err)
	}
	if log.entry.TargetCount != 1 || len(log.entry.TargetIDs) != 1 || log.entry.TargetIDs[0] != rows[0].ID {
		t.Fatal("incorrect read audit targets")
	}
}

func TestBoardCannotChangeAccounts(t *testing.T) {
	t.Parallel()
	ctx := tenancy.With(t.Context(), tenancy.Scope{Unit: value.NewID()})
	s := application.Accounts{}
	if _, err := s.Create(ctx, value.NewID(), "open"); !errors.Is(err, domain.ErrAccountForbidden) {
		t.Fatalf("board create: %v", err)
	}
	if _, err := s.Change(ctx, domain.ChangeStatus{AccountID: value.NewID(), To: "closed"}); !errors.Is(err, domain.ErrAccountForbidden) {
		t.Fatalf("board close: %v", err)
	}
}

type batchGroups struct {
	roster.Service
	students      []value.ID
	labels, batch int
}

func (g *batchGroups) ClassGroupsOf(context.Context, []value.ID, value.Date) (map[value.ID]value.ID, error) {
	g.labels++
	return nil, nil
}

func (g *batchGroups) StudentsIn(context.Context, value.ID, value.Date) ([]value.ID, error) {
	g.batch++
	return g.students, nil
}

func TestBatchClassAndMissingNames(t *testing.T) {
	t.Parallel()
	ctx := tenancy.With(t.Context(), tenancy.Scope{Unit: value.NewID()})
	first, second, outside := value.NewID(), value.NewID(), value.NewID()
	group := value.NewID()
	g := &batchGroups{students: []value.ID{first, second}}
	rows := make([]application.AccountView, 0, 3)
	for _, id := range []value.ID{first, second, outside} {
		rows = append(rows, application.AccountView{Account: domain.Account{ID: value.NewID(), StudentID: id}})
	}
	policy := &readPolicy{filter: access.Filter{ClassGroups: []value.ID{group}}}
	s := application.AccountReads{Store: readAccounts{rows: rows}, Access: policy, Roster: g, People: names{byID: map[value.ID]string{second: "B", outside: "C"}}, Clock: value.SystemClock{}}
	got, err := s.Visible(ctx, application.AccountFilter{}, "finance.account.read")
	if err != nil || len(got) != 1 || got[0].StudentID != second || got[0].Class != group || g.labels != 0 || g.batch != 1 {
		t.Errorf("class rows=%d labels=%d batch=%d err=%v", len(got), g.labels, g.batch, err)
	}
	policy.filter = access.Filter{All: true}
	got, err = s.Visible(ctx, application.AccountFilter{}, "finance.account.read")
	if err != nil || len(got) != 2 || g.labels != 0 {
		t.Errorf("unit rows=%d labels=%d err=%v", len(got), g.labels, err)
	}
	page, next, err := s.Page(ctx, application.AccountFilter{}, 2, "")
	if err != nil || len(page) != 2 || next != "" || g.labels != 1 {
		t.Fatalf("page rows=%d labels=%d err=%v", len(page), g.labels, err)
	}
}

type counterStore struct {
	readAccounts
	got *value.ID
}

func (s counterStore) FindAccounts(ctx context.Context, q application.AccountFilter) ([]application.AccountView, error) {
	*s.got = q.Counter
	return s.readAccounts.FindAccounts(ctx, q)
}

type countPolicy struct {
	readPolicy
	counts bool
}

func (p *countPolicy) Can(context.Context, string, access.Target) error {
	if !p.counts {
		return access.ErrForbidden
	}
	return nil
}

// Only someone who may count a handover is treated as a possible recounter.
func TestVisibleMarksPossibleRecounters(t *testing.T) {
	staff := value.NewID()
	for _, counts := range []bool{true, false} {
		var got value.ID
		policy := &countPolicy{readPolicy: readPolicy{filter: access.Filter{All: true}}, counts: counts}
		s := application.AccountReads{Store: counterStore{got: &got}, Access: policy, Roles: cashRoles{staff, "any"}, People: names{}, Clock: value.SystemClock{}}
		ctx := tenancy.With(t.Context(), tenancy.Scope{Unit: value.NewID(), Write: true})
		if _, err := s.Visible(ctx, application.AccountFilter{}, "finance.account.read"); err != nil {
			t.Fatal(err)
		}
		if (got == staff) != counts {
			t.Errorf("counts %v: counter = %v", counts, got)
		}
	}
}
