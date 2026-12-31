//go:build integration

package integration

import (
	"os"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/attendance"
)

// attendanceSchema describes every object of the attendance schema: columns, constraints, indexes, row security,
// policies, grants and functions.
const attendanceSchema = `SELECT string_agg(line, E'\n' ORDER BY line) FROM (
    SELECT concat_ws(' ', 'column', c.relname, a.attnum, a.attname, format_type(a.atttypid, a.atttypmod), a.attnotnull, pg_get_expr(d.adbin, d.adrelid), a.attacl) AS line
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
	d := pg.NewDatabase(t)
	migrate(t, d.OwnerURL, attendance.Module)
	file, err := os.ReadFile("../../modules/attendance/migrations/0006_add_correction_request.sql")
	if err != nil {
		t.Fatal(err)
	}
	up, down, ok := strings.Cut(string(file), "-- +goose Down")
	if !ok {
		t.Fatal("the migration has no way down")
	}
	run := func(name, sql string) {
		t.Helper()
		err := pgx.BeginFunc(t.Context(), d.Owner, func(tx pgx.Tx) error {
			if _, err := tx.Exec(t.Context(), "SET LOCAL search_path = attendance"); err != nil {
				return err
			}
			_, err := tx.Exec(t.Context(), sql)
			return err
		})
		if err != nil {
			t.Fatalf("%s: %v", name, err)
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
    (id,unit_id,register_id,class_group_id,school_day,semester_id,revision,actor_id,request_key,fingerprint,basis,marks,reason,voided,correct_through,created_at)
    VALUES ($1,$2,$2,$2,'2027-02-08',$2,$3,$2,$4,repeat('0',64),repeat('1',64),
     '[{"status":"hadir","late":false,"studentId":"00000000-0000-7000-8000-000000000001"}]',$5,$6,'2027-02-11',now())`
	unit := value.NewID()
	for _, r := range []struct {
		number int
		reason string
		voided bool
	}{{1, "", false}, {2, "roster_change", true}} {
		if _, err := d.Owner.Exec(t.Context(), revision, value.NewID(), unit, r.number, r.reason+"key", r.reason, r.voided); err != nil {
			t.Fatal(err)
		}
	}
	const kept = `SELECT string_agg(r::text, E'\n' ORDER BY revision) FROM attendance.register_revision r`
	schema, revisions := read(attendanceSchema), read(kept)
	run("down", down)
	run("up again", up)
	if again := read(attendanceSchema); again != schema {
		t.Errorf("the schema differs after running again:\n%s\n\n%s", schema, again)
	}
	if again := read(kept); again != revisions {
		t.Errorf("the revisions differ:\n%s\n%s", revisions, again)
	}
}
