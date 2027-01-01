//go:build integration

package integration

import (
	"errors"
	"os"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// attendanceSchema describes every object of the attendance schema: columns, constraints, indexes, row security,
// policies, grants and functions.
const attendanceSchema = `SELECT string_agg(line, E'\n' ORDER BY line) FROM (
    SELECT concat_ws(' ', 'column', c.relname, row_number() OVER (PARTITION BY c.oid ORDER BY a.attnum), a.attname, format_type(a.atttypid, a.atttypmod), a.attnotnull, pg_get_expr(d.adbin, d.adrelid), a.attacl) AS line
      FROM pg_attribute a JOIN pg_class c ON c.oid = a.attrelid LEFT JOIN pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
     WHERE c.relnamespace = 'attendance'::regnamespace AND c.relkind IN ('r', 'v') AND a.attnum > 0 AND NOT a.attisdropped
    UNION ALL SELECT concat_ws(' ', 'table', relname, relowner::regrole, relrowsecurity, relforcerowsecurity, relacl) FROM pg_class
     WHERE relnamespace = 'attendance'::regnamespace AND relkind IN ('r', 'v')
    UNION ALL SELECT concat_ws(' ', 'constraint', conrelid::regclass, conname, convalidated, pg_get_constraintdef(oid)) FROM pg_constraint WHERE connamespace = 'attendance'::regnamespace
    UNION ALL SELECT concat_ws(' ', 'index', indexdef) FROM pg_indexes WHERE schemaname = 'attendance'
    UNION ALL SELECT concat_ws(' ', 'policy', tablename, policyname, permissive, roles, cmd, qual, with_check) FROM pg_policies WHERE schemaname = 'attendance'
    UNION ALL SELECT concat_ws(' ', 'trigger', tgrelid::regclass, pg_get_triggerdef(oid)) FROM pg_trigger
     WHERE NOT tgisinternal AND tgrelid IN (SELECT oid FROM pg_class WHERE relnamespace = 'attendance'::regnamespace)
    UNION ALL SELECT concat_ws(' ', 'function', proowner::regrole, proacl, pg_get_functiondef(oid)) FROM pg_proc WHERE pronamespace = 'attendance'::regnamespace
) AS described`

// TestCorrectionRequestMigrationRunsAgain takes migration 0006 down and up again: the schema is the same as after the
// first time, and the register keeps every revision.
func TestCorrectionRequestMigrationRunsAgain(t *testing.T) {
	t.Parallel()
	for _, reason := range []string{"recorded request", "new reason", "voided revision"} {
		t.Run(reason, func(t *testing.T) { checkCorrectionMigration(t, reason) })
	}
}

func checkCorrectionMigration(t *testing.T, refusal string) {
	t.Helper()
	d := pg.NewDatabase(t)
	migrate(t, d.OwnerURL)
	ctx := t.Context()
	if _, err := d.Owner.Exec(ctx, "CREATE SCHEMA attendance"); err != nil {
		t.Fatal(err)
	}
	cfg, err := pgx.ParseConfig(d.OwnerURL)
	if err != nil {
		t.Fatal(err)
	}
	cfg.RuntimeParams["search_path"] = "attendance"
	conn := stdlib.OpenDB(*cfg)
	t.Cleanup(func() { _ = conn.Close() })
	provider, err := goose.NewProvider(goose.DialectPostgres, conn, os.DirFS("../../modules/attendance/migrations"), goose.WithTableName("attendance.goose_db_version"))
	if err != nil {
		t.Fatal(err)
	}
	up := func(version int64) {
		t.Helper()
		if _, err := provider.UpTo(ctx, version); err != nil {
			t.Fatal(err)
		}
	}
	read := func(sql string) string {
		t.Helper()
		var out string
		if err := d.Owner.QueryRow(t.Context(), sql).Scan(&out); err != nil {
			t.Fatal(err)
		}
		return out
	}
	const revision = `INSERT INTO attendance.register_revision
    (id,register_id,class_group_id,school_day,semester_id,revision,actor_id,request_key,fingerprint,basis,marks,reason,voided,correct_through,created_at)
    VALUES ($1,$2,$3,'2027-02-08',$4,$5,$6,$7,repeat('0',64),repeat('1',64),
     '[{"status":"hadir","late":false,"studentId":"00000000-0000-7000-8000-000000000001"}]',$8,$9,'2027-02-11',now())`
	scoped := tenancy.With(ctx, tenancy.Scope{Unit: value.NewID(), Write: true})
	pool, err := pgxpool.New(ctx, d.AppURL)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	register, class, semester, actor := value.NewID(), value.NewID(), value.NewID(), value.NewID()
	insert := func(sql string, args ...any) {
		t.Helper()
		if err := db.InTenantTx(scoped, pool, "insert migration evidence", func(tx db.TenantTx) error {
			_, err := tx.Exec(scoped, sql, args...)
			return err
		}); err != nil {
			t.Fatal(err)
		}
	}
	add := func(number int, reason string, voided bool) {
		t.Helper()
		insert(revision, value.NewID(), register, class, semester, number, actor, reason+"key", reason, voided)
	}
	const kept = `SELECT string_agg(r::text, E'\n' ORDER BY revision) FROM attendance.register_revision r`
	up(5)
	original := read(attendanceSchema)
	up(6)
	add(1, "", false)
	add(2, "entry_error", false)
	schema, revisions := read(attendanceSchema), read(kept)
	if _, err := provider.Down(ctx); err != nil {
		t.Fatal(err)
	}
	if read(attendanceSchema) != original {
		t.Error("Down did not restore migration 0005's schema")
	}
	up(6)
	if read(attendanceSchema) != schema || read(kept) != revisions {
		t.Fatal("re-up changed schema or revisions")
	}
	const requests = `SELECT coalesce(string_agg(r::text, E'\n' ORDER BY id),'') FROM attendance.correction_request r`
	refused := func(reason string) {
		t.Helper()
		before, queue := read(kept), read(requests)
		_, err := provider.Down(ctx)
		var pgErr *pgconn.PgError
		if !errors.As(err, &pgErr) || pgErr.Code != "55000" {
			t.Fatalf("%s: want preflight refusal, got %v", reason, err)
		}
		if read(attendanceSchema) != schema || read(kept) != before || read(requests) != queue {
			t.Fatalf("%s: refusal changed schema, revisions or requests", reason)
		}
	}
	switch refusal {
	case "recorded request":
		insert(`INSERT INTO attendance.correction_request
 (id,register_id,class_group_id,school_day,semester_id,base_revision,kind,reason,basis,maker_id,request_key,fingerprint,created_at)
 VALUES ($1,$2,$3,'2027-02-08',$4,2,'void','entry_error',repeat('1',64),$5,'key',repeat('0',64),now())`, value.NewID(), register, class, semester, actor)
	case "new reason":
		add(3, "roster_change", false)
	case "voided revision":
		add(3, "reviewed_evidence", true)
	}
	refused(refusal)
}
