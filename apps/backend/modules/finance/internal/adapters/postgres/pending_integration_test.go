//go:build integration

package postgres_test

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/adapters/postgres"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
	"github.com/cendekia-app/platform/apps/backend/modules/setting"
)

type directory struct {
	staff, class value.ID
	failAt       int
}

func (f *directory) Authorize(context.Context, pgx.Tx, value.Date, domain.Selection, bool) (application.Access, error) {
	return application.Access{Staff: f.staff, Role: "homeroom_teacher", Classes: []value.ID{f.class}}, nil
}
func (f *directory) Placed(context.Context, pgx.Tx, value.Date, domain.Selection) (domain.Placed, error) {
	return domain.Placed{Class: f.class}, nil
}
func (f *directory) Members(ctx context.Context, tx pgx.Tx, _ domain.Placed, _ domain.Selection, _ bool) ([]domain.Candidate, string, error) {
	rows, err := tx.Query(ctx, `SELECT id,student_id,balance FROM savings_account ORDER BY id`)
	if err != nil {
		return nil, "", err
	}
	defer rows.Close()
	var members []domain.Candidate
	for rows.Next() {
		m := domain.Candidate{Name: "Murid Uji", Class: f.class, Status: "active"}
		if err := rows.Scan(&m.Account, &m.Student, &m.Balance); err != nil {
			return nil, "", err
		}
		members = append(members, m)
	}
	return members, "", rows.Err()
}
func (f *directory) NextNumber(ctx context.Context, tx pgx.Tx, _ string, _ value.Date) (string, error) {
	var n int
	if err := tx.QueryRow(ctx, "SELECT count(*) FROM ledger_journal").Scan(&n); err != nil {
		return "", err
	}
	if n == f.failAt {
		return "", domain.ErrUnavailable
	}
	return fmt.Sprintf("R-%d", n), nil
}

func (f *directory) NextNumbers(ctx context.Context, tx pgx.Tx, _ string, _ value.Date, count int) ([]string, error) {
	return testReceiptNumbers(ctx, tx, count, f.failAt)
}

// Every line has just posted. Derive the whole range from the last journal in this transaction.
func testReceiptNumbers(ctx context.Context, tx pgx.Tx, count, failAt int) ([]string, error) {
	var last int
	if err := tx.QueryRow(ctx, "SELECT count(*) FROM ledger_journal").Scan(&last); err != nil {
		return nil, err
	}
	numbers := make([]string, count)
	for i := range numbers {
		n := last - count + i + 1
		if n == failAt {
			return nil, domain.ErrUnavailable
		}
		numbers[i] = fmt.Sprintf("R-%d", n)
	}
	return numbers, nil
}

type channelSettings struct {
	*directory
	allowed []string
	limit   value.Rupiah // zero serves the registry default
}

func (s channelSettings) Policy(_ context.Context, key string, on value.Date, out any) error {
	if key == "finance.deposit_line_max_amount" && !on.IsZero() {
		v, ok := out.(*setting.AmountLimit)
		if !ok {
			return domain.ErrUnavailable
		}
		*v = setting.AmountLimit{Amount: cmp.Or(s.limit, domain.MaxLineAmount)}
		return nil
	}
	if key != "finance.collection_channels" || on.IsZero() {
		return domain.ErrUnavailable
	}
	v, ok := out.(*[]string)
	if !ok {
		return domain.ErrUnavailable
	}
	*v = s.allowed
	return nil
}

