//go:build e2e

package live

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"runtime"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/trace"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/tests/testpg"
)

// The budgets of spec 0030, NFR-001 and NFR-002. A budget on latency holds for 95 of 100 requests.
const (
	ordinaryRead     = 500 * time.Millisecond
	moneyWrite       = time.Second
	unitReport       = 1500 * time.Millisecond
	foundationReport = 3 * time.Second
	listStatements   = 8
	noBudget         = time.Duration(0)
)

// machine names what the figures of a run belong to (FR-030).
func machine() string {
	host, err := os.Hostname()
	if err != nil {
		host = "unknown"
	}
	return fmt.Sprintf("%s, %s/%s, %d threads, %s, %s", host, runtime.GOOS, runtime.GOARCH, runtime.NumCPU(), runtime.Version(), testpg.Image)
}

// latencies reports an operation and fails the run when its 95th percentile is over the budget.
func latencies(t *testing.T, op string, samples []time.Duration, budget time.Duration) {
	t.Helper()
	if len(samples) == 0 {
		t.Fatalf("%s was not measured", op)
	}
	slices.Sort(samples)
	at := func(p int) time.Duration { return samples[(len(samples)*p+99)/100-1].Round(time.Millisecond) }
	t.Logf("%s n=%d p50=%s p95=%s p99=%s budget=%s", op, len(samples), at(50), at(95), at(99), budget)
	if budget != noBudget && at(95) > budget {
		t.Errorf("%s: 95 of 100 took up to %s, want at most %s", op, at(95), budget)
	}
}

// statements counts what each traced request sends to the database, through the tracer every pool already has.
type statements struct {
	mu   sync.Mutex
	sent map[trace.TraceID][]string
}

func countStatements(t *testing.T) *statements {
	t.Helper()
	s := &statements{sent: map[trace.TraceID][]string{}}
	before, provider := otel.GetTracerProvider(), sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(s))
	otel.SetTracerProvider(provider)
	t.Cleanup(func() {
		otel.SetTracerProvider(before)
		_ = provider.Shutdown(context.WithoutCancel(t.Context()))
	})
	return s
}

func (*statements) OnStart(context.Context, sdktrace.ReadWriteSpan) {}
func (*statements) Shutdown(context.Context) error                  { return nil }
func (*statements) ForceFlush(context.Context) error                { return nil }

func (s *statements) OnEnd(span sdktrace.ReadOnlySpan) {
	s.mu.Lock()
	defer s.mu.Unlock()
	sent, watched := s.sent[span.SpanContext().TraceID()]
	if !watched || strings.HasPrefix(span.Name(), "prepare") {
		return
	}
	i := slices.IndexFunc(span.Attributes(), func(a attribute.KeyValue) bool { return a.Key == "db.query.text" })
	if i < 0 {
		return
	}
	sql := strings.ToLower(strings.TrimSpace(span.Attributes()[i].Value.AsString()))
	if perRequest(sql) {
		return
	}
	s.sent[span.SpanContext().TraceID()] = append(sent, sql)
}

// perRequest reports whether every request sends sql: it opens or scopes a transaction, or finds out who is asking and
// what they may do. The budget is about what the list itself reads.
func perRequest(sql string) bool {
	for _, start := range []string{"begin", "commit", "rollback", "select set_config("} {
		if strings.HasPrefix(sql, start) {
			return true
		}
	}
	for _, who := range []string{"from membership", "from account", "from unit u join institution", "from staff s", "from staff_assignment"} {
		if strings.Contains(strings.Join(strings.Fields(sql), " "), who) {
			return true
		}
	}
	return false
}

func (s *statements) during(ctx context.Context, api http.Handler, request func(traced http.Handler)) []string {
	ctx, span := otel.Tracer("capacity").Start(ctx, "list")
	defer span.End()
	id := span.SpanContext().TraceID()
	s.mu.Lock()
	s.sent[id] = nil
	s.mu.Unlock()
	request(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { api.ServeHTTP(w, r.WithContext(ctx)) }))
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.sent[id]
}

