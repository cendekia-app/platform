//go:build e2e

package live

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"go.uber.org/fx"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/entitlement"
	"github.com/cendekia-app/platform/apps/backend/tests/testpg"
)

// guardianPIN is every seeded guardian's PIN. Synthetic.
const guardianPIN = "739214"

var unitNames = [2]string{"SD Contoh Harapan", "SMP Contoh Harapan"}

type seededStudent struct {
	Name      string   `json:"name"`
	Guardian  string   `json:"guardian"`
	ID        value.ID `json:"studentId"`
	AccountID value.ID `json:"accountId"`
	guardian  string   // guardian ID
	authority string   // the guardian's verified authority
}

type school struct {
	mts           map[string]mtsUnit
	foundation    value.ID
	units         [2]value.ID
	accounts      map[string]value.ID
	classes       map[string]value.ID
	students      map[string][]seededStudent // by class name
	closing       [2]value.ID                // units of another foundation whose year ended yesterday
	preschool     value.ID                   // a kindergarten of its own foundation
	madrasah      value.ID                   // an MI of its own foundation
	diniyah       value.ID                   // an MDT Ula of its own foundation
	pesantren     value.ID                   // a pesantren of its own foundation
	inclusive     value.ID                   // a primary school with learning plans, of its own foundation
	course        value.ID                   // a learning centre with courses and Paket B, of its own foundation
	coop          value.ID                   // an SMP with a cooperative, of its own foundation
	canteen       value.ID                   // an MTs that keeps pocket money, of its own foundation
	vocational    value.ID                   // an SMK of its own foundation
	international value.ID                   // an SMP with a foreign curriculum, of its own foundation
	office        value.ID                   // the office of a foundation
	paying        value.ID                   // the school of that foundation
	nextSchool    value.ID                   // the primary school beside the kindergarten
	nextOffice    value.ID                   // the office of their foundation
}

// fixture is what a spec needs to know about the school.
func (s school) fixture() map[string]any {
	return map[string]any{
		"mts":        s.mts,
		"foundation": s.foundation, "units": s.units, "accounts": s.accounts, "classes": s.classes, "students": s.students, "closing": s.closing, "preschool": s.preschool, "madrasah": s.madrasah, "diniyah": s.diniyah, "pesantren": s.pesantren, "inclusive": s.inclusive, "course": s.course, "canteen": s.canteen, "coop": s.coop, "vocational": s.vocational, "international": s.international, "office": s.office, "paying": s.paying, "nextSchool": s.nextSchool, "nextOffice": s.nextOffice, "guardianPin": guardianPIN,
	}
}

type seeder struct {
	t   *testing.T
	api http.Handler
	idp identity
}

// post records something through the real operation, as that account in unit.
func (s seeder) post(account, unit value.ID, path, body string, headers ...string) map[string]any {
	s.t.Helper()
	return s.call(http.MethodPost, account, unit, path, body, headers...)
}

func (s seeder) get(account, unit value.ID, path string) map[string]any {
	s.t.Helper()
	return s.call(http.MethodGet, account, unit, path, "")
}

func (s seeder) call(method string, account, unit value.ID, path, body string, headers ...string) map[string]any {
	s.t.Helper()
	rec := s.response(method, account, unit, path, body, headers...)
	var out map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		s.t.Fatalf("%s %s: %v", method, path, err)
	}
	return out
}

func (s seeder) response(method string, account, unit value.ID, path, body string, headers ...string) *httptest.ResponseRecorder {
	s.t.Helper()
	req, rec := s.request(method, account, unit, path, body, headers...)
	// "Expect-Status" names one more status the caller accepts.
	if rec.Code != http.StatusOK && rec.Code != http.StatusCreated && fmt.Sprint(rec.Code) != req.Header.Get("Expect-Status") {
		s.t.Fatalf("%s %s: %d %s", method, path, rec.Code, rec.Body)
	}
	return rec
}

