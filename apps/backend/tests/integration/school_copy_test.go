//go:build integration

package integration

import (
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/fx"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/export"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules"
)

// leftOut are the tables a school's copy does not carry, each with its reason. A new tenant table fails the
// test until its module adds it to a dataset or somebody writes the reason here.
var leftOut = map[string]string{
	"academic.class_grouping":            "a version counter; the groups are copied",
	"academic.class_plan":                "a version counter",
	"academic.load_snapshot":             "teaching load added up from the copied timetable",
	"academic.school_week":               "a version counter",
	"academic.timetable":                 "a version counter; the lessons are copied",
	"boarding.health_visit":              "health data, for the keepers of the health post and the guardian only (spec 0063)",
	"boarding.health_note":               "health data, for the keepers of the health post only (spec 0063)",
	"inclusive.plan":                     "data on a disability, for the special support teachers and the guardian only (spec 0064)",
	"inclusive.progress":                 "data on a disability, for the special support teachers and the guardian only (spec 0064)",
	"affairs.aid_record":                 "who receives aid stays in its register, never in an export (spec 0042)",
	"affairs.counselling_note":           "confidential to the counsellors, never exported (spec 0042)",
	"canteen.ledger_period":              "never locked; the journals are copied",
	"coop.ledger_period":                 "never locked; the journals are copied",
	"coop.ledger_reconciliation":         "Cendekia's own nightly check",
	"canteen.ledger_reconciliation":      "Cendekia's own nightly check",
	"communication.announcement_opening": "how often families read a text; the school sees a number and no names",
	"communication.guardian_message":     "a private conversation the principal may not read (0037 FR-006)",
	"communication.message_submission":   "retry receipts for private messages (0037 FR-006)",
	"communication.guardian_thread":      "a private conversation the principal may not read (0037 FR-006)",
	"finance.effective_deposit_line":     "a view over the copied deposits",
	"finance.fee_bill_run":               "how a bill run was worked through; the invoices are copied",
	"finance.fee_bill_run_chunk":         "how a bill run was worked through; the invoices are copied",
	"finance.fee_command":                "replayed answers",
	"finance.fee_preview":                "expiring previews",
	"finance.fee_reconciliation":         "Cendekia's own nightly check",
	"finance.fee_relief_occurrence":      "derived from the copied relief",
	"finance.fee_reminder":               "a list of notices sent",
	"finance.handover_credit":            "derived from the copied handovers",
	"finance.ledger_reconciliation":      "Cendekia's own nightly check",
	"finance.payout_pin_failure":         "sign-in evidence, kept with the audit trail",
	"finance.pin_failure":                "sign-in evidence, kept with the audit trail",
	"finance.pilot_usage_week":           "weekly totals derived from the copied savings",
	"finance.receipt_print":              "a print counter",
	"finance.report_export":              "finished downloads",
	"finance.weekly_report":              "derived from the copied savings",
	"integration.api_call":               "which operation a key called and how it ended, deleted after 30 days",
	"integration.webhook_delivery":       "how often a message was sent, deleted after 30 days",
	"org.unit_identifier_history":        "evidence for the copied numbers; only the console's owner role may read it",
	"people.active_student_total":        "a count for billing",
	"people.guardian_match":              "expiring search results",
	"people.guardian_match_attempt":      "rate limits",
	"people.guardian_pin":                "a secret",
	"people.guardian_pin_attempt":        "sign-in evidence, kept with the audit trail",
	"people.identifier_candidate":        "numbers waiting for a check; the accepted ones are copied",
	"people.identifier_check":            "how a number was checked; the accepted ones are copied",
	"people.staff_attempt":               "rate limits",
	"people.staff_match":                 "expiring search results",
	"privacy.request_transition":         "the steps of a copied request",
	"roster.placement_span":              "a view over the copied placements",
	"setting.number_counter":             "a counter; the numbers are copied",
}

// machinery are tables every module keeps for its own work, never the school's records.
var machinery = []string{"inbox", "outbox", "outbox_failure", "idempotency", "creation"}

// platform are the modules whose tables describe accounts, files, subscriptions and Cendekia's own work.
var platform = []string{"access", "audit", "auth", "billing", "document", "entitlement", "flag", "importer", "notify"}

type copyParts struct {
	fx.In
	Datasets []export.Dataset `group:"export.datasets"`
	Checks   []export.Check   `group:"export.checks"`
}

func newCopyParts(t *testing.T, appURL string) copyParts {
	t.Helper()
	var parts copyParts
	a := fx.New(fx.NopLogger, app.Kernel(t.Context(), testConfig(appURL), slog.New(slog.DiscardHandler)), modules.All, fx.Populate(&parts))
	if err := a.Err(); err != nil {
		t.Fatal(err)
	}
	return parts
}

