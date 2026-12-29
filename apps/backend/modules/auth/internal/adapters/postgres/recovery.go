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
	"github.com/cendekia-app/platform/apps/backend/modules/access"
	"github.com/cendekia-app/platform/apps/backend/modules/auth/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/auth/internal/domain"
)

// mayMove answers whether actor may move the sign-in of account to another address: an active account that may grant
// everything account can do. Nobody grants a link to a child, which the guardian proves with the desk PIN (0036), so an
// account that holds one is refused.
func (r Invitations) mayMove(ctx context.Context, actor, account value.ID) error {
	accounts := Accounts{Pool: r.Pool}
	if _, err := accounts.Identity(ctx, actor); errors.Is(err, pgx.ErrNoRows) {
		return access.ErrRoleNotGrantable
	} else if err != nil {
		return err
	}
	if err := r.Roles.CanMoveSignIn(ctx, actor, account); err != nil {
		return err
	}
	links, err := accounts.FamilyLinks(ctx, account)
	if err != nil {
		return err
	}
	if len(links) > 0 {
		return access.ErrRoleNotGrantable
	}
	return nil
}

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
	if err := r.target(ctx, id, true); err != nil {
		return a.Account, nil, false, err
	}
	s, _ := tenancy.From(ctx)
	actor, err := value.ParseID(s.Subject)
	if err != nil {
		return a.Account, nil, false, tenancy.ErrForbidden
	}
	var pre preparedReset
	if email != nil {
		if err = r.mayMove(ctx, actor, id); err != nil {
			return a.Account, nil, false, err
		}
		pre, err = r.prepareReset(ctx, id, actor, s.Unit, key, *email)
		if err != nil {
			return a.Account, nil, false, err
		}
	}
	retryID := value.NewID()
	a, link, replay, err := r.saveReset(ctx, id, actor, key, email, pre, &retryID)
	if (err != nil || replay) && pre.ticket.ID != "" && (link == nil || !replay || link.ProviderID != pre.ticket.ID) {
		if e := r.Identity.RevokeInvitation(context.WithoutCancel(ctx), pre.ticket.ID); e != nil {
			err = errors.Join(err, application.ErrIdentityUnavailable)
		}
	}
	if err == nil {
		err = r.retry(ctx, retryID)
	}
	return a.Account, link, replay, err
}

func (r Invitations) saveReset(ctx context.Context, id, actor value.ID, key string, email *string, pre preparedReset, retryID *value.ID) (linked, *domain.Invitation, bool, error) {
	var a linked
	var link *domain.Invitation
	var replay bool
	err := r.scoped(ctx, func(tx pgx.Tx) error {
		var err error
		a, err = readAccount(ctx, tx, id, true)
		if err != nil {
			return err
		}
		link, replay, err = resetReplay(ctx, tx, actor, id, key, email, retryID)
		if err != nil || replay {
			return err
		}
		if a.Status != "active" {
			return application.ErrInactive
		}
		if err := queue(ctx, tx, *retryID, "reset", a.user); err != nil {
			return err
		}
		var invitationID *value.ID
		if email != nil {
			if a.Version != pre.account.Version || a.user != pre.account.user {
				return application.ErrIdentityUnavailable
			}
			link = &pre.link
			_, err = r.insert(ctx, tx, "reset:"+key, link, func() (application.ClerkInvitation, error) { return pre.ticket, nil })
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
	return a, link, replay, err
}

func (r Invitations) relink(ctx context.Context, tx pgx.Tx, i domain.Invitation, key, user string, f value.ID) (application.Account, error) {
	a, err := readAccount(ctx, tx, *i.AccountID, true)
	if err != nil {
		return a.Account, err
	}
	if a.Status != "active" || *a.StaffID != i.StaffID || *a.FoundationID != f || a.user == user {
		return a.Account, application.ErrInactive
	}
	// Roles may have changed on either side since the link was sent.
	if err := r.mayMove(ctx, i.InvitedBy, a.ID); err != nil {
		if errors.Is(err, access.ErrRoleNotGrantable) {
			err = access.ErrInvitationInvalid
		}
		return a.Account, err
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
	for _, role := range []string{"operator", "treasurer", "teller", "homeroom_teacher", "teacher", "principal"} {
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

type preparedReset struct {
	account linked
	link    domain.Invitation
	ticket  application.ClerkInvitation
}

func (r Invitations) prepareReset(ctx context.Context, id, actor, unit value.ID, key, email string) (preparedReset, error) {
	var pre preparedReset
	addr, err := mail.ParseAddress(email)
	if len(email) > 254 || err != nil || addr.Address != email {
		return pre, application.ErrResetEmail
	}
	var replay bool
	err = r.scoped(ctx, func(tx pgx.Tx) error {
		var retryID value.ID
		_, replay, err = resetReplay(ctx, tx, actor, id, key, &email, &retryID)
		if err != nil || replay {
			return err
		}
		pre.account, err = readAccount(ctx, tx, id, false)
		if err != nil {
			return err
		}
		if pre.account.Status != "active" {
			return application.ErrInactive
		}
		return checkPreviousAddress(ctx, tx, id, email)
	})
	if err != nil || replay {
		return pre, err
	}
	current, err := r.Identity.PrimaryVerifiedEmail(ctx, pre.account.user)
	if err != nil {
		return pre, application.ErrIdentityUnavailable
	}
	if strings.EqualFold(current, email) {
		return pre, application.ErrResetEmail
	}
	roles, err := r.staffRoles(ctx, *pre.account.StaffID)
	if err != nil {
		return pre, err
	}
	i, token := domain.NewInvitation(r.Clock.Now(), unit, *pre.account.StaffID, actor, email, roles)
	i.AccountID, i.Purpose, i.PreviousEmail = &id, "relink", current
	pre.link = i
	pre.ticket, err = r.ticket(ctx, email, token)
	return pre, err
}

func checkPreviousAddress(ctx context.Context, tx pgx.Tx, id value.ID, email string) error {
	var previous string
	err := tx.QueryRow(ctx, `SELECT email FROM invitation WHERE account_id=$1 AND status='accepted' ORDER BY accepted_at DESC,id DESC LIMIT 1`, id).Scan(&previous)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return fmt.Errorf("read accepted address: %w", err)
	}
	if strings.EqualFold(previous, email) {
		return application.ErrResetEmail
	}
	return nil
}
