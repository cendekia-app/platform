package postgres

import (
	"context"
	"errors"

	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/modules/access"
	"github.com/cendekia-app/platform/apps/backend/modules/auth"
	"github.com/cendekia-app/platform/apps/backend/modules/entitlement"
)

// Authority reads the current account, role and licence for deferred work.
// Resolve these before holding the job transaction, even on a one-connection pool.
type Authority struct {
	Accounts auth.Service
	Access   access.Service
	Core     entitlement.Service
}

func (a Authority) active(ctx context.Context) bool {
	scope, ok := tenancy.From(ctx)
	id, signed := auth.Subject(ctx)
	if !ok || !signed || scope.Subject != id.String() || a.Accounts == nil {
		return false
	}
	account, err := a.Accounts.Account(ctx, id)
	return err == nil && account.ID == id && account.Status == auth.StatusActive
}

func (a Authority) denial(ctx context.Context, kind string) string {
	scope, _ := tenancy.From(ctx)
	if !scope.Write || !a.active(ctx) || a.Access == nil || a.Core == nil {
		return "forbidden"
	}
	perm := "importer.import.create"
	if kind == "import_commit" {
		perm = "importer.import.commit"
	} else if kind != "import_validate" {
		return "forbidden"
	}
	if a.Access.Can(ctx, perm, access.Target{}) != nil {
		return "forbidden"
	}
	if err := a.Core.Check(ctx, "core", true); err != nil {
		if errors.Is(err, entitlement.ErrModuleReadOnly) {
			return "module-read-only"
		}
		return "module-not-active"
	}
	return ""
}
