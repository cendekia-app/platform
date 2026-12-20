// Package postgres stores accounts and invitations under forced row-level security.
package postgres

import (
	"context"
	"errors"
	"fmt"
	"strings"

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
