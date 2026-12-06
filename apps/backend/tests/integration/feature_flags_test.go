//go:build integration

package integration

import (
	"context"
	"testing"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/flag"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

func TestFeatureFlags(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	d := pg.NewDatabase(t)
	migrate(t, d.OwnerURL)
	unitA, unitB := value.NewID(), value.NewID()
	if _, err := d.Owner.Exec(ctx, `INSERT INTO flag.feature_flags (key, unit_id, enabled)
		VALUES ('module.exam', NULL, false), ('module.exam', $1, true), ('beta.report', $2, true)`,
		unitA, unitB); err != nil {
		t.Fatal(err)
	}
	pool, err := db.OpenPool(ctx, d.AppURL, flag.Schema, 1)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	store := flag.NewStore(pool)

	tests := []struct {
		name string
		key  string
		unit value.ID
		def  bool
		want bool
	}{
		{"unit row wins over global", "module.exam", unitA, true, true},
		{"global row applies without a unit row", "module.exam", unitB, true, false},
		{"unit row only affects its unit", "beta.report", unitA, false, false},
		{"unit row applies", "beta.report", unitB, false, true},
		{"unknown flag returns the default", "module.library", unitA, true, true},
	}
	for _, tc := range tests {
		got, err := store.Enabled(ctx, tc.key, tc.unit, tc.def)
		if err != nil {
			t.Fatalf("%s: %v", tc.name, err)
		}
		if got != tc.want {
			t.Errorf("%s: got %v, want %v", tc.name, got, tc.want)
		}
	}

	if _, err := d.Owner.Exec(ctx,
		`INSERT INTO flag.feature_flags (key, unit_id, enabled) VALUES ('module.exam', NULL, true)`); err == nil {
		t.Error("a second global row for the same key must be rejected")
	}
}
