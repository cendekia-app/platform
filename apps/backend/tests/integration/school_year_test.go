//go:build integration

package integration

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/fx"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/config"
	"github.com/cendekia-app/platform/apps/backend/kernel/event"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules"
)

// yearWorld is a school whose clock moves, with the worker that carries events between the modules.
type yearWorld struct {
	reportWorld
	relay event.Relay
}

// newYearWorld is a school of the level whose last class is `last`, with every module of the year switched on.
func newYearWorld(t *testing.T, level string, last int) yearWorld {
	t.Helper()
	w := yearWorld{reportWorld: reportWorld{savingsWorld: savingsWorldOn(t, nil, "admission", "attendance", "academic", "grading")}}
	w.operator, w.head = w.subjects["operator"], w.principal("ketua")
	w.maths = w.member("maths", "teacher")
	w.enableTeller()
	w.exec(`UPDATE entitlement.agreement SET ends_on='2028-12-31' WHERE foundation_id=(SELECT foundation_id FROM auth.account LIMIT 1)`)
	w.exec(`UPDATE entitlement.activation SET ends_on='2028-12-31' WHERE unit_id=$1`, w.unit)
	w.exec(`UPDATE org.unit SET level=$2 WHERE id=$1`, w.unit, level)
	w.exec(`UPDATE roster.grade_level SET code='first',name='Kelas '||$2::int,position=$2 WHERE unit_id=$1`, w.unit, last-2)
	for i := last - 1; i <= last; i++ {
		w.exec(`INSERT INTO roster.grade_level(id,unit_id,code,name,position) VALUES ($1,$2,$3,'Kelas '||$4::int,$4)`, value.NewID(), w.unit, fmt.Sprintf("g%d", i), i)
	}
	w.exec(`UPDATE roster.homeroom_assignment SET effective_from='2027-01-04' WHERE unit_id=$1`, w.unit)
	for _, flag := range []string{"admission.office", "attendance.daily_register", "grading.report_cards", "roster.rollover", "finance.teller_deposit", "finance.cash_custody", "finance.payout", "finance.fees", "org.fee_authority_approval"} {
		w.exec(`INSERT INTO flag.feature_flags(key,unit_id,enabled) VALUES ($1,$2,true)`, flag, w.unit)
	}

	mods := make([]fx.Option, 0, len(servingModules)+3)
	mods = append(mods, modules.BindRelations, fx.Replace(fx.Annotate(w.clock, fx.As(new(value.Clock)))),
		fx.Decorate(func(c config.Config) config.Config {
			c.PrivacyEnabled, c.PrivacyConsentEnabled = true, true
			return c
		}))
	for _, m := range servingModules {
		mods = append(mods, m)
	}
	log := slog.New(slog.NewJSONHandler(w.logs, nil))
	w.router = signedInHandlerWithLog(t, w.db.AppURL, log, mods...)
	worker := fx.New(app.Kernel(t.Context(), testConfig(w.db.WorkerURL), log), fx.NopLogger, testAuth, fx.Options(mods...), fx.Populate(&w.relay.Bus))
	if err := worker.Start(t.Context()); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _, worker = worker.Stop(context.WithoutCancel(t.Context())), nil })
	pool, err := pgxpool.New(t.Context(), w.db.WorkerURL)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	w.relay.Pool, w.relay.Log = pool, log
	schemas, err := w.db.Owner.Query(t.Context(), `SELECT schemaname FROM pg_tables WHERE tablename='outbox' ORDER BY 1`)
	if err != nil {
		t.Fatal(err)
	}
	for schemas.Next() {
		var s string
		if err := schemas.Scan(&s); err != nil {
			t.Fatal(err)
		}
		w.relay.Schemas = append(w.relay.Schemas, s)
	}
	return w
}

// deliver runs the worker until no event is left, and expects every handler to take every event.
func (w yearWorld) deliver() {
	w.t.Helper()
	for range 20 {
		n, err := w.relay.RunOnce(w.t.Context())
		if err != nil {
			w.t.Fatalf("after %s: %v", w.last, err)
		}
		if n == 0 {
			break
		}
	}
	for _, s := range w.relay.Schemas {
		if n := w.count(`SELECT count(*) FROM ` + s + `.outbox WHERE published_at IS NULL`); n != 0 {
			w.t.Fatalf("after %s: %d events of %s wait\n%s", w.last, n, s, w.logs)
		}
	}
}

func (w yearWorld) on(day string) {
	w.t.Helper()
	at, err := time.Parse(time.DateOnly, day)
	if err != nil {
		w.t.Fatal(err)
	}
	w.clock.now = at.Add(3 * time.Hour)
}

