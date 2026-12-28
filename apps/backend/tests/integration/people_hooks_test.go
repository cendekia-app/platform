//go:build integration

package integration

import (
	"context"
	"errors"
	"log/slog"
	"testing"
	"time"

	"go.uber.org/fx"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/event"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/notify"
	"github.com/cendekia-app/platform/apps/backend/modules/people"
)

func TestPeopleActiveStudentsInFoundation(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	d := pg.NewDatabase(t)
	migrate(t, d.OwnerURL, people.Module)

	f, otherF := value.NewID(), value.NewID()
	u1, u2, uOther := value.NewID(), value.NewID(), value.NewID()
	if _, err := d.Owner.Exec(ctx, `
		INSERT INTO people.active_student_total (unit_id, foundation_id, active)
		VALUES ($1, $4, 300), ($2, $4, 125), ($3, $5, 999)`,
		u1, u2, uOther, f, otherF); err != nil {
		t.Fatal(err)
	}

	var svc people.Service
	a := fx.New(fx.NopLogger, app.Kernel(ctx, testConfig(d.AppURL), slog.New(slog.DiscardHandler)), people.Module, fx.Populate(&svc))
	if err := a.Start(ctx); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _, a = a.Stop(context.WithoutCancel(ctx)), nil })

	scope := tenancy.With(ctx, tenancy.Scope{Unit: u1, Foundation: f, Write: false})
	got, err := svc.ActiveStudentsInFoundation(scope, f)
	if err != nil || got != 425 {
		t.Fatalf("ActiveStudentsInFoundation = %d, %v; want 425", got, err)
	}
	if _, err := svc.ActiveStudentsInFoundation(scope, otherF); !errors.Is(err, tenancy.ErrForbidden) {
		t.Fatalf("cross-foundation read = %v, want ErrForbidden", err)
	}
	if _, err := svc.ActiveStudentsInFoundation(ctx, f); !errors.Is(err, tenancy.ErrForbidden) {
		t.Fatalf("unscoped read = %v, want ErrForbidden", err)
	}
}

func TestPeopleEmailBouncedRelayConsumer(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	d := pg.NewDatabase(t)
	migrate(t, d.OwnerURL, notify.Module, people.Module)

	f, u, otherUnit := value.NewID(), value.NewID(), value.NewID()
	staffID, otherStaff := value.NewID(), value.NewID()
	if _, err := d.Owner.Exec(ctx, `
		INSERT INTO people.staff (id, unit_id, foundation_id, full_name, name_key, gender, email)
		VALUES ($1, $3, $5, 'Budi Synthetic', 'budi synthetic', 'male', 'budi@example.test'),
		       ($2, $4, $5, 'Sari Synthetic', 'sari synthetic', 'female', 'sari@example.test')`,
		staffID, otherStaff, u, otherUnit, f); err != nil {
		t.Fatal(err)
	}
	if _, err := d.Owner.Exec(ctx, `
		INSERT INTO people.staff_assignment (id, unit_id, foundation_id, staff_id, position, starts_on)
		VALUES ($1, $3, $5, $4, 'teacher', '2026-07-01'),
		       ($2, $6, $5, $7, 'teacher', '2026-07-01')`,
		value.NewID(), value.NewID(), u, staffID, f, otherUnit, otherStaff); err != nil {
		t.Fatal(err)
	}

	var bus event.Bus
	a := fx.New(fx.NopLogger, app.Kernel(ctx, testConfig(d.AppURL), slog.New(slog.DiscardHandler)), people.Module, fx.Populate(&bus))
	if err := a.Start(ctx); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _, a = a.Stop(context.WithoutCancel(ctx)), nil })

	now := time.Date(2027, 1, 10, 3, 0, 0, 0, time.UTC)
	ev, err := event.New(notify.EmailBounced, u, now, notify.EmailBouncedV1{
		UnitID: u, StaffID: staffID, Kind: "hard_bounce", OccurredAt: now,
	})
	if err != nil {
		t.Fatal(err)
	}
	// Poison event: wrong unit or invalid kind must be rejected with Poison.
	badEv, err := event.New(notify.EmailBounced, u, now, notify.EmailBouncedV1{
		UnitID: otherUnit, StaffID: staffID, Kind: "hard_bounce", OccurredAt: now,
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := bus.Dispatch(tenancy.With(ctx, tenancy.Scope{Subject: event.RelaySubject, Unit: u, Write: true}), badEv); !event.IsPoison(err) {
		t.Fatalf("mismatched unit event = %v, want poison", err)
	}

	// Publish to notify.outbox and drain via real event.Relay (no scope.Foundation!).
	if _, err := d.Owner.Exec(ctx, `
		INSERT INTO notify.outbox (id, name, unit_id, occurred_at, payload)
		VALUES ($1, $2, $3, $4, $5)`, ev.ID, ev.Name, ev.UnitID, ev.OccurredAt, ev.Payload); err != nil {
		t.Fatal(err)
	}
	relayPool, err := db.OpenPool(ctx, d.WorkerURL, "public", 2)
	if err != nil {
		t.Fatal(err)
	}
	defer relayPool.Close()
	relay := &event.Relay{Pool: relayPool, Schemas: []string{notify.Name}, Bus: bus, Log: slog.New(slog.DiscardHandler)}
	if n, err := relay.RunOnce(ctx); err != nil || n != 1 {
		t.Fatalf("relay RunOnce = %d, %v; want 1", n, err)
	}

	// Redelivering the exact same event must be a no-op via people.inbox.
	later := now.Add(time.Hour)
	replayScope := tenancy.With(ctx, tenancy.Scope{Subject: event.RelaySubject, Unit: u, Write: true})
	ev.OccurredAt = later
	if err := bus.Dispatch(replayScope, ev); err != nil {
		t.Fatalf("idempotent redelivery failed: %v", err)
	}

	var kind *string
	var bouncedAt *time.Time
	if err := d.Owner.QueryRow(ctx, `SELECT email_bounce_kind, email_bounced_at FROM people.staff WHERE id = $1`, staffID).Scan(&kind, &bouncedAt); err != nil {
		t.Fatal(err)
	}
	if kind == nil || *kind != "hard_bounce" || bouncedAt == nil || !bouncedAt.Equal(now) {
		t.Fatalf("staff bounce flag = kind:%v at:%v; want hard_bounce at %v", kind, bouncedAt, now)
	}

	// Cross-unit bounce event targeting otherUnit's staff from unit u must not flag otherStaff.
	crossEv, err := event.New(notify.EmailBounced, u, now, notify.EmailBouncedV1{
		UnitID: u, StaffID: otherStaff, Kind: "complaint", OccurredAt: now,
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := bus.Dispatch(replayScope, crossEv); err != nil {
		t.Fatalf("cross-unit event returned error: %v", err)
	}
	var otherKind *string
	if err := d.Owner.QueryRow(ctx, `SELECT email_bounce_kind FROM people.staff WHERE id = $1`, otherStaff).Scan(&otherKind); err != nil {
		t.Fatal(err)
	}
	if otherKind != nil {
		t.Fatalf("unit u event flagged unit otherUnit staff: %v", *otherKind)
	}
	var inboxCount int
	if err := d.Owner.QueryRow(ctx, `SELECT count(*) FROM people.inbox WHERE event_id = $1`, ev.ID).Scan(&inboxCount); err != nil || inboxCount != 1 {
		t.Fatalf("inbox rows = %d, %v; want 1", inboxCount, err)
	}
}
