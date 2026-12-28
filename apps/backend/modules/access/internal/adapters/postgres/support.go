package postgres

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/event"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/access/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/access/internal/domain"
)

func (r *Administration) grants(ctx context.Context, tx pgx.Tx) ([]domain.SupportGrant, error) {
	rows, err := tx.Query(ctx, `SELECT id,kind,access,reason,starts_at,expires_at,granted_by,
 CASE WHEN revoked_at IS NOT NULL THEN 'revoked' WHEN expires_at<=$1 THEN 'expired' ELSE 'active' END,revoked_at
 FROM access.support_grant ORDER BY starts_at DESC,id`, r.Clock.Now())
	if err != nil {
		return nil, fmt.Errorf("list support: %w", err)
	}
	grants, err := pgx.CollectRows(rows, pgx.RowToStructByPos[domain.SupportGrant])
	if err != nil {
		return nil, fmt.Errorf("read support: %w", err)
	}
	return grants, nil
}

func (r *Administration) Grants(ctx context.Context) ([]domain.SupportGrant, error) {
	var out []domain.SupportGrant
	err := r.transaction(ctx, false, func(tx pgx.Tx) error {
		var err error
		out, err = r.grants(ctx, tx)
		return err
	})
	return out, err
}

// Consume expiry once under the same unit lock as grant, use and revoke.
func (r *Administration) expire(ctx context.Context, tx pgx.Tx) error {
	rows, err := tx.Query(ctx, `UPDATE access.support_grant SET expiry_recorded=true
 WHERE NOT expiry_recorded AND revoked_at IS NULL AND expires_at<=$1 RETURNING id`, r.Clock.Now())
	if err != nil {
		return fmt.Errorf("expire support grants: %w", err)
	}
	ids, err := pgx.CollectRows(rows, pgx.RowTo[value.ID])
	if err != nil {
		return fmt.Errorf("read expired grants: %w", err)
	}
	ctx = tenancy.WithActor(ctx, tenancy.Actor{Kind: tenancy.ActorSystem, Subject: "access"})
	for _, id := range ids {
		if err := r.record(ctx, tx, "access.support_grant.expire", id, nil, nil); err != nil {
			return err
		}
	}
	return nil
}

