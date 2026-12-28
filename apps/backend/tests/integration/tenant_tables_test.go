//go:build integration

package integration

import (
	"testing"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/modules"
)

// TestTenantTables reads the catalogue after every migration (spec 0007 AC-060), so a new table is checked before
// anyone writes a test for it: each school's rows are behind a forced policy, and what must stay as written cannot
// be changed or removed by the application.
func TestTenantTables(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	d := pg.NewDatabase(t)
	migrate(t, d.OwnerURL, modules.All)
	names := func(query string, args ...any) []string {
		t.Helper()
		rows, err := d.Owner.Query(ctx, query, args...)
		if err != nil {
			t.Fatal(err)
		}
		out, err := pgx.CollectRows(rows, pgx.RowTo[string])
		if err != nil {
			t.Fatal(err)
		}
		return out
	}
	const tenant = ` FROM pg_class c JOIN pg_attribute a ON a.attrelid=c.oid AND a.attname='unit_id' AND NOT a.attisdropped
 WHERE c.relkind IN ('r','p') AND c.relnamespace::regnamespace::text NOT LIKE 'pg\_%'`
	const tenantPolicy = ` FROM pg_class c JOIN pg_attribute a ON a.attrelid=c.oid AND a.attname='unit_id' AND NOT a.attisdropped
 JOIN pg_policy p ON p.polrelid=c.oid AND p.polpermissive AND p.polcmd IN ('*','a') AND (p.polroles='{0}' OR 'cendekia_app'::regrole=ANY(p.polroles))
 WHERE has_any_column_privilege('cendekia_app',c.oid,'INSERT')`
	if n := len(names("SELECT c.oid::regclass::text" + tenant)); n < 50 {
		t.Fatalf("only %d tenant tables", n)
	}
	// Flags are platform configuration that the application only reads (kernel/flag/migrations/0001_init.sql).
	if open := names("SELECT c.oid::regclass::text" + tenant + ` AND c.oid<>'flag.feature_flags'::regclass
 AND has_table_privilege('cendekia_app',c.oid,'SELECT') AND NOT (c.relrowsecurity AND c.relforcerowsecurity)`); len(open) != 0 {
		t.Errorf("tables without forced row security: %v", open)
	}
	// A new row belongs to the school of the transaction and to no other: the check holds that comparison and no way
	// around it. Two tables
	// differ on purpose. The log of reads also takes entries for the schools a foundation reader may open, and a
	// guardian's PIN, one per foundation, is set by a school that guardian has a child in.
	if open := names(`SELECT t FROM (SELECT c.oid::regclass::text AS t,
  replace(coalesce(pg_get_expr(p.polwithcheck,p.polrelid),pg_get_expr(p.polqual,p.polrelid),''),'( SELECT tenancy.current_unit() AS current_unit)','tenancy.current_unit()') AS rule` + tenantPolicy + `) x
 WHERE t NOT IN ('audit.read_entry','people.guardian_pin') AND (rule !~ '\(unit_id = tenancy\.current_unit\(\)\)' OR rule ~ ' OR | NOT ')`); len(open) != 0 {
		t.Errorf("tables that take rows for another school: %v", open)
	}
	written := []string{
		"people.student_status_entry", "people.identifier_candidate", "people.identifier_check", "people.guardian_evidence",
		"people.guardian_authority", "people.guardian_pin_attempt", "people.guardian_match_attempt", "people.staff_attempt",
		"people.inbox", "people.outbox", "roster.placement", "roster.homeroom_assignment", "roster.inbox", "roster.outbox",
		"importer.import_key", "audit.entry", "audit.read_entry", "privacy.consent_decision",
	}
	if loose := names(`SELECT t FROM unnest($1::text[]) t WHERE has_any_column_privilege('cendekia_app',t,'UPDATE') OR has_table_privilege('cendekia_app',t,'DELETE,TRUNCATE')`, written); len(loose) != 0 {
		t.Errorf("records the application can rewrite: %v", loose)
	}
}
