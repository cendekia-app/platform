//go:build integration

package postgres_test

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/engines/ledger"
	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
)

// contribution puts counted contribution money in the safe.
func (x cashFixture) contribution(t *testing.T, clock value.Clock, amount value.Rupiah) {
	t.Helper()
	book := ledger.NewBook(x.owner, clock)
	err := pgx.BeginFunc(x.ctx, x.owner, func(tx pgx.Tx) error {
		if _, err := tx.Exec(x.ctx, "SET LOCAL search_path=finance"); err != nil {
			return err
		}
		if err := db.ScopeTx(x.ctx, tx); err != nil {
			return err
		}
		var ids []value.ID
		for _, spec := range []ledger.AccountSpec{
			{Kind: ledger.KindContributionIncome, Holder: ledger.HolderUnit},
			{Kind: ledger.KindContributionCash, Holder: ledger.HolderStaff, HolderID: x.holder.Staff},
			{Kind: ledger.KindContributionCash, Holder: ledger.HolderSafe},
		} {
			id, err := book.EnsureAccount(x.ctx, tx, spec)
			if err != nil {
				return err
			}
			ids = append(ids, id)
		}
		for i, source := range []ledger.Source{ledger.SourceFeeContribution, ledger.SourceFeeHandover} {
			if _, err := book.Post(x.ctx, tx, ledger.Journal{Source: source, SourceRef: value.NewID(), On: value.Today(clock), RecordedBy: x.holder.Staff,
				Postings: []ledger.Posting{{Account: ids[i], Amount: -amount}, {Account: ids[i+1], Amount: amount}}}); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

// One safe, two kinds of money: the close counts both, asks for a note when
// either differs, and posts nothing for the contribution difference.
func TestDayCloseCountsEveryStream(t *testing.T) {
	t.Parallel()
	x, clock := dayCloseFixture(t, at("2027-01-15", 14))
	friday := value.Today(clock)
	x.closeHandover(t, "friday")
	x.contribution(t, clock, 40_000)

	day, err := x.store.BusinessDay(x.ctx)
	if err != nil || !slices.Equal(day.Streams, []string{"contributions"}) {
		t.Fatalf("business day %+v: %v", day, err)
	}
	create := application.DayCloseCommand{Action: "create", Key: "close", Date: friday, Counts: closeCounts(15000), Counted: 15000}
	if _, _, err = x.store.ChangeDayClose(x.ctx, x.counter, create); !errors.Is(err, domain.ErrStreamCount) {
		t.Fatalf("a close left contributions out: %v", err)
	}
	create.Streams = []domain.StreamCount{{Stream: "contributions", Amount: 30_000}}
	d := x.dayClose(t, create)
	if d.Expected != 15000 || len(d.Streams) != 1 || d.Streams[0] != (domain.StreamClose{Stream: "contributions", Expected: 40_000, Counted: 30_000}) {
		t.Fatalf("count %+v", d)
	}

	// Money that reaches the safe after the count makes the count stale.
	x.contribution(t, clock, 5_000)
	lock := application.DayCloseCommand{Action: "lock", Key: "stale", ID: d.ID, Version: d.Version, Note: "Selisih sumbangan"}
	if _, _, err = x.store.ChangeDayClose(x.ctx, x.counter, lock); !errors.Is(err, domain.ErrStaleVersion) {
		t.Fatalf("a stale count locked: %v", err)
	}
	d = x.dayClose(t, application.DayCloseCommand{Action: "recount", Key: "recount", ID: d.ID, Version: d.Version, Counts: closeCounts(15000), Counted: 15000,
		Streams: []domain.StreamCount{{Stream: "contributions", Amount: 44_000}}})
	lock.Key, lock.Version, lock.Note = "silent", d.Version, ""
	if _, _, err = x.store.ChangeDayClose(x.ctx, x.counter, lock); !errors.Is(err, domain.ErrNoteRequired) {
		t.Fatalf("a contribution difference locked without a note: %v", err)
	}
	var journals int
	count := func() int {
		if err := x.owner.QueryRow(x.ctx, "SELECT count(*) FROM finance.ledger_journal").Scan(&journals); err != nil {
			t.Fatal(err)
		}
		return journals
	}
	before := count()
	lock.Key, lock.Note = "lock", "Selisih sumbangan seribu"
	x.dayClose(t, lock)
	if after := count(); after != before {
		t.Fatalf("the contribution difference posted %d journals", after-before)
	}
	rows, err := x.store.DayCloses(x.ctx, application.DayCloseFilter{ID: d.ID, Limit: 1})
	if err != nil || len(rows) != 1 || rows[0].Status != "locked" || len(rows[0].Streams) != 1 || rows[0].Streams[0].Difference() != -1000 {
		t.Fatalf("locked close %+v: %v", rows, err)
	}

	foreign := tenancy.With(x.ctx, tenancy.Scope{Unit: value.NewID(), Write: true})
	tx, err := x.owner.Begin(x.ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(x.ctx) }()
	if _, err = tx.Exec(x.ctx, "SET LOCAL ROLE cendekia_app"); err != nil {
		t.Fatal(err)
	}
	if err = db.ScopeTx(foreign, tx); err != nil {
		t.Fatal(err)
	}
	var seen int
	if err = tx.QueryRow(x.ctx, "SELECT count(*) FROM finance.day_close_stream").Scan(&seen); err != nil || seen != 0 {
		t.Fatalf("another unit sees %d stream counts: %v", seen, err)
	}
	scope, _ := tenancy.From(x.ctx)
	requireDenied(t, x.ctx, tx, `INSERT INTO finance.day_close_stream(unit_id,id,day_close_id,attempt,stream,opening_amount,expected_amount,counted_amount) VALUES ($1,$2,$3,1,'fees',0,0,0)`, scope.Unit, value.NewID(), d.ID)
	_ = tx.Rollback(x.ctx)
	if _, err = x.owner.Exec(x.ctx, "UPDATE finance.day_close_stream SET counted_amount=1"); err == nil || !strings.Contains(err.Error(), "append-only") {
		t.Fatalf("a stream count changed: %v", err)
	}
}
