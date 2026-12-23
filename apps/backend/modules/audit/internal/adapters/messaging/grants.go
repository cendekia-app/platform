package messaging

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cendekia-app/platform/apps/backend/kernel/event"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/access"
)

// Keep support intervals for evidence. Only the access resolver grants access.
func SubscribeGrants(bus event.Bus, pool *pgxpool.Pool) error {
	for _, name := range []string{access.SupportGrantCreated, access.SupportGrantRevoked} {
		if err := bus.Subscribe(name, "audit.support_interval", func(ctx context.Context, e event.Event) error {
			scope, ok := tenancy.From(ctx)
			if !ok || scope.Unit != e.UnitID || scope.Unit == (value.ID{}) {
				return event.Poison(errors.New("invalid grant scope"))
			}
			return event.Once(ctx, pool, "audit.support_interval", e, func(ctx context.Context, tx pgx.Tx) error {
				return recordInterval(ctx, tx, e)
			})
		}); err != nil {
			return err
		}
	}
	return nil
}

func recordInterval(ctx context.Context, tx pgx.Tx, e event.Event) error {
	// Revocation may arrive first. Filling in a missing interval must never clear it.
	if e.Name == access.SupportGrantCreated {
		var g access.SupportGrantCreatedV1
		if json.Unmarshal(e.Payload, &g) != nil || g.SchemaVersion != 1 || g.UnitID != e.UnitID || g.GrantID == (value.ID{}) || !g.StartsAt.Before(g.ExpiresAt) || (g.Access != "read" && g.Access != "write") {
			return event.Poison(errors.New("invalid support interval"))
		}
		_, err := tx.Exec(ctx, `INSERT INTO support_interval(grant_id,access_level,starts_at,expires_at)
 VALUES($1,$2,$3,$4) ON CONFLICT (unit_id,grant_id) DO UPDATE SET access_level=excluded.access_level,
 starts_at=excluded.starts_at,expires_at=excluded.expires_at WHERE support_interval.starts_at IS NULL`, g.GrantID, g.Access, g.StartsAt, g.ExpiresAt)
		if err != nil {
			return fmt.Errorf("record grant: %w", err)
		}
		return nil
	}
	return recordRevoked(ctx, tx, e)
}
func recordRevoked(ctx context.Context, tx pgx.Tx, e event.Event) error {
	var g access.SupportGrantRevokedV1
	if json.Unmarshal(e.Payload, &g) != nil || g.SchemaVersion != 1 || g.UnitID != e.UnitID || g.GrantID == (value.ID{}) || g.RevokedAt.IsZero() {
		return event.Poison(errors.New("invalid support revocation"))
	}
	_, err := tx.Exec(ctx, `INSERT INTO support_interval(grant_id,revoked_at) VALUES($1,$2)
 ON CONFLICT (unit_id,grant_id) DO UPDATE SET revoked_at=least(support_interval.revoked_at,excluded.revoked_at)`, g.GrantID, g.RevokedAt)
	if err != nil {
		return fmt.Errorf("record revocation: %w", err)
	}
	return nil
}