func (r *Administration) CreateGrant(ctx context.Context, unit value.ID, g application.Grant) (domain.SupportGrant, bool, error) {
	var out domain.SupportGrant
	var replay bool
	subject, _ := tenancy.SubjectFrom(ctx)
	actor, err := value.ParseID(subject)
	if err != nil {
		return out, false, application.Denied
	}
	g.Reason = strings.TrimSpace(g.Reason)
	if utf8.RuneCountInString(g.Reason) < 5 {
		return out, false, application.InvalidReason
	}
	action := "access.support_grant.create"
	if g.Kind == "onboarding" {
		ctx, err = r.onboardingScope(ctx, subject, unit)
		if err != nil {
			return out, false, err
		}
		action = "access.onboarding_grant.create"
	}
	err = r.transaction(ctx, true, func(tx pgx.Tx) error {
		if g.Kind == "support" {
			if _, _, err := r.actor(ctx, tx, true); err != nil {
				return err
			}
		}
		return createOnce(ctx, tx, actor, action, g.Key, g, &out, &replay, func() error {
			if g.Kind == "onboarding" {
				staffed, err := r.staffed(ctx, tx)
				if err != nil {
					return err
				}
				if staffed {
					return application.Staffed
				}
			}
			if err := r.expire(ctx, tx); err != nil {
				return err
			}
			var active bool
			if err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT FROM access.support_grant WHERE revoked_at IS NULL AND expires_at>$1)`, r.Clock.Now()).Scan(&active); err != nil {
				return fmt.Errorf("check support: %w", err)
			}
			if active {
				return application.Overlap
			}
			now := r.Clock.Now()
			out = domain.SupportGrant{ID: value.NewID(), Kind: g.Kind, Access: g.Access, Reason: g.Reason, StartsAt: now, ExpiresAt: now.Add(g.Duration), GrantedBy: actor, Status: "active"}
			if _, err := tx.Exec(ctx, `INSERT INTO access.support_grant(id,kind,access,reason,starts_at,expires_at,granted_by)
 VALUES($1,$2,$3,$4,$5,$6,$7)`, out.ID, g.Kind, g.Access, g.Reason, now, out.ExpiresAt, actor); err != nil {
				return fmt.Errorf("create grant: %w", err)
			}
			if err := announceGrant(ctx, tx, out); err != nil {
				return err
			}
			return r.record(ctx, tx, action, out.ID, nil, nil)
		})
	})
	return out, replay, err
}

// Onboarding reports on one unit without opening any of its records to the console.
func (r *Administration) Onboarding(ctx context.Context, unit value.ID) (domain.Onboarding, error) {
	out := domain.Onboarding{State: "none"}
	subject, _ := tenancy.SubjectFrom(ctx)
	ctx, err := r.onboardingScope(ctx, subject, unit)
	if err != nil {
		return out, err
	}
	err = r.transaction(ctx, false, func(tx pgx.Tx) error {
		staffed, err := r.staffed(ctx, tx)
		if err != nil {
			return err
		}
		if staffed {
			out.State = "staffed"
			return nil
		}
		var until time.Time
		err = tx.QueryRow(ctx, `SELECT expires_at FROM access.support_grant
WHERE kind = 'onboarding' AND revoked_at IS NULL AND expires_at > $1 LIMIT 1`, r.Clock.Now()).Scan(&until)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return fmt.Errorf("read onboarding: %w", err)
		}
		out = domain.Onboarding{State: "open", ExpiresAt: &until}
		return nil
	})
	return out, err
}

// announceGrant tells other modules that support access began.
func announceGrant(ctx context.Context, tx pgx.Tx, g domain.SupportGrant) error {
	scope, _ := tenancy.From(ctx)
	created, err := event.New(domain.SupportGrantCreated, scope.Unit, g.StartsAt, domain.SupportGrantCreatedV1{
		SchemaVersion: 1, UnitID: scope.Unit, GrantID: g.ID, Kind: g.Kind, Access: g.Access, StartsAt: g.StartsAt, ExpiresAt: g.ExpiresAt,
	})
	if err != nil {
		return err
	}
	return event.Publish(ctx, tx, "access", created)
}

func (r *Administration) staffed(ctx context.Context, tx pgx.Tx) (bool, error) {
	var found bool
	err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT FROM access.membership m JOIN access.membership_role r USING(unit_id,subject)
 WHERE m.status='active' AND (m.ends_on IS NULL OR m.ends_on>$1) AND r.role IN ('operator','principal'))`, value.Today(r.Clock)).Scan(&found)
	if err != nil {
		return false, fmt.Errorf("check staffing: %w", err)
	}
	return found, nil
}

func (r *Administration) RevokeGrant(ctx context.Context, id value.ID) (domain.SupportGrant, error) {
	var out domain.SupportGrant
	err := r.transaction(ctx, true, func(tx pgx.Tx) error {
		actor, _, err := r.actor(ctx, tx, false)
		if err != nil {
			return err
		}
		grants, err := r.grants(ctx, tx)
		if err != nil {
			return err
		}
		for _, g := range grants {
			if g.ID != id {
				continue
			}
			if g.Status != "active" {
				return application.Ended
			}
			now := r.Clock.Now()
			if _, err := tx.Exec(ctx, "UPDATE access.support_grant SET revoked_at=$1,revoked_by=$2 WHERE id=$3", now, actor, id); err != nil {
				return fmt.Errorf("revoke support: %w", err)
			}
			out = g
			out.Status = "revoked"
			out.RevokedAt = &now
			scope, _ := tenancy.From(ctx)
			revoked, err := event.New(domain.SupportGrantRevoked, scope.Unit, now, domain.SupportGrantRevokedV1{SchemaVersion: 1, UnitID: scope.Unit, GrantID: id, RevokedAt: now})
			if err != nil {
				return err
			}
			if err := event.Publish(ctx, tx, "access", revoked); err != nil {
				return err
			}
			return r.record(ctx, tx, "access.support_grant.revoke", id, nil, nil)
		}
		return application.Missing
	})
	return out, err
}

// CanOnboard checks the sole support exception at issue time. Acceptance
// checks it again under the same unit lock as membership changes.
func (r *Administration) CanOnboard(ctx context.Context, roles []string) error {
	subject, _ := tenancy.SubjectFrom(ctx)
	id, err := value.ParseID(subject)
	if err != nil || !tenancy.IsConsoleIdentity(ctx) {
		return application.Denied
	}
	return r.transaction(ctx, true, func(tx pgx.Tx) error { return r.onboardingInvite(ctx, tx, id, roles) })
}

func (r *Administration) onboardingInvite(ctx context.Context, tx pgx.Tx, inviter value.ID, roles []string) error {
	if len(roles) != 1 || roles[0] != "operator" {
		return application.ErrInvalidInvitation
	}
	var active bool
	err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT FROM access.support_grant WHERE kind='onboarding'
 AND unit_id=tenancy.current_unit() AND granted_by=$1 AND starts_at<=$2 AND expires_at>$2 AND revoked_at IS NULL)`, inviter, r.Clock.Now()).Scan(&active)
	if err != nil {
		return fmt.Errorf("check onboarding grant: %w", err)
	}
	if !active {
		return application.ErrInvalidInvitation
	}
	staffed, err := r.staffed(ctx, tx)
	if err != nil {
		return err
	}
	if staffed {
		return application.ErrInvalidInvitation
	}
	return nil
}

// Support never returns a scope until the audit transaction commits.
func (r *Administration) Support(ctx context.Context, subject string, unit value.ID) (tenancy.Scope, error) {
	var s tenancy.Scope
	signed, _ := tenancy.SubjectFrom(ctx)
	if _, err := value.ParseID(subject); err != nil || signed != subject || !tenancy.IsConsoleIdentity(ctx) || unit == (value.ID{}) {
		return s, tenancy.ErrForbidden
	}
	member, err := r.ConsoleMember(ctx, subject)
	if err != nil {
		return s, err
	}
	if !member {
		return s, tenancy.ErrForbidden
	}
	return r.supportScope(ctx, tenancy.Scope{Unit: unit, Subject: subject, Write: true})
}
func (r *Administration) supportScope(ctx context.Context, s tenancy.Scope) (tenancy.Scope, error) {
	ctx = tenancy.With(ctx, s)
	err := r.transaction(ctx, true, func(tx pgx.Tx) error {
		if err := r.expire(ctx, tx); err != nil {
			return err
		}
		grants, err := r.grants(ctx, tx)
		if err != nil {
			return err
		}
		for _, g := range grants {
			if g.Status != "active" || g.StartsAt.After(r.Clock.Now()) {
				continue
			}
			if g.Kind == "onboarding" {
				staffed, err := r.staffed(ctx, tx)
				if err != nil || staffed {
					return err
				}
			}
			s.Support = g.Access
			s.SupportGrantID = g.ID
			return r.record(ctx, tx, "access.support_grant.use", g.ID, nil, nil)
		}
		return nil
	})
	if err != nil {
		return tenancy.Scope{}, err
	}
	if s.Support == "" {
		return tenancy.Scope{}, tenancy.ErrForbidden
	}
	s.Write = s.Support == "write"
	return s, nil
}

func (r *Administration) onboardingScope(ctx context.Context, subject string, unit value.ID) (context.Context, error) {
	if !tenancy.IsConsoleIdentity(ctx) || r.Directory == nil || unit == (value.ID{}) {
		return ctx, application.Denied
	}
	s := tenancy.Scope{Subject: subject, Unit: unit, Write: true}
	bindings, err := r.Directory.Bindings(tenancy.With(ctx, s))
	if err != nil {
		return ctx, err
	}
	if s.Foundation = bindings[unit]; s.Foundation == (value.ID{}) {
		return ctx, application.Missing
	}
	return tenancy.With(ctx, s), nil
}