// longLists holds a list of 200 rows to its budget of statements, and to the same number as a list of 10.
func longLists(t *testing.T, s packed, out school, counted *statements) {
	t.Helper()
	for _, list := range []struct{ who, path string }{
		{"office", "/people/students"},
		{"office", "/roster/enrolments"},
		{"treasurer", "/finance/savings/accounts"},
	} {
		sent := func(limit int) []string {
			rows := 0
			n := counted.during(t.Context(), s.api, func(traced http.Handler) {
				desk := s.seeder
				desk.t, desk.api = t, traced
				rows = len(desk.get(out.accounts[list.who], s.unit, fmt.Sprintf("%s?limit=%d", list.path, limit))["items"].([]any))
			})
			if rows != limit {
				t.Fatalf("%s returned %d rows, want %d", list.path, rows, limit)
			}
			return n
		}
		sent(10) // the first request may also read the session
		short, long := sent(10), sent(200)
		t.Logf("%s: %d statements for 10 rows, %d for 200", list.path, len(short), len(long))
		if len(long) == 0 || len(long) > listStatements || len(long) != len(short) {
			t.Errorf("%s: %d statements for 200 rows and %d for 10, want the same and at most %d:\n%s", list.path, len(long), len(short), listStatements, strings.Join(short, "\n"))
		}
	}
}

// officeMorning is what the office reads while the classes work.
func officeMorning(t *testing.T, s packed, out school, day value.Date, classes [40]value.ID) {
	t.Helper()
	const rounds = 40
	desk := s.seeder
	desk.t = t
	timed := func(who, path string) time.Duration {
		before := time.Now()
		desk.get(out.accounts[who], s.unit, path)
		return time.Since(before)
	}
	samples := func() []time.Duration { return make([]time.Duration, 0, rounds) }
	search, students, enrolments, groups, invoices, report := samples(), samples(), samples(), samples(), samples(), samples()
	for i := range rounds {
		search = append(search, timed("office", "/people/students?q=murid"))
		students = append(students, timed("office", "/people/students?limit=200"))
		enrolments = append(enrolments, timed("office", "/roster/enrolments?classGroupId="+classes[i].String()))
		groups = append(groups, timed("office", "/roster/class-groups?limit=200"))
		invoices = append(invoices, timed("treasurer", "/finance/fee-invoices?limit=200"))
		if i%4 == 0 {
			report = append(report, timed("treasurer", fmt.Sprintf("/finance/savings/reports/unit?from=%s&to=%s", day, day)))
		}
	}
	latencies(t, "search students", search, ordinaryRead)
	latencies(t, "list 200 students", students, ordinaryRead)
	latencies(t, "list enrolments", enrolments, ordinaryRead)
	latencies(t, "list classes", groups, ordinaryRead)
	latencies(t, "list bills", invoices, ordinaryRead)
	latencies(t, "unit report, busy morning", report, unitReport)
}

const monthlyFee = 350000

