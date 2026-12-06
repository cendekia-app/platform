//go:build integration

package integration

import (
	"context"
	"errors"
	"testing"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/modules/finance"
)

// TestRoleCheck proves the api refuses to serve as a role that escapes
// row-level security (the migrating owner) and accepts the application role.
func TestRoleCheck(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	d := pg.NewDatabase(t)
	migrate(t, d.OwnerURL, finance.Module)
	if err := db.CheckRole(ctx, d.OwnerURL); !errors.Is(err, db.ErrUnsafeRole) {
		t.Errorf("owner: %v, want ErrUnsafeRole", err)
	}
	if err := db.CheckRole(ctx, d.AppURL); err != nil {
		t.Errorf("application role: %v, want nil", err)
	}
}
