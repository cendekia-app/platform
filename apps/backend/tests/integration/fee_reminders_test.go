//go:build integration

package integration

import (
	"context"
	"log/slog"
	"slices"
	"testing"

	"go.uber.org/fx"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/event"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules"
	"github.com/cendekia-app/platform/apps/backend/modules/access"
	"github.com/cendekia-app/platform/apps/backend/modules/finance"
	"github.com/cendekia-app/platform/apps/backend/modules/org"
)

// The real access service names the treasurers to the system, which knows only the unit it sweeps (0019 FR-017).
func TestFeeRemindersFindTheTreasurers(t *testing.T) {
	t.Parallel()
	d := pg.NewDatabase(t)
	pg.Migrate(t, d.OwnerURL, modules.All)
	foundation, institution, unit := value.NewID(), value.NewID(), value.NewID()
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := d.Owner.Exec(t.Context(), sql, args...); err != nil {
			t.Fatal(err)
		}
	}
	exec("INSERT INTO org.foundation(id,name) VALUES($1,'Yayasan Uji')", foundation)
	exec("INSERT INTO org.institution(id,name,foundation_id) VALUES($1,'Lembaga Uji',$2)", institution, foundation)
	exec("INSERT INTO org.unit(id,name,institution_id,level) VALUES($1,'SD Uji',$2,'sd')", unit, institution)
	treasurer := value.NewID()
	former := value.NewID() // Their work ended and nobody closed the account.
	for staff, role := range map[value.ID]string{treasurer: "treasurer", value.NewID(): "teller", former: "treasurer"} {
		account := value.NewID()
		exec("INSERT INTO people.staff(id,unit_id,foundation_id,full_name,name_key,gender) VALUES($1,$2,$3,'Pegawai Uji','pegawai uji','female')", staff, unit, foundation)
		if staff != former {
			exec("INSERT INTO people.staff_assignment(id,unit_id,foundation_id,staff_id,position,starts_on) VALUES($1,$2,$3,$4,'treasurer','2020-07-01')", value.NewID(), unit, foundation, staff)
		}
		exec("INSERT INTO auth.account(id,clerk_user_id,kind,staff_id,foundation_id) VALUES($1,$2,'staff',$3,$4)", account, account.String(), staff, foundation)
		exec("INSERT INTO access.membership(unit_id,account_id,foundation_id) VALUES($1,$2,$3)", unit, account, foundation)
		exec("INSERT INTO access.membership_role(unit_id,account_id,role) VALUES($1,$2,$3)", unit, account, role)
	}
	cfg := testConfig(d.WorkerURL)
	var staff access.Service
	var units org.Service
	worker := fx.New(fx.NopLogger, app.Kernel(t.Context(), cfg, slog.New(slog.DiscardHandler)), modules.All, fx.Populate(&staff, &units))
	if err := worker.Start(t.Context()); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = worker.Stop(context.Background()) })
	system := tenancy.With(tenancy.WithActor(t.Context(), tenancy.Actor{Kind: tenancy.ActorSystem, Subject: event.RelaySubject}), tenancy.Scope{Subject: event.RelaySubject, Unit: unit, Write: true})
	got, err := finance.ReminderReaders(system, staff, units)
	if err != nil || !slices.Equal(got, []value.ID{treasurer}) {
		t.Fatalf("got %v, want %v: %v", got, treasurer, err)
	}
}
