// Package db opens one bounded connection pool per module and runs a request's
// work under its tenancy.Scope, enforced by row-level security.
package db

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/exaring/otelpgx"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// ErrNoUnit is returned when tenant work starts without a tenancy.Scope in the
// context.
var ErrNoUnit = errors.New("db: no unit in context")

// ErrNoConsole is returned when console work starts without console scope in
// the context.
var ErrNoConsole = errors.New("db: no console scope in context")

// OpenPool opens a pool for one module. The pool's search_path is the module's
// schema, and maxConns bounds how much of the database one module can take,
// so a busy module cannot starve the others (bulkhead). It opens no connection
// until the first query, and idle connections close after a minute so a quiet
// service lets Neon scale to zero.
func OpenPool(ctx context.Context, url, schema string, maxConns int32) (*pgxpool.Pool, error) {
	return openPool(ctx, url, schema, maxConns, nil)
}

// ConsolePool uses a separate login. An unset URL disables console tickets.
type ConsolePool struct{ Pool *pgxpool.Pool }

// Or returns the console pool, or module when no console login is configured: a
// job such as the seeder connects the module's own pool as the console role. In
// the api the module pool is the app login, whose grants refuse console work.
func (c ConsolePool) Or(module *pgxpool.Pool) *pgxpool.Pool {
	if c.Pool != nil {
		return c.Pool
	}
	return module
}

func OpenConsolePool(ctx context.Context, url string, maxConns int32) (ConsolePool, error) {
	if url == "" {
		return ConsolePool{}, nil
	}
	pool, err := openPool(ctx, url, "public", maxConns, checkConsoleLogin)
	return ConsolePool{Pool: pool}, err
}

func checkConsoleLogin(ctx context.Context, conn *pgx.Conn) error {
	var safe bool
	err := conn.QueryRow(ctx, `SELECT NOT rolsuper AND NOT rolbypassrls
 AND pg_has_role('cendekia_console','USAGE') AND NOT pg_has_role('cendekia_app','MEMBER')
 AND NOT EXISTS (SELECT FROM pg_roles p WHERE p.rolname IN ('cendekia_wallet','cendekia_audit_owner')
 AND pg_has_role(p.oid,'MEMBER'))
 AND NOT EXISTS (SELECT FROM pg_class c JOIN pg_namespace n ON n.oid=c.relnamespace
 WHERE c.relkind IN ('r','p') AND n.nspname NOT IN ('pg_catalog','information_schema') AND pg_has_role(c.relowner,'USAGE'))
 FROM pg_roles WHERE rolname=current_user`).Scan(&safe)
	if err != nil {
		return fmt.Errorf("verify console login: %w", err)
	}
	if !safe {
		return ErrUnsafeRole
	}
	return nil
}

func openPool(ctx context.Context, url, schema string, maxConns int32, check func(context.Context, *pgx.Conn) error) (*pgxpool.Pool, error) {
	cfg, err := pgxpool.ParseConfig(url)
	if err != nil {
		return nil, fmt.Errorf("db: parse url: %w", err)
	}
	cfg.AfterConnect = check
	cfg.MaxConns = maxConns
	cfg.MinConns = 0
	cfg.MaxConnIdleTime = time.Minute
	cfg.ConnConfig.RuntimeParams["search_path"] = schema
	cfg.ConnConfig.RuntimeParams["application_name"] = "cendekia-" + schema
	if check != nil {
		cfg.ConnConfig.RuntimeParams["application_name"] = "cendekia-console"
	}
	cfg.ConnConfig.Tracer = otelpgx.NewTracer()
	if request, ok := ctx.Value(commitKey{}).(func(context.Context)); ok {
		cfg.BeforeConnect = traceCommit(request)
	}
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("db: open %s pool: %w", schema, err)
	}
	return pool, nil
}

// setScope scopes the rest of the transaction: $1 is the unit it writes to
// (empty for a read-only scope), $2 the units it reads, $3 the foundation of
// that unit (empty when the scope names none).
const setScope = "SELECT set_config('app.unit_id', $1, true), set_config('app.unit_ids', $2, true), " +
	"set_config('app.foundation_id', '', true), set_config('app.tenant_foundation_id', $3, true)"

// setFamilyScope scopes the rest of the transaction to one child (ADR 0021). The unit settings stay empty, so every
// staff policy is closed, and the role holds only what migrations grant to families. The role lasts until the
// transaction ends, so a later staff scope in the same transaction fails instead of widening it.
const setFamilyScope = "SELECT set_config('app.unit_id', '', true), set_config('app.unit_ids', '', true), " +
	"set_config('app.foundation_id', '', true), set_config('app.tenant_foundation_id', '', true), " +
	"set_config('app.family_unit_id', $1, true), set_config('app.family_foundation_id', $2, true), " +
	"set_config('app.family_child_id', $3, true), set_config('app.family_guardian_id', $4, true), " +
	"set_config('app.family_class_id', $5, true), set_config('app.family_pupil', $6, true), " +
	"set_config('role', 'cendekia_family', true)"

