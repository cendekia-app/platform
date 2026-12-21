// Package postgres stores accounts and invitations under forced row-level security.
package postgres

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/modules/access"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/auth/internal/application"
)

// Accounts reads accounts through the module pool.
type Accounts struct{ Pool *pgxpool.Pool }

// ByClerkUser runs before tenant selection. The setting lasts only for
// the implicit transaction of this batch.
func (r Accounts) ByClerkUser(ctx context.Context, user string) (*application.Account, error) {
	var a application.Account
	b := &pgx.Batch{}
	b.Queue("SELECT set_config('auth.clerk_user', $1, true)", user)
	b.Queue(`SELECT id, kind, status, staff_id, foundation_id, created_at, version
 FROM account WHERE clerk_user_id = auth.current_clerk_user()`).QueryRow(func(row pgx.Row) error {
		return row.Scan(&a.ID, &a.Kind, &a.Status, &a.StaffID, &a.FoundationID, &a.CreatedAt, &a.Version)
	})
	err := r.Pool.SendBatch(ctx, b).Close()
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read session account: %w", err)
	}
	return &a, nil
}

// Visible applies the caller and active membership allowlist in the same
// implicit transaction. Requested IDs only narrow what RLS permits.
func (r Accounts) Visible(ctx context.Context, self value.ID, allowed, ids []value.ID, staff *value.ID) ([]application.Account, error) {
	scope := make([]string, len(allowed))
	for i, id := range allowed {
		scope[i] = id.String()
	}
	b := &pgx.Batch{}
	b.Queue("SELECT set_config('app.subject',$1,true),set_config('auth.account_ids',$2,true)", self.String(), strings.Join(scope, ","))
	var out []application.Account
	b.Queue(`SELECT id,kind,status,staff_id,foundation_id FROM account
 WHERE id=ANY($1::uuid[]) OR staff_id=$2::uuid ORDER BY id`, ids, staff).Query(func(rows pgx.Rows) error {
		var err error
		out, err = pgx.CollectRows(rows, func(row pgx.CollectableRow) (application.Account, error) {
			var a application.Account
			err := row.Scan(&a.ID, &a.Kind, &a.Status, &a.StaffID, &a.FoundationID)
			if err != nil {
				return a, fmt.Errorf("scan account: %w", err)
			}
			return a, nil
		})
		if err != nil {
			return fmt.Errorf("collect accounts: %w", err)
		}
		return nil
	})
	if err := r.Pool.SendBatch(ctx, b).Close(); err != nil {
		return nil, fmt.Errorf("read scoped accounts: %w", err)
	}
	return out, nil
}

// AccountForAccess is bound to the transaction that validates the target membership.
func (Accounts) AccountForAccess(ctx context.Context, tx pgx.Tx, id value.ID) (access.Account, error) {
	var a access.Account
	var previous string
	if err := tx.QueryRow(ctx, "SELECT coalesce(current_setting('auth.account_ids',true),'')").Scan(&previous); err != nil {
		return a, fmt.Errorf("read account scope: %w", err)
	}
	if _, err := tx.Exec(ctx, "SELECT set_config('auth.account_ids',$1,true)", id.String()); err != nil {
		return a, fmt.Errorf("scope account: %w", err)
	}
	err := tx.QueryRow(ctx, "SELECT kind,status,staff_id,foundation_id FROM auth.account WHERE id=$1 AND kind<>'console' FOR SHARE", id).Scan(&a.Kind, &a.Status, &a.Staff, &a.Foundation)
	if _, resetErr := tx.Exec(ctx, "SELECT set_config('auth.account_ids',$1,true)", previous); resetErr != nil {
		return a, fmt.Errorf("restore account scope: %w", resetErr)
	}
	if err != nil {
		return a, fmt.Errorf("read membership account: %w", err)
	}
	return a, nil
}

type AccessEffects struct {
	Accounts  Accounts
	Roles     access.Service
	Directory tenancy.Directory
}

func (e AccessEffects) GrantFromInvitation(ctx context.Context, tx pgx.Tx, unit, id, inviter value.ID, roles []string) error {
	if e.Roles == nil {
		return application.ErrUnavailable
	}
	return e.Roles.GrantFromInvitation(ctx, tx, unit, id, inviter, roles)
}

func (e AccessEffects) Foundation(ctx context.Context, unit value.ID) (value.ID, error) {
	if e.Directory == nil {
		return value.ID{}, application.ErrUnavailable
	}
	rows, err := e.Directory.Bindings(tenancy.With(ctx, tenancy.Scope{Unit: unit}))
	if err != nil {
		return value.ID{}, err
	}
	if rows[unit] == (value.ID{}) {
		return value.ID{}, application.ErrUnavailable
	}
	return rows[unit], nil
}

func (e AccessEffects) HasAccount(ctx context.Context, staff value.ID) (bool, error) {
	s, ok := tenancy.From(ctx)
	if !ok || e.Roles == nil {
		return false, application.ErrUnavailable
	}
	ids, err := e.Roles.AccountsInUnits(ctx, []value.ID{s.Unit})
	if err != nil {
		return false, err
	}
	rows, err := e.Accounts.Visible(ctx, value.ID{}, ids, nil, &staff)
	return len(rows) > 0, err
}

func (r Accounts) Identity(ctx context.Context, id value.ID) (string, error) {
	var user string
	err := pgx.BeginFunc(ctx, r.Pool, func(tx pgx.Tx) error {
		if err := accountScope(ctx, tx, []value.ID{id}); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, "SELECT clerk_user_id FROM account WHERE id=$1 AND status='active'", id).Scan(&user); err != nil {
			return fmt.Errorf("read linked identity: %w", err)
		}
		return nil
	})
	if err != nil {
		return "", fmt.Errorf("lookup identity: %w", err)
	}
	return user, nil
}
