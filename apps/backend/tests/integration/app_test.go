//go:build integration

package integration

import (
	"context"
	"log/slog"
	"net/http"
	"testing"
	"time"

	"go.uber.org/fx"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/config"
	"github.com/cendekia-app/platform/apps/backend/kernel/server"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
)

// testConfig is a local configuration pointing at url.
func testConfig(url string) config.Config {
	// The people keys are synthetic: they only let the vault seal and digest identifiers in tests.
	return config.Config{Env: config.Local, Version: "test", DatabaseURL: url, DBMaxConns: 4, ReqTimeout: 10 * time.Second,
		PeopleEncryptionKeyV1: "QUFBQUFBQUFBQUFBQUFBQUFBQUFBQUFBQUFBQUFBQUE=", PeopleDigestKey: "QkJCQkJCQkJCQkJCQkJCQkJCQkJCQkJCQkJCQkJCQkI=", PeoplePINPepperV1: "Q0NDQ0NDQ0NDQ0NDQ0NDQ0NDQ0NDQ0NDQ0NDQ0NDQ0M="}
}

// migrate applies the kernel's and modules' migrations as the database owner,
// as `api migrate` does.
func migrate(t *testing.T, ownerURL string, modules ...fx.Option) {
	t.Helper()
	pg.Migrate(t, ownerURL, modules...)
}

// testSubject names the signed-in subject of a test request; testAuth stands
// in for Clerk and reads it.
const testSubject = "X-Test-Subject"

var testAuth = fx.Supply(fx.Annotated{Group: "api_middleware", Target: server.Middleware(
	func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			next.ServeHTTP(w, r.WithContext(tenancy.WithSubject(r.Context(), r.Header.Get(testSubject))))
		})
	},
)})

// handler builds the real root handler for modules, connected as the
// application role, and stops the application when t ends.
func handler(t *testing.T, appURL string, modules ...fx.Option) http.Handler {
	t.Helper()
	var h http.Handler
	a := fx.New(app.Kernel(t.Context(), testConfig(appURL), slog.New(slog.DiscardHandler)), app.OnFirstUse, testAuth, fx.Options(modules...), app.Handler(&h))
	if err := a.Start(t.Context()); err != nil {
		t.Fatal(err)
	}
	// nil: the testing package holds finished cleanups, and so the whole application, until the last parallel test ends.
	t.Cleanup(func() { _, a = a.Stop(context.WithoutCancel(t.Context())), nil })
	return h
}