// scopeStatement is the statement that applies s to a transaction, with its arguments.
func scopeStatement(s tenancy.Scope) (string, []any) {
	if s.Family() {
		return setFamilyScope, []any{s.Unit.String(), foundation(s), s.Child.String(), guardian(s), class(s), pupil(s)}
	}
	write, read := unitSettings(s)
	return setScope, []any{write, read, foundation(s)}
}

// Batcher is the part of a pool or connection that sends a batch.
type Batcher interface {
	SendBatch(ctx context.Context, b *pgx.Batch) pgx.BatchResults
}

// InTenantBatch sends the request's tenancy.Scope and every statement fn queues in
// one network round trip. Postgres runs a pipelined batch as one implicit
// transaction: either every statement commits or none does, and row-level
// security sees the unit from the first statement on. Read results with the
// QueuedQuery callbacks (QueryRow, Query, Exec); the first error aborts the
// batch and is returned.
func InTenantBatch(ctx context.Context, conn Batcher, fn func(b *pgx.Batch)) error {
	s, ok := tenancy.From(ctx)
	if !ok {
		return ErrNoUnit
	}
	sql, args := scopeStatement(s)
	b := &pgx.Batch{}
	b.Queue(sql, args...)
	fn(b)
	if err := conn.SendBatch(ctx, b).Close(); err != nil {
		return fmt.Errorf("db: tenant batch: %w", err)
	}
	return nil
}

// ScopeTx applies the scope in ctx to tx, for code that needs a transaction
// rather than a batch (an event handler recording its inbox row).
func ScopeTx(ctx context.Context, tx pgx.Tx) error {
	s, ok := tenancy.From(ctx)
	if !ok {
		return ErrNoUnit
	}
	sql, args := scopeStatement(s)
	if _, err := tx.Exec(ctx, sql, args...); err != nil {
		return fmt.Errorf("db: scope transaction: %w", err)
	}
	return nil
}

const setConsoleScope = "SELECT set_config('app.console', 'on', true), set_config('app.subject','',true), set_config('app.unit_id', '', true), " +
	"set_config('app.unit_ids', '', true), set_config('app.tenant_foundation_id', '', true), set_config('app.foundation_id', '', true)"

// guardian is the scope's guardian as a setting value, empty for a student who signed in.
func guardian(s tenancy.Scope) string {
	if s.Self {
		return ""
	}
	return s.Guardian.String()
}

func pupil(s tenancy.Scope) string {
	if s.Self {
		return "on"
	}
	return ""
}

func class(s tenancy.Scope) string {
	if s.ChildClass == (value.ID{}) {
		return ""
	}
	return s.ChildClass.String()
}

func foundation(s tenancy.Scope) string {
	if s.Foundation == (value.ID{}) {
		return ""
	}
	return s.Foundation.String()
}

// InConsoleBatch sends the console scope and every statement fn queues in one
// network round trip. Tenant unit settings are cleared so tenant policies stay
// closed and console policies (tenancy.console_scope()) apply.
func InConsoleBatch(ctx context.Context, conn Batcher, fn func(b *pgx.Batch)) error {
	if !tenancy.IsConsole(ctx) {
		return ErrNoConsole
	}
	b := &pgx.Batch{}
	b.Queue(setConsoleScope)
	fn(b)
	if err := conn.SendBatch(ctx, b).Close(); err != nil {
		return fmt.Errorf("db: console batch: %w", err)
	}
	return nil
}

func unitSettings(s tenancy.Scope) (string, string) {
	if s.Unit != (value.ID{}) {
		id := s.Unit.String()
		if s.Write {
			return id, id
		}
		return "", id
	}
	ids := make([]string, len(s.Units))
	for i, id := range s.Units {
		ids[i] = id.String()
	}
	return "", strings.Join(ids, ",")
}

// InConsoleTx scopes dependent operations and their audit in a single transaction.
func InConsoleTx(ctx context.Context, pool *pgxpool.Pool, fn func(pgx.Tx) error) error {
	if !tenancy.IsConsole(ctx) || pool == nil {
		return ErrNoConsole
	}
	err := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, setConsoleScope); err != nil {
			return fmt.Errorf("set console scope: %w", err)
		}
		return fn(tx)
	})
	if err != nil {
		return fmt.Errorf("console transaction: %w", err)
	}
	return nil
}
