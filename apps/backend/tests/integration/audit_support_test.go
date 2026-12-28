//go:build integration

package integration

import (
	"context"
	"log/slog"
	"testing"
	"time"

	"go.uber.org/fx"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/event"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/access"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
)

func TestAuditGrantEvidence(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	d := pg.NewDatabase(t)
	migrate(t, d.OwnerURL, audit.Module)
	var bus event.Bus
	var service audit.Service
	a := fx.New(app.Kernel(ctx, testConfig(d.AppURL), slog.New(slog.DiscardHandler)), audit.Module, fx.Populate(&bus, &service))
	if err := a.Start(ctx); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = a.Stop(context.WithoutCancel(ctx)) }()
	unit, grant := value.NewID(), value.NewID()
	now := time.Date(2027, 1, 2, 3, 0, 0, 0, time.UTC)
	created, err := event.New(access.SupportGrantCreated, unit, now, access.SupportGrantCreatedV1{SchemaVersion: 1, GrantID: grant, UnitID: unit, Access: "read", Kind: "support", StartsAt: now, ExpiresAt: now.Add(4 * time.Hour)})
	if err != nil {
		t.Fatal(err)
	}
	revoked, err := event.New(access.SupportGrantRevoked, unit, now.Add(time.Hour), access.SupportGrantRevokedV1{SchemaVersion: 1, GrantID: grant, UnitID: unit, RevokedAt: now.Add(time.Hour)})
	if err != nil {
		t.Fatal(err)
	}
	delivery := tenancy.With(ctx, tenancy.Scope{Unit: unit, Write: true, Subject: event.RelaySubject})
	for _, e := range []event.Event{revoked, created, created, revoked} {
		if err := bus.Dispatch(delivery, e); err != nil {
			t.Fatal(err)
		}
	}
	var ok bool
	if err := d.Owner.QueryRow(ctx, `SELECT access_level='read' AND starts_at=$2 AND revoked_at=$3
 AND (SELECT count(*) FROM audit.inbox)=2 FROM audit.support_interval WHERE grant_id=$1`, grant, now, now.Add(time.Hour)).Scan(&ok); err != nil || !ok {
		t.Fatal("grant replay lost evidence", err)
	}
	staff := tenancy.WithConsoleIdentity(tenancy.WithSubject(ctx, "support"))
	read := audit.Read{Operation: "getStudent", Purpose: "view", TargetType: "people.student", TargetIDs: []value.ID{value.NewID()}}
	scoped := tenancy.With(staff, tenancy.Scope{Unit: unit, Subject: "support", Support: "read", SupportGrantID: grant})
	if err := service.RecordRead(scoped, read); err != nil {
		t.Fatal(err)
	}
	if err := d.Owner.QueryRow(ctx, `SELECT purpose='support' AND support_grant_id=$1 AND actor_kind='console' FROM audit.read_entry WHERE unit_id=$2`, grant, unit).Scan(&ok); err != nil || !ok {
		t.Fatal("missing support evidence", err)
	}
	read.SupportGrantID = &grant
	if err := service.RecordRead(tenancy.With(staff, tenancy.Scope{Unit: unit}), read); err == nil {
		t.Fatal("caller supplied grant accepted")
	}
}