func TestCollectionChannels(t *testing.T) {
	t.Parallel()
	ctx, repo, _, owner, ids := setup(t, 1)
	f := &directory{staff: value.NewID(), class: value.NewID()}
	teller := &desk{directory: f, enabled: true}
	store := postgres.PendingStore{ReceiptNames: receiptNames, Repo: repo, Directory: f, Numbers: channelSettings{directory: f, allowed: []string{"teller"}}, Flags: teller}
	d := domain.Submission{CollectiveDeposit: deposit("class", ids), Class: f.class}
	if _, err := store.Submit(ctx, d); !errors.Is(err, domain.ErrChannelDisabled) {
		t.Fatalf("collective: %v", err)
	}
	store.Directory = teller
	store.Numbers = channelSettings{directory: f, allowed: []string{"collective"}}
	d = domain.Submission{CollectiveDeposit: deposit("desk", ids), Teller: true}
	if _, err := store.Submit(ctx, d); !errors.Is(err, domain.ErrChannelDisabled) {
		t.Fatalf("teller: %v", err)
	}
	var n int
	if err := owner.QueryRow(ctx, "SELECT count(*) FROM finance.deposit").Scan(&n); err != nil || n != 0 {
		t.Fatalf("denied submissions: %d %v", n, err)
	}
	store.Numbers = channelSettings{directory: f, allowed: []string{"teller"}}
	saved, err := store.Submit(ctx, d)
	if err != nil {
		t.Fatal(err)
	}
	store.Numbers = channelSettings{directory: f, allowed: []string{"collective"}}
	replay, err := store.Submit(ctx, d)
	if err != nil || !replay.Replayed || replay.ID != saved.ID {
		t.Fatalf("replay after policy change: %v", err)
	}
}

func TestDepositLineLimit(t *testing.T) {
	t.Parallel()
	ctx, repo, _, owner, ids := setup(t, 2)
	f := &directory{staff: value.NewID(), class: value.NewID()}
	teller := &desk{directory: f, enabled: true}
	both := []string{"collective", "teller"}
	limited := channelSettings{directory: f, allowed: both, limit: 100_000}
	for _, c := range []struct {
		name   string
		teller bool
		ids    []value.ID
	}{{"class", false, ids}, {"desk", true, ids[:1]}} {
		store := postgres.PendingStore{ReceiptNames: receiptNames, Repo: repo, Directory: f, Numbers: limited, Flags: teller}
		if c.teller {
			store.Directory = teller
		}
		d := domain.Submission{CollectiveDeposit: deposit(c.name, c.ids), Teller: c.teller, Class: f.class}
		last := len(d.Lines) - 1
		d.Lines[last].Amount = 100_001
		var over domain.LineOverLimit
		if _, err := store.Submit(ctx, d); !errors.As(err, &over) || over.Index != last {
			t.Fatalf("%s over the limit: %v", c.name, err)
		}
		var n int
		if err := owner.QueryRow(ctx, "SELECT count(*) FROM finance.deposit WHERE channel = $1",
			map[bool]string{false: "collective", true: "teller"}[c.teller]).Scan(&n); err != nil || n != 0 {
			t.Fatalf("%s refused deposit stored: %d %v", c.name, n, err)
		}
		d.Lines[last].Amount = 100_000
		saved, err := store.Submit(ctx, d)
		if err != nil {
			t.Fatalf("%s at the limit: %v", c.name, err)
		}
		limited.limit = 1
		store.Numbers = limited
		if replay, err := store.Submit(ctx, d); err != nil || !replay.Replayed || replay.ID != saved.ID {
			t.Fatalf("%s replay after the limit was lowered: %v", c.name, err)
		}
		limited.limit = 100_000
	}
}

func TestPendingReceiptNamesBeforeClearingLock(t *testing.T) {
	t.Parallel()
	ctx, repo, _, owner, accounts := setup(t, 1)
	f := &directory{staff: value.NewID(), class: value.NewID()}
	store := postgres.PendingStore{ReceiptNames: receiptNames, Repo: repo, Directory: f, Numbers: f}
	d := domain.Submission{CollectiveDeposit: deposit("warm", accounts), Class: f.class}
	if _, err := store.Submit(ctx, d); err != nil {
		t.Fatal(err)
	}
	store.ReceiptNames = func(ctx context.Context, staff, class value.ID, on value.Date) (string, string, error) {
		var id value.ID
		if err := owner.QueryRow(ctx, `SELECT id FROM finance.ledger_account
 WHERE kind='deposit_clearing' FOR NO KEY UPDATE NOWAIT`).Scan(&id); err != nil {
			t.Fatalf("held the school clearing account during directory reads: %v", err)
		}
		return receiptNames(ctx, staff, class, on)
	}
	d.Key = "next"
	if _, err := store.Submit(ctx, d); err != nil {
		t.Fatal(err)
	}
}