func (w yearWorld) get(who, path string) map[string]any {
	w.t.Helper()
	return w.must(w.call(who, "GET", path, ""), 200)
}

func (w yearWorld) grade(position int) (id string) {
	w.t.Helper()
	if err := w.db.Owner.QueryRow(w.t.Context(), `SELECT id::text FROM roster.grade_level WHERE unit_id=$1 AND position=$2`, w.unit, position).Scan(&id); err != nil {
		w.t.Fatal(err)
	}
	return id
}

// only returns the one row of a list that matches, and fails when there is none.
func (w yearWorld) only(list []map[string]any, key, want string) map[string]any {
	w.t.Helper()
	for _, r := range list {
		if fmt.Sprint(r[key]) == want {
			return r
		}
	}
	w.t.Fatalf("%s: no row with %s %s in %v", w.last, key, want, list)
	return nil
}

// TestOneStudentThroughTheYear follows one pupil from the application to the certificate through every module, on one
// student record: admission, a class, fees, savings, attendance, two report cards, graduation and the payout.
func TestOneStudentThroughTheYear(t *testing.T) {
	t.Parallel()
	for _, school := range []struct {
		level string
		last  int
	}{{"mi", 6}, {"smp", 9}, {"smk", 12}} {
		t.Run(school.level, func(t *testing.T) {
			t.Parallel()
			throughTheYear(newYearWorld(t, school.level, school.last), school.last)
		})
	}
}

