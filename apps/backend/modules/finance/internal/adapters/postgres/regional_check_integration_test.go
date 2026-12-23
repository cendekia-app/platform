//go:build integration

package postgres_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/event"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/adapters/postgres"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
	"github.com/cendekia-app/platform/apps/backend/modules/roster"
)

func testRegion(context.Context, value.ID) (string, error) { return "Kabupaten Cirebon", nil }

func clearFixture(t testing.TB, owner *pgxpool.Pool, unit value.ID, repo *postgres.SavingsRepository) {
	t.Helper()
	repo.Region = testRegion
	_, err := owner.Exec(t.Context(), `INSERT INTO finance.regional_check(id,unit_id,checked_on,review_by,region,authority,scope,outcome,sources,recorded_by,submission_key)
 VALUES($1,$2,'2000-01-01','2100-01-01','Kabupaten Cirebon','Dinas Pendidikan','school_held_voluntary_savings','no_ban_found','Dokumen peraturan daerah',$3,'fixture')`, value.NewID(), unit, value.NewID())
	if err != nil {
		t.Fatal(err)
	}
}

type regionalAudit struct {
	audit.Service
	entries []audit.Entry
	fail    bool
}

func (a *regionalAudit) Record(_ context.Context, _ pgx.Tx, e audit.Entry) error {
	if a.fail {
		return domain.ErrUnavailable
	}
	a.entries = append(a.entries, e)
	return nil
}

func TestRegionalGate(t *testing.T) {
	t.Parallel()
	d := pg.NewDatabase(t)
	migrateAll(t, d.OwnerURL)
	clock := value.SystemClock{}
	day := value.Today(clock)
	unit, actor := value.NewID(), value.NewID()
	ctx := tenancy.With(t.Context(), tenancy.Scope{Unit: unit, Write: true})
	connect := func(url string) *postgres.SavingsRepository {
		pool, err := db.OpenPool(ctx, url, "finance", 2)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(pool.Close)
		r := postgres.NewSavingsRepository(pool, clock)
		r.Region = testRegion
		return r
	}
	r, console := connect(d.AppURL), connect(d.ConsoleURL)
	log := &regionalAudit{fail: true}
	console.Audit = log
	staff := tenancy.WithConsole(tenancy.WithSubject(t.Context(), actor.String()))
	check := domain.RegionalCheck{UnitID: unit, CheckedOn: day, ReviewBy: day.AddDays(2), Region: "Kabupaten Cirebon", Authority: "Dinas Pendidikan", Scope: domain.VoluntarySavings, Outcome: "no_ban_found", Sources: "Dokumen peraturan daerah", RecordedBy: actor}
	if _, err := console.RecordRegionalCheck(staff, check, "first"); !errors.Is(err, domain.ErrUnavailable) {
		t.Fatal(err)
	}
	if _, err := r.Open(ctx, value.NewID(), day, "open"); !errors.Is(err, domain.ErrNotCleared) {
		t.Fatalf("missing approval: %v", err)
	}
	enrolment, err := event.New(roster.EnrolmentChanged, unit, clock.Now(), roster.EnrolmentChangedV1{StudentID: value.NewID(), UnitID: unit, Change: "enrolled", EffectiveOn: day})
	if err != nil {
		t.Fatal(err)
	}
	if err := r.Enrolled(ctx, enrolment); !errors.Is(err, domain.ErrNotCleared) {
		t.Fatal("uncleared enrolment", err)
	}
	var count int
	if err := d.Owner.QueryRow(ctx, "SELECT count(*) FROM finance.ledger_account").Scan(&count); err != nil || count != 0 {
		t.Fatal("unexpected ledger accounts", count, err)
	}
	account := value.NewID()
	if _, err := d.Owner.Exec(ctx, "INSERT INTO finance.savings_account(id,unit_id,student_id) VALUES($1,$2,$3)", account, unit, value.NewID()); err != nil {
		t.Fatal(err)
	}
	f := &desk{directory: &directory{staff: value.NewID(), class: value.NewID()}, enabled: true}
	store := postgres.PendingStore{ReceiptNames: receiptNames, Repo: r, Directory: f, Numbers: f, Flags: f}
	post := func(key string, want error) {
		t.Helper()
		_, err := store.Submit(ctx, domain.Submission{Teller: true, CollectiveDeposit: deposit(key, []value.ID{account})})
		if !errors.Is(err, want) {
			t.Fatalf("deposit: got %v, want %v", err, want)
		}
	}
	post("one", domain.ErrNotCleared)
	log.fail = false
	approved, err := console.RecordRegionalCheck(staff, check, "first")
	if err != nil {
		t.Fatal(err)
	}
	replay, err := console.RecordRegionalCheck(staff, check, "first")
	if err != nil || replay.ID != approved.ID || len(log.entries) != 1 || log.entries[0].TargetID != approved.ID {
		t.Fatal("replay or audit", err)
	}
	if id, err := r.RegionalClearance(ctx, unit, day); err != nil || id != approved.ID {
		t.Fatal(id, err)
	}
	if _, err := console.RegionalClearance(staff, unit, check.ReviewBy); !errors.Is(err, domain.ErrNotCleared) {
		t.Fatal("expired", err)
	}
	other := value.NewID()
	if _, err := r.RegionalClearance(tenancy.With(ctx, tenancy.Scope{Unit: other, Write: true}), other, day); !errors.Is(err, domain.ErrNotCleared) {
		t.Fatal("other unit", err)
	}
	post("one", nil)
	check.Outcome = "ban_found"
	if _, err := console.RecordRegionalCheck(staff, check, "second"); err != nil {
		t.Fatal(err)
	}
	post("two", domain.ErrNotCleared)
	if _, err := r.Account(ctx, account); err != nil {
		t.Fatal(err)
	}
	page, cursor, err := console.RegionalChecks(staff, unit, 1, "")
	if err != nil || len(page) != 1 || page[0].Outcome != "ban_found" || cursor == "" {
		t.Fatal("latest check", err)
	}
	page, cursor, err = console.RegionalChecks(staff, unit, 1, cursor)
	if err != nil || len(page) != 1 || page[0].ID != approved.ID || cursor != "" {
		t.Fatal("earlier check", err)
	}
	check.Outcome = "no_ban_found"
	if _, err := console.RecordRegionalCheck(staff, check, "renew"); err != nil {
		t.Fatal(err)
	}
	if err := r.Enrolled(ctx, enrolment); err != nil {
		t.Fatal("retry enrolled account", err)
	}
	check.Outcome = "unresolved"
	check.CheckedOn = day.AddDays(-1)
	if _, err := console.RecordRegionalCheck(staff, check, "pending"); err != nil {
		t.Fatal(err)
	}
	post("three", domain.ErrNotCleared)
	if _, err := d.Owner.Exec(ctx, "DELETE FROM finance.regional_check"); err == nil {
		t.Fatal("mutable history")
	}
}

