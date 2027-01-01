//go:build integration

package postgres_test

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/access"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/adapters/postgres"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
	"github.com/cendekia-app/platform/apps/backend/modules/people"
)

// The ports the directory takes from access, roster and people, answered from a small school: two classes.
type school struct {
	staff    value.ID
	filter   access.Filter
	classOf  map[value.ID]value.ID   // student -> class
	students map[value.ID][]value.ID // class -> students
	names    map[value.ID]string
	unit     value.ID
}

func (s *school) CurrentStaff(context.Context) (value.ID, error) { return s.staff, nil }
func (s *school) CurrentRoles(context.Context) ([]string, error) { return nil, nil }
func (s *school) MembersWithRole(context.Context, string) ([]value.ID, error) {
	return nil, nil
}
func (s *school) Filter(context.Context, string, value.Date) (access.Filter, error) {
	return s.filter, nil
}
func (s *school) ClassGroupOf(_ context.Context, st value.ID, _ value.Date) (value.ID, error) {
	return s.classOf[st], nil
}
func (s *school) StudentsIn(_ context.Context, c value.ID, _ value.Date) ([]value.ID, error) {
	return s.students[c], nil
}
func (s *school) Student(_ context.Context, id value.ID) (people.StudentInfo, error) {
	if _, ok := s.names[id]; !ok {
		return people.StudentInfo{}, people.ErrNotFound
	}
	return people.StudentInfo{ID: id, UnitID: s.unit, FullName: s.names[id], Status: "active"}, nil
}
func (s *school) StudentsByIDs(_ context.Context, ids []value.ID) ([]people.StudentInfo, error) {
	out := make([]people.StudentInfo, 0, len(ids))
	for _, id := range ids {
		out = append(out, people.StudentInfo{ID: id, UnitID: s.unit, FullName: s.names[id]})
	}
	return out, nil
}

func (s *school) NextNumbers(ctx context.Context, tx pgx.Tx, _ string, _ value.Date, count int) ([]string, error) {
	return testReceiptNumbers(ctx, tx, count, 0)
}

// seed opens one savings account per student through the repository and returns the school and the accounts.
func seed(t *testing.T, perClass int) (context.Context, postgres.PendingStore, *school, map[value.ID][]value.ID, *pgxpool.Pool) {
	t.Helper()
	ctx, repo, _, owner, _ := setup(t, 0)
	s := &school{staff: value.NewID(), classOf: map[value.ID]value.ID{}, students: map[value.ID][]value.ID{}, names: map[value.ID]string{}}
	classA, classB := value.NewID(), value.NewID()
	accounts := map[value.ID][]value.ID{}
	today := value.Today(value.SystemClock{})
	for _, class := range []value.ID{classA, classB} {
		for i := range perClass {
			st := value.NewID()
			a, err := repo.Open(ctx, st, today, "")
			if err != nil {
				t.Fatal(err)
			}
			s.classOf[st] = class
			s.students[class] = append(s.students[class], st)
			s.names[st] = fmt.Sprintf("Murid %c%d", 'A'+rune(len(accounts)), i)
			accounts[class] = append(accounts[class], a.ID)
		}
	}
	scope, _ := tenancy.From(ctx)
	s.unit = scope.Unit
	s.filter = access.Filter{ClassGroups: []value.ID{classA}}
	store := postgres.PendingStore{ReceiptNames: receiptNames, Repo: repo, Flags: cashFlags{on: true}, Directory: postgres.ClassDirectory{Access: s, Roster: s, People: s}, Numbers: s}
	return ctx, store, s, accounts, owner
}

func classes(s *school) (a, b value.ID) {
	for c := range s.students {
		if s.filter.ClassGroups[0] == c {
			a = c
		} else {
			b = c
		}
	}
	return a, b
}

