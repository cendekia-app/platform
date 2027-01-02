//go:build e2e

// Package live runs the whole product for a browser: every module on a fresh
// local Postgres, the outbox worker, a seeded synthetic school and the real web
// builds, with one origin per school role. See
// apps/frontend/web/tests/live/README.md.
//
// It is opt-in: without CDK_LIVE every test here skips, so CI runs of
// ./... do not start it.
package live

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"go.uber.org/fx"

	"github.com/cendekia-app/platform/apps/backend/adapters/collectiontest"
	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/config"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules"
	"github.com/cendekia-app/platform/apps/backend/modules/auth"
	"github.com/cendekia-app/platform/apps/backend/modules/finance"
	"github.com/cendekia-app/platform/apps/backend/modules/integration"
	"github.com/cendekia-app/platform/apps/backend/modules/notify"
	"github.com/cendekia-app/platform/apps/backend/tests/testpg"
)

const (
	// modeEnv is "test" (run the Playwright specs) or "up" (serve until interrupted).
	modeEnv = "CDK_LIVE"
	// portEnv fixes the first origin's port; the other roles take the next ones. Unset picks free ports.
	portEnv = "CDK_LIVE_PORT"
	// distEnv reuses web builds made by an earlier run, to restart quickly.
	distEnv = "CDK_LIVE_DIST"

	frontend = "../../../frontend/"
)

var pg *testpg.Server

func TestMain(m *testing.M) {
	if os.Getenv(modeEnv) == "" {
		os.Exit(m.Run())
	}
	os.Exit(testpg.Main(m, &pg, testpg.Loopback()))
}

func TestLiveStack(t *testing.T) {
	mode := os.Getenv(modeEnv)
	switch mode {
	case "":
		t.Skip("set CDK_LIVE=test or CDK_LIVE=up")
	case "test", "up":
	default:
		t.Fatalf("CDK_LIVE=%q: want test or up", mode)
	}
	ctx, stop := signal.NotifyContext(t.Context(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	idp := newIdentity(t)
	dist := buildWeb(t)
	d := pg.NewDatabase(t)
	migrate(t, d.OwnerURL)
	gateway := collectiontest.New()
	api := serveAPI(t, d, idp, fx.Provide(func() finance.PaymentGateway { return gateway }))
	today := value.Today(value.SystemClock{})
	past := today.AddDays(-2)
	if past.Weekday() == time.Saturday || past.Weekday() == time.Sunday {
		past = past.AddDays(-1)
	}
	historical := api
	now := today.MidnightUTC()
	if past.MidnightUTC().Month() == now.Month() || (now.Month() != time.January && now.Month() != time.July) {
		historical = apiHandler(t, d, idp, attendanceClock(past))
	}
	school := seedWithClassHistory(t, d, api, idp, historical)
	seeder{t, api, idp}.feeRule(school)
	seedClosing(t, d, api, idp, &school)
	seedPreschool(t, d, api, idp, &school)
	seedNextSchool(t, d, &school)
	seedMadrasah(t, d, api, idp, &school)
	seedDiniyah(t, d, api, idp, &school)
	seedPesantren(t, d, api, idp, &school)
	seedInclusiveSchool(t, d, api, idp, &school)
	seedLearningCentre(t, d, api, idp, &school)
	seedCanteenSchool(t, d, api, idp, &school)
	seedCoopSchool(t, d, api, idp, &school)
	seedVocationalSchool(t, d, api, idp, &school)
	seedInternationalSchool(t, d, api, idp, &school)
	seedOffice(t, d, api, idp, &school)
	seedSavingsMadrasah(t, d, api, idp, &school)
	api = collectionFixture(seeder{t, api, idp}, d, school, gateway)
	api = attendanceFixture(api, seeder{t, historical, idp}, school, past)
	roles := serveRoles(t, api, idp, school.accounts, dist)

	if mode == "up" {
		printStack(roles, school)
		<-ctx.Done()
		return
	}
	runBrowser(t, ctx, roles, school.fixture(), os.Getenv("CDK_LIVE_SPEC"))
}

func attendanceClock(day value.Date) fx.Option {
	return fx.Replace(fx.Annotate(value.FixedClock{T: day.MidnightUTC()}, fx.As(new(value.Clock))))
}

func TestMidSemesterAttendance(t *testing.T) {
	if os.Getenv(modeEnv) != "test" {
		t.Skip("set CDK_LIVE=test")
	}
	dist := buildWeb(t)
	for _, width := range []int{360, 1280} {
		t.Run(fmt.Sprint(width), func(t *testing.T) {
			runMidSemesterAttendance(t, dist, width)
		})
	}
}

func runMidSemesterAttendance(t *testing.T, dist string, width int) {
	t.Helper()
	idp := newIdentity(t)
	d := pg.NewDatabase(t)
	migrate(t, d.OwnerURL)
	today := value.DateFromUTC(time.Date(2027, time.March, 17, 0, 0, 0, 0, time.UTC))
	past := today.AddDays(-2)
	api := serveAPI(t, d, idp, attendanceClock(today))
	historical := apiHandler(t, d, idp, attendanceClock(past))
	school := seedRoster(t, d, api, idp, historical, today.MidnightUTC())
	seeder{t, api, idp}.schoolWeek(school, today)
	api = attendanceFixture(api, seeder{t, historical, idp}, school, past)
	roles := serveRoles(t, api, idp, school.accounts, dist)
	fixture := school.fixture()
	fixture["attendanceDay"] = today.String()
	fixture["attendanceWidth"] = width
	runBrowser(t, t.Context(), roles, fixture, `zzzzzz-semester-attendance\.stack\.spec\.ts`)
}

func runBrowser(t *testing.T, ctx context.Context, roles map[string]string, school map[string]any, pattern string) {
	t.Helper()
	urls, err := json.Marshal(roles)
	if err != nil {
		t.Fatal(err)
	}
	fixture, err := json.Marshal(school)
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.CommandContext(ctx, "pnpm", "exec", "playwright", "test", "--config=playwright.live.config.ts", "--workers=1")
	if pattern != "" {
		cmd.Args = append(cmd.Args, pattern)
	}
	cmd.Dir = frontend + "web"
	cmd.Env = append(os.Environ(), "LIVE_ROLES="+string(urls), "LIVE_SCHOOL="+string(fixture))
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		t.Fatal(err)
	}
}

// settings is the configuration of one process. The keys are synthetic; they
// only let the people vault seal identifiers and hash guardian PINs.
func settings(url string) config.Config {
	key := func(c string) string { return base64.StdEncoding.EncodeToString([]byte(strings.Repeat(c, 32))) }
	return config.Config{
		Env: config.Local, Version: "live-stack", DatabaseURL: url, DBMaxConns: 4, ReqTimeout: 15 * time.Second,
		LogLevel: "warn", ClerkSecretKey: clerkKey,
		// Off everywhere else until the foundation and counsel approve them.
		PrivacyEnabled: true, PrivacyConsentEnabled: true, PrivacyRequestsEnabled: true,
		PrivacyResponseHours: map[string]int{
			"access": 72, "correction": 72, "deletion": 72, "restriction": 72, "portability": 72, "objection": 72, "other": 72,
		},
		PeopleEncryptionKeyV1: key("A"), PeopleDigestKey: key("B"), PeoplePINPepperV1: key("C"), ImporterDigestKey: key("D"),
	}
}

func logger() *slog.Logger {
	return slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelWarn}))
}