func throughTheYear(w yearWorld, last int) {
	t := w.t
	t.Helper()
	treasurer, teller := w.subjects["treasurer"], w.subjects["teller"]

	// February: next year is planned and the family applies for the last class, as a transfer.
	year := w.must(w.call(w.operator, "POST", "/roster/school-years", `{"name":"2027/2028","startsOn":"2027-07-01","endsOn":"2028-06-30","semesters":[{"number":1,"startsOn":"2027-07-12","endsOn":"2027-12-18"},{"number":2,"startsOn":"2028-01-03","endsOn":"2028-06-30"}]}`), 201)
	yearID, first := fmt.Sprint(year["id"]), fmt.Sprint(rows(year, "semesters")[0]["id"])
	second := fmt.Sprint(rows(year, "semesters")[1]["id"])
	class := map[string]string{}
	for name, c := range map[string]struct {
		grade   int
		teacher string
	}{"nextA": {last - 1, "homeroom_b"}, "nextB": {last - 1, "homeroom_b"}, "final": {last, "homeroom_a"}} {
		class[name] = w.id(w.must(w.call(w.operator, "POST", "/roster/class-groups", fmt.Sprintf(`{"schoolYearId":"%s","gradeLevelId":"%s","name":"%d%s","homeroomStaffId":"%s"}`, yearID, w.grade(c.grade), c.grade, name[4:], w.staff[c.teacher])), 201)).String()
	}
	wave := "/admission/intakes/" + w.id(w.must(w.call(w.operator, "POST", "/admission/intakes", fmt.Sprintf(`{"name":"Pindahan","schoolYearId":"%s","gradeLevelId":"%s","opensOn":"2027-02-01","endsOn":"2027-02-28","seats":1,"order":"registered","documents":[]}`, yearID, w.grade(last))), 201)).String()
	w.must(w.write(w.head, "POST", wave, "/open", ""), 200)
	application := w.id(w.must(w.call(w.operator, "POST", wave+"/applications", family("Sari Dewi", "2013-05-01", "", `,"previousSchool":"Sekolah Lama"`)), 201)).String()
	w.must(w.write(w.operator, "POST", wave, "/selection", `{"offerUntil":"2027-02-20"}`), 200)
	w.must(w.call(w.head, "POST", wave+"/selection/approve", "", "If-Match", match(w.get(w.operator, wave+"/selection"))), 200)
	w.must(w.write(w.operator, "POST", "/admission/applications/"+application, "/accept", ""), 200)
	enrolled := w.must(w.write(w.operator, "POST", wave, "/enrolments", `{"applicationIds":["`+application+`"]}`), 200)
	student := fmt.Sprint(rows(enrolled, "rows")[0]["studentId"])
	w.deliver()

	// The office checks the guardian once: authority, PIN and the consent to be billed.
	link := rows(w.get(w.operator, "/people/students/"+student+"/guardians"), "items")[0]
	guardian := fmt.Sprint(link["guardianId"])
	verified := w.must(w.call(w.operator, "PATCH", fmt.Sprintf("/people/guardian-links/%v", link["id"]), `{"authority":{"basis":"parental_authority","document":"birth_certificate","seenOn":"2027-02-12","validFrom":"2027-02-12"}}`, "If-Match", match(link)), 200)
	w.must(w.call(w.operator, "POST", "/people/guardians/"+guardian+"/pin", `{"pin":"739214","pinConfirmation":"739214"}`), 200)
	w.consent(student, guardian, fmt.Sprint(verified["authorityId"]))
	w.must(w.call(w.operator, "POST", "/roster/enrolments", fmt.Sprintf(`{"studentId":"%s","semesterId":"%s","classGroupId":"%s","effectiveFrom":"2027-07-12"}`, student, first, class["final"])), 201)

	// June and July: the school closes one year and opens the next. The new pupil is not part of that plan.
	w.on("2027-06-25")
	w.openNextYear(w.year2026(), "", map[string]string{w.classes["homeroom_a"].String(): class["nextA"], w.classes["homeroom_b"].String(): class["nextB"]}, "2027-07-01")
	w.deliver()

	// July: school fees, savings and the first day in class.
	w.on("2027-07-19")
	invoice := w.bill(yearID, class["final"])
	receipt := w.must(w.call(teller, "POST", "/finance/fee-payments", fmt.Sprintf(`{"amount":350000,"channel":"cash","receivedOn":"2027-07-19","allocations":[{"feeInvoiceId":"%s","amount":350000}]}`, invoice)), 201)
	if receipt["studentId"] != student {
		t.Errorf("the receipt is for %v", receipt["studentId"])
	}
	account := fmt.Sprint(w.only(rows(w.get(treasurer, "/finance/savings/accounts?classGroupId="+class["final"]), "items"), "studentId", student)["id"])
	w.must(w.call(teller, "POST", "/finance/savings/deposits/teller", fmt.Sprintf(`{"accountId":"%s","amount":50000}`, account)), 201)
	w.toSafe(teller, treasurer, 50000)
	homeroom := w.subjects["homeroom_a"]
	calendar := w.id(w.must(w.call(w.operator, "POST", "/setting/policy-changes", `{"key":"attendance.calendar_confirmed","value":{"boolean":true},"effectiveFrom":"2027-07-19","reason":"Kalender tahun ajaran baru"}`), 201))
	w.must(w.call(w.head, "POST", "/setting/policy-changes/"+calendar.String()+"/approve", "{}"), 200)
	register := "/attendance/class-groups/" + class["final"] + "/register-preview?day=2027-07-19"
	w.must(w.call(homeroom, "POST", "/attendance/registers", fmt.Sprintf(`{"classGroupId":"%s","day":"2027-07-19","basis":"%v","marks":[{"studentId":"%s","status":"hadir","late":false}]}`, class["final"], w.get(homeroom, register)["basis"], student)), 201)

	// December and June: two report cards from the same subject teacher.
	maths := w.subject("MTK", "Matematika", "score", 1)
	taught := rows(w.must(w.call(w.operator, "PUT", "/academic/classes/"+class["final"]+"/teaching", fmt.Sprintf(`{"schoolYearId":"%s","items":[{"subjectId":"%s","staffId":"%s"}]}`, yearID, maths, w.staff["maths"]), "If-Match", `"0"`), 200), "items")[0]["id"]
	w.on("2027-12-17")
	w.reportCard(taught, class["final"], first, student)
	w.on("2028-01-03")
	if n := w.must(w.call(w.operator, "POST", "/roster/semesters/"+second+"/continue", ""), 200)["placed"]; n != float64(5) {
		t.Errorf("%v pupils go on to semester 2, want 5", n)
	}
	w.on("2028-06-16")
	w.reportCard(taught, class["final"], second, student)

	// The last class graduates and the year closes. Savings are a warning, not a debt.
	w.on("2028-06-20")
	w.openNextYear(yearID, class["final"], nil, "2028-07-01")
	w.deliver()
	if s := w.get(w.operator, "/people/students/"+student); s["status"] != "graduated" || s["statusSince"] != "2028-06-20" {
		t.Errorf("after graduation: %v since %v", s["status"], s["statusSince"])
	}
	if rec := w.call(homeroom, "GET", "/people/students/"+student, ""); rec.Code != 404 {
		t.Errorf("last year's homeroom teacher still reads the pupil: %d", rec.Code)
	}

	// July: the family collects the savings and the account closes.
	due := w.only(rows(w.get(treasurer, "/finance/savings/due-payouts"), "items"), "studentId", student)
	if due["reason"] != "graduated" || due["amount"] != float64(50000) || due["blocked"] != nil {
		t.Errorf("due: %v", due)
	}
	paid := w.must(w.call(treasurer, "POST", "/finance/savings/payouts", fmt.Sprintf(`{"accountId":"%s","amount":50000,"channel":"teller_pin","guardianId":"%s","paidFromAccountId":"%s","pin":"739214"}`, account, guardian, w.cash("safe", nil))), 201)
	if paid["closedAccount"] != true || paid["studentId"] != student {
		t.Errorf("paid: %v", paid)
	}
	w.deliver()

	// One record holds the whole story, and the books agree with it.
	history := rows(w.get(w.operator, "/people/students/"+student+"/status-history"), "items")
	if len(history) != 2 {
		t.Errorf("history: %v", history)
	}
	if n := len(rows(w.get(w.head, "/grading/report-cards?studentId="+student), "items")); n != 2 {
		t.Errorf("%d report cards", n)
	}
	if n := w.count(`SELECT count(*) FROM people.student WHERE unit_id=$1 AND full_name='Sari Dewi'`, w.unit); n != 1 {
		t.Errorf("%d records of one child", n)
	}
	if strings.Contains(w.logs.String(), "Sari Dewi") || strings.Contains(w.logs.String(), `"level":"ERROR"`) {
		t.Errorf("the log names the child or reports an error:\n%s", w.logs)
	}
}

