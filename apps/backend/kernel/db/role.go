package db

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
)

// ErrUnsafeRole means the role the service connects with escapes row-level
// security: it is a superuser, has BYPASSRLS, or owns (directly or through a
// role it belongs to) a table, and an owner is exempt from its own policies
// unless they are forced.
var ErrUnsafeRole = errors.New("database role escapes row-level security")

// roleCheck reports what would let the current role escape row-level security.
const roleCheck = `
SELECT r.rolsuper, r.rolbypassrls,
       EXISTS (
           SELECT 1 FROM pg_class c JOIN pg_namespace n ON n.oid = c.relnamespace
           WHERE c.relkind IN ('r', 'p') AND n.nspname NOT IN ('pg_catalog', 'information_schema')
             AND pg_has_role(c.relowner, 'USAGE')
       )
FROM pg_roles r WHERE r.rolname = current_user`

// CheckRole connects to url and returns ErrUnsafeRole if its role could read
// or write another unit's rows. The api and worker run it before serving.
func CheckRole(ctx context.Context, url string) error {
	conn, err := pgx.Connect(ctx, url)
	if err != nil {
		return fmt.Errorf("check database role: %w", err)
	}
	defer func() { _ = conn.Close(context.WithoutCancel(ctx)) }()
	var super, bypass, owns bool
	if err := conn.QueryRow(ctx, roleCheck).Scan(&super, &bypass, &owns); err != nil {
		return fmt.Errorf("check database role: %w", err)
	}
	if super || bypass || owns {
		return fmt.Errorf("%w (superuser=%t, bypassrls=%t, owns tables=%t): connect as a member of cendekia_app",
			ErrUnsafeRole, super, bypass, owns)
	}
	return nil
}
