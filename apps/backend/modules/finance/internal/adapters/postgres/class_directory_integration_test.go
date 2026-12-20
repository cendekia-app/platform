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
	hook     func() // called while a deposit holds its account locks
}

func (s *school) CurrentStaff(context.Context) (value.ID, error) { return s.staff, nil }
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
func (s *school) StudentsByIDs(_ context.Context, ids []value.ID) ([]people.StudentInfo, error) {
	out := make([]people.StudentInfo, 0, len(ids))
	for _, id := range ids {
		out = append(out, people.StudentInfo{ID: id, UnitID: s.unit, FullName: s.names[id]})
	}
	return out, nil
}

// NextNumber runs after the directory locked the accounts, inside the deposit's transaction.
func (s *school) NextNumber(ctx context.Context, tx pgx.Tx, _ string, _ value.Date) (string, error) {
	if s.hook != nil {
		s.hook()
	}
	var n int
	if err := tx.QueryRow(ctx, "SELECT count(*) FROM ledger_journal").Scan(&n); err != nil {
		return "", fmt.Errorf("count journals: %w", err)
	}
	return fmt.Sprintf("R-%d", n), nil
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
	store := postgres.PendingStore{Repo: repo, Directory: postgres.ClassDirectory{Access: s, Roster: s, People: s}, Numbers: s}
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
	ctx, store, s, accounts, _ := seed(t, 2)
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
	if _, err := store.Submit(ctx, mixed); err == nil {
		t.Fatal("a line for another class's student was accepted")
	}
}

// A closed account takes no deposit, on the class path and on the teller path.
func TestClosedAccountTakesNoDeposit(t *testing.T) {
	ctx, store, s, accounts, owner := seed(t, 2)
	a, _ := classes(s)
	if _, err := owner.Exec(ctx, "UPDATE finance.savings_account SET status='closed', closed_on=current_date WHERE id=$1", accounts[a][0]); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Submit(ctx, domain.Submission{CollectiveDeposit: deposit("closed", accounts[a][:1]), Class: a}); err == nil {
		t.Fatal("a closed account took a collective deposit")
	}
	s.filter = access.Filter{All: true}
	desk := domain.Submission{CollectiveDeposit: deposit("desk", accounts[a][:1]), Teller: true}
	if _, err := store.Submit(ctx, desk); err == nil {
		t.Fatal("a closed account took a teller deposit")
	}
}

// FR-003: a deposit holds FOR SHARE on its account rows, so a close waits for it, and concurrent deposits that
// overlap lock in ascending ID order and never deadlock.
func TestCloseWaitsForDeposit(t *testing.T) {
	ctx, store, s, accounts, owner := seed(t, 3)
	a, _ := classes(s)
	locked, release := make(chan struct{}), make(chan struct{})
	var once, releaseOnce sync.Once
	// A failed assertion must not leave the deposit waiting for ever.
	t.Cleanup(func() { releaseOnce.Do(func() { close(release) }) })
	s.hook = func() {
		once.Do(func() { close(locked) })
		<-release
	}
	deposited := make(chan error, 1)
	go func() {
		_, err := store.Submit(ctx, domain.Submission{CollectiveDeposit: deposit("hold", accounts[a]), Class: a})
		deposited <- err
	}()
	<-locked
	closed := make(chan error, 1)
	go func() {
		_, err := owner.Exec(ctx, "UPDATE finance.savings_account SET status='closed', closed_on=current_date WHERE id=$1", accounts[a][1])
		closed <- err
	}()
	select {
	case err := <-closed:
		t.Fatalf("the close finished while a deposit held the account (%v)", err)
	case <-time.After(400 * time.Millisecond):
	}
	releaseOnce.Do(func() { close(release) })
	if err := <-deposited; err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-closed: // the close went through once the deposit committed
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("the close never finished")
	}
}

func TestOverlappingDepositsDoNotDeadlock(t *testing.T) {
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