func TestPendingDepositRoundTrips(t *testing.T) {
	t.Parallel()
	ctx, repo, trips, _, accounts := setup(t, 30)
	f := &directory{staff: value.NewID(), class: value.NewID()}
	store := postgres.PendingStore{ReceiptNames: receiptNames, Repo: repo, Directory: f, Numbers: f}
	submit := func(key string, ids []value.ID) int64 {
		t.Helper()
		trips.n.Store(0)
		got, err := store.Submit(ctx, domain.Submission{CollectiveDeposit: deposit(key, ids), Class: f.class})
		if err != nil || len(got.Lines) != len(ids) || got.Replayed {
			t.Fatalf("submit %d lines: got %d, replay %t, err %v", len(ids), len(got.Lines), got.Replayed, err)
		}
		return trips.n.Load()
	}
	submit("warm", accounts[:1]) // creates the custody and clearing accounts
	one, class := submit("one", accounts[:1]), submit("class", accounts)
	t.Logf("round trips for one line %d, for a class %d", one, class)
	if class > one {
		t.Fatal("round trips grow with class size")
	}
}

func TestPendingDeposit(t *testing.T) {
	t.Parallel()
	ctx, repo, _, owner, ids := setup(t, 30)
	f := &directory{staff: value.NewID(), class: value.NewID(), failAt: 2}
	store := postgres.PendingStore{ReceiptNames: receiptNames, Repo: repo, Directory: f, Numbers: f}
	d := domain.Submission{CollectiveDeposit: deposit("one", ids), Class: f.class}
	if _, err := store.Submit(ctx, d); !errors.Is(err, domain.ErrUnavailable) {
		t.Fatalf("rollback: %v", err)
	}
	f.failAt = 0
	var wg sync.WaitGroup
	results := make(chan domain.RecordedDeposit, 2)
	for range 2 {
		wg.Go(func() {
			out, err := store.Submit(ctx, d)
			if err != nil {
				t.Error(err)
				return
			}
			results <- out
		})
	}
	wg.Wait()
	close(results)
	a, b := <-results, <-results
	if a.ID != b.ID || a.Replayed == b.Replayed || len(a.Lines) != 30 || len(b.Lines) != 30 {
		t.Fatal("expected one replay")
	}
	for i, l := range a.Lines {
		if l != b.Lines[i] || l.Number != fmt.Sprintf("R-%d", i+1) {
			t.Fatal("unexpected receipt", i)
		}
	}
	d.Note = "changed"
	if _, err := store.Submit(ctx, d); !errors.Is(err, domain.ErrIdempotencyKeyReused) {
		t.Fatal(err)
	}
	var journals, lines, events, balances, cash, clearing int
	err := owner.QueryRow(ctx, `SELECT (SELECT count(*) FROM finance.ledger_journal),
 (SELECT count(*) FROM finance.deposit_line WHERE status='pending' AND balance_after=0 AND pending_amount=5000),
 (SELECT count(*) FROM finance.outbox WHERE jsonb_array_length(payload->'lines')=30 AND NOT payload::text LIKE '%name%'),
 (SELECT sum(balance) FROM finance.savings_account),
 (SELECT balance FROM finance.ledger_account WHERE kind='custody_cash'),
 (SELECT balance FROM finance.ledger_account WHERE kind='deposit_clearing')`).Scan(&journals, &lines, &events, &balances, &cash, &clearing)
	if err != nil || journals != 30 || lines != 30 || events != 1 || balances != 0 || cash != 150000 || clearing != cash {
		t.Fatal(err, journals, lines, events, balances, cash, clearing)
	}
	otherUnit := value.NewID()
	// Clear both units so the foreign account reaches the class isolation check.
	clearFixture(t, owner, otherUnit, repo)
	other := tenancy.With(ctx, tenancy.Scope{Unit: otherUnit, Write: true})
	store.Directory = isolationDirectory{f}
	if _, err := store.Submit(other, d); !errors.As(err, new(domain.ClassMismatch)) {
		t.Fatal(err)
	}
}

