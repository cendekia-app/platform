//go:build integration

package integration

import (
	"bytes"
	"context"
	"errors"
	"net/url"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/access"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	"github.com/cendekia-app/platform/apps/backend/modules/org"
	"github.com/cendekia-app/platform/apps/backend/tests/testpg"
)

const appendEntry = `SELECT audit.append_entry($1, 'staff', 'user_1', 'treasurer', '203.0.113.7', 'test', ` +
	`'setting.policy.propose', 'setting.policy', $2, '[]', NULL)`

// inUnit runs fn in a transaction scoped to unit as the application role, and commits unless rollback is set.
func inUnit(ctx context.Context, conn interface {
	Begin(context.Context) (pgx.Tx, error)
}, unit value.ID, rollback bool, fn func(tx pgx.Tx) error,
) error {
	tx, err := conn.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if _, err := tx.Exec(ctx, "SELECT set_config('app.unit_id', $1, true), set_config('app.unit_ids', $1, true)",
		unit.String()); err != nil {
		return err
	}
	if err := fn(tx); err != nil {
		return err
	}
	if rollback {
		return tx.Rollback(ctx)
	}
	return tx.Commit(ctx)
}

func isPrivilegeError(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "42501"
}

// assertChain checks that unit's chain runs 1..n without a gap, each prev_hash is the hash before it (32 zero bytes
// first), and every stored hash is what audit.entry_hash recomputes.
func assertChain(t *testing.T, owner *pgxpool.Pool, unit value.ID, n int) {
	t.Helper()
	rows, err := owner.Query(context.Background(), `SELECT seq, prev_hash, hash,
		audit.entry_hash(prev_hash, unit_id, seq, occurred_at, actor_kind, actor_subject, role, source_ip, user_agent,
			action, target_type, target_id, changes, note)
		FROM audit.entry WHERE unit_id = $1 ORDER BY seq`, unit)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	prev := make([]byte, 32)
	count := 0
	for rows.Next() {
		var seq int64
		var prevHash, hash, recomputed []byte
		if err := rows.Scan(&seq, &prevHash, &hash, &recomputed); err != nil {
			t.Fatal(err)
		}
		count++
		if seq != int64(count) {
			t.Fatalf("seq %d at position %d: the chain has a gap", seq, count)
		}
		if !bytes.Equal(prevHash, prev) {
			t.Fatalf("seq %d: prev_hash is not the previous entry's hash", seq)
		}
		if !bytes.Equal(hash, recomputed) {
			t.Fatalf("seq %d: stored hash differs from the recomputed one", seq)
		}
		prev = hash
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	if count != n {
		t.Fatalf("chain holds %d entries, want %d", count, n)
	}
}

// TestAuditChainConcurrentWrites is AC-002: 50 concurrent writes in one unit, 10 rolled back, leave 40 entries with
// consecutive sequence numbers, each linked to the one before (FR-002, FR-003).
func TestAuditChainConcurrentWrites(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	d := pg.NewDatabase(t)
	migrate(t, d.OwnerURL, access.Module, org.Module, audit.Module)
	app, err := pgxpool.New(ctx, d.AppURL)
	if err != nil {
		t.Fatal(err)
	}
	defer app.Close()

	mts := value.NewID()
	var wg sync.WaitGroup
	errs := make(chan error, 50)
	for i := range 50 {
		wg.Go(func() {
			errs <- inUnit(ctx, app, mts, i%5 == 0, func(tx pgx.Tx) error {
				_, err := tx.Exec(ctx, appendEntry, nil, value.NewID())
				return err
			})
		})
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Fatal(err)
		}
	}
	assertChain(t, d.Owner, mts, 40)
}

// TestAuditChainStaysInUnit is AC-003: a tenant transaction writes only to its own unit's chain, a call naming
// another unit fails, and only a console login may write without a unit (FR-004).
func TestAuditChainStaysInUnit(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	d := pg.NewDatabase(t)
	consoleURL := consoleLogin(t, d)
	migrate(t, d.OwnerURL, access.Module, org.Module, audit.Module)
	app, err := pgxpool.New(ctx, d.AppURL)
	if err != nil {
		t.Fatal(err)
	}
	defer app.Close()
	mts, tk := value.NewID(), value.NewID()

	if err := inUnit(ctx, app, mts, false, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, appendEntry, tk, value.NewID())
		return err
	}); !isPrivilegeError(err) {
		t.Fatalf("MTs scope naming the TK: err %v, want a privilege error", err)
	}
	if err := inUnit(ctx, app, mts, false, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, appendEntry, nil, value.NewID())
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := app.Exec(ctx, appendEntry, nil, value.NewID()); !isPrivilegeError(err) {
		t.Fatalf("no unit outside the console: err %v, want a privilege error", err)
	}
	// Setting console scope is not enough without the console role.
	if err := func() error {
		tx, err := app.Begin(ctx)
		if err != nil {
			return err
		}
		defer func() { _ = tx.Rollback(ctx) }()
		if _, err := tx.Exec(ctx, "SELECT set_config('app.console', 'on', true)"); err != nil {
			return err
		}
		_, err = tx.Exec(ctx, appendEntry, tk, value.NewID())
		return err
	}(); !isPrivilegeError(err) {
		t.Fatalf("app role posing as console: err %v, want a privilege error", err)
	}

	console, err := pgx.Connect(ctx, consoleURL)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = console.Close(ctx) }()
	for _, unit := range []*value.ID{&tk, nil} {
		tx, err := console.Begin(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := tx.Exec(ctx, "SELECT set_config('app.console', 'on', true)"); err != nil {
			t.Fatal(err)
		}
		if _, err := tx.Exec(ctx, appendEntry, unit, value.NewID()); err != nil {
			t.Fatal(err)
		}
		if err := tx.Commit(ctx); err != nil {
			t.Fatal(err)
		}
	}
	assertChain(t, d.Owner, mts, 1)
	assertChain(t, d.Owner, tk, 1)
	assertChain(t, d.Owner, audit.PlatformChain, 1)
}

