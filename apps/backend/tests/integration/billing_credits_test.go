//go:build integration

package integration

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/fx"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/billing"
)

type creditFixture struct {
	clock                  value.FixedClock
	credits                billing.Credits
	owner, tenant, console *pgxpool.Pool
	tariff                 value.ID
}

func newCredits(t *testing.T) *creditFixture {
	t.Helper()
	ctx := t.Context()
	d := pg.NewDatabase(t)
	migrate(t, d.OwnerURL, billing.Module)
	f := &creditFixture{owner: d.Owner, tariff: value.NewID()}
	cfg := testConfig(d.AppURL)
	cfg.DBMaxConns = 20
	// Midnight on January 2 in Jakarta, still January 1 in UTC.
	f.clock = value.FixedClock{T: time.Date(2027, 1, 1, 17, 0, 0, 0, time.UTC)}
	a := fx.New(app.Kernel(ctx, cfg, slog.New(slog.DiscardHandler)), billing.Module,
		fx.Replace(fx.Annotate(&f.clock, fx.As(new(value.Clock)))), fx.Populate(&f.credits))
	if err := a.Start(ctx); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = a.Stop(context.Background()) })
	open := func(url string) *pgxpool.Pool {
		pool, err := db.OpenPool(ctx, url, billing.Name, 4)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(pool.Close)
		return pool
	}
	f.tenant = open(d.AppURL)
	f.console = open(d.ConsoleURL)
	err := db.InConsoleBatch(tenancy.WithConsole(ctx), f.console, func(b *pgx.Batch) {
		b.Queue(`INSERT INTO credit_tariff (id,feature,unit_label,unit_price,effective_from,created_by) VALUES
 ($1,'sms','segment',900,'2027-01-01','staff'),($2,'sms','segment',1000,'2027-01-02','staff'),
 ($3,'sms','segment',1200,'2027-01-03','staff'),($4,'ai','1k_tokens',100,'2027-01-03','staff')`, value.NewID(), f.tariff, value.NewID(), value.NewID())
	})
	if err != nil {
		t.Fatal(err)
	}
	return f
}

func creditScope(ctx context.Context, foundation value.ID) context.Context {
	return tenancy.With(ctx, tenancy.Scope{Foundation: foundation, Unit: value.NewID(), Subject: "staff", Write: true})
}

func (f *creditFixture) fund(ctx context.Context, wallet value.ID, amount value.Rupiah) error {
	s, _ := tenancy.From(ctx)
	funding := value.NewID()
	return db.InConsoleBatch(tenancy.WithConsole(ctx), f.console, func(b *pgx.Batch) {
		b.Queue(`INSERT INTO credit_wallet (id,foundation_id) VALUES ($1,$2) ON CONFLICT DO NOTHING`, wallet, s.Foundation)
		b.Queue(`INSERT INTO credit_funding (id,foundation_id,bank_reference,received_amount,received_on,recorded_by)
 VALUES ($1,$2,upper($1::uuid::text),$3,'2027-01-01','console')`, funding, s.Foundation, amount)
		b.Queue(`INSERT INTO credit_entry (id,foundation_id,wallet_id,kind,amount,source,source_ref,created_by)
 VALUES ($1,$2,$3,'topup',$4,'console.topup',$5,'console')`, value.NewID(), s.Foundation, wallet, amount, funding.String())
	})
}

func (f *creditFixture) wallet(t *testing.T, ctx context.Context) value.ID {
	t.Helper()
	wallet := value.NewID()
	if err := f.fund(ctx, wallet, 10000); err != nil {
		t.Fatal(err)
	}
	return wallet
}

func (f *creditFixture) check(t *testing.T, ctx context.Context, balance, reserved value.Rupiah, count int) {
	t.Helper()
	var got, held value.Rupiah
	var entries int
	err := db.InTenantBatch(ctx, f.tenant, func(b *pgx.Batch) {
		b.Queue(`SELECT balance,reserved,(SELECT count(*) FROM credit_entry) FROM credit_wallet`).QueryRow(func(r pgx.Row) error { return r.Scan(&got, &held, &entries) })
	})
	if err != nil || got != balance || held != reserved || entries != count {
		t.Fatalf("balance %d reserved %d entries %d, want %d %d %d: %v", got, held, entries, balance, reserved, count, err)
	}
}