// TestSchoolCopyCarriesEveryTable covers 0050 AC-002.
func TestSchoolCopyCarriesEveryTable(t *testing.T) {
	t.Parallel()
	d := pg.NewDatabase(t)
	migrate(t, d.OwnerURL, modules.All)
	carried, names := map[string]bool{}, map[string]bool{}
	for _, set := range newCopyParts(t, d.AppURL).Datasets {
		if names[set.Name] {
			t.Errorf("two datasets are called %s", set.Name)
		}
		names[set.Name] = true
		if !strings.Contains(set.SQL, "tenancy.current_unit()") {
			t.Errorf("%s does not limit itself to the unit", set.Name)
		}
		for _, table := range set.Tables {
			carried[table] = true
			if module, _, _ := strings.Cut(table, "."); !strings.Contains(set.SQL, table) && !strings.Contains(set.SQL, module+".placement_span") {
				t.Errorf("%s says it carries %s and never reads it", set.Name, table)
			}
		}
	}
	rows, err := d.Owner.Query(t.Context(), `SELECT table_schema||'.'||table_name FROM information_schema.columns
 WHERE column_name='unit_id' AND table_schema NOT IN ('information_schema','pg_catalog','tenancy') ORDER BY 1`)
	if err != nil {
		t.Fatal(err)
	}
	tables, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		t.Fatal(err)
	}
	for _, table := range tables {
		module, name, _ := strings.Cut(table, ".")
		if slices.Contains(platform, module) || slices.Contains(machinery, name) {
			continue
		}
		if reason := leftOut[table]; carried[table] == (reason != "") {
			t.Errorf("%s: copied %v, reason for leaving it out %q", table, carried[table], reason)
		}
	}
	for table := range leftOut {
		if !slices.Contains(tables, table) {
			t.Errorf("%s is left out and does not exist", table)
		}
	}
}

// TestSchoolCopyKeepsToOneSchool covers 0050 AC-003 and AC-005: every dataset runs as the application's own
// login, and the rows of a second school in the same foundation never appear.
func TestSchoolCopyKeepsToOneSchool(t *testing.T) {
	t.Parallel()
	d := pg.NewDatabase(t)
	migrate(t, d.OwnerURL, modules.All)
	ours, theirs, foundation := value.NewID(), value.NewID(), value.NewID()
	seedOrgUnits(t, d.Owner, foundation, ours, theirs)
	for unit, name := range map[value.ID]string{ours: "Murid Kami", theirs: "Murid Mereka"} {
		for _, sql := range []string{
			`INSERT INTO people.student(id,unit_id,foundation_id,full_name,name_key,gender,birth_date,admission_kind,status,status_since,nik_last_four)
 VALUES(uuidv7(),$1,$3,$2,lower($2),'female','2019-02-03','new','active','2026-07-13',NULL)`,
			// A pupil of 145.6 cm and 38.5 kg, and one who was not measured.
			`WITH r AS (INSERT INTO grading.class_report(id,unit_id,class_group_id,semester_id) VALUES(uuidv7(),$1,uuidv7(),uuidv7()) RETURNING id)
 INSERT INTO grading.pupil_report(unit_id,class_report_id,student_id,note,height,weight)
 SELECT $1,r.id,uuidv7(),$2||coalesce($3::uuid::text,''),h,w FROM r, (VALUES (1456,385),(NULL,NULL)) AS m(h,w)`,
			`INSERT INTO roster.school_event(id,unit_id,title,kind,starts_on,ends_on,note) SELECT uuidv7(),$1,$2,'activity','2026-08-17','2026-08-17',coalesce($3::uuid::text,'')`,
		} {
			if _, err := d.Owner.Exec(t.Context(), sql, unit, name, foundation); err != nil {
				t.Fatal(err)
			}
		}
	}
	parts := newCopyParts(t, d.AppURL)
	pool, err := pgxpool.New(t.Context(), d.AppURL)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	ctx := tenancy.With(t.Context(), tenancy.Scope{Unit: ours, Foundation: foundation, Subject: "principal", Write: true})
	seen, measured := 0, []string{}
	err = pgx.BeginTxFunc(ctx, pool, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly}, func(tx pgx.Tx) error {
		if err := db.ScopeTx(ctx, tx); err != nil {
			return err
		}
		// Even a caller who reads both schools gets a copy of one.
		if _, err := tx.Exec(ctx, "SELECT set_config('app.unit_ids', $1, true)", ours.String()+","+theirs.String()); err != nil {
			return err
		}
		for _, check := range parts.Checks {
			if err := check.Run(ctx, tx); err != nil {
				return err
			}
		}
		for _, set := range parts.Datasets {
			if _, err := tx.Exec(ctx, "SAVEPOINT next"); err != nil {
				return err
			}
			var columns []string
			err := set.Read(ctx, tx, func(names []string) error {
				columns = names
				for _, name := range names {
					if name == "" || strings.Contains(name, "_") || name == "?column?" {
						t.Errorf("%s has a column called %q", set.Name, name)
					}
				}
				return nil
			}, func(row []any) error {
				if set.Name == "catatan-rapor" {
					at := func(name string) any { return row[slices.Index(columns, name)] }
					measured = append(measured, fmt.Sprintf("%v mm, %v gram", at("Tinggi badan (mm)"), at("Berat badan (gram)")))
				}
				for _, cell := range row {
					if text, ok := cell.(string); ok && strings.Contains(text, "Mereka") {
						t.Errorf("%s holds another school's row", set.Name)
					}
					if cell == "Murid Kami" {
						seen++
					}
				}
				return nil
			})
			if err != nil {
				t.Error(err)
				if _, err = tx.Exec(ctx, "ROLLBACK TO SAVEPOINT next"); err != nil {
					return err
				}
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	slices.Sort(measured)
	if want := []string{"1456 mm, 38500 gram", "<nil> mm, <nil> gram"}; !slices.Equal(measured, want) {
		t.Errorf("measurements %q, want %q", measured, want)
	}
	if seen != 2 {
		t.Fatalf("found our own rows %d times, want 2", seen)
	}
}
