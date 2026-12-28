//go:build integration

package postgres_test

import (
	"context"
	"errors"
	"fmt"
	"os"
	"slices"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/setting"
	"github.com/cendekia-app/platform/apps/backend/modules/setting/internal/adapters/postgres"
	"github.com/cendekia-app/platform/apps/backend/modules/setting/internal/domain"
	"github.com/cendekia-app/platform/apps/backend/tests/testpg"
)

var pg *testpg.Server

func TestMain(m *testing.M) { os.Exit(testpg.Main(m, &pg)) }

const (
	receipt = "finance.receipt"
	closing = "finance.closing_report"
)

var defs = []domain.SeriesDef{
	{Code: receipt, Title: "Kuitansi", DefaultFormat: "KW/{YYYY}/{SEQ:6}", DefaultReset: domain.Yearly},
	{Code: closing, Title: "Laporan penutupan", DefaultFormat: "LT/{YYYY}/{SEQ:5}", DefaultReset: domain.Yearly},
}

func date(t testing.TB, s string) value.Date {
	t.Helper()
	d, err := value.ParseDate(s)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

// trail is the audit of a test: what was recorded, the series version the auditor saw inside the caller's
// transaction, and an error to fail with.
type trail struct {
	mu       sync.Mutex
	entries  []postgres.SeriesAudit
	versions []int32
	fail     error
}

func (a *trail) record(ctx context.Context, tx pgx.Tx, e postgres.SeriesAudit) error {
	var v int32
	if err := tx.QueryRow(ctx, `SELECT version FROM number_series WHERE id = $1`, e.SeriesID).Scan(&v); err != nil {
		return err
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.fail != nil {
		return a.fail
	}
	a.entries = append(a.entries, e)
	a.versions = append(a.versions, v)
	return nil
}

type env struct {
	store *postgres.Numbering
	pool  *pgxpool.Pool
	owner *pgxpool.Pool
	audit *trail
}

func setup(t testing.TB) env {
	t.Helper()
	ctx := t.Context()
	d := pg.NewDatabase(t)
	pg.Migrate(t, d.OwnerURL, setting.Module)
	pc, err := pgxpool.ParseConfig(d.AppURL)
	if err != nil {
		t.Fatal(err)
	}
	pc.ConnConfig.RuntimeParams["search_path"] = setting.Name
	pc.MaxConns = 60
	pool, err := pgxpool.NewWithConfig(ctx, pc)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	audit := &trail{}
	store := postgres.NewNumbering(pool, value.SystemClock{}, defs).WithAudit(audit.record)
	return env{store: store, pool: pool, owner: d.Owner, audit: audit}
}

func unitCtx(ctx context.Context) context.Context {
	return tenancy.With(ctx, tenancy.Scope{Subject: "treasurer", Unit: value.NewID(), Write: true})
}

// next issues one number in its own transaction, committing or rolling back as asked.
func (e env) next(ctx context.Context, series string, on value.Date, commit bool) (string, error) {
	tx, err := e.pool.Begin(ctx)
	if err != nil {
		return "", err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if err = db.ScopeTx(ctx, tx); err != nil {
		return "", err
	}
	n, err := e.store.NextNumber(ctx, tx, series, on)
	if err != nil {
		return "", err
	}
	if !commit {
		return n, tx.Rollback(ctx)
	}
	return n, tx.Commit(ctx)
}

func (e env) series(t testing.TB, ctx context.Context, code string) domain.Series {
	t.Helper()
	rows, err := e.store.ListSeries(ctx, "", 50, date(t, "2027-01-11"))
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range rows {
		if s.Code == code {
			return s
		}
	}
	t.Fatalf("series %s not listed", code)
	return domain.Series{}
}

// AC-015: 50 concurrent callers, 10 roll back: the 40 committed numbers are 1..40, each once.
func TestConcurrentCallersLeaveNoGap(t *testing.T) {
	t.Parallel()
	e := setup(t)
	ctx := unitCtx(t.Context())
	on := date(t, "2027-01-11")
	var (
		mu        sync.Mutex
		committed []string
		wg        sync.WaitGroup
	)
	for i := range 50 {
		wg.Go(func() {
			n, err := e.next(ctx, receipt, on, i%5 != 0)
			if err != nil {
				t.Errorf("caller %d: %v", i, err)
				return
			}
			if i%5 != 0 {
				mu.Lock()
				committed = append(committed, n)
				mu.Unlock()
			}
		})
	}
	wg.Wait()
	slices.Sort(committed)
	want := make([]string, 40)
	for i := range want {
		want[i] = fmt.Sprintf("KW/2027/%06d", i+1)
	}
	if !slices.Equal(committed, want) {
		t.Fatalf("committed numbers = %v, want %v", committed, want)
	}
	s := e.series(t, ctx, receipt)
	issued, err := e.store.ListIssued(ctx, s.ID, "2027", 0, 200)
	if err != nil || len(issued) != 40 {
		t.Fatalf("issued list: %d rows, %v", len(issued), err)
	}
	for i, n := range issued {
		if n.Seq != int64(i+1) || n.Number != want[i] {
			t.Fatalf("issued[%d] = %d %s", i, n.Seq, n.Number)
		}
	}
	if s.NextNumber != "KW/2027/000041" {
		t.Fatalf("next number = %s", s.NextNumber)
	}
}

// FR-017: a rolled-back caller leaves nothing behind.
func TestRollbackReleasesTheNumber(t *testing.T) {
	t.Parallel()
	e := setup(t)
	ctx := unitCtx(t.Context())
	on := date(t, "2027-01-11")
	if n, err := e.next(ctx, receipt, on, false); err != nil || n != "KW/2027/000001" {
		t.Fatalf("first: %s %v", n, err)
	}
	if n, err := e.next(ctx, receipt, on, true); err != nil || n != "KW/2027/000001" {
		t.Fatalf("after rollback: %s %v", n, err)
	}
	if n, err := e.next(ctx, receipt, on, true); err != nil || n != "KW/2027/000002" {
		t.Fatalf("second: %s %v", n, err)
	}
}

// AC-016: the period follows the document's day, never the clock.
func TestPeriodFollowsTheDocumentDay(t *testing.T) {
	t.Parallel()
	e := setup(t)
	ctx := unitCtx(t.Context())
	for _, tc := range []struct{ on, want string }{
		{"2027-12-31", "KW/2027/000001"},
		{"2027-12-30", "KW/2027/000002"},
		{"2028-01-02", "KW/2028/000001"},
		{"2027-12-31", "KW/2027/000003"},
	} {
		if n, err := e.next(ctx, receipt, date(t, tc.on), true); err != nil || n != tc.want {
			t.Fatalf("on %s: %s %v, want %s", tc.on, n, err, tc.want)
		}
	}
}

func TestUnknownSeries(t *testing.T) {
	t.Parallel()
	e := setup(t)
	if _, err := e.next(unitCtx(t.Context()), "finance.nope", date(t, "2027-01-11"), true); !errors.Is(err, setting.ErrUnknownSeries) {
		t.Fatalf("err = %v", err)
	}
}

// Units never share a sequence or see each other's numbers.
func TestUnitsAreIsolated(t *testing.T) {
	t.Parallel()
	e := setup(t)
	a, b := unitCtx(t.Context()), unitCtx(t.Context())
	on := date(t, "2027-01-11")
	for _, ctx := range []context.Context{a, b} {
		if n, err := e.next(ctx, receipt, on, true); err != nil || n != "KW/2027/000001" {
			t.Fatalf("first of unit: %s %v", n, err)
		}
	}
	sa := e.series(t, a, receipt)
	if _, err := e.store.ListIssued(b, sa.ID, "2027", 0, 200); !errors.Is(err, domain.ErrSeriesNotFound) {
		t.Fatalf("unit B reading A's series: %v", err)
	}
	if _, err := e.store.UpdateSeries(b, sa.ID, sa.Version, domain.SeriesChange{StartAt: ptr(int64(5))}, on); !errors.Is(err, domain.ErrSeriesNotFound) {
		t.Fatalf("unit B updating A's series: %v", err)
	}
	// Each unit issued one number, so each sees exactly its own counter and issued row, never the other's.
	for _, table := range []string{"number_counter", "issued_number"} {
		for _, ctx := range []context.Context{a, b} {
			var n int
			err := pgx.BeginFunc(ctx, e.pool, func(tx pgx.Tx) error {
				if err := db.ScopeTx(ctx, tx); err != nil {
					return err
				}
				return tx.QueryRow(ctx, `SELECT count(*) FROM `+table).Scan(&n)
			})
			if err != nil || n != 1 {
				t.Fatalf("a unit sees %d rows of %s (%v), want its own 1", n, table, err)
			}
		}
	}
}

// BR-004: the application role can only append issued numbers.
func TestIssuedNumbersAreAppendOnly(t *testing.T) {
	t.Parallel()
	e := setup(t)
	ctx := unitCtx(t.Context())
	if _, err := e.next(ctx, receipt, date(t, "2027-01-11"), true); err != nil {
		t.Fatal(err)
	}
	for _, stmt := range []string{`UPDATE issued_number SET number = 'X'`, `DELETE FROM issued_number`} {
		err := pgx.BeginFunc(ctx, e.pool, func(tx pgx.Tx) error {
			if err := db.ScopeTx(ctx, tx); err != nil {
				return err
			}
			_, err := tx.Exec(ctx, stmt)
			return err
		})
		if err == nil {
			t.Fatalf("%q succeeded", stmt)
		}
	}
	var n int
	if err := e.owner.QueryRow(ctx, `SELECT count(*) FROM setting.issued_number`).Scan(&n); err != nil || n != 1 {
		t.Fatalf("issued rows = %d (%v)", n, err)
	}
	// Even the table owner cannot rewrite history.
	if _, err := e.owner.Exec(ctx, `DELETE FROM setting.issued_number`); err == nil {
		t.Fatal("owner deleted an issued number")
	}
}

func ptr[T any](v T) *T { return &v }

// AC-018: a used series keeps its rules; a new one takes its start.
func TestUsedSeriesKeepsItsRules(t *testing.T) {
	t.Parallel()
	e := setup(t)
	ctx := unitCtx(t.Context())
	on := date(t, "2027-01-11")

	fresh := e.series(t, ctx, receipt)
	changed, err := e.store.UpdateSeries(ctx, fresh.ID, fresh.Version, domain.SeriesChange{StartAt: ptr(int64(1532))}, on)
	if err != nil || changed.StartAt != 1532 || changed.Version != fresh.Version+1 {
		t.Fatalf("start on a new series: %+v %v", changed, err)
	}
	if n, err := e.next(ctx, receipt, on, true); err != nil || n != "KW/2027/001532" {
		t.Fatalf("first receipt: %s %v", n, err)
	}
	if _, err = e.store.UpdateSeries(ctx, fresh.ID, changed.Version, domain.SeriesChange{StartAt: ptr(int64(7))}, on); !errors.Is(err, domain.ErrSeriesInUse) {
		t.Fatalf("start after a number: %v", err)
	}
	if _, err = e.store.UpdateSeries(ctx, fresh.ID, changed.Version, domain.SeriesChange{Reset: ptr(domain.Monthly), Format: ptr("KW/{YYYY}/{MM}/{SEQ:6}")}, on); !errors.Is(err, domain.ErrSeriesInUse) {
		t.Fatalf("reset after a number: %v", err)
	}
	// A format that keeps the period token is still allowed, and the next number follows it.
	got, err := e.store.UpdateSeries(ctx, fresh.ID, changed.Version, domain.SeriesChange{Format: ptr("KWT/{ROM}/{YYYY}/{SEQ:5}")}, on)
	if err != nil || got.Format != "KWT/{ROM}/{YYYY}/{SEQ:5}" || got.NextNumber != "KWT/I/2027/01533" {
		t.Fatalf("format change: %+v %v", got, err)
	}
}

func TestUpdateRefusesBadFormatAndStaleVersion(t *testing.T) {
	t.Parallel()
	e := setup(t)
	ctx := unitCtx(t.Context())
	on := date(t, "2027-01-11")
	s := e.series(t, ctx, closing)
	for _, f := range []string{"LT/{SEQ:6}", "LT/{YYYY}/{SEQ:6}/{SEQ:2}", "{YYYY}-{SEQ:12}"} {
		if _, err := e.store.UpdateSeries(ctx, s.ID, s.Version, domain.SeriesChange{Format: ptr(f)}, on); !errors.Is(err, domain.ErrInvalidFormat) {
			t.Fatalf("%q: %v", f, err)
		}
	}
	if _, err := e.store.UpdateSeries(ctx, s.ID, s.Version+5, domain.SeriesChange{StartAt: ptr(int64(3))}, on); !errors.Is(err, domain.ErrStaleVersion) {
		t.Fatalf("stale: %v", err)
	}
}

// An operator's change is audited in the same transaction, with the old and new values; a failed or absent audit
// fails the change and leaves the series as it was.
func TestUpdateIsAudited(t *testing.T) {
	t.Parallel()
	e := setup(t)
	ctx := unitCtx(t.Context())
	on := date(t, "2027-01-11")
	s := e.series(t, ctx, receipt)

	got, err := e.store.UpdateSeries(ctx, s.ID, s.Version, domain.SeriesChange{Format: ptr("KWT/{ROM}/{YYYY}/{SEQ:5}"), StartAt: ptr(int64(20))}, on)
	if err != nil {
		t.Fatal(err)
	}
	if len(e.audit.entries) != 1 {
		t.Fatalf("audit entries = %d, want 1", len(e.audit.entries))
	}
	a := e.audit.entries[0]
	if a.SeriesID != s.ID || a.Code != receipt || e.audit.versions[0] != got.Version {
		t.Fatalf("audit = %+v seen at version %d, series is at %d", a, e.audit.versions[0], got.Version)
	}
	want := map[string][2]any{"format": {"KW/{YYYY}/{SEQ:6}", "KWT/{ROM}/{YYYY}/{SEQ:5}"}, "startAt": {int64(1), int64(20)}}
	if len(a.Changes) != len(want) {
		t.Fatalf("changes = %+v", a.Changes)
	}
	for _, c := range a.Changes {
		if w, ok := want[c.Field]; !ok || c.Old != w[0] || c.New != w[1] {
			t.Fatalf("change %+v, want %v", c, want[c.Field])
		}
	}

	e.audit.fail = errors.New("audit down")
	if _, err = e.store.UpdateSeries(ctx, s.ID, got.Version, domain.SeriesChange{StartAt: ptr(int64(30))}, on); err == nil {
		t.Fatal("update succeeded although the audit failed")
	}
	if after := e.series(t, ctx, receipt); after.Version != got.Version || after.StartAt != 20 {
		t.Fatalf("a failed audit left %+v", after)
	}
}

func TestUpdateWithoutAuditFails(t *testing.T) {
	t.Parallel()
	e := setup(t)
	bare := postgres.NewNumbering(e.pool, value.SystemClock{}, defs)
	ctx := unitCtx(t.Context())
	s := e.series(t, ctx, receipt)
	if _, err := bare.UpdateSeries(ctx, s.ID, s.Version, domain.SeriesChange{StartAt: ptr(int64(5))}, date(t, "2027-01-11")); !errors.Is(err, domain.ErrAuditUnavailable) {
		t.Fatalf("update without an audit: %v", err)
	}
	if after := e.series(t, ctx, receipt); after.Version != s.Version {
		t.Fatalf("an unaudited update left %+v", after)
	}
}

// A foundation scope reads several units, but a unit's numbers are only its own: nothing of another unit shows.
func TestReadableUnitsDoNotLeakNumbers(t *testing.T) {
	t.Parallel()
	e := setup(t)
	on := date(t, "2027-01-11")
	unitA, unitB := value.NewID(), value.NewID()
	ctxB := tenancy.With(t.Context(), tenancy.Scope{Subject: "treasurer", Unit: unitB, Write: true})
	if _, err := e.next(ctxB, receipt, on, true); err != nil {
		t.Fatal(err)
	}
	seriesB := e.series(t, ctxB, receipt)
	board := tenancy.With(t.Context(), tenancy.Scope{Subject: "board", Units: []value.ID{unitA, unitB}})
	if _, err := e.store.ListIssued(board, seriesB.ID, "2027", 0, 50); !errors.Is(err, domain.ErrSeriesNotFound) {
		t.Fatalf("a foundation scope read unit B's numbers: %v", err)
	}
}

func (e env) issueBatch(ctx context.Context, on value.Date, count int, commit bool) ([]string, error) {
	tx, err := e.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if err = db.ScopeTx(ctx, tx); err != nil {
		return nil, err
	}
	numbers, err := e.store.NextNumbers(ctx, tx, receipt, on, count)
	if err != nil {
		return nil, err
	}
	if !commit {
		return numbers, tx.Rollback(ctx)
	}
	return numbers, tx.Commit(ctx)
}

func TestNextNumbersConcurrent(t *testing.T) {
	t.Parallel()
	e := setup(t)
	ctx := unitCtx(t.Context())
	on := date(t, "2027-01-11")
	var wg sync.WaitGroup
	issued := make(chan []string, 25)
	for i := range 25 {
		wg.Go(func() {
			commit := i%5 != 0
			ns, err := e.issueBatch(ctx, on, 5, commit)
			if err != nil || len(ns) != 5 {
				t.Errorf("batch %d: %v %v", i, ns, err)
				return
			}
			if commit {
				issued <- ns
			}
		})
	}
	wg.Wait()
	close(issued)
	var batches [][]string
	for ns := range issued {
		batches = append(batches, ns)
	}
	slices.SortFunc(batches, slices.Compare[[]string])
	series := e.series(t, ctx, receipt)
	rows, err := e.store.ListIssued(ctx, series.ID, "2027", 0, 200)
	if err != nil || len(batches) != 20 || len(rows) != 100 || series.NextNumber != "KW/2027/000101" {
		t.Fatalf("commits %d, issued %d, next %q: %v", len(batches), len(rows), series.NextNumber, err)
	}
	for i, row := range rows {
		want := fmt.Sprintf("KW/2027/%06d", i+1)
		if row.Seq != int64(i+1) || row.Number != want || batches[i/5][i%5] != want {
			t.Fatalf("issued row %d and its batch must both give %s", i, want)
		}
	}
}

func TestNextNumbersMonthly(t *testing.T) {
	t.Parallel()
	e := setup(t)
	a, b := unitCtx(t.Context()), unitCtx(t.Context())
	jan, feb := date(t, "2027-01-31"), date(t, "2027-02-01")
	for _, ctx := range []context.Context{a, b} {
		s := e.series(t, ctx, receipt)
		change := domain.SeriesChange{Reset: ptr(domain.Monthly), Format: ptr("KW/{YYYY}/{MM}/{SEQ:6}"), StartAt: ptr(int64(29))}
		if _, err := e.store.UpdateSeries(ctx, s.ID, s.Version, change, jan); err != nil {
			t.Fatal(err)
		}
	}
	first, err := e.issueBatch(a, jan, 3, false)
	if err != nil || !slices.Equal(first, []string{"KW/2027/01/000029", "KW/2027/01/000030", "KW/2027/01/000031"}) {
		t.Fatal(first, err)
	}
	for _, on := range []value.Date{jan, feb, jan} {
		batch, err := e.issueBatch(a, on, 3, true)
		if err != nil || len(batch) != 3 {
			t.Fatal(batch, err)
		}
		for _, got := range batch {
			want, err := e.next(b, receipt, on, true)
			if err != nil || got != want {
				t.Fatalf("%s: batch %s, single %s, %v", on, got, want, err)
			}
		}
	}
	if n, err := e.next(b, receipt, feb, true); err != nil || n != "KW/2027/02/000032" {
		t.Fatalf("other unit in February: %s, %v", n, err)
	}
	if n, err := e.next(a, receipt, jan, true); err != nil || n != "KW/2027/01/000035" {
		t.Fatalf("January after rollback and two batches: %s, %v", n, err)
	}
}

func TestNextNumbersBounds(t *testing.T) {
	t.Parallel()
	e := setup(t)
	ctx := unitCtx(t.Context())
	on := date(t, "2027-01-11")
	for _, count := range []int{-1, 61} {
		if ns, err := e.issueBatch(ctx, on, count, true); err == nil || len(ns) != 0 {
			t.Fatalf("accepted batch size %d", count)
		}
	}
	if ns, err := e.issueBatch(ctx, on, 0, true); err != nil || len(ns) != 0 {
		t.Fatalf("empty batch: %v, %v", ns, err)
	}
	if ns, err := e.issueBatch(ctx, on, 60, true); err != nil || len(ns) != 60 || ns[0] != "KW/2027/000001" || ns[59] != "KW/2027/000060" {
		t.Fatalf("maximum batch: %v, %v", ns, err)
	}
}
