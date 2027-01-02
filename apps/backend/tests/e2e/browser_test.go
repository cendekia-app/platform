//go:build e2e && web

package e2e

import (
	"os"
	"os/exec"
	"testing"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// TestSavingsBrowser runs the web build against the same short-lived binaries and
// isolated Postgres as the command journeys. Only the setup job uses the owner.
func TestSavingsBrowser(t *testing.T) {
	ctx := t.Context()
	d := pg.NewDatabase(t)
	owner := []string{"DATABASE_URL=" + d.OwnerURL}
	job(t, owner, "migrate")
	if _, err := d.Owner.Exec(ctx, "COMMENT ON DATABASE "+pgx.Identifier{d.Name}.Sanitize()+" IS 'cendekia.environment=local'"); err != nil {
		t.Fatal(err)
	}
	job(t, owner, "seed")
	var unit, account string
	if err := d.Owner.QueryRow(ctx, "SELECT unit_id::text, id::text FROM finance.savings_account ORDER BY unit_id, id LIMIT 1").Scan(&unit, &account); err != nil {
		t.Fatal(err)
	}
	job(t, owner, "seed", "--entitlements", unit)
	// Clerk-free requests share one local subject. Give it a real staff record
	// and membership so handovers resolve the actor through access and people.
	var foundation string
	if err := d.Owner.QueryRow(ctx, "SELECT institution.foundation_id::text FROM org.unit JOIN org.institution ON institution.id=unit.institution_id WHERE unit.id=$1", unit).Scan(&foundation); err != nil {
		t.Fatal(err)
	}
	staff := value.NewID()
	setup := &pgx.Batch{}
	setup.Queue("INSERT INTO people.staff (id,unit_id,foundation_id,full_name,name_key,gender) VALUES ($1,$2,$3,'Staf Contoh','staf contoh','female')", staff, unit, foundation)
	setup.Queue("INSERT INTO people.staff_assignment (id,unit_id,staff_id,foundation_id,position,starts_on) VALUES ($1,$2,$3,$4,'treasurer','2020-01-01')", value.NewID(), unit, staff, foundation)
	setup.Queue("INSERT INTO auth.account (id,clerk_user_id,kind,staff_id,foundation_id) VALUES ($1,'local-test','staff',$2,$3)", tenancy.LocalSubject, staff, foundation)
	setup.Queue("INSERT INTO access.membership(unit_id,account_id,foundation_id,read_only) VALUES ($1,$2,$3,false)", unit, tenancy.LocalSubject, foundation)
	setup.Queue("INSERT INTO access.membership_role(unit_id,account_id,role) VALUES ($1,$2,'treasurer')", unit, tenancy.LocalSubject)
	setup.Queue("INSERT INTO flag.feature_flags (key,unit_id,enabled) VALUES ('finance.cash_custody',$1,true),('finance.day_close',$1,true)", unit)
	if err := d.Owner.SendBatch(ctx, setup).Close(); err != nil {
		t.Fatal(err)
	}
	base := serve(t, []string{"DATABASE_URL=" + d.AppURL, "CLERK_SECRET_KEY=", "CORS_ORIGINS=http://127.0.0.1:4183"})
	cmd := exec.CommandContext(ctx, "pnpm", "exec", "playwright", "test", "--config=playwright.live.config.ts")
	cmd.Dir = "../../../frontend/web"
	cmd.Env = append(os.Environ(), "LIVE_API="+base, "LIVE_UNIT="+unit, "LIVE_ACCOUNT="+account)
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		t.Fatal(err)
	}
}
