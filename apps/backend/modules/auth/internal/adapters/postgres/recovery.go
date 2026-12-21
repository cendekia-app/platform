package postgres

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/auth/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/auth/internal/domain"
)

func resetReplay(ctx context.Context, tx pgx.Tx, actor, id value.ID, key string, email *string) (*domain.Invitation, bool, error) {
	var previous value.ID
	var link *value.ID
	err := tx.QueryRow(ctx, "SELECT account_id,invitation_id FROM sign_in_reset WHERE actor=$1 AND request_key=$2", actor, key).Scan(&previous, &link)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, fmt.Errorf("check reset: %w", err)
	}
	if previous != id || (link == nil) != (email == nil) {
		return nil, false, domain.ErrKeyReused
	}
	if link == nil {
		return nil, true, nil
	}
	i, _, err := readInvitation(tx.QueryRow(ctx, invitationFields+"WHERE id=$1", link))
	if err != nil {
		return nil, false, err
	}
	if !strings.EqualFold(i.Email, strings.TrimSpace(*email)) {
		return nil, false, domain.ErrKeyReused
	}
	return &i, true, nil
}

func (r Invitations) Reset(ctx context.Context, id value.ID, key string, email *string) (application.Account, *domain.Invitation, bool, error) {
	var a linked
	var link *domain.Invitation
	var replay bool
	if err := r.target(ctx, id, true); err != nil {
		return a.Account, nil, false, err
	}
	s, _ := tenancy.From(ctx)
	actor, err := value.ParseID(s.Subject)
	if err != nil {
		return a.Account, nil, false, tenancy.ErrForbidden
	}
	err = r.scoped(ctx, func(tx pgx.Tx) error {
		var err error
		a, err = readAccount(ctx, tx, id, true)
		if err != nil {
			return err
		}
		link, replay, err = resetReplay(ctx, tx, actor, id, key, email)
		if err != nil || replay {
			return err
		}
		if err := r.invalidate(ctx, a); err != nil {
			return err
		}
		var invitationID *value.ID
		if email != nil {
			roles, e := r.staffRoles(ctx, *a.StaffID)
			if e != nil {
				return e
			}
			i, token := domain.NewInvitation(r.Clock.Now(), s.Unit, *a.StaffID, actor, strings.TrimSpace(*email), roles)
			i.AccountID, i.Purpose = &id, "relink"
			link = &i
			if _, err := r.issue(ctx, tx, "reset:"+key, link, token); err != nil {
				return err
			}
			invitationID = &i.ID
		}
		if _, err := tx.Exec(ctx, `INSERT INTO sign_in_reset(actor,request_key,account_id,invitation_id) VALUES($1,$2,$3,$4)`, actor, key, id, invitationID); err != nil {
			return fmt.Errorf("save reset: %w", err)
		}
		return r.record(ctx, tx, "account", "reset", id, a.Status, a.Status)
	})
	if err != nil && link != nil && !replay {
		err = r.compensate(ctx, *link, err)
	}
	return a.Account, link, replay, err
}

func (r Invitations) relink(ctx context.Context, tx pgx.Tx, i domain.Invitation, key, user string, f value.ID) (application.Account, error) {
	a, err := readAccount(ctx, tx, *i.AccountID, true)
	if err != nil {
		return a.Account, err
	}
	if a.Status != "active" || *a.StaffID != i.StaffID || *a.FoundationID != f || a.user == user {
		return a.Account, application.ErrInactive
	}
	ctx = tenancy.WithSubject(ctx, a.ID.String())
	ctx = tenancy.With(ctx, tenancy.Scope{Subject: a.ID.String(), Foundation: f, Unit: i.UnitID, Write: true})
	if err := db.ScopeTx(ctx, tx); err != nil {
		return a.Account, err
	}
	if err := tx.QueryRow(ctx, `UPDATE account SET clerk_user_id=auth.current_clerk_user(),version=version+1,updated_at=$2 WHERE id=$1 RETURNING version`, a.ID, r.Clock.Now()).Scan(&a.Version); err != nil {
		return a.Account, fmt.Errorf("link identity: %w", err)
	}
	if err := r.finish(ctx, tx, i, a.Account, key); err != nil {
		return a.Account, err
	}
	if err := r.record(ctx, tx, "account", "relink", a.ID, a.Status, a.Status); err != nil {
		return a.Account, err
	}
	if err := r.Identity.BanUser(ctx, a.user); err != nil {
		return a.Account, application.ErrIdentityUnavailable
	}
	return a.Account, nil
}

func (r Invitations) staffRoles(ctx context.Context, staff value.ID) ([]string, error) {
	var roles []string
	for _, role := range []string{"operator", "treasurer", "teller", "homeroom_teacher", "principal"} {
		ids, err := r.Roles.MembersWithRole(ctx, role)
		if err != nil {
			return nil, err
		}
		if slices.Contains(ids, staff) {
			roles = append(roles, role)
		}
	}
	if len(roles) == 0 {
		return nil, application.ErrMissing
	}
	return roles, nil
}

func (r Invitations) invalidate(ctx context.Context, a linked) error {
	if a.Status != "active" {
		return application.ErrInactive
	}
	if err := r.Identity.RevokeSessions(ctx, a.user); err != nil {
		return application.ErrIdentityUnavailable
	}
	if err := r.Identity.DisableMFA(ctx, a.user); err != nil {
		return application.ErrIdentityUnavailable
	}
	return nil
}