// BR-005: a homeroom teacher deposits for their own class and is refused for another class.
func TestHomeroomDepositsOnlyForOwnClass(t *testing.T) {
	t.Parallel()
	ctx, store, s, accounts, owner := seed(t, 2)
	a, b := classes(s)
	own := domain.Submission{CollectiveDeposit: deposit("own", accounts[a]), Class: a}
	if r, err := store.Submit(ctx, own); err != nil || len(r.Lines) != 2 {
		t.Fatalf("own class: %+v %v", r, err)
	}
	other := domain.Submission{CollectiveDeposit: deposit("other", accounts[b]), Class: b}
	if _, err := store.Submit(ctx, other); !errors.Is(err, access.ErrNotFound) {
		t.Fatalf("another class: %v, want access.ErrNotFound", err)
	}
	// An own-class deposit that names another class's student is refused too.
	mixed := domain.Submission{CollectiveDeposit: deposit("mixed", append([]value.ID{accounts[a][0]}, accounts[b][0])), Class: a}
	if _, err := store.Submit(ctx, mixed); !errors.Is(err, access.ErrNotFound) {
		t.Fatalf("a line for another class's student: %v, want access.ErrNotFound", err)
	}
	// All or nothing: the own-class line of the refused deposit was not recorded either.
	if journals, lines := recorded(t, owner); journals != 2 || lines != 2 {
		t.Fatalf("after the refused deposit: %d journals, %d pending lines in total, want 2 and 2", journals, lines)
	}
}

// recorded counts the journals in the unit and the deposit lines in the test database.
func recorded(t *testing.T, owner *pgxpool.Pool) (journals, lines int) {
	t.Helper()
	if err := owner.QueryRow(context.Background(), "SELECT count(*) FROM finance.ledger_journal").Scan(&journals); err != nil {
		t.Fatal(err)
	}
	if err := owner.QueryRow(context.Background(), "SELECT count(*) FROM finance.deposit_line").Scan(&lines); err != nil {
		t.Fatal(err)
	}
	return journals, lines
}

// A closed account takes no deposit, on the class path and on the teller path: the refusal is domain.ErrClosed
// (409 account-closed) and nothing is recorded.
func TestClosedAccountTakesNoDeposit(t *testing.T) {
	t.Parallel()
	ctx, store, s, accounts, owner := seed(t, 2)
	a, _ := classes(s)
	if err := closeAccount(ctx, store, accounts[a][0]); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Submit(ctx, domain.Submission{CollectiveDeposit: deposit("closed", accounts[a][:1]), Class: a}); !errors.Is(err, domain.ErrClosed) {
		t.Fatalf("collective deposit into a closed account: %v, want ErrClosed", err)
	}
	s.filter = access.Filter{All: true}
	desk := domain.Submission{CollectiveDeposit: deposit("desk", accounts[a][:1]), Teller: true}
	if _, err := store.Submit(ctx, desk); !errors.Is(err, domain.ErrClosed) {
		t.Fatalf("teller deposit into a closed account: %v, want ErrClosed", err)
	}
	if journals, lines := recorded(t, owner); journals != 0 || lines != 0 {
		t.Fatalf("a refused deposit left %d journals and %d lines", journals, lines)
	}
}

// A homeroom teacher cannot probe the teller path: an unknown and a real account answer the same.
func TestTellerPathRefusesHomeroomBeforeLookup(t *testing.T) {
	t.Parallel()
	ctx, store, s, accounts, _ := seed(t, 1)
	a, _ := classes(s)
	for name, id := range map[string]value.ID{"real": accounts[a][0], "unknown": value.NewID()} {
		_, err := store.Submit(ctx, domain.Submission{CollectiveDeposit: deposit("probe-"+name, []value.ID{id}), Teller: true})
		if !errors.Is(err, domain.ErrForbidden) {
			t.Errorf("%s account on the teller path as homeroom: %v, want ErrForbidden", name, err)
		}
	}
}

type treasurer struct{ staff value.ID }

func (r treasurer) CurrentStaff(context.Context) (value.ID, error) { return r.staff, nil }
func (r treasurer) CurrentRoles(context.Context) ([]string, error) { return []string{"treasurer"}, nil }
func (r treasurer) MembersWithRole(_ context.Context, role string) ([]value.ID, error) {
	if role == "treasurer" {
		return []value.ID{r.staff}, nil
	}
	return nil, nil
}