// TestAuditAppendOnly is the audit part of AC-025: the application role cannot insert an entry directly, nor update or
// delete entries and read entries; the table owner cannot either (BR-001).
func TestAuditAppendOnly(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	d := pg.NewDatabase(t)
	migrate(t, d.OwnerURL, access.Module, org.Module, audit.Module)
	app, err := pgxpool.New(ctx, d.AppURL)
	if err != nil {
		t.Fatal(err)
	}
	defer app.Close()
	mts := value.NewID()
	if err := inUnit(ctx, app, mts, false, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, appendEntry, nil, value.NewID()); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `INSERT INTO audit.read_entry (id, actor_kind, operation, purpose, target_type, target_count)
			VALUES ($1, 'staff', 'getStudent', 'view', 'people.student', 1)`, value.NewID())
		return err
	}); err != nil {
		t.Fatal(err)
	}

	for name, stmt := range map[string]string{
		"insert an entry":      `INSERT INTO audit.entry (id, seq, prev_hash, hash, actor_kind, action, target_type, target_id) VALUES (gen_random_uuid(), 9, sha256(''), sha256(''), 'staff', 'x', 'x', gen_random_uuid())`,
		"update an entry":      `UPDATE audit.entry SET note = 'x'`,
		"delete an entry":      `DELETE FROM audit.entry`,
		"update a read entry":  `UPDATE audit.read_entry SET purpose = 'print'`,
		"delete a read entry":  `DELETE FROM audit.read_entry`,
		"advance a chain head": `UPDATE audit.chain_head SET last_seq = last_seq + 1`,
	} {
		if err := inUnit(ctx, app, mts, false, func(tx pgx.Tx) error {
			_, err := tx.Exec(ctx, stmt)
			return err
		}); !isPrivilegeError(err) {
			t.Errorf("application role, %s: err %v, want a privilege error", name, err)
		}
	}
	for name, stmt := range map[string]string{
		"update an entry":       `UPDATE audit.entry SET note = 'x'`,
		"delete an entry":       `DELETE FROM audit.entry`,
		"truncate entries":      `TRUNCATE audit.entry`,
		"update a read entry":   `UPDATE audit.read_entry SET purpose = 'print'`,
		"truncate read entries": `TRUNCATE audit.read_entry`,
	} {
		if _, err := d.Owner.Exec(ctx, stmt); err == nil {
			t.Errorf("owner, %s: succeeded, want a refusal", name)
		}
	}
	assertChain(t, d.Owner, mts, 1)
}

// TestAuditRefusesSecretValues checks the database's own guard on FR-005: a change marked secret cannot carry a value.
func TestAuditRefusesSecretValues(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	d := pg.NewDatabase(t)
	migrate(t, d.OwnerURL, access.Module, org.Module, audit.Module)
	app, err := pgxpool.New(ctx, d.AppURL)
	if err != nil {
		t.Fatal(err)
	}
	defer app.Close()
	err = inUnit(ctx, app, value.NewID(), false, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `SELECT audit.append_entry(NULL, 'staff', NULL, NULL, NULL, NULL, 'access.guardian_pin.change',
			'access.guardian', $1, '[{"field":"pin","secret":true,"new":"1234"}]', NULL)`, value.NewID())
		return err
	})
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) || pgErr.Code != "23514" {
		t.Fatalf("secret change with a value: err %v, want a check violation", err)
	}
}

// consoleLogin creates the console group role, as tenancy's console scope migration does, and a login in it for this
// test. Roles are shared by the whole server, so creation tolerates another test having made them.
func consoleLogin(t *testing.T, d *testpg.Database) string {
	t.Helper()
	ctx := context.Background()
	if _, err := d.Owner.Exec(ctx, `DO $$
		BEGIN
			CREATE ROLE cendekia_console NOLOGIN;
		EXCEPTION WHEN duplicate_object OR unique_violation THEN NULL;
		END $$`); err != nil {
		t.Fatal(err)
	}
	if _, err := d.Owner.Exec(ctx, `DO $$
		BEGIN
			CREATE ROLE console_rw LOGIN PASSWORD 'console' IN ROLE cendekia_console;
		EXCEPTION WHEN duplicate_object OR unique_violation THEN NULL;
		END $$`); err != nil {
		t.Fatal(err)
	}
	u, err := url.Parse(d.AppURL)
	if err != nil {
		t.Fatal(err)
	}
	u.User = url.UserPassword("console_rw", "console")
	return u.String()
}
