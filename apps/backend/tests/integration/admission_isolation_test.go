//go:build integration

package integration

import (
	"context"
	"errors"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// AC-008: another unit neither reads nor writes a wave, its applications or its decision.
func TestAdmissionIsolation(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	w := newAdmissionWorld(t)
	w.on()
	wave := w.open(w.plan(w.first, 1, "registered", "2027-02-01", "2027-02-28", ""))
	w.register(wave, "Gita", "2020-01-01", "")
	w.decide(wave)
	app, err := pgxpool.New(ctx, w.db.AppURL)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(app.Close)
	asUnit := func(unit value.ID, fn func(pgx.Tx) error) error {
		tx, err := app.Begin(ctx)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = tx.Rollback(ctx) }()
		if _, err := tx.Exec(ctx, `SELECT set_config('app.unit_id',$1,true)`, unit.String()); err != nil {
			t.Fatal(err)
		}
		return fn(tx)
	}
	other := value.NewID()
	for _, table := range []string{"intake", "application", "application_event", "selection", "selection_row"} {
		name := pgx.Identifier{"admission", table}.Sanitize()
		seen := func(unit value.ID) (n int) {
			if err := asUnit(unit, func(tx pgx.Tx) error {
				return tx.QueryRow(ctx, `SELECT count(*) FROM `+name).Scan(&n)
			}); err != nil {
				t.Fatalf("read %s: %v", table, err)
			}
			return n
		}
		if own, foreign := seen(w.unit), seen(other); own == 0 || foreign != 0 {
			t.Errorf("%s: the unit reads %d rows and another unit %d, want some and none", table, own, foreign)
		}
		var row string
		if err := w.db.Owner.QueryRow(ctx, `SELECT to_jsonb(r) FROM `+name+` r WHERE unit_id=$1 LIMIT 1`, w.unit).Scan(&row); err != nil {
			t.Fatal(err)
		}
		err := asUnit(other, func(tx pgx.Tx) error {
			_, err := tx.Exec(ctx, `INSERT INTO `+name+` SELECT * FROM jsonb_populate_record(NULL::`+name+`,$1::jsonb)`, row)
			return err
		})
		var refused *pgconn.PgError
		if !errors.As(err, &refused) || refused.Code != "42501" {
			t.Errorf("%s: another unit writing into this one: %v, want a row-level security refusal", table, err)
		}
	}
}