func (w yearWorld) year2026() string {
	w.t.Helper()
	return fmt.Sprint(w.only(rows(w.get(w.operator, "/roster/school-years"), "items"), "status", "active")["id"])
}

// consent records that the guardian agreed to be billed.
func (w yearWorld) consent(student, guardian, authority string) {
	w.t.Helper()
	notice, purpose := value.NewID(), value.NewID()
	w.exec(`INSERT INTO privacy.consent_roles(foundation_id,effective_from,controller_ref,processor_ref) SELECT foundation_id,'2026-01-01',uuidv7(),uuidv7() FROM auth.account WHERE id=$1`, w.subjects["treasurer"])
	w.exec(`INSERT INTO privacy.notice(id,foundation_id,version,effective_from,title,body,published_by,submission_key) SELECT $2,foundation_id,1,'2027-01-01','Pemberitahuan',repeat('x',100),'system','notice' FROM auth.account WHERE id=$1`, w.subjects["treasurer"], notice)
	w.exec(`INSERT INTO privacy.consent_purpose(id,foundation_id,code,title,description,submission_key) SELECT $2,foundation_id,'fee_administration','Penagihan','Penagihan biaya sekolah','purpose' FROM auth.account WHERE id=$1`, w.subjects["treasurer"], purpose)
	w.must(w.call(w.operator, "POST", "/privacy/consent-decisions", fmt.Sprintf(`{"studentId":"%s","guardianId":"%s","authorityId":"%s","purposeId":"%s","decision":"given","noticeId":"%s","evidence":"witnessed_in_person","decidedOn":"2027-02-12"}`, student, guardian, authority, purpose, notice)), 201)
}

// bill puts a monthly fee in force under an approved decree and bills the class for July. It returns the one bill.
func (w yearWorld) bill(year, class string) string {
	w.t.Helper()
	w.exec(`INSERT INTO org.fee_authority(id,unit_id,revision,ownership,education_stream,allowed_fee_kinds,accept_voluntary,relief_approved,custody_approved,opening_approved,valid_from,valid_through,issuer,decree_number,decreed_on,jurisdiction,status,proposed_by,proposed_at,decided_by,decided_at,decision_note)
 VALUES ($1,$2,1,'private','sekolah','{spp}',true,true,true,false,'2027-07-01','2028-06-30','Pengurus yayasan','012/SK/2027','2027-07-01','Dinas Contoh','approved',$3,now(),$4,now(),'Sesuai SK')`, value.NewID(), w.unit, value.NewID(), value.NewID())
	treasurer := w.subjects["treasurer"]
	fee := w.must(w.call(treasurer, "POST", "/finance/fee-plans", fmt.Sprintf(`{"schoolYearId":"%s","feeCode":"spp","kind":"spp","title":"SPP bulanan","amount":350000,"schedule":{"opensOn":"2027-07-01","closesOn":"2028-06-30","eligibilityDay":15,"dueDay":28}}`, year)), 201)
	w.must(w.call(w.head, "POST", fmt.Sprintf("/finance/fee-plans/%v/publish", fee["id"]), "", "If-Match", match(fee)), 200)
	preview := w.must(w.call(treasurer, "POST", "/finance/fee-bill-runs/preview", fmt.Sprintf(`{"feePlanId":"%v","occurrence":"2027-07","scopeMode":"class_groups","classGroupIds":["%s"]}`, fee["id"], class)), 200)
	run := w.must(w.call(treasurer, "POST", "/finance/fee-bill-runs", fmt.Sprintf(`{"feePlanId":"%v","occurrence":"2027-07","previewId":"%v","previewDigest":"%v"}`, fee["id"], preview["previewId"], preview["previewDigest"])), 201)
	ids, _ := run["invoiceIds"].([]any)
	if len(ids) != 1 {
		w.t.Fatalf("bills: %v from %v", run, preview)
	}
	return fmt.Sprint(ids[0])
}

