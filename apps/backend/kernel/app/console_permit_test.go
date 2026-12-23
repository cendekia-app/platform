package app

import (
	"context"
	"log/slog"
	"net/http"
	"testing"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/humatest"

	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
)

type grants struct{ consoleOnly, console string }

func (grants) Declared(string) bool                    { return true }
func (g grants) ConsoleOnly(p string) bool             { return p == g.consoleOnly }
func (g grants) ConsoleGrant(p string) bool            { return p == g.console || p == g.consoleOnly }
func (grants) Authorize(context.Context, string) error { return nil }

// On a console route a shared permission is open to verified console staff
// only, and only when console staff hold it, whatever the authorizer says.
func TestPermitGuardsConsoleRoutes(t *testing.T) {
	cat := grants{consoleOnly: "audit.entry.read", console: "billing.plan.read"}
	for _, tc := range []struct {
		name, permission string
		console          bool
		want             int
	}{
		{"console staff, shared permission", "billing.plan.read", true, http.StatusNoContent},
		{"school user, shared permission", "billing.plan.read", false, http.StatusForbidden},
		{"console staff, school-only permission", "finance.deposit.read", true, http.StatusForbidden},
	} {
		_, api := humatest.New(t)
		api.UseMiddleware(func(c huma.Context, next func(huma.Context)) {
			ctx := tenancy.WithSubject(c.Context(), "synthetic")
			if tc.console {
				ctx = tenancy.WithConsoleIdentity(ctx)
			}
			next(huma.WithContext(c, ctx))
		}, permit(cat, cat, slog.New(slog.DiscardHandler), false)(api))
		huma.Register(api, huma.Operation{OperationID: "x", Method: http.MethodGet, Path: "/api/v1/x/console/y", Metadata: map[string]any{"permission": tc.permission}},
			func(context.Context, *struct{}) (*struct{}, error) { return nil, nil })
		if got := api.Get("/api/v1/x/console/y").Code; got != tc.want {
			t.Errorf("%s: status %d, want %d", tc.name, got, tc.want)
		}
	}
}
