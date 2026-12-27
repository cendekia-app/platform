//go:build integration

package integration

import (
	"testing"

	"github.com/jackc/pgx/v5"
)

// AC-008: another unit neither reads nor writes a wave, its applications or its decision.
func TestAdmissionIsolation(t *testing.T) {
	t.Parallel()
	w := newAdmissionWorld(t)
	w.on()
	wave := w.open(w.plan(w.first, 1, "registered", "2027-02-01", "2027-02-28", ""))
	w.register(wave, "Gita", "2020-01-01", "")
	w.decide(wave)
	keptApart(t, w.db, w.unit, pgx.Identifier{"admission", "intake"}, pgx.Identifier{"admission", "application"},
		pgx.Identifier{"admission", "application_event"}, pgx.Identifier{"admission", "selection"}, pgx.Identifier{"admission", "selection_row"})
}