// AC-005
func TestCreditConcurrentReservations(t *testing.T) {
	t.Parallel()
	f := newCredits(t)
	ctx := creditScope(t.Context(), value.NewID())
	f.wallet(t, ctx)
	start := make(chan struct{})
	results := make(chan error, 100)
	for i := range 100 {
		go func() {
			<-start
			_, err := f.credits.Reserve(ctx, billing.FeatureSMS, "notify.sms", fmt.Sprint(i), 1)
			results <- err
		}()
	}
	close(start)
	var successes int
	for range 100 {
		err := <-results
		if err == nil {
			successes++
		} else if !errors.Is(err, billing.ErrInsufficientCredit) {
			t.Errorf("reserve: %v", err)
		}
	}
	if successes != 10 {
		t.Fatalf("%d reservations, want 10", successes)
	}
	f.check(t, ctx, 10000, 10000, 11)
}

// AC-007 and AC-008
func TestCreditSettlementAndReplay(t *testing.T) {
	t.Parallel()
	f := newCredits(t)
	ctx := creditScope(t.Context(), value.NewID())
	reserve := func(q int32) (billing.Reservation, error) {
		return f.credits.Reserve(ctx, billing.FeatureSMS, "notify.sms", "r", q)
	}
	if _, err := reserve(1); !errors.Is(err, billing.ErrInsufficientCredit) {
		t.Fatalf("no wallet: %v", err)
	}
	f.wallet(t, ctx)
	if _, err := reserve(0); !errors.Is(err, billing.ErrInvalidQuantity) {
		t.Fatalf("zero: %v", err)
	}
	if _, err := f.credits.Reserve(ctx, billing.FeatureAI, "notify.ai", "future", 1); !errors.Is(err, billing.ErrServiceUnavailable) {
		t.Fatalf("future tariff: %v", err)
	}
	r, err := reserve(5)
	if err != nil || r.Amount != 5000 {
		t.Fatalf("reservation %+v: %v", r, err)
	}
	// A new tariff takes effect before either the retry or the settlement.
	f.clock.T = f.clock.T.Add(24 * time.Hour)
	if again, err := reserve(9); err != nil || again != r {
		t.Fatalf("replay %+v: %v", again, err)
	}
	consume := func(q int32, e string) (billing.Settlement, error) { return f.credits.Consume(ctx, r.ID, q, e) }
	if _, err := consume(6, "E"); !errors.Is(err, billing.ErrOverConsume) {
		t.Fatalf("over: %v", err)
	}
	if _, err := consume(-1, "E"); !errors.Is(err, billing.ErrInvalidQuantity) {
		t.Fatalf("negative: %v", err)
	}
	f.check(t, ctx, 10000, 5000, 2)
	s, err := consume(3, "E")
	if err != nil || s.Amount != 3000 || s.Reservation != r.ID {
		t.Fatalf("settlement %+v: %v", s, err)
	}
	if again, err := consume(3, "E"); err != nil || again != s {
		t.Fatalf("replay %+v: %v", again, err)
	}
	for _, tc := range []struct {
		q int32
		e string
	}{{2, "E"}, {3, "F"}} {
		if _, err := consume(tc.q, tc.e); !errors.Is(err, billing.ErrReservationSettled) {
			t.Fatalf("conflict: %v", err)
		}
	}
	if _, err := f.credits.Release(ctx, r.ID, "E"); !errors.Is(err, billing.ErrReservationSettled) {
		t.Fatalf("release: %v", err)
	}
	f.check(t, ctx, 7000, 0, 3)
	next, err := f.credits.Reserve(ctx, billing.FeatureSMS, "notify.sms", "tomorrow", 1)
	if err != nil || next.Amount != 1200 {
		t.Fatalf("next tariff: %+v %v", next, err)
	}
}

// AC-008: every writer must see the winning IDs, even on a lost response.
func TestCreditConcurrentRetries(t *testing.T) {
	t.Parallel()
	f := newCredits(t)
	ctx := creditScope(t.Context(), value.NewID())
	f.wallet(t, ctx)
	type result struct {
		r   billing.Reservation
		s   billing.Settlement
		err error
	}
	ch := make(chan result, 20)
	for range 20 {
		go func() {
			r, err := f.credits.Reserve(ctx, billing.FeatureSMS, "notify.sms", "same", 10)
			if err != nil {
				ch <- result{err: err}
				return
			}
			s, err := f.credits.Release(ctx, r.ID, "timeout")
			ch <- result{r, s, err}
		}()
	}
	first := <-ch
	if first.err != nil {
		t.Fatal(first.err)
	}
	for range 19 {
		if got := <-ch; got.err != nil || got.r != first.r || got.s != first.s {
			t.Errorf("retry %+v, want %+v", got, first)
		}
	}
	if _, err := f.credits.Release(ctx, first.r.ID, "other"); !errors.Is(err, billing.ErrReservationSettled) {
		t.Fatalf("second reason: %v", err)
	}
	f.check(t, ctx, 10000, 0, 3)
}