// billFirstPupils gives the first pupil of every class a guardian who agreed to be billed, and one open bill.
func billFirstPupils(t *testing.T, d *testpg.Database, s packed, out school, day value.Date) []string {
	t.Helper()
	year := s.get(out.accounts["treasurer"], s.unit, "/roster/school-years?limit=5")["items"].([]any)[0].(map[string]any)
	consent := portalConsent{notice: value.NewID(), purpose: value.NewID(), on: day}
	b := &pgx.Batch{}
	b.Queue("INSERT INTO privacy.notice(id,foundation_id,version,effective_from,title,body,published_by,submission_key) VALUES($1,$2,2,$3,'Pemberitahuan tagihan',repeat('x',100),'seed','fee')", consent.notice, s.foundation, day)
	b.Queue("INSERT INTO privacy.consent_purpose(id,foundation_id,code,title,description,submission_key) VALUES ($1,$2,'fee_administration','Tagihan','Administrasi tagihan','fee')", consent.purpose, s.foundation)
	b.Queue(`INSERT INTO org.fee_authority(id,unit_id,revision,ownership,education_stream,allowed_fee_kinds,accept_voluntary,relief_approved,custody_approved,opening_approved,valid_from,valid_through,issuer,decree_number,decreed_on,jurisdiction,status,proposed_by,proposed_at,decided_by,decided_at,decision_note)
 VALUES ($1,$2,1,'private','sekolah','{spp}',false,true,true,false,$3,$4,'Pengurus yayasan','012/SK/2026',$3,'Dinas Contoh','approved',$5,now(),$6,now(),'Sesuai SK')`,
		value.NewID(), s.unit, year["startsOn"], year["endsOn"], value.NewID(), value.NewID())
	var pupils []value.ID
	b.Queue(`SELECT DISTINCT ON (p.class_group_id) e.student_id FROM roster.placement p JOIN roster.enrolment e ON e.id=p.enrolment_id
 WHERE p.unit_id=$1 ORDER BY p.class_group_id,e.student_id`, s.unit).Query(func(rows pgx.Rows) (err error) {
		pupils, err = pgx.CollectRows(rows, pgx.RowTo[value.ID])
		return err
	})
	ownerExec(t, d, b)
	// Two operators share the work, because one may look up only so many guardians in an hour.
	operators := []value.ID{out.accounts["office"], out.accounts["office_2"]}
	for i, pupil := range pupils {
		guardian, authority := s.verifiedGuardian(operators[i%2], s.unit, pupil, fmt.Sprintf("Wali Contoh %02d", i+1), fmt.Sprintf("+62812111%05d", i+1), day)
		consent.give(t, d, s.unit, pupil, guardian, authority)
	}
	treasurer := out.accounts["treasurer"]
	plan := s.post(treasurer, s.unit, "/finance/fee-plans", fmt.Sprintf(`{"schoolYearId":%q,"feeCode":"spp","kind":"spp","title":"SPP bulanan","amount":%d,"schedule":{"opensOn":%q,"closesOn":%q,"eligibilityDay":%d,"dueDay":28}}`,
		s.year, monthlyFee, year["startsOn"], year["endsOn"], day.MidnightUTC().Day()))
	s.post(out.accounts["principal"], s.unit, fmt.Sprintf("/finance/fee-plans/%v/publish", plan["id"]), "", "If-Match", fmt.Sprintf(`"%v"`, plan["version"]))
	scope := fmt.Sprintf(`"feePlanId":%q,"occurrence":%q`, plan["id"], day.MidnightUTC().Format("2006-01"))
	preview := s.post(treasurer, s.unit, "/finance/fee-bill-runs/preview", "{"+scope+`,"scopeMode":"plan_eligible"}`)
	if preview["totalEligibleCount"] != float64(len(pupils)) {
		t.Fatalf("%v pupils can be billed, want %d", preview["totalEligibleCount"], len(pupils))
	}
	run := s.post(treasurer, s.unit, "/finance/fee-bill-runs", fmt.Sprintf(`{%s,"previewId":%q,"previewDigest":%q}`, scope, preview["previewId"], preview["previewDigest"]))
	issued := run["invoiceIds"].([]any)
	bills := make([]string, 0, len(issued))
	for _, id := range issued {
		bills = append(bills, id.(string))
	}
	if len(bills) != len(pupils) {
		t.Fatalf("issued %d bills, want %d", len(bills), len(pupils))
	}
	return bills
}

// feeDesk is one teller who takes every bill in cash, one family after the other.
func feeDesk(t *testing.T, s packed, out school, day value.Date, bills []string) {
	t.Helper()
	desk := s.seeder
	desk.t = t
	teller, treasurer := out.accounts["teller"], out.accounts["treasurer"]
	reads, payments := make([]time.Duration, 0, len(bills)), make([]time.Duration, 0, len(bills))
	for _, bill := range bills {
		before := time.Now()
		desk.get(teller, s.unit, "/finance/fee-invoices/"+bill)
		reads = append(reads, time.Since(before))
		before = time.Now()
		desk.post(teller, s.unit, "/finance/fee-payments", fmt.Sprintf(`{"amount":%d,"channel":"cash","receivedOn":%q,"allocations":[{"feeInvoiceId":%q,"amount":%d}]}`, monthlyFee, day, bill, monthlyFee))
		payments = append(payments, time.Since(before))
	}
	latencies(t, "open a bill", reads, ordinaryRead)
	latencies(t, "fee payment", payments, moneyWrite)
	total := monthlyFee * len(bills)
	handover := desk.post(teller, s.unit, "/finance/fee-handovers", `{"stream":"fees"}`)
	if handover["expectedAmount"] != float64(total) {
		t.Fatalf("the teller holds %v, want %d", handover["expectedAmount"], total)
	}
	settled := desk.post(treasurer, s.unit, fmt.Sprintf("/finance/fee-handovers/%v/count", handover["id"]), fmt.Sprintf(`{"countedAmount":%d}`, total), "If-Match", fmt.Sprintf(`"%v"`, handover["version"]))
	if settled["status"] != "settled" {
		t.Fatalf("fee handover is %v, want settled", settled["status"])
	}
}

