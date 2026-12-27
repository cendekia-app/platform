//go:build integration

package integration

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/privacy"
)

// AC-018 and AC-025. A second unit cannot see the decision, and neither table is mutable.
func TestPrivacyDecisionIsolation(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	d := pg.NewDatabase(t)
	migrate(t, d.OwnerURL, privacy.Module)
	unit, foundation, notice, purpose := value.NewID(), value.NewID(), value.NewID(), value.NewID()
	if _, err := d.Owner.Exec(ctx, `INSERT INTO privacy.notice(id,foundation_id,version,effective_from,title,body,published_by,submission_key)
 VALUES($1,$2,1,current_date,'Test',repeat('x',100),'system','notice')`, notice, foundation); err != nil {
		t.Fatal(err)
	}
	if _, err := d.Owner.Exec(ctx, `INSERT INTO privacy.consent_purpose(id,foundation_id,code,title,description,submission_key)
 VALUES($1,$2,'guardian_email','Test','Test purpose','purpose')`, purpose, foundation); err != nil {
		t.Fatal(err)
	}
	pool, err := pgxpool.New(ctx, d.AppURL)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	if err := inUnit(ctx, pool, unit, false, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, "SELECT set_config('app.tenant_foundation_id',$1,true)", foundation.String()); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `INSERT INTO privacy.consent_decision(id,student_id,guardian_id,authority_id,purpose_id,notice_id,controller_ref,processor_ref,decision,evidence,decided_on,recorded_by,submission_key)
 VALUES($1,$2,$3,$4,$5,$6,$7,$8,'given','witnessed_in_person',current_date,'system','first')`, value.NewID(), value.NewID(), value.NewID(), value.NewID(), purpose, notice, value.NewID(), value.NewID())
		return err
	}); err != nil {
		t.Fatal(err)
	}
	for u, want := range map[value.ID]int{unit: 1, value.NewID(): 0} {
		var count int
		err := inUnit(ctx, pool, u, false, func(tx pgx.Tx) error {
			return tx.QueryRow(ctx, "SELECT count(*) FROM privacy.consent_decision").Scan(&count)
		})
		if err != nil || count != want {
			t.Fatalf("got %d, want %d: %v", count, want, err)
		}
	}
	for _, sql := range []string{"UPDATE privacy.notice SET title='Test'", "DELETE FROM privacy.notice", "UPDATE privacy.consent_decision SET decision='refused'", "DELETE FROM privacy.consent_decision"} {
		if _, err := pool.Exec(ctx, sql); !isPrivilegeError(err) {
			t.Fatalf("%s: %v", sql, err)
		}
	}
}
