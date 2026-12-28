//go:build e2e

package live

import (
	"testing"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/tests/testpg"
)

// Use the canteen school's existing teacher, office, principal and treasury accounts.
func seedOperations(t *testing.T, d *testpg.Database, unit value.ID) {
	t.Helper()
	b := &pgx.Batch{}
	b.Queue(`INSERT INTO entitlement.activation(id,agreement_id,unit_id,module,starts_on,ends_on,created_by)
 SELECT $1,agreement_id,unit_id,'procurement',starts_on,ends_on,created_by FROM entitlement.activation WHERE unit_id=$2 AND module='core'`, value.NewID(), unit)
	b.Queue("INSERT INTO flag.feature_flags(key,unit_id,enabled) VALUES ('procurement.purchasing',$1,true),('procurement.inventory',$1,true),('procurement.repairs',$1,true)", unit)
	ownerExec(t, d, b)
}