// booksAgree recomputes every balance from its postings, and the cash of the day from what pupils and families paid.
func booksAgree(t *testing.T, d *testpg.Database, s packed, out school, day value.Date, fees int) {
	t.Helper()
	var unbalanced, drifted, received int
	if err := d.Owner.QueryRow(t.Context(), `SELECT
 (SELECT count(*) FROM (SELECT journal_id FROM finance.ledger_posting WHERE unit_id=$1 GROUP BY journal_id HAVING sum(amount)<>0) j),
 (SELECT count(*) FROM finance.ledger_account a WHERE a.unit_id=$1 AND abs(a.balance)<>abs(coalesce((SELECT sum(amount) FROM finance.ledger_posting p WHERE p.account_id=a.id),0))),
 (SELECT coalesce(sum(amount),0) FROM finance.fee_receipt WHERE unit_id=$1)`, s.unit).Scan(&unbalanced, &drifted, &received); err != nil {
		t.Fatal(err)
	}
	if unbalanced != 0 || drifted != 0 || received != fees {
		t.Fatalf("%d unbalanced journals, %d drifted accounts, %d in fee receipts, want 0, 0 and %d", unbalanced, drifted, received, fees)
	}
	books := s.get(out.accounts["treasurer"], s.unit, "/finance/savings/reports/reconciliation?asOfDate="+day.String())
	if books["differenceAmount"] != 0.0 || books["physicalDifference"] != 0.0 || books["studentSavingsTotal"] != 5000000.0 || books["safeCountedAmount"] != 5000000.0 {
		t.Fatalf("the savings books do not agree with the cash: %v", books)
	}
}

const (
	foundationUnits = 20
	historyDays     = 20
)

// growFoundation repeats the school's day of savings on the 20 days before it, then copies the school to the other
// units of the foundation. The copies only feed the reports, so they skip the checks that postings pass on their way in.
const growFoundation = `DO $grow$
DECLARE school uuid := '%s'; step record;
BEGIN
 SET LOCAL session_replication_role = replica;
 INSERT INTO org.unit(id,name,institution_id,level)
  SELECT md5(id::text||n)::uuid, name||' '||n+1, institution_id, level FROM org.unit, generate_series(1,%d) n WHERE id=school;
 FOR step IN
  SELECT c.table_name AS name, h.keys, string_agg(quote_ident(c.column_name),',' ORDER BY c.ordinal_position) AS cols,
   -- An account has one first posting, so every repeated posting names a predecessor.
   string_agg(CASE WHEN c.column_name='prev_posting_id' THEN 'md5(''before''||id||n)::uuid'
    WHEN c.column_name=ANY(h.keys) THEN format('md5(''past''||%%I||n)::uuid',c.column_name)
    WHEN c.column_name='posted_on' THEN 'posted_on-n' ELSE quote_ident(c.column_name) END,',' ORDER BY c.ordinal_position) AS past,
   string_agg(CASE WHEN c.data_type='uuid' THEN format('md5(%%I::text||n)::uuid',c.column_name) ELSE quote_ident(c.column_name) END,',' ORDER BY c.ordinal_position) AS copy
  FROM information_schema.columns c JOIN (VALUES (1,'ledger_journal','{id,source_ref}'::text[]),(2,'ledger_posting','{id,journal_id}'),
   (3,'ledger_account','{}'),(4,'savings_account','{}'),(5,'day_close','{}'),(6,'handover','{}')) h(place,name,keys) ON h.name=c.table_name
  WHERE c.table_schema='finance' AND c.is_generated='NEVER' GROUP BY h.place,c.table_name,h.keys ORDER BY h.place
 LOOP
  IF step.keys<>'{}' THEN
   EXECUTE format('INSERT INTO finance.%%1$I(%%2$s) SELECT %%3$s FROM finance.%%1$I, generate_series(1,%d) n WHERE unit_id=%%4$L', step.name, step.cols, step.past, school);
  END IF;
  EXECUTE format('INSERT INTO finance.%%1$I(%%2$s) SELECT %%3$s FROM finance.%%1$I, generate_series(1,%d) n WHERE unit_id=%%4$L', step.name, step.cols, step.copy, school);
 END LOOP;
END $grow$`