// AC-004, AC-008 and AC-016: siblings share the wallet and funding history,
// but can neither inspect nor settle one another's reservations.
func TestCreditTenantIsolation(t *testing.T) {
	t.Parallel()
	f := newCredits(t)
	foundation := value.NewID()
	a, b, other := creditScope(t.Context(), foundation), creditScope(t.Context(), foundation), creditScope(t.Context(), value.NewID())
	wallet := f.wallet(t, a)
	foreign := f.wallet(t, other)
	for i, ctx := range []context.Context{a, other} {
		err := db.InTenantBatch(ctx, f.tenant, func(batch *pgx.Batch) {
			batch.Queue(`INSERT INTO topup_request(id,reference,amount,requested_by) VALUES ($1,$2,10000,'staff')`, value.NewID(), fmt.Sprintf("KRD-%08d", i))
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	ar, err := f.credits.Reserve(a, billing.FeatureSMS, "notify.sms", "shared", 3)
	if err != nil {
		t.Fatal(err)
	}
	br, err := f.credits.Reserve(b, billing.FeatureSMS, "notify.sms", "shared", 2)
	if err != nil || br.ID == ar.ID {
		t.Fatalf("sibling: %+v %v", br, err)
	}
	if _, err := f.credits.Release(a, br.ID, "other"); !errors.Is(err, billing.ErrReservationNotFound) {
		t.Fatalf("sibling release: %v", err)
	}
	if _, err := f.credits.Consume(a, ar.ID, 1, "A"); err != nil {
		t.Fatal(err)
	}
	if _, err := f.credits.Consume(b, br.ID, 2, "B"); err != nil {
		t.Fatal(err)
	}
	f.check(t, a, 7000, 0, 3)
	f.check(t, b, 7000, 0, 3)
	f.check(t, other, 10000, 0, 1)
	var own bool
	err = db.InTenantBatch(a, f.tenant, func(batch *pgx.Batch) {
		batch.Queue(`SELECT (SELECT count(*) = 1 AND bool_and(id=$1) FROM credit_wallet)
 AND (SELECT count(*) = 1 AND bool_and(reference='KRD-00000000') FROM topup_request)
 AND (SELECT count(*) = 1 FROM credit_entry WHERE kind='topup')
 AND (SELECT sum(amount)=1000 FROM credit_entry WHERE kind='consume')
 AND NOT EXISTS (SELECT FROM credit_entry WHERE id=$2 OR reservation_id=$2 OR wallet_id=$3)`, wallet, br.ID, foreign).QueryRow(func(r pgx.Row) error { return r.Scan(&own) })
	})
	if err != nil || !own {
		t.Fatalf("scope leaked: %v", err)
	}
	for _, sql := range []string{
		`UPDATE credit_wallet SET balance=999999`, `UPDATE credit_wallet SET reserved=0`,
		`DELETE FROM credit_entry`, `UPDATE credit_entry SET amount=1`, `SELECT * FROM credit_funding`,
		`INSERT INTO credit_entry (id,wallet_id,kind,unit_id,amount,source,source_ref,created_by)
 VALUES ($1,(SELECT id FROM credit_wallet),'topup',NULL,1,'console.topup','fake','staff')`,
		`INSERT INTO credit_entry (id,wallet_id,kind,unit_id,amount,source,source_ref,created_by,reason)
 VALUES ($1,(SELECT id FROM credit_wallet),'adjustment',NULL,1,'console.adjust','extra','staff','not permitted')`,
		`UPDATE topup_request SET status='rejected',reject_reason='no permission'`,
	} {
		err := db.InTenantBatch(a, f.tenant, func(batch *pgx.Batch) {
			if strings.Contains(sql, "$1") {
				batch.Queue(sql, value.NewID())
			} else {
				batch.Queue(sql)
			}
		})
		requireCreditRefusal(t, err, "42501")
	}
	err = db.InTenantBatch(a, f.tenant, func(batch *pgx.Batch) {
		batch.Queue(`INSERT INTO credit_entry (id,wallet_id,foundation_id,kind,quantity,amount,feature,tariff_id,source,source_ref,created_by)
 VALUES ($1,$2,$3,'reserve',1,1000,'sms',$4,'notify.sms','foreign','staff')`, value.NewID(), foreign, scopeFoundation(other), f.tariff)
	})
	requireCreditRefusal(t, err, "42501")
	err = db.InConsoleBatch(tenancy.WithConsole(a), f.console, func(batch *pgx.Batch) { batch.Queue("UPDATE credit_wallet SET balance=1") })
	requireCreditRefusal(t, err, "42501")
	f.check(t, a, 7000, 0, 3)
}

func scopeFoundation(ctx context.Context) value.ID {
	s, _ := tenancy.From(ctx)
	return s.Foundation
}

func requireCreditRefusal(t *testing.T, err error, code string) {
	t.Helper()
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) || pgErr.Code != code {
		t.Fatalf("want SQLSTATE %s, got %v", code, err)
	}
}

// Invalid direct SQL must not be able to bypass the application rules.
func TestCreditEntryGuards(t *testing.T) {
	t.Parallel()
	f := newCredits(t)
	ctx := creditScope(t.Context(), value.NewID())
	wallet := f.wallet(t, ctx)
	r, err := f.credits.Reserve(ctx, billing.FeatureSMS, "notify.sms", "held", 5)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		ctx    context.Context
		qty    int32
		amount value.Rupiah
	}{
		{ctx, 6, 6000}, {ctx, 3, 1}, {creditScope(t.Context(), scopeFoundation(ctx)), 3, 3000},
	} {
		err := db.InTenantBatch(tc.ctx, f.tenant, func(b *pgx.Batch) {
			b.Queue(`INSERT INTO credit_entry (id,wallet_id,kind,quantity,amount,feature,tariff_id,reservation_id,source,source_ref,evidence_ref,created_by)
 VALUES ($1,$2,'consume',$3,$4,'sms',$5,$6,'notify.sms','bad','bad','staff')`, value.NewID(), wallet, tc.qty, tc.amount, f.tariff, r.ID)
		})
		requireCreditRefusal(t, err, "23514")
	}
	for _, sql := range []string{"UPDATE billing.credit_entry SET amount=1", "DELETE FROM billing.credit_entry", "TRUNCATE billing.credit_entry", "DELETE FROM billing.credit_tariff", "UPDATE billing.credit_funding SET received_amount=5"} {
		_, err := f.owner.Exec(ctx, sql)
		requireCreditRefusal(t, err, "23514")
	}
	f.check(t, ctx, 10000, 5000, 2)
}

// An entire multi-row statement succeeds or rolls back. The trigger owner
// can update totals, but cannot log in or bypass row security.
func TestCreditStatementAtomicity(t *testing.T) {
	t.Parallel()
	f := newCredits(t)
	ctx := creditScope(t.Context(), value.NewID())
	wallet := f.wallet(t, ctx)
	var restricted bool
	err := f.owner.QueryRow(ctx, `SELECT rolname='cendekia_wallet' AND NOT rolcanlogin AND NOT rolbypassrls AND NOT rolsuper AND prosecdef
 FROM pg_proc JOIN pg_roles ON proowner=pg_roles.oid
 WHERE pg_proc.oid='billing.apply_credit_entries()'::regprocedure`).Scan(&restricted)
	if err != nil || !restricted {
		t.Fatalf("trigger role: %v", err)
	}
	reservePair := func(q int32) error {
		return db.InTenantBatch(ctx, f.tenant, func(b *pgx.Batch) {
			b.Queue(`INSERT INTO credit_entry (id,wallet_id,kind,quantity,amount,feature,tariff_id,source,source_ref,created_by)
 VALUES ($1,$3,'reserve',$4::int,$4::int*1000,'sms',$5,'notify.sms','batch1','staff'),
        ($2,$3,'reserve',$4::int,$4::int*1000,'sms',$5,'notify.sms','batch2','staff')`, value.NewID(), value.NewID(), wallet, q, f.tariff)
		})
	}
	requireCreditRefusal(t, reservePair(6), "23514")
	f.check(t, ctx, 10000, 0, 1)
	if err := reservePair(5); err != nil {
		t.Fatal(err)
	}
	f.check(t, ctx, 10000, 10000, 3)
}
