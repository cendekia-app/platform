package app

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

var (
	ErrModuleNotActive = errors.New("entitlement: module not active")
	ErrModuleReadOnly  = errors.New("entitlement: module read-only")
)

type EntitlementGuard interface {
	Check(context.Context, string, bool) error
}

// EntitlementKeys maps checked manifests to the keys sold to a unit.
func EntitlementKeys(ms []Manifest) map[string]string {
	keys := make(map[string]string)
	for _, m := range ms {
		switch m.Kind {
		case Daily, Pack:
			keys[m.Name] = m.Name
		case Foundation:
			keys[m.Name] = "core"
		case Platform:
		}
	}
	return keys
}

func entitled(api huma.API, g EntitlementGuard, key string, unit bool, log *slog.Logger) func(huma.Context, func(huma.Context)) {
	return func(ctx huma.Context, next func(huma.Context)) {
		if !unit && ctx.Operation().Extensions["x-scope"] != "foundation" {
			next(ctx)
			return
		}
		var err error
		if unit {
			// Creating a delivery copy is a read for a lapsed entitlement. The route still requires a writable unit and export permission.
			op := ctx.Operation()
			export := op.OperationID == "createReportExport" && op.Metadata["permission"] == "finance.report.export"
			export = export || (op.OperationID == "createExport" && op.Metadata["permission"] == "importer.export.create" && key == "core")
			err = g.Check(tenancy.UnitOnly(ctx.Context()), key, !export && writesData(ctx.Method(), op))
		} else {
			var narrowed tenancy.Scope
			narrowed, err = filterUnits(ctx.Context(), g, key)
			if err == nil {
				ctx = huma.WithContext(ctx, tenancy.With(ctx.Context(), narrowed))
			}
		}
		switch {
		case err == nil:
			next(ctx)
		case errors.Is(err, ErrModuleNotActive):
			_ = huma.WriteErr(api, ctx, 403, "", &ProblemDetails{Status: 403, Title: "Modul ini belum aktif untuk unit Anda", Type: "https://cendekia.app/problems/module-not-active"})
		case errors.Is(err, ErrModuleReadOnly):
			_ = huma.WriteErr(api, ctx, 403, "", &ProblemDetails{Status: 403, Title: "Masa aktif modul ini sudah berakhir; data hanya bisa dilihat", Type: "https://cendekia.app/problems/module-read-only"})
		default:
			log.ErrorContext(ctx.Context(), "entitlement check failed", "error_type", fmt.Sprintf("%T", err))
			_ = huma.WriteErr(api, ctx, 503, "Layanan sedang sibuk, coba lagi sebentar")
		}
	}
}

// Preserve the resolver's cached slice. Only the handler sees a filtered copy.
func filterUnits(ctx context.Context, g EntitlementGuard, key string) (tenancy.Scope, error) {
	s, ok := tenancy.From(ctx)
	if !ok {
		return tenancy.Scope{}, tenancy.ErrForbidden
	}
	allowed := make([]value.ID, 0, len(s.Units))
	for _, id := range s.Units {
		one := s
		one.Unit, one.Units = id, nil
		err := g.Check(tenancy.With(ctx, one), key, false)
		if errors.Is(err, ErrModuleNotActive) {
			continue
		}
		if err != nil {
			return tenancy.Scope{}, err
		}
		allowed = append(allowed, id)
	}
	s.Units = allowed
	return s, nil
}

func requireEntitlementScope(op *huma.Operation) {
	if hasFlag(op, Public) {
		return
	}
	switch op.Extensions["x-scope"] {
	case "account", "console", "foundation":
	default:
		panic(op.OperationID + ": checked operation needs an explicit scope")
	}
}