func TestSuggestionAudit(t *testing.T) {
	t.Parallel()
	clock := &value.FixedClock{T: time.Date(2026, time.January, 5, 6, 0, 0, 0, time.UTC)}
	ctx, repo, _, owner, ids := setupClock(t, 3, clock)
	f := &directory{staff: value.NewID(), class: value.NewID()}
	store := postgres.PendingStore{ReceiptNames: receiptNames, Repo: repo, Directory: f, Numbers: f}
	form, err := store.Suggestions(ctx, domain.Selection{Class: f.class, Limit: 60})
	if err != nil || len(form.Items) != 3 || form.Items[0].Basis != "none" {
		t.Fatal(form, err)
	}
	for i, amount := range []value.Rupiah{99000, 5000, 7000, 5000, 10000} {
		d := domain.Submission{CollectiveDeposit: deposit(fmt.Sprintf("week-%d", i), ids[:2])}
		d.Lines[0].Amount = amount
		d.Lines[1].Amount = 3000
		if _, err := store.Submit(ctx, d); err != nil {
			t.Fatal(err)
		}
		clock.T = clock.T.AddDate(0, 0, 7)
	}
	form, err = store.Suggestions(ctx, domain.Selection{Class: f.class, Limit: 60})
	if err != nil || len(form.Items) != 3 {
		t.Fatal(form, err)
	}
	if form.Items[0].Amount != 5000 || form.Items[0].Basis != "student_weekday_median" || form.Items[1].Amount != 3000 || form.Items[2].Basis != "class_median" || form.Items[2].Amount != 3000 {
		t.Fatal(form)
	}
	d := domain.Submission{CollectiveDeposit: deposit("audit", ids[:2])}
	d.Lines[1].Amount = 4000
	out, err := store.Submit(ctx, d)
	if err != nil {
		t.Fatal(err)
	}
	var matches int
	err = owner.QueryRow(ctx, `SELECT count(*) FROM finance.deposit_line l JOIN finance.deposit d ON d.id=l.deposit_id
 WHERE d.id=$1 AND d.recorded_by=$2 AND l.actor_role='homeroom_teacher' AND d.channel='collective'
 AND ((suggestion=5000 AND equals_suggestion) OR (suggestion=3000 AND NOT equals_suggestion))`, out.ID, f.staff).Scan(&matches)
	if err != nil || matches != 2 {
		t.Fatal(matches, err)
	}
}

// BenchmarkCollective60 measures the database portion of AC-028 locally.
// Staging still needs the complete HTTP journey and its own seeded volume.
func BenchmarkCollective60(b *testing.B) {
	ctx, repo, _, _, ids := setup(b, 60)
	f := &directory{staff: value.NewID(), class: value.NewID()}
	store := postgres.PendingStore{ReceiptNames: receiptNames, Repo: repo, Directory: f, Numbers: f}
	durations := make([]time.Duration, b.N)
	b.ResetTimer()
	for i := range b.N {
		start := time.Now()
		if _, err := store.Submit(ctx, domain.Submission{CollectiveDeposit: deposit(fmt.Sprintf("k-%d", i), ids)}); err != nil {
			b.Fatal(err)
		}
		durations[i] = time.Since(start)
	}
	b.StopTimer()
	slices.Sort(durations)
	b.ReportMetric(float64(durations[(b.N*95-1)/100].Microseconds()), "p95-us")
}

type isolationDirectory struct{ *directory }

func (f isolationDirectory) Authorize(ctx context.Context, tx pgx.Tx, on value.Date, q domain.Selection, write bool) (application.Access, error) {
	var n int
	if err := tx.QueryRow(ctx, "SELECT (SELECT count(*) FROM deposit)+(SELECT count(*) FROM deposit_line)").Scan(&n); err != nil {
		return application.Access{}, err
	}
	if n != 0 {
		return application.Access{}, fmt.Errorf("another unit can read %d deposit records", n)
	}
	return f.directory.Authorize(ctx, tx, on, q, write)
}

func receiptNames(context.Context, value.ID, value.ID, value.Date) (string, string, error) {
	return "Ibu Sari", "7A", nil
}

func (*directory) Policy(ctx context.Context, key string, on value.Date, out any) error {
	return (channelSettings{allowed: []string{"collective", "teller"}}).Policy(ctx, key, on, out)
}
