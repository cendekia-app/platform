//go:build integration

package integration

import (
	"context"
	"testing"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/finance"
)

// TestLedgerIntegrity proves savings entries cannot be changed or moved across
// units by anyone, the table owner included: an entry cannot point at another
// unit's account, and entries can be neither updated, deleted nor truncated.
func TestLedgerIntegrity(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	d := pg.NewDatabase(t)
	migrate(t, d.OwnerURL, finance.Module)
	unitA, unitB := value.NewID(), value.NewID()
	accA, entry := value.NewID(), value.NewID()
	if _, err := d.Owner.Exec(ctx, `INSERT INTO finance.savings_account (id, unit_id, student_id) VALUES ($1, $2, $3)`,
		accA, unitA, value.NewID()); err != nil {
		t.Fatal(err)
	}
	if _, err := d.Owner.Exec(ctx, `INSERT INTO finance.savings_entry (id, unit_id, account_id, batch_id, kind, amount)
		VALUES ($1, $2, $3, $4, 'deposit', 1000)`, entry, unitA, accA, value.NewID()); err != nil {
		t.Fatal(err)
	}
	for name, stmt := range map[string]string{
		"entry of unit B on unit A's account": `INSERT INTO finance.savings_entry (id, unit_id, account_id, batch_id, kind, amount)
			VALUES ('` + value.NewID().String() + `', '` + unitB.String() + `', '` + accA.String() + `', '` + value.NewID().String() + `', 'deposit', 1)`,
		"update an entry": `UPDATE finance.savings_entry SET amount = 1 WHERE id = '` + entry.String() + `'`,
		"delete an entry": `DELETE FROM finance.savings_entry WHERE id = '` + entry.String() + `'`,
		"truncate":        `TRUNCATE finance.savings_entry CASCADE`,
	} {
		if _, err := d.Owner.Exec(ctx, stmt); err == nil {
			t.Errorf("%s: the owner succeeded, want a refusal", name)
		}
	}
}
