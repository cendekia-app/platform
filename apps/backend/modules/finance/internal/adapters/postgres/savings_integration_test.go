//go:build integration

package postgres_test

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"sync/atomic"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/fx"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/config"

	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/finance"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/adapters/postgres"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
	"github.com/cendekia-app/platform/apps/backend/tests/testpg"
)

var pg *testpg.Server

func TestMain(m *testing.M) { os.Exit(testpg.Main(m, &pg)) }

// roundTrips counts what reaches the network: each query outside a batch, and
// each batch as one.
type roundTrips struct{ n atomic.Int64 }

func (r *roundTrips) TraceQueryStart(ctx context.Context, _ *pgx.Conn, _ pgx.TraceQueryStartData) context.Context {
	if ctx.Value(inBatch{}) == nil {
		r.n.Add(1)
	}
	return ctx
}
func (*roundTrips) TraceQueryEnd(context.Context, *pgx.Conn, pgx.TraceQueryEndData) {}
func (r *roundTrips) TraceBatchStart(ctx context.Context, _ *pgx.Conn, _ pgx.TraceBatchStartData) context.Context {
	r.n.Add(1)
	return context.WithValue(ctx, inBatch{}, true)
}
func (*roundTrips) TraceBatchQuery(context.Context, *pgx.Conn, pgx.TraceBatchQueryData) {}
func (*roundTrips) TraceBatchEnd(context.Context, *pgx.Conn, pgx.TraceBatchEndData)     {}

type inBatch struct{}

// migrateAll applies every migration finance needs, as `api migrate` does.
func migrateAll(t testing.TB, ownerURL string) {
	t.Helper()
	cfg := config.Config{Env: config.Local, DatabaseURL: ownerURL, DBMaxConns: 1}
	if err := fx.New(app.Kernel(t.Context(), cfg, slog.New(slog.DiscardHandler)), finance.Module, app.Migrate).Err(); err != nil {
		t.Fatal(err)
	}
}

// setup migrates a fresh database and returns a store on the application role
// whose round trips are counted, plus n accounts in one unit.
func setup(t testing.TB, n int) (context.Context, *postgres.SavingsRepository, *roundTrips, *pgxpool.Pool, []value.ID) {
	t.Helper()
	return setupClock(t, n, value.SystemClock{})
}

func setupClock(t testing.TB, n int, clock value.Clock) (context.Context, *postgres.SavingsRepository, *roundTrips, *pgxpool.Pool, []value.ID) {
	t.Helper()
	ctx := t.Context()
	d := pg.NewDatabase(t)
	migrateAll(t, d.OwnerURL)
	unit := value.NewID()
	accounts := make([]value.ID, n)
	for i := range accounts {
		accounts[i] = value.NewID()
	}
	if _, err := d.Owner.Exec(ctx, `INSERT INTO finance.savings_account (id, unit_id, student_id)
		SELECT a, $2, gen_random_uuid() FROM unnest($1::uuid[]) AS a`, accounts, unit); err != nil {
		t.Fatal(err)
	}
	cfg, err := pgxpool.ParseConfig(d.AppURL)
	if err != nil {
		t.Fatal(err)
	}
	rt := &roundTrips{}
	cfg.ConnConfig.Tracer = rt
	cfg.ConnConfig.RuntimeParams["search_path"] = finance.Name
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	if err := pool.Ping(ctx); err != nil { // connect before counting
		t.Fatal(err)
	}
	repo := postgres.NewSavingsRepository(pool, clock)
	clearFixture(t, d.Owner, unit, repo)
	return tenancy.With(ctx, tenancy.Scope{Subject: "teacher", Unit: unit, Write: true}), repo, rt, d.Owner, accounts
}

func deposit(key string, accounts []value.ID) domain.CollectiveDeposit {
	d := domain.CollectiveDeposit{Key: key, Note: "Setoran Senin"}
	for _, a := range accounts {
		d.Lines = append(d.Lines, domain.DepositLine{AccountID: a, Amount: 5000})
	}
	return d
}