func closeAccount(ctx context.Context, store postgres.PendingStore, target value.ID) error {
	service := application.Accounts{Store: store.Repo, Roles: treasurer{value.NewID()}, Clock: value.SystemClock{}}
	_, err := service.Change(ctx, domain.ChangeStatus{AccountID: target, Version: 1, To: "closed"})
	return err
}

// Observe the actual lock chain in this test's database. A slow goroutine alone cannot prove blocking.
func blockedBy(t *testing.T, owner *pgxpool.Pool, pid uint32, done <-chan error) uint32 {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 4*time.Second)
	defer cancel()
	for {
		select {
		case err := <-done:
			t.Fatalf("operation finished before waiting for blocker %d: %v", pid, err)
		default:
		}
		var waiting uint32
		err := owner.QueryRow(ctx, `SELECT pid FROM pg_stat_activity
 WHERE datname=current_database() AND $1::int=ANY(pg_blocking_pids(pid))`, pid).Scan(&waiting)
		if err == nil {
			return waiting
		}
		if !errors.Is(err, pgx.ErrNoRows) {
			t.Fatalf("waiting for blocker %d: %v", pid, err)
		}
	}
}

// FR-003 (#793). Pause the first writer at a table it updates after locking the account.
// PostgreSQL must show the second writer blocked by the first before either can finish.
func orderedWrites(t *testing.T, depositFirst bool) {
	t.Helper()
	ctx, store, s, accounts, owner := seed(t, 2)
	a, _ := classes(s)
	target := accounts[a][0]
	hold, err := owner.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = hold.Rollback(ctx) }()
	lock := "LOCK TABLE finance.savings_card IN SHARE MODE"
	if depositFirst {
		lock = "LOCK TABLE finance.deposit_line IN SHARE MODE"
	}
	if _, err := hold.Exec(ctx, lock); err != nil {
		t.Fatal(err)
	}
	deposited, closed := make(chan error, 1), make(chan error, 1)
	submit := func() {
		_, err := store.Submit(ctx, domain.Submission{CollectiveDeposit: deposit("hold", accounts[a]), Class: a})
		deposited <- err
	}
	shut := func() { closed <- closeAccount(ctx, store, target) }
	first, second := shut, submit
	winner, loser := closed, deposited
	want, count := domain.ErrClosed, 0
	if depositFirst {
		first, second = submit, shut
		winner, loser = deposited, closed
		want, count = domain.ErrPendingDeposit, len(accounts[a])
	}
	go first()
	pid := blockedBy(t, owner, hold.Conn().PgConn().PID(), winner)
	go second()
	blockedBy(t, owner, pid, loser)
	if err := hold.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	if err := <-winner; err != nil {
		t.Fatal(err)
	}
	if err := <-loser; !errors.Is(err, want) {
		t.Fatalf("second writer: %v, want %v", err, want)
	}
	if journals, lines := recorded(t, owner); journals != count || lines != count {
		t.Fatalf("got %d journals and %d lines, want %d of each", journals, lines, count)
	}
}

func TestCloseWaitsForDeposit(t *testing.T) { orderedWrites(t, true) }
func TestDepositWaitsForClose(t *testing.T) { orderedWrites(t, false) }

func TestOverlappingDepositsDoNotDeadlock(t *testing.T) {
	t.Parallel()
	ctx, store, s, accounts, _ := seed(t, 6)
	a, _ := classes(s)
	var wg sync.WaitGroup
	errs := make(chan error, 16)
	for i := range 16 {
		wg.Go(func() {
			// Each caller names the accounts in a different order; the directory locks them in ascending ID.
			lines := append([]value.ID(nil), accounts[a]...)
			for j := range lines {
				k := (j + i) % len(lines)
				lines[j], lines[k] = lines[k], lines[j]
			}
			_, err := store.Submit(ctx, domain.Submission{CollectiveDeposit: deposit(fmt.Sprintf("k%d", i), lines), Class: a})
			errs <- err
		})
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Fatal(err)
		}
	}
}

func (*school) Policy(ctx context.Context, key string, on value.Date, out any) error {
	return (channelSettings{allowed: []string{"collective", "teller"}}).Policy(ctx, key, on, out)
}