// cash is the account of the safe, or of the cash a staff member answers for.
func (w yearWorld) cash(kind string, holder any) (id string) {
	w.t.Helper()
	if err := w.db.Owner.QueryRow(w.t.Context(), `SELECT id::text FROM finance.ledger_account WHERE unit_id=$1 AND kind='custody_cash' AND holder_kind=$2 AND holder_id IS NOT DISTINCT FROM $3`, w.unit, kind, holder).Scan(&id); err != nil {
		w.t.Fatalf("cash of the %s: %v", kind, err)
	}
	return id
}

// toSafe hands the teller's cash to the treasurer, who counts it.
func (w yearWorld) toSafe(teller, treasurer string, amount int) {
	w.t.Helper()
	handover := w.must(w.call(teller, "POST", "/finance/savings/handovers", fmt.Sprintf(`{"custodyAccountId":"%s"}`, w.cash("staff", w.staff["teller"]))), 201)
	if got := w.must(w.call(treasurer, "POST", fmt.Sprintf("/finance/savings/handovers/%v/count", handover["id"]), fmt.Sprintf(`{"countedAmount":%d}`, amount), "If-Match", match(handover)), 200); got["status"] != "closed" {
		w.t.Fatalf("count: %v", got)
	}
}

// reportCard scores the pupil, completes the report and has the principal publish it.
func (w yearWorld) reportCard(teaching any, class, semester, student string) {
	w.t.Helper()
	homeroom := w.subjects["homeroom_a"]
	book, report := fmt.Sprintf("/grading/gradebooks/%v/%s", teaching, semester), "/grading/class-reports/"+class+"/"+semester
	scores := make([]string, 0, 2)
	for _, a := range rows(w.must(w.write(w.maths, "PUT", book, "/plan", plan), 200), "plan") {
		scores = append(scores, fmt.Sprintf(`{"studentId":"%s","assessmentId":"%v","score":88}`, student, a["id"]))
	}
	w.must(w.write(w.maths, "PATCH", book, "/scores", `{"scores":[`+strings.Join(scores, ",")+`],"descriptions":[]}`), 200)
	w.must(w.write(w.maths, "POST", book, "/submit", ""), 200)
	w.must(w.write(homeroom, "PATCH", report, "", fmt.Sprintf(`{"items":[{"studentId":"%s","sick":0,"excused":0,"unexcused":0,"note":"Rajin","cocurricular":"","activities":[]}]}`, student)), 200)
	w.must(w.write(homeroom, "POST", report, "/submit", ""), 200)
	w.must(w.write(w.head, "POST", report, "/publish", ""), 200)
}

// openNextYear plans, submits and opens the year after source: moves send a class to its next one, and the graduating
// class leaves on the day the plan is made.
func (w yearWorld) openNextYear(source, graduating string, moves map[string]string, opens string) {
	w.t.Helper()
	plan := w.must(w.call(w.operator, "POST", "/roster/year-rollovers", fmt.Sprintf(`{"sourceYearId":"%s"}`, source)), 201)
	path := "/roster/year-rollovers/" + w.id(plan).String()
	for from, to := range moves {
		w.must(w.write(w.operator, "POST", path, "/decisions", fmt.Sprintf(`{"sourceClassGroupId":"%s","outcome":"promote","targetClassGroupId":"%s"}`, from, to)), 200)
	}
	if graduating != "" {
		w.must(w.write(w.operator, "POST", path, "/decisions", fmt.Sprintf(`{"sourceClassGroupId":"%s","outcome":"graduate","decisionReference":"SK-1","graduatesOn":"%s"}`, graduating, w.clock.now.Format(time.DateOnly))), 200)
	}
	w.must(w.write(w.operator, "POST", path, "/submit", ""), 200)
	w.on(opens)
	w.must(w.write(w.head, "POST", path, "/lock", `{"approvalReference":"SK-9","acknowledgeWarnings":true}`), 200)
}