func (s seeder) request(method string, account, unit value.ID, path, body string, headers ...string) (*http.Request, *httptest.ResponseRecorder) {
	s.t.Helper()
	req := httptest.NewRequestWithContext(s.t.Context(), method, "/api/v1"+path, strings.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+s.idp.token(s.t, account))
	if unit != (value.ID{}) { // console staff act on no unit
		req.Header.Set(tenancy.Header, unit.String())
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Idempotency-Key", value.NewID().String())
	for i := 0; i+1 < len(headers); i += 2 {
		req.Header.Set(headers[i], headers[i+1])
	}
	rec := httptest.NewRecorder()
	s.api.ServeHTTP(rec, req)
	return req, rec
}

func (s seeder) create(account, unit value.ID, path, body string) value.ID {
	s.t.Helper()
	out := s.post(account, unit, path, body)
	id, err := value.ParseID(fmt.Sprint(out["id"]))
	if err != nil {
		s.t.Fatalf("POST %s: no id in %v", path, out)
	}
	return id
}

// seed builds one foundation with two units. The organisation, the school year,
// grade levels, the operator, memberships and sign-in accounts have no operation
// to create them here and are inserted as the owner; staff, classes, students,
// guardians, PINs, savings accounts and opening balances go through the api,
// permission checks included.
func seed(t *testing.T, d *testpg.Database, api http.Handler, idp identity) school {
	t.Helper()
	return seedWithClassHistory(t, d, api, idp, api)
}

func seedWithClassHistory(t *testing.T, d *testpg.Database, api http.Handler, idp identity, historical http.Handler) school {
	t.Helper()
	out := seedRoster(t, d, api, idp, historical, time.Now())
	s := seeder{t, api, idp}
	s.openAccounts(out)
	s.openingBalances(out)
	s.schoolWeek(out, value.Today(value.SystemClock{}))
	s.feeConsent(out)
	s.invitedSignIns(out)
	pastSubscription(t, d, out)
	lateBooks(t, d, out)
	openSignUp(t, d)
	return out
}

func seedRoster(t *testing.T, d *testpg.Database, api http.Handler, idp identity, historical http.Handler, now time.Time) school {
	t.Helper()
	s := seeder{t, api, idp}
	out := school{
		units: [2]value.ID{value.NewID(), value.NewID()}, accounts: map[string]value.ID{},
		classes: map[string]value.ID{}, students: map[string][]seededStudent{},
	}
	foundation, institution := value.NewID(), value.NewID()
	out.foundation = foundation
	org := &pgx.Batch{}
	org.Queue("INSERT INTO org.foundation(id,name) VALUES($1,'Yayasan Contoh Harapan')", foundation)
	org.Queue("INSERT INTO org.institution(id,name,foundation_id) VALUES($1,'Perguruan Contoh Harapan',$2)", institution, foundation)
	for i, level := range []string{"sd", "smp"} {
		org.Queue("INSERT INTO org.unit(id,name,institution_id,level) VALUES($1,$2,$3,$4)", out.units[i], unitNames[i], institution, level)
	}
	// Who decides over the data and who processes it is agreed on paper; no login may write it.
	org.Queue("INSERT INTO privacy.consent_roles(foundation_id,effective_from,controller_ref,processor_ref) VALUES($1,'2026-01-01',$2,$3)", foundation, value.NewID(), value.NewID())
	ownerExec(t, d, org)
	for _, unit := range out.units {
		d.ClearSavings(t, unit)
	}
	entitle(t, d, foundation, out.units[:])

	// July to June, in two semesters that meet, so today is always inside the active year.
	start := now.Year()
	if now.Month() < time.July {
		start--
	}
	from := func(year int, month time.Month, day int) string {
		return time.Date(year, month, day, 0, 0, 0, 0, time.UTC).Format(time.DateOnly)
	}
	semesterStart := from(start, time.July, 1)
	years, semesters, grades := [2]value.ID{}, [2]value.ID{}, [2]value.ID{}
	calendar := &pgx.Batch{}
	for i, unit := range out.units {
		years[i], grades[i] = value.NewID(), value.NewID()
		first, second := value.NewID(), value.NewID()
		semesters[i] = first
		if now.Year() > start {
			semesters[i] = second
		}
		calendar.Queue(`INSERT INTO roster.school_year(id,unit_id,name,starts_on,ends_on,status) VALUES ($1,$2,$3,$4,$5,'active')`,
			years[i], unit, fmt.Sprintf("%d/%d", start, start+1), from(start, time.July, 1), from(start+1, time.June, 30))
		calendar.Queue(`INSERT INTO roster.semester(id,unit_id,school_year_id,number,starts_on,ends_on) VALUES ($1,$2,$3,1,$4,$5),($6,$2,$3,2,$7,$8)`,
			first, unit, years[i], from(start, time.July, 1), from(start, time.December, 31), second, from(start+1, time.January, 1), from(start+1, time.June, 30))
		calendar.Queue(`INSERT INTO roster.grade_level(id,unit_id,code,name,position) VALUES ($1,$2,$3,$4,$5)`,
			grades[i], unit, []string{"four", "seven"}[i], []string{"Kelas 4", "Kelas 7"}[i], []int{4, 7}[i])
		if i == 0 { // a grade above the first one, where children may be ranked by score
			calendar.Queue("INSERT INTO roster.grade_level(id,unit_id,code,name,position) VALUES ($1,$2,'five','Kelas 5',5)", value.NewID(), unit)
		}
		calendar.Queue("INSERT INTO flag.feature_flags(key,unit_id,enabled) VALUES ($1,$2,true)", "importer.reports", unit)
		for _, flag := range []string{"teller_deposit", "cash_custody", "day_close", "withdrawal", "deduction", "payout"} {
			calendar.Queue("INSERT INTO flag.feature_flags(key,unit_id,enabled) VALUES ($1,$2,true)", "finance."+flag, unit)
		}
		calendar.Queue("INSERT INTO flag.feature_flags(key,unit_id,enabled) VALUES ('search.timeline',$1,true),('search.automation',$1,true)", unit)
		calendar.Queue("INSERT INTO flag.feature_flags(key,unit_id,enabled) VALUES ('attendance.devices',$1,true)", unit)
		calendar.Queue("INSERT INTO flag.feature_flags(key,unit_id,enabled) VALUES ('attendance.daily_register',$1,true),('finance.fees',$1,true),('finance.bank_statements',$1,true),('finance.online_payments',$1,true),('finance.guardian_fee_web',$1,true),('org.fee_authority_approval',$1,true),('admission.office',$1,true),('grading.report_cards',$1,true),('communication.announcements',$1,true),('people.cards',$1,true),('people.biodata',$1,true),('academic.timetable',$1,true),('importer.school_copy',$1,true),('exam.paper_exams',$1,true),('learning.class_work',$1,true),('access.family_portal',$1,true),('billing.subscription_invoices',$1,true),('admission.online',$1,true),('access.student_accounts',$1,true),('communication.family_messages',$1,true),('attendance.leave_notices',$1,true),('affairs.student_life',$1,true),('affairs.counselling',$1,true),('administration.office',$1,true),('accounting.books',$1,true),('quality.leadership',$1,true),('consolidation.foundation',$1,true),('exam.screen_exams',$1,true),('exam.locked_browser',$1,true),('learning.online_work',$1,true),('library.circulation',$1,true),('hr.staff_office',$1,true),('payroll.pay_runs',$1,true),('integration.api',$1,true),('billing.help_guides',$1,true),('billing.support_questions',$1,true)", unit)
	}
	if now.Year() > start {
		semesterStart = from(start+1, time.January, 1)
	}
	ownerExec(t, d, calendar)

	// account gives someone a sign-in; member gives them a role in a unit.
	account := func(role, kind string, staff, f *value.ID) value.ID {
		id := value.NewID()
		out.accounts[role] = id
		b := &pgx.Batch{}
		b.Queue("INSERT INTO auth.account(id,clerk_user_id,kind,staff_id,foundation_id) VALUES($1,$2,$3,$4,$5)", id, id.String(), kind, staff, f)
		ownerExec(t, d, b)
		return id
	}
	member := func(id, unit value.ID, role string, readOnly bool) {
		b := &pgx.Batch{}
		b.Queue("INSERT INTO access.membership(unit_id,account_id,foundation_id,read_only) VALUES ($1,$2,$3,$4)", unit, id, foundation, readOnly)
		b.Queue("INSERT INTO access.membership_role(unit_id,account_id,role) VALUES ($1,$2,$3)", unit, id, role)
		ownerExec(t, d, b)
	}

	operatorStaff := value.NewID()
	first := &pgx.Batch{}
	first.Queue("INSERT INTO people.staff(id,unit_id,foundation_id,full_name,name_key,gender) VALUES ($1,$2,$3,'Rina Operator','rina operator','female')", operatorStaff, out.units[0], foundation)
	for _, unit := range out.units {
		first.Queue("INSERT INTO people.staff_assignment(id,unit_id,staff_id,foundation_id,position,starts_on) VALUES ($1,$2,$3,$4,'operator',$5)", value.NewID(), unit, operatorStaff, foundation, from(start, time.July, 1))
	}
	ownerExec(t, d, first)
	operator := account("operator", "staff", &operatorStaff, &foundation)
	for _, unit := range out.units {
		member(operator, unit, "operator", false)
	}

	var homeroomStaff value.ID
	// account names the sign-in where it differs from the role: a counsellor and a librarian are teachers by role.
	for _, p := range []struct{ role, name, gender, position, account string }{
		{"treasurer", "Budi Bendahara", "male", "treasurer", "treasurer"},
		{"teller", "Tono Teller", "male", "administration", "teller"},
		{"homeroom_teacher", "Wati Wali Kelas", "female", "teacher", "homeroom_teacher"},
		{"principal", "Sri Kepala Sekolah", "female", "principal", "principal"},
		{"teacher", "Tari Guru Mapel", "female", "teacher", "teacher"},
		{"teacher", "Kemal Guru BK", "male", "counselor", "counselor"},
		{"teacher", "Lina Pustakawan", "female", "librarian", "librarian"},
	} {
		staff := s.create(operator, out.units[0], "/people/staff", fmt.Sprintf(`{"fullName":%q,"gender":%q,"assignment":{"position":%q,"startsOn":%q}}`, p.name, p.gender, p.position, from(start, time.July, 1)))
		member(account(p.account, "staff", &staff, &foundation), out.units[0], p.role, false)
		if p.role == "homeroom_teacher" {
			homeroomStaff = staff
		}
	}
	head := s.create(operator, out.units[1], "/people/staff", fmt.Sprintf(`{"fullName":"Hadi Kepala SMP","gender":"male","assignment":{"position":"principal","startsOn":%q}}`, from(start, time.July, 1)))
	member(account("smp_principal", "staff", &head, &foundation), out.units[1], "principal", false)
	board := account("foundation_board", "board", nil, &foundation)
	grant := &pgx.Batch{}
	grant.Queue("INSERT INTO access.board_grant(foundation_id,account_id,created_at) VALUES($1,$2,now())", foundation, board)
	ownerExec(t, d, grant)
	for _, unit := range out.units {
		member(board, unit, "foundation_board", true)
	}
	console := account("console", "console", nil, nil)
	staffOfCendekia := &pgx.Batch{}
	staffOfCendekia.Queue("INSERT INTO access.console_member(account_id,created_by) VALUES($1,$1)", console)
	checker := account("console_checker", "console", nil, nil)
	staffOfCendekia.Queue("INSERT INTO access.console_member(account_id,created_by) VALUES($1,$2)", checker, console)
	ownerExec(t, d, staffOfCendekia)

	// 4A is the homeroom teacher's class and 4B that of a colleague. The teacher of 7A (the second unit) does not sign in.
	number := 0
	for _, c := range []struct {
		name     string
		unit     int
		teacher  string      // homeroom teacher to register; empty for the homeroom_teacher account
		students [][2]string // student, guardian
	}{
		{"4A", 0, "", [][2]string{
			{"Aisyah Rahmawati", "Dewi Rahmawati"}, {"Bima Nugraha", "Agus Nugraha"}, {"Citra Lestari", "Sari Lestari"},
			{"Daffa Pratama", "Joko Pratama"}, {"Fitri Handayani", "Maya Handayani"},
		}},
		{"4B", 0, "Yuni Wali Kelas", [][2]string{{"Galih Saputra", "Hendra Saputra"}, {"Hana Permata", "Laras Permata"}, {"Iqbal Maulana", "Yusuf Maulana"}, {"Jihan Lestari", "Kartika Lestari"}, {"Lukman Hakim", "Nurdin Hakim"}}},
		{"7A", 1, "Dodi Wali Kelas", [][2]string{{"Kirana Wijaya", "Ratna Wijaya"}, {"Malik Hidayat", "Taufik Hidayat"}}},
	} {
		unit := out.units[c.unit]
		teacher := homeroomStaff
		if c.teacher != "" {
			teacher = s.create(operator, unit, "/people/staff", fmt.Sprintf(`{"fullName":%q,"gender":"female","assignment":{"position":"teacher","startsOn":%q}}`, c.teacher, from(start, time.July, 1)))
			if c.name == "4B" {
				member(account("homeroom_4b", "staff", &teacher, &foundation), unit, "homeroom_teacher", false)
			}
		}
		classOffice := s
		if c.name == "4A" {
			classOffice.api = historical
		}
		class := classOffice.create(operator, unit, "/roster/class-groups", fmt.Sprintf(`{"schoolYearId":%q,"gradeLevelId":%q,"name":%q,"homeroomStaffId":%q}`, years[c.unit], grades[c.unit], c.name, teacher))
		out.classes[c.name] = class
		for _, names := range c.students {
			number++
			student := s.create(operator, unit, "/people/students", fmt.Sprintf(`{"fullName":%q,"nis":"26%04d","gender":"female","birthDate":"2016-03-04","admission":{"kind":"new"}}`, names[0], number))
			s.create(operator, unit, "/roster/enrolments", fmt.Sprintf(`{"studentId":%q,"semesterId":%q,"classGroupId":%q,"effectiveFrom":%q}`, student, semesters[c.unit], class, semesterStart))
			linked := s.post(operator, unit, "/people/guardians", fmt.Sprintf(`{"fullName":%q,"phone":"+62812000%05d","link":{"studentId":%q,"relationship":"guardian","isPrimary":true}}`, names[1], number, student))
			guardian := fmt.Sprint(linked["id"])
			// A guardian approves money leaving an account only with verified legal authority over the child.
			link := linked["links"].([]any)[0].(map[string]any)
			verified := s.call(http.MethodPatch, operator, unit, fmt.Sprintf("/people/guardian-links/%s", link["id"]),
				fmt.Sprintf(`{"authority":{"basis":"legal_guardianship","document":"court_order","seenOn":%q,"validFrom":%q}}`, from(start, time.July, 1), from(start, time.July, 1)),
				"If-Match", fmt.Sprintf(`"%v"`, link["version"]))
			s.post(operator, unit, "/people/guardians/"+guardian+"/pin", fmt.Sprintf(`{"pin":%q,"pinConfirmation":%q}`, guardianPIN, guardianPIN))
			entry := seededStudent{Name: names[0], Guardian: names[1], ID: student, guardian: guardian, authority: fmt.Sprint(verified["authorityId"])}
			out.students[c.name] = append(out.students[c.name], entry)
		}
	}
	return out
}

// pastSubscription gives the first unit an agreement that ended before the current one began, with students in
// it from the first day, so the console has whole months to bill.
func pastSubscription(t *testing.T, d *testpg.Database, out school) {
	t.Helper()
	agreement, unit := value.NewID(), out.units[0]
	b := &pgx.Batch{}
	b.Queue(`INSERT INTO billing.plan(id,code,name,term,rate_per_student_month,term_multiplier_bp,unit_floor_month,onboarding_fee,created_by)
 VALUES($1,'perintis','Paket Perintis','semester',4000,13000,250000,500000,'seeder')`, value.NewID())
	b.Queue(`INSERT INTO entitlement.agreement(id,foundation_id,reference,plan_code,student_quota,starts_on,ends_on,created_by)
 VALUES($1,$2,'PKS/CDK/2026/000','perintis',300,'2026-09-01','2026-12-14','seeder')`, agreement, out.foundation)
	for _, module := range []string{"core", "finance"} {
		b.Queue(`INSERT INTO entitlement.activation(id,agreement_id,unit_id,module,starts_on,ends_on,created_by)
 VALUES($1,$2,$3,$4,'2026-09-01','2026-12-14','seeder')`, value.NewID(), agreement, unit, module)
	}
	for _, class := range []string{"4A", "4B"} {
		for _, student := range out.students[class] {
			b.Queue(`INSERT INTO people.student_status_entry(id,unit_id,student_id,event,to_status,effective_on,recorded_by)
 VALUES($1,$2,$3,'registered','active','2026-09-01','seeder')`, value.NewID(), unit, student.ID)
		}
	}
	ownerExec(t, d, b)
}

// lateBooks lets one pupil of each class have two books since ten days ago, one late and one not yet. No screen lends a
// book in the past.
func lateBooks(t *testing.T, d *testpg.Database, out school) {
	t.Helper()
	unit, by := out.units[0], out.accounts["librarian"]
	b := &pgx.Batch{}
	for _, class := range []string{"4A", "4B"} {
		for _, lent := range []struct {
			title, code string
			due         int // days from today
		}{{"Hujan di Halaman ", "LAMA-", -3}, {"Atlas Lama ", "ATLAS-", 2}} {
			book, loaned := value.NewID(), value.NewID()
			b.Queue(`INSERT INTO library.book(id,unit_id,title,authors,call_number,recorded_by,submission_key) VALUES($1,$2,$3,'Penulis Contoh','813 PEN h',$4,$3)`, book, unit, lent.title+class, by)
			b.Queue(`INSERT INTO library.copy(id,unit_id,book_id,code) VALUES($1,$2,$3,$4)`, loaned, unit, book, lent.code+class)
			b.Queue(`INSERT INTO library.loan(id,unit_id,copy_id,book_id,student_id,borrowed_on,due_on,lent_by,submission_key) VALUES($1,$2,$3,$4,$5,(now() AT TIME ZONE 'Asia/Jakarta')::date-10,(now() AT TIME ZONE 'Asia/Jakarta')::date+$6::int,$7,$8)`,
				value.NewID(), unit, loaned, book, out.students[class][3].ID, lent.due, by, lent.code+class)
		}
	}
	ownerExec(t, d, b)
}

// openSignUp publishes one plan, so a school that is not a customer yet can see its price and ask to join.
func openSignUp(t *testing.T, d *testpg.Database) {
	t.Helper()
	b := &pgx.Batch{}
	b.Queue(`INSERT INTO flag.feature_flags(key,unit_id,enabled) VALUES('billing.self_serve_signup',NULL,true)`)
	b.Queue(`INSERT INTO billing.plan(id,code,name,term,rate_per_student_month,term_multiplier_bp,unit_floor_month,onboarding_fee,created_by,published)
 VALUES($1,'tahunan','Paket Tahunan','one_year',2500,13000,150000,500000,'seeder',true)`, value.NewID())
	ownerExec(t, d, b)
}

// openAccounts gives every student of the first unit a savings account. The worker's relay may have opened
// one from the enrolment already, so an account that exists is not an error.
func (s seeder) openAccounts(out school) {
	s.t.Helper()
	unit, treasurer := out.units[0], out.accounts["treasurer"]
	for _, class := range []string{"4A", "4B"} {
		for _, st := range out.students[class] {
			s.call(http.MethodPost, treasurer, unit, "/finance/savings/accounts", fmt.Sprintf(`{"studentId":%q}`, st.ID), "Expect-Status", "409")
		}
	}
	ids := map[string]value.ID{}
	for _, item := range s.get(treasurer, unit, "/finance/savings/accounts?limit=200")["items"].([]any) {
		account := item.(map[string]any)
		id, err := value.ParseID(fmt.Sprint(account["id"]))
		if err != nil {
			s.t.Fatal(err)
		}
		ids[fmt.Sprint(account["studentId"])] = id
	}
	for _, class := range []string{"4A", "4B"} {
		for i, st := range out.students[class] {
			id, ok := ids[st.ID.String()]
			if !ok {
				s.t.Fatalf("no savings account for %s", st.Name)
			}
			out.students[class][i].AccountID = id
		}
	}
}

// openingBalances gives 4B money to withdraw and deduct: the teller takes each
// deposit and hands the cash over, and the treasurer counts it. 4A starts empty.
func (s seeder) openingBalances(out school) {
	s.t.Helper()
	unit, teller, treasurer := out.units[0], out.accounts["teller"], out.accounts["treasurer"]
	change := s.create(out.accounts["operator"], unit, "/setting/policy-changes", fmt.Sprintf(`{"key":"finance.collection_channels","value":{"choices":["collective","teller"]},"effectiveFrom":%q,"reason":"Setoran langsung di loket"}`, value.Today(value.SystemClock{}).String()))
	s.post(out.accounts["principal"], unit, "/setting/policy-changes/"+change.String()+"/approve", "{}")
	var total int
	for i, st := range out.students["4B"] {
		amount := 50000 * (i + 1)
		total += amount
		s.post(teller, unit, "/finance/savings/deposits/teller", fmt.Sprintf(`{"accountId":%q,"amount":%d}`, st.AccountID, amount))
	}
	custody := s.get(teller, unit, "/finance/savings/custody-accounts?kind=staff")["items"].([]any)[0].(map[string]any)["id"]
	handover := s.post(teller, unit, "/finance/savings/handovers", fmt.Sprintf(`{"custodyAccountId":%q}`, custody))
	s.post(treasurer, unit, fmt.Sprintf("/finance/savings/handovers/%s/count", handover["id"]), fmt.Sprintf(`{"countedAmount":%d}`, total),
		"If-Match", fmt.Sprintf(`"%v"`, handover["version"]))
}

// schoolWeek makes every day a school day, so the attendance spec runs on any date. The calendar itself
// stays unconfirmed: the spec confirms it on screen.
func (s seeder) schoolWeek(out school, today value.Date) {
	s.t.Helper()
	unit := out.units[0]
	change := s.create(out.accounts["operator"], unit, "/setting/policy-changes", fmt.Sprintf(`{"key":"attendance.school_week","value":{"weekdays":[1,2,3,4,5,6,7]},"effectiveFrom":%q,"reason":"Sekolah berasrama"}`, today.String()))
	s.post(out.accounts["principal"], unit, "/setting/policy-changes/"+change.String()+"/approve", "{}")
}

// entitle gives every unit its agreement and module activations, as the console's seeder does.
func entitle(t *testing.T, d *testpg.Database, foundation value.ID, units []value.ID) {
	t.Helper()
	var grants entitlement.Seeder
	a := fx.New(fx.NopLogger, app.Kernel(t.Context(), settings(d.ConsoleURL), logger()), entitlement.Module, fx.Populate(&grants))
	if err := a.Start(t.Context()); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = a.Stop(context.WithoutCancel(t.Context())) }()
	for _, unit := range units {
		if err := grants.Seed(tenancy.WithConsole(t.Context()), foundation, unit); err != nil {
			t.Fatal(err)
		}
		// The seeder activates what the first schools buy; the modules of the later specs are on trial.
		trial := &pgx.Batch{}
		for _, module := range []string{"attendance", "admission", "academic", "grading", "communication", "exam", "learning", "affairs", "administration", "accounting", "quality", "consolidation", "library", "hr", "payroll"} {
			trial.Queue(`INSERT INTO entitlement.activation(id,agreement_id,unit_id,module,starts_on,ends_on,created_by)
 SELECT $1,agreement_id,unit_id,$3,starts_on,ends_on,created_by FROM entitlement.activation WHERE unit_id=$2 AND module='core'`, value.NewID(), unit, module)
		}
		ownerExec(t, d, trial)
	}
}
