//go:build integration || e2e

package testpg

import (
	"testing"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// ClearSavings supplies an existing unit with a matching jurisdiction and approval.
func (d *Database) ClearSavings(t testing.TB, unit value.ID) {
	t.Helper()
	b := &pgx.Batch{}
	b.Queue("UPDATE org.unit SET regency='Kabupaten Contoh' WHERE id=$1", unit)
	b.Queue(`INSERT INTO finance.regional_check(id,unit_id,checked_on,review_by,region,authority,scope,outcome,sources,recorded_by,submission_key)
 VALUES($1,$2,'2000-01-01','2100-01-01','Kabupaten Contoh','Dinas Pendidikan','school_held_voluntary_savings','no_ban_found','Dokumen peraturan daerah',$3,'fixture')`, value.NewID(), unit, value.NewID())
	if err := d.Owner.SendBatch(t.Context(), b).Close(); err != nil {
		t.Fatal(err)
	}
}
