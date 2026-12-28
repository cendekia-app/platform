//go:build integration || e2e

// Package testpg runs one throwaway PostgreSQL container per test package and
// hands every test its own fresh database, so tests stay isolated and can run
// in parallel without paying for a container each.
package testpg

import (
	"context"
	"fmt"
	"net/netip"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/moby/moby/api/types/container"
	"github.com/moby/moby/api/types/network"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// Image is the PostgreSQL image every test uses; keep it in step with compose.yaml.
const Image = "postgres:18-alpine"

// AppRole is a plain login role that does not own any table, as in
// production; superusers and table owners bypass row-level security.
const (
	AppRole = "app_rw"
	// GroupRole holds the application's privileges; see kernel/tenancy/migrations.
	GroupRole   = "cendekia_app"
	appPassword = "app_rw"
	// WorkerRole is the worker's login: a member of cendekia_app and of
	// cendekia_relay, whose policy on each outbox shows every unit's events.
	WorkerRole     = "worker_rw"
	RelayRole      = "cendekia_relay"
	workerPassword = "worker_rw"
	// ConsoleRole is the console login: a member of cendekia_console only,
	// without BYPASSRLS or membership in cendekia_app.
	ConsoleRole      = "console_rw"
	ConsoleGroupRole = "cendekia_console"
	consolePassword  = "console_rw"
	// ReconcileLogin is the nightly reconcile job's login: a member of
	// cendekia_reconcile only, so it reads the ledger and appends run rows.
	ReconcileLogin    = "reconcile_rw"
	ReconcileRole     = "cendekia_reconcile"
	reconcilePassword = "reconcile_rw"
)

// Loopback publishes the container's port on 127.0.0.1 only, for a server that
// stays up while someone browses it.
func Loopback() testcontainers.ContainerCustomizer {
	return testcontainers.WithHostConfigModifier(func(h *container.HostConfig) {
		h.PortBindings = network.PortMap{network.MustParsePort("5432/tcp"): {{HostIP: netip.AddrFrom4([4]byte{127, 0, 0, 1})}}}
	})
}

// Server is one running PostgreSQL container.
type Server struct {
	host, port string
	admin      *pgxpool.Pool
	// databases holds each test's Database by OwnerURL, and templates one
	// builder per set of migrations; see Migrate.
	databases, templates sync.Map
}

// Main starts the container, runs the package's tests, and stops it. Call it
// from TestMain: os.Exit(testpg.Main(m, &srv)).
func Main(m *testing.M, out **Server, opts ...testcontainers.ContainerCustomizer) int {
	ctx := context.Background()
	pg, err := postgres.Run(ctx, Image, append([]testcontainers.ContainerCustomizer{
		postgres.WithDatabase("postgres"),
		postgres.WithUsername("owner"),
		postgres.WithPassword("owner"),
		// Parallel tests each keep their own pools; the default of 100 connections runs out. The server is thrown away
		// after the package, so it never waits for the disk: only a crash of the machine could tell the difference.
		testcontainers.WithCmdArgs("-c", "max_connections=500",
			"-c", "fsync=off", "-c", "synchronous_commit=off", "-c", "full_page_writes=off"),
		testcontainers.WithWaitStrategy(wait.ForLog("database system is ready to accept connections").
			WithOccurrence(2).WithStartupTimeout(60 * time.Second)),
	}, opts...)...)
	if err != nil {
		fmt.Fprintln(os.Stderr, "testpg: start postgres:", err)
		return 1
	}
	defer func() { _ = testcontainers.TerminateContainer(pg) }()

	host, err := pg.Host(ctx)
	if err != nil {
		fmt.Fprintln(os.Stderr, "testpg:", err)
		return 1
	}
	port, err := pg.MappedPort(ctx, "5432/tcp")
	if err != nil {
		fmt.Fprintln(os.Stderr, "testpg:", err)
		return 1
	}
	s := &Server{host: host, port: port.Port()}
	s.admin, err = pgxpool.New(ctx, s.url("owner", "owner", "postgres"))
	if err != nil {
		fmt.Fprintln(os.Stderr, "testpg:", err)
		return 1
	}
	defer s.admin.Close()
	// As in production: the migrations grant to the cendekia_app group role, and
	// the api logs in as a member of it that owns nothing.
	if _, err := s.admin.Exec(ctx, "CREATE ROLE "+GroupRole+" NOLOGIN; CREATE ROLE "+RelayRole+" NOLOGIN; CREATE ROLE "+ConsoleGroupRole+" NOLOGIN; "+
		"CREATE ROLE cendekia_wallet NOLOGIN; CREATE ROLE cendekia_family NOLOGIN; GRANT cendekia_family TO "+GroupRole+" WITH INHERIT FALSE, SET TRUE; "+
		"CREATE ROLE "+ReconcileRole+" NOLOGIN; "+
		"CREATE ROLE "+ReconcileLogin+" LOGIN PASSWORD '"+reconcilePassword+"' IN ROLE "+ReconcileRole+"; "+
		"CREATE ROLE "+AppRole+" LOGIN PASSWORD '"+appPassword+"' IN ROLE "+GroupRole+"; "+
		"CREATE ROLE "+ConsoleRole+" LOGIN PASSWORD '"+consolePassword+"' IN ROLE "+ConsoleGroupRole+"; "+
		"CREATE ROLE "+WorkerRole+" LOGIN PASSWORD '"+workerPassword+"' IN ROLE "+GroupRole+", "+RelayRole); err != nil {
		fmt.Fprintln(os.Stderr, "testpg: create role:", err)
		return 1
	}
	*out = s
	return m.Run()
}

func (s *Server) url(user, password, db string) string {
	return "postgres://" + user + ":" + password + "@" + s.host + ":" + s.port + "/" + db + "?sslmode=disable"
}

// Database is one fresh database inside the shared server.
type Database struct {
	// Name is the PostgreSQL database name.
	Name string
	// OwnerURL connects as the superuser that runs migrations and seeds data.
	OwnerURL string
	// AppURL connects as AppRole, which row-level security applies to.
	AppURL string
	// WorkerURL connects as WorkerRole, the worker's relay login.
	WorkerURL string
	// ConsoleURL connects as ConsoleRole, the console pool login.
	ConsoleURL string
	// ReconcileURL connects as ReconcileLogin, the reconcile job's login.
	ReconcileURL string
	// Owner is a pool on OwnerURL, closed when the test ends.
	Owner *pgxpool.Pool
}

// NewDatabase creates an empty database for t and drops it when t ends. Call
// Migrate before anything else uses it to get the modules' schema.
func (s *Server) NewDatabase(t testing.TB) *Database {
	t.Helper()
	ctx := context.Background()
	name := "t_" + strings.ReplaceAll(value.NewID().String(), "-", "")
	if _, err := s.admin.Exec(ctx, "CREATE DATABASE "+pgx.Identifier{name}.Sanitize()); err != nil {
		t.Fatal(err)
	}
	d := &Database{
		Name:         name,
		OwnerURL:     s.url("owner", "owner", name),
		AppURL:       s.url(AppRole, appPassword, name),
		WorkerURL:    s.url(WorkerRole, workerPassword, name),
		ConsoleURL:   s.url(ConsoleRole, consolePassword, name),
		ReconcileURL: s.url(ReconcileLogin, reconcilePassword, name),
	}
	owner, err := pgxpool.New(ctx, d.OwnerURL)
	if err != nil {
		t.Fatal(err)
	}
	d.Owner = owner
	s.databases.Store(d.OwnerURL, d)
	t.Cleanup(func() {
		s.databases.Delete(d.OwnerURL)
		owner.Close()
		_, _ = s.admin.Exec(context.Background(), "DROP DATABASE IF EXISTS "+pgx.Identifier{name}.Sanitize()+" WITH (FORCE)")
	})
	return d
}