func TestRegionalLookupFailure(t *testing.T) {
	t.Parallel()
	ctx, r, _, _, _ := setup(t, 0)
	scope, _ := tenancy.From(ctx)
	r.Region = func(context.Context, value.ID) (string, error) { return "", errors.New("lookup failed") }
	if _, err := r.RegionalClearance(ctx, scope.Unit, value.Today(value.SystemClock{})); !errors.Is(err, domain.ErrNotCleared) {
		t.Fatal(err)
	}
}

func TestBackdatedClearance(t *testing.T) {
	t.Parallel()
	clock := &value.FixedClock{T: time.Date(2100, 1, 1, 0, 0, 0, 0, time.UTC)}
	d := pg.NewDatabase(t)
	migrateAll(t, d.OwnerURL)
	unit := value.NewID()
	ctx := tenancy.With(t.Context(), tenancy.Scope{Unit: unit, Write: true})
	pool, err := db.OpenPool(ctx, d.AppURL, "finance", 2)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	r := postgres.NewSavingsRepository(pool, clock)
	clearFixture(t, d.Owner, unit, r)
	err = pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		if err := db.ScopeTx(ctx, tx); err != nil {
			return err
		}
		return r.RequireClearance(ctx, tx, value.Today(clock).AddDays(-1))
	})
	if !errors.Is(err, domain.ErrNotCleared) {
		t.Fatal("expired today", err)
	}
}

func TestConcurrentRegionalBan(t *testing.T) {
	t.Parallel()
	ctx, r, _, owner, ids := setup(t, 1)
	scope, _ := tenancy.From(ctx)
	tx, err := owner.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if _, err := tx.Exec(ctx, "SELECT pg_advisory_xact_lock(hashtextextended($1::text,18))", scope.Unit.String()); err != nil {
		t.Fatal(err)
	}
	if _, err := tx.Exec(ctx, `INSERT INTO finance.regional_check(id,unit_id,checked_on,review_by,region,authority,scope,outcome,sources,recorded_by,submission_key)
 SELECT $1,unit_id,checked_on,review_by,region,authority,scope,'ban_found',sources,recorded_by,'ban' FROM finance.regional_check`, value.NewID()); err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() { _, _, err := r.RecordDeposit(ctx, deposit("racing", ids)); done <- err }()
	deadline := time.After(5 * time.Second)
	for {
		select {
		case err := <-done:
			t.Fatal("deposit overtook ban", err)
		case <-deadline:
			t.Fatal("deposit did not wait for review")
		case <-time.After(10 * time.Millisecond):
		}
		var waiting bool
		if err := tx.QueryRow(ctx, "SELECT EXISTS (SELECT FROM pg_locks WHERE locktype='advisory' AND NOT granted AND database=(SELECT oid FROM pg_database WHERE datname=current_database()))").Scan(&waiting); err != nil {
			t.Fatal(err)
		}
		if waiting {
			break
		}
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	if err := <-done; !errors.Is(err, domain.ErrNotCleared) {
		t.Fatal(err)
	}
	if a, err := r.Account(ctx, ids[0]); err != nil || a.Balance != 0 {
		t.Fatal(a, err)
	}
}