// TestOneRoundTripPerCall pins the cost of every store call to one network
// round trip, whatever the number of deposit lines.
func TestOneRoundTripPerCall(t *testing.T) {
	t.Parallel()
	for _, lines := range []int{1, domain.MaxLinesPerDeposit} {
		t.Run(fmt.Sprintf("%d lines", lines), func(t *testing.T) {
			t.Parallel()
			ctx, store, rt, owner, accounts := setup(t, lines)

			rt.n.Store(0)
			batch, replayed, err := store.RecordDeposit(ctx, deposit("k1", accounts))
			if err != nil || replayed {
				t.Fatalf("deposit: %v replayed=%v", err, replayed)
			}
			if got := rt.n.Load(); got != 1 {
				t.Errorf("deposit took %d round trips, want 1", got)
			}

			rt.n.Store(0)
			again, replayed, err := store.RecordDeposit(ctx, deposit("k1", accounts))
			if err != nil || !replayed || again != batch {
				t.Fatalf("replay: batch %v replayed=%v err=%v, want %v true nil", again, replayed, err, batch)
			}
			if got := rt.n.Load(); got != 1 {
				t.Errorf("replay took %d round trips, want 1", got)
			}

			different := deposit("k1", accounts)
			different.Lines[0].Amount += 1000
			if _, _, err := store.RecordDeposit(ctx, different); !errors.Is(err, domain.ErrIdempotencyKeyReused) {
				t.Fatalf("reused key with different body: got %v, want ErrIdempotencyKeyReused", err)
			}

			rt.n.Store(0)
			acc, err := store.Account(ctx, accounts[0])
			if err != nil || acc.Balance != 5000 {
				t.Fatalf("account: %+v %v, want balance 5000 after one deposit and one replay", acc, err)
			}
			if got := rt.n.Load(); got != 1 {
				t.Errorf("account took %d round trips, want 1", got)
			}

			var entries, outbox int
			if err := owner.QueryRow(t.Context(), `SELECT (SELECT count(*) FROM finance.savings_entry), (SELECT count(*) FROM finance.outbox)`).
				Scan(&entries, &outbox); err != nil || entries != lines || outbox != 1 {
				t.Fatalf("entries=%d outbox=%d (%v), want %d and 1", entries, outbox, err, lines)
			}
		})
	}
}

// TestDepositIsAllOrNothing proves a deposit with one account from another
// unit writes nothing at all.
func TestDepositIsAllOrNothing(t *testing.T) {
	t.Parallel()
	ctx, store, _, owner, accounts := setup(t, 3)
	foreign := value.NewID()
	if _, err := owner.Exec(t.Context(), `INSERT INTO finance.savings_account (id, unit_id, student_id) VALUES ($1, gen_random_uuid(), gen_random_uuid())`, foreign); err != nil {
		t.Fatal(err)
	}
	_, _, err := store.RecordDeposit(ctx, deposit("k2", append(accounts, foreign)))
	if !errors.Is(err, domain.ErrAccountNotFound) {
		t.Fatalf("got %v, want ErrAccountNotFound", err)
	}
	var written int
	if err := owner.QueryRow(t.Context(), `SELECT (SELECT count(*) FROM finance.savings_entry) + (SELECT count(*) FROM finance.idempotency)
		+ (SELECT count(*) FROM finance.outbox) + (SELECT coalesce(sum(balance), 0) FROM finance.savings_account)`).Scan(&written); err != nil || written != 0 {
		t.Fatalf("rows or balance written = %d (%v), want 0", written, err)
	}
}

// BenchmarkRecordDeposit measures a deposit end to end against a local
// Postgres, so it reports the cost on our side of the network; production
// adds one network round trip to Neon per call.
func BenchmarkRecordDeposit(b *testing.B) {
	for _, lines := range []int{1, domain.MaxLinesPerDeposit} {
		b.Run(fmt.Sprintf("%d lines", lines), func(b *testing.B) {
			ctx, store, _, _, accounts := setup(b, lines)
			b.ReportAllocs()
			i := 0
			for b.Loop() {
				i++
				if _, _, err := store.RecordDeposit(ctx, deposit(fmt.Sprint(i), accounts)); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
