package postgres

import (
	"context"
	"errors"
	"fmt"
	"net/mail"
	"slices"
	"strings"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/auth/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/auth/internal/domain"
)

func resetReplay(ctx context.Context, tx pgx.Tx, actor, id value.ID, key string, email *string, retryID *value.ID) (*domain.Invitation, bool, error) {
	var previous value.ID
	var link *value.ID
	err := tx.QueryRow(ctx, "SELECT account_id,invitation_id,retry_id FROM sign_in_reset WHERE actor=$1 AND request_key=$2", actor, key).Scan(&previous, &link, retryID)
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
	if !strings.EqualFold(i.Email, *email) {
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
	retryID := value.NewID()
	err = r.scoped(ctx, func(tx pgx.Tx) error {
		var err error
		a, err = readAccount(ctx, tx, id, true)
		if err != nil {
			return err
		}
		link, replay, err = resetReplay(ctx, tx, actor, id, key, email, &retryID)
		if err != nil || replay {
			return err
		}
		if a.Status != "active" {
			return application.ErrInactive
		}
		if err := queue(ctx, tx, retryID, "reset", a.user); err != nil {
			return err
		}
		var invitationID *value.ID
		if email != nil {
			link, err = r.resetInvitation(ctx, tx, a, actor, s.Unit, key, *email)
			if err != nil {
				return err
			}
			invitationID = &link.ID
		}
		if _, err := tx.Exec(ctx, `INSERT INTO sign_in_reset(actor,request_key,account_id,invitation_id,retry_id) VALUES($1,$2,$3,$4,$5)`, actor, key, id, invitationID, retryID); err != nil {
			return fmt.Errorf("save reset: %w", err)
		}
		return r.record(ctx, tx, "account", "reset", id, a.Status, a.Status)
	})
	if err != nil && link != nil && !replay {
		err = r.compensate(ctx, *link, err)
	}
	if err == nil {
		err = r.retry(ctx, retryID)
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
	return a.Account, queue(ctx, tx, i.ID, "retire", a.user)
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

func (r Invitations) resetInvitation(ctx context.Context, tx pgx.Tx, a linked, actor, unit value.ID, key, email string) (*domain.Invitation, error) {
	if len(email) > 254 {
		return nil, application.ErrResetEmail
	}
	addr, err := mail.ParseAddress(email)
	if err != nil || addr.Address != email {
		return nil, application.ErrResetEmail
	}
	// Reject reuse of the last accepted address before contacting the provider.
	// A different unit or a later provider change can leave this unit without
	// the current address, so also check the verified primary before issuing.
	var previous string
	err = tx.QueryRow(ctx, `SELECT email FROM invitation WHERE account_id=$1 AND status='accepted' ORDER BY accepted_at DESC,id DESC LIMIT 1`, a.ID).Scan(&previous)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return nil, fmt.Errorf("read accepted address: %w", err)
	}
	if strings.EqualFold(previous, email) {
		return nil, application.ErrResetEmail
	}
	current, err := r.Identity.PrimaryVerifiedEmail(ctx, a.user)
	if err != nil {
		return nil, application.ErrIdentityUnavailable
	}
	if strings.EqualFold(current, email) {
		return nil, application.ErrResetEmail
	}
	roles, err := r.staffRoles(ctx, *a.StaffID)
	if err != nil {
		return nil, err
	}
	i, token := domain.NewInvitation(r.Clock.Now(), unit, *a.StaffID, actor, email, roles)
	i.AccountID, i.Purpose = &a.ID, "relink"
	_, err = r.issue(ctx, tx, "reset:"+key, &i, token)
	return &i, err
}