// foundationMorning opens the figures of a month for one school and for a foundation of 20 schools of its size.
func foundationMorning(t *testing.T, d *testpg.Database, s packed, out school, day value.Date) {
	t.Helper()
	if _, err := d.Owner.Exec(t.Context(), fmt.Sprintf(growFoundation, s.unit, foundationUnits-1, historyDays, foundationUnits-1)); err != nil {
		t.Fatal(err)
	}
	var units []value.ID
	rows, err := d.Owner.Query(t.Context(), "SELECT u.id FROM org.unit u JOIN org.institution i ON i.id=u.institution_id WHERE i.foundation_id=$1", s.foundation)
	if err == nil {
		units, err = pgx.CollectRows(rows, pgx.RowTo[value.ID])
	}
	if err != nil {
		t.Fatal(err)
	}
	entitle(t, d, s.foundation, slices.DeleteFunc(slices.Clone(units), func(id value.ID) bool { return id == s.unit }))
	board := value.NewID()
	b := &pgx.Batch{}
	b.Queue("INSERT INTO auth.account(id,clerk_user_id,kind,foundation_id) VALUES ($1,$2,'board',$3)", board, board.String(), s.foundation)
	b.Queue("INSERT INTO access.board_grant(foundation_id,account_id,created_at) VALUES ($1,$2,now())", s.foundation, board)
	for _, unit := range units {
		b.Queue("INSERT INTO access.membership(unit_id,account_id,foundation_id,read_only) VALUES ($1,$2,$3,true)", unit, board, s.foundation)
		b.Queue("INSERT INTO access.membership_role(unit_id,account_id,role) VALUES ($1,$2,'foundation_board')", unit, board)
	}
	ownerExec(t, d, b)
	if _, err := d.Owner.Exec(t.Context(), "ANALYZE"); err != nil {
		t.Fatal(err)
	}
	const rounds = 20
	period := fmt.Sprintf("from=%s&to=%s", day.AddDays(-historyDays), day)
	one, all := make([]time.Duration, 0, rounds), make([]time.Duration, 0, rounds)
	for range rounds {
		before := time.Now()
		unit := s.get(out.accounts["treasurer"], s.unit, "/finance/savings/reports/unit?"+period)
		one = append(one, time.Since(before))
		if want := 5000000.0 * (historyDays + 1); unit["accountCount"] != 1000.0 || unit["totals"].(map[string]any)["closingBalance"] != want {
			t.Fatalf("the unit report shows %v accounts and %v, want 1000 and %.0f", unit["accountCount"], unit["totals"], want)
		}
		before = time.Now()
		report := s.call(http.MethodGet, board, value.ID{}, "/finance/foundation/savings/reports?asOfDate="+day.String()+"&"+period, "", "X-Foundation-ID", s.foundation.String())
		all = append(all, time.Since(before))
		if report["coverage"] != "complete" || len(report["items"].([]any)) != foundationUnits {
			t.Fatalf("the foundation report is %v for %d units", report["coverage"], len(report["items"].([]any)))
		}
	}
	latencies(t, "unit report, one month", one, unitReport)
	latencies(t, "foundation report, 20 units, one month", all, foundationReport)
}
