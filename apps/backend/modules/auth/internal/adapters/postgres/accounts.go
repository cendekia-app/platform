// Package postgres stores accounts and invitations under forced row-level security.
package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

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