func migrate(t *testing.T, ownerURL string) {
	t.Helper()
	if err := fx.New(fx.NopLogger, app.Kernel(t.Context(), settings(ownerURL), logger()), modules.All, app.Migrate).Err(); err != nil {
		t.Fatal(err)
	}
}

// serveAPI starts the api and the worker as cmd/api and cmd/worker compose
// them, each on its own database login, and returns the api's handler.
func serveAPI(t *testing.T, d *testpg.Database, idp identity, options ...fx.Option) http.Handler {
	t.Helper()
	h := apiHandler(t, d, idp, options...)
	provider := fx.Provide(func() auth.IdentityProvider { return idp.mail }, func() auth.SessionKeys { return idp.keys })
	start(t, fx.New(fx.NopLogger, app.Kernel(t.Context(), settings(d.WorkerURL), logger()), modules.All, provider,
		auth.Worker, notify.Worker, finance.Worker, integration.Worker, app.Work))
	return h
}

func apiHandler(t *testing.T, d *testpg.Database, idp identity, options ...fx.Option) http.Handler {
	t.Helper()
	cfg := settings(d.AppURL)
	cfg.ConsoleDatabaseURL = d.ConsoleURL
	files := &browserFiles{data: map[string][]byte{}, links: map[string]fileLease{}}
	provider := fx.Provide(func() auth.IdentityProvider { return idp.mail }, func() auth.SessionKeys { return idp.keys })
	var h http.Handler
	start(t, fx.New(fx.NopLogger, app.Kernel(t.Context(), cfg, logger()), modules.All, provider, files.providers(), fx.Options(options...), app.Handler(&h)))
	return files.serve(h)
}

func start(t *testing.T, a *fx.App) {
	t.Helper()
	if err := a.Start(t.Context()); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.WithoutCancel(t.Context()), app.ShutdownTimeout)
		defer cancel()
		_ = a.Stop(ctx)
	})
}

// buildWeb builds the school app and the console without mocks and returns the
// folder holding both.
func buildWeb(t *testing.T) string {
	t.Helper()
	if dir := os.Getenv(distEnv); dir != "" {
		if _, err := os.Stat(filepath.Join(dir, "web", "index.html")); err == nil {
			return dir
		}
	}
	dir := os.Getenv(distEnv)
	if dir == "" {
		dir = t.TempDir()
	}
	dir, err := filepath.Abs(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"web", "admin"} {
		cmd := exec.CommandContext(t.Context(), "pnpm", "exec", "vite", "build", "--logLevel=warn", "--emptyOutDir", "--outDir", filepath.Join(dir, name))
		cmd.Dir = frontend + name
		// The empty Clerk key overrides one a developer's env file may set.
		cmd.Env = append(os.Environ(),
			"VITE_API_MOCK=false",
			"VITE_APP_ENV=local",
			"VITE_CLERK_PUBLISHABLE_KEY=",
			"VITE_API_URL="+apiPlaceholder,
		)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("build %s: %v\n%s", name, err, out)
		}
	}
	return dir
}

func printStack(roles map[string]string, s school) {
	fmt.Printf("\nLive stack is up. Each URL signs you in as that role; Ctrl-C stops it.\n\n")
	for _, role := range roleNames {
		fmt.Printf("  %-18s %s  account %s\n", role, roles[role], s.accounts[role])
	}
	fmt.Printf("\n  guardian PIN (every guardian): %s\n  unit (%s): %s\n  unit (%s): %s\n\n",
		guardianPIN, unitNames[0], s.units[0], unitNames[1], s.units[1])
}

// exec runs one statement as the database owner, for the rows no operation creates yet.
func ownerExec(t *testing.T, d *testpg.Database, b *pgx.Batch) {
	t.Helper()
	if err := d.Owner.SendBatch(t.Context(), b).Close(); err != nil {
		t.Fatal(err)
	}
}
