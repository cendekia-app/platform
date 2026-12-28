//go:build e2e

package live

import (
	"fmt"
	"os"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"go.uber.org/fx"

	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// The role servers use wall time for their sessions. The school can move through its
// two semesters without changing the host clock.
type yearClock struct{ now atomic.Value }

func (c *yearClock) Now() time.Time { return c.now.Load().(time.Time) }

func (c *yearClock) move(day value.Date) { c.now.Store(day.MidnightUTC().Add(3 * time.Hour)) }

// The live pack's agreement starts in mid-December 2026. Admit a transfer pupil
// during that first semester and follow the next semester through June.
func releaseCalendar(t *testing.T) *packCalendar {
	t.Helper()
	date := func(s string) value.Date {
		t.Helper()
		d, err := value.ParseDate(s)
		if err != nil {
			t.Fatal(err)
		}
		return d
	}
	return &packCalendar{today: date("2026-12-16"), start: date("2026-07-01"), second: date("2027-01-01"), end: date("2027-06-30")}
}

// TestLivePupilYear follows one final-year entrant through the real API in each school.
// Only the school, its staff and the empty class exist before the counter opens.
func TestLivePupilYear(t *testing.T) {
	if os.Getenv(modeEnv) == "" {
		t.Skip("set CDK_LIVE=test")
	}
	term := releaseCalendar(t)
	d := pg.NewDatabase(t)
	migrate(t, d.OwnerURL)
	for _, p := range []struct{ level, grade, born string }{
		{"sd", "6A", "2015-03-04"},
		{"mi", "6A", "2015-03-04"},
		{"smk", "12A", "2009-03-04"},
	} {
		t.Run(p.level, func(t *testing.T) {
			clock := &yearClock{}
			clock.move(term.today)
			idp := newIdentity(t)
			api := serveAPI(t, d, idp, fx.Replace(fx.Annotate(clock, fx.As(new(value.Clock)))))
			out := school{accounts: make(map[string]value.ID), classes: make(map[string]value.ID)}
			s := seedPack(t, d, api, idp, &out, packSchool{
				calendar:   term,
				foundation: "Yayasan Contoh " + p.level, institution: "Perguruan Contoh " + p.level, name: "Sekolah Contoh " + p.level, level: p.level,
				flags: []string{"admission.office", "roster.rollover", "attendance.daily_register", "finance.fees", "org.fee_authority_approval", "grading.report_cards"},
				staff: []packStaff{
					{"office", "Rani Operator", "operator", "operator"},
					{"home", "Sari Guru", "teacher", "homeroom_teacher"},
					{"treasurer", "Dewi Bendahara", "treasurer", "treasurer"},
					{"head", "Dini Kepala", "principal", "principal"},
				},
				classes: []packClass{{name: p.grade}},
			})
			b := &pgx.Batch{}
			out.accounts["console"], out.accounts["checker"] = value.NewID(), value.NewID()
			for _, k := range []string{"console", "checker"} {
				id := out.accounts[k]
				b.Queue("INSERT INTO auth.account(id,clerk_user_id,kind) VALUES($1,$2,'console')", id, id.String())
				b.Queue("INSERT INTO access.console_member(account_id,created_by) VALUES ($1,$2)", id, out.accounts["console"])
			}
			confirmCalendar(b, s.unit, value.Today(clock))
			ownerExec(t, d, b)
			var grade, first, second value.ID
			if err := d.Owner.QueryRow(t.Context(), `SELECT c.grade_level_id,one.id,two.id FROM roster.class_group c
 JOIN roster.semester one ON one.school_year_id=c.school_year_id AND one.number=1
 JOIN roster.semester two ON two.school_year_id=c.school_year_id AND two.number=2 WHERE c.id=$1`, s.classes[0]).Scan(&grade, &first, &second); err != nil {
				t.Fatal(err)
			}
			head, office, today := out.accounts["head"], s.operator, value.Today(clock)
			change := func(who value.ID, path, action, body string) map[string]any {
				t.Helper()
				row := s.get(office, s.unit, path)
				return s.post(who, s.unit, path+action, body, "If-Match", fmt.Sprintf(`"%v"`, row["version"]))
			}
			wave := "/admission/intakes/" + s.create(office, s.unit, "/admission/intakes", fmt.Sprintf(`{"name":"Pindahan","schoolYearId":%q,"gradeLevelId":%q,"opensOn":%q,"endsOn":%q,"seats":1,"order":"registered","documents":[]}`, s.year, grade, today, today.AddDays(7))).String()
			change(head, wave, "/open", "")
			id := s.create(office, s.unit, wave+"/applications", fmt.Sprintf(`{"child":{"name":"Sinta Contoh","gender":"female","birthDate":%q},"guardian":{"name":"Ibu Contoh","relationship":"mother","phone":"+6281200000001"},"documentsSeen":[],"consent":true}`, p.born))
			change(office, wave, "/selection", fmt.Sprintf(`{"offerUntil":%q}`, today.AddDays(8)))
			change(head, wave+"/selection", "/approve", "")
			change(office, "/admission/applications/"+id.String(), "/accept", "")
			rows := change(office, wave, "/enrolments", fmt.Sprintf(`{"applicationIds":[%q]}`, id))["rows"].([]any)
			if len(rows) != 1 || rows[0].(map[string]any)["studentId"] == nil {
				t.Fatal("accepted application did not yield one pupil")
			}
			pupil := rows[0].(map[string]any)["studentId"].(string)
			guardian := consentForYear(t, s, out.accounts["console"], pupil, today)
			enrol := func(semester value.ID) {
				t.Helper()
				s.create(office, s.unit, "/roster/enrolments", fmt.Sprintf(`{"studentId":%q,"semesterId":%q,"classGroupId":%q,"effectiveFrom":%q}`, pupil, semester, s.classes[0], value.Today(clock)))
			}
			enrol(first)
			clock.move(term.second)
			enrol(second)
			day := today.AddDays(75)
			for day.MidnightUTC().Weekday() != time.Monday {
				day = day.AddDays(1)
			}
			clock.move(day)
			stream := "sekolah"
			if p.level == "mi" {
				stream = "madrasah"
			}
			invoice := billForYear(t, s, out, stream, day)
			teachYear(t, s, out, pupil, second, day)
			reports := s.call("GET", guardian, value.ID{}, "/grading/family/report-cards", "", tenancy.ChildHeader, pupil)["items"].([]any)
			if len(reports) != 1 || reports[0].(map[string]any)["content"].(map[string]any)["note"] != "Rajin membaca" {
				t.Fatal("the family did not receive the issued report")
			}
			bill := s.get(out.accounts["treasurer"], s.unit, "/finance/fee-invoices/"+invoice)
			if bill["studentId"] != pupil || fmt.Sprint(bill["balance"]) != "350000" {
				t.Fatal("expected an unpaid bill for the pupil who received a report")
			}
			clock.move(term.end.AddDays(-1))
			board := "/roster/year-rollovers/" + s.create(office, s.unit, "/roster/year-rollovers", fmt.Sprintf(`{"sourceYearId":%q}`, s.year)).String()
			change(office, board, "/decisions", fmt.Sprintf(`{"sourceClassGroupId":%q,"outcome":"graduate","decisionReference":"SK-1","graduatesOn":%q}`, s.classes[0], value.Today(clock)))
			change(office, board, "/submit", "")
			clock.move(term.end.AddDays(1))
			change(head, board, "/lock", `{"approvalReference":"SK-9","acknowledgeWarnings":true}`)
			var graduated bool
			if err := d.Owner.QueryRow(t.Context(), `SELECT status='graduated' FROM people.student WHERE id=$1 AND unit_id=$2`, pupil, s.unit).Scan(&graduated); err != nil || !graduated {
				t.Fatalf("original pupil graduated = %v, query error %v", graduated, err)
			}
		})
	}
}

// Consent at admission does not cover billing. Verify the guardian already
// recorded by the admissions office before recording a separate decision.
func consentForYear(t *testing.T, s packed, console value.ID, pupil string, day value.Date) value.ID {
	t.Helper()
	links := s.get(s.operator, s.unit, "/people/students/"+pupil+"/guardians")["items"].([]any)
	if len(links) != 1 {
		t.Fatal("expected the guardian supplied at admission")
	}
	link := links[0].(map[string]any)
	verified := s.call("PATCH", s.operator, s.unit, fmt.Sprintf("/people/guardian-links/%s", link["id"]),
		fmt.Sprintf(`{"authority":{"basis":"parental_authority","document":"birth_certificate","seenOn":%q,"validFrom":%q}}`, day, day), "If-Match", fmt.Sprintf(`"%v"`, link["version"]))
	base := "/privacy/console/foundations/" + s.foundation.String()
	notice := s.create(console, value.ID{}, base+"/notices", fmt.Sprintf(`{"title":"Pemberitahuan privasi sekolah","effectiveFrom":%q,"body":"Sekolah menyimpan nama dan kelas murid untuk menerbitkan tagihan dan kuitansi. Wali dapat memeriksa dan memperbaiki data anak."}`, day))
	purpose := s.create(console, value.ID{}, base+"/consent-purposes", `{"code":"fee_administration","title":"Penagihan biaya sekolah","description":"Nama dan kelas anak dipakai untuk membuat tagihan dan kuitansi."}`)
	decide := func(purpose any) {
		t.Helper()
		s.post(s.operator, s.unit, "/privacy/consent-decisions", fmt.Sprintf(`{"studentId":%q,"guardianId":%q,"authorityId":%q,"purposeId":%q,"decision":"given","noticeId":%q,"evidence":"witnessed_in_person","decidedOn":%q}`, pupil, link["guardianId"], verified["authorityId"], purpose, notice, day))
	}
	decide(purpose)
	var portal any
	for _, item := range s.get(s.operator, s.unit, "/privacy/consent-purposes?active=true")["items"].([]any) {
		if purpose := item.(map[string]any); purpose["code"] == "mobile_view" {
			portal = purpose["id"]
		}
	}
	if portal == nil {
		t.Fatal("missing purpose for the family portal")
	}
	decide(portal)
	guardian := link["guardianId"].(string)
	s.post(s.operator, s.unit, "/people/guardians/"+guardian+"/pin", fmt.Sprintf(`{"pin":%q,"pinConfirmation":%q}`, guardianPIN, guardianPIN))
	const address = "parent@example.test"
	s.post(s.operator, s.unit, "/auth/guardian-invitations", fmt.Sprintf(`{"guardianId":%q,"email":%q}`, guardian, address))
	user := value.NewID()
	mail := s.idp.mail
	mail.mu.Lock()
	mail.emails[user.String()] = address
	_, token, ok := strings.Cut(mail.links[address], "#token=")
	mail.mu.Unlock()
	if !ok {
		t.Fatal("missing guardian invitation in the local mailbox")
	}
	s.post(user, value.ID{}, "/auth/guardian-invitations/accept", fmt.Sprintf(`{"token":%q,"pin":%q}`, token, guardianPIN))
	return user
}

// The bill is deliberately left open. Report cards and graduation must still follow.
func billForYear(t *testing.T, s packed, out school, stream string, day value.Date) string {
	t.Helper()
	treasurer, head := out.accounts["treasurer"], out.accounts["head"]
	year := s.get(treasurer, s.unit, "/roster/school-years?limit=5")["items"].([]any)[0].(map[string]any)
	rules := "/org/console/units/" + s.unit.String() + "/fee-authorities"
	rule := s.post(out.accounts["console"], value.ID{}, rules, fmt.Sprintf(`{"ownership":"private","educationStream":%q,"allowedFeeKinds":["spp"],"acceptVoluntary":false,"reliefApproved":true,"custodyApproved":true,"openingApproved":true,
 "validFrom":%q,"validThrough":%q,"issuer":"Pengurus yayasan","decreeNumber":"012/SK/2026","decreedOn":%q,"jurisdiction":"Dinas Pendidikan Contoh"}`, stream, year["startsOn"], year["endsOn"], year["startsOn"]))
	s.post(out.accounts["checker"], value.ID{}, fmt.Sprintf("%s/%v/decide", rules, rule["id"]), `{"decision":"approve","note":"SK sudah dicocokkan."}`, "If-Match", fmt.Sprintf(`"%v"`, rule["version"]))
	plan := fmt.Sprintf(`{"schoolYearId":%q,"feeCode":"spp","kind":"spp","title":"SPP bulanan","amount":350000,"schedule":{"opensOn":%q,"closesOn":%q,"eligibilityDay":1,"dueDay":28}}`, s.year, year["startsOn"], year["endsOn"])
	p := s.post(treasurer, s.unit, "/finance/fee-plans", plan)
	s.post(head, s.unit, fmt.Sprintf("/finance/fee-plans/%v/publish", p["id"]), "", "If-Match", fmt.Sprintf(`"%v"`, p["version"]))
	month := day.MidnightUTC().Format("2006-01")
	preview := s.post(treasurer, s.unit, "/finance/fee-bill-runs/preview", fmt.Sprintf(`{"feePlanId":%q,"occurrence":%q,"scopeMode":"class_groups","classGroupIds":[%q]}`, p["id"], month, s.classes[0]))
	if preview["totalEligibleCount"] != 1.0 || preview["processingRefusedCount"] != 0.0 {
		t.Fatalf("expected one eligible pupil, got %v eligible and %v refused", preview["totalEligibleCount"], preview["processingRefusedCount"])
	}
	run := s.post(treasurer, s.unit, "/finance/fee-bill-runs", fmt.Sprintf(`{"feePlanId":%q,"occurrence":%q,"previewId":%q,"previewDigest":%q}`, p["id"], month, preview["previewId"], preview["previewDigest"]))
	if len(run["invoiceIds"].([]any)) != 1 {
		t.Fatal("one pupil should receive one bill")
	}
	return run["invoiceIds"].([]any)[0].(string)
}

func teachYear(t *testing.T, s packed, out school, pupil string, semester value.ID, day value.Date) {
	t.Helper()
	home, head := out.accounts["home"], out.accounts["head"]
	class := s.classes[0].String()
	check := s.get(home, s.unit, "/attendance/class-groups/"+class+"/register-preview?day="+day.String())
	register := s.post(home, s.unit, "/attendance/registers", fmt.Sprintf(`{"classGroupId":%q,"day":%q,"basis":%q,"marks":[{"studentId":%q,"status":"hadir","late":false}]}`, class, day, check["basis"], pupil))
	marks := register["marks"].([]any)
	if len(marks) != 1 || marks[0].(map[string]any)["studentId"] != pupil || marks[0].(map[string]any)["status"] != "hadir" {
		t.Fatal("teacher did not register the admitted pupil")
	}
	subject := s.create(s.operator, s.unit, "/academic/subjects", `{"code":"SENI","name":"Seni","category":"general","reporting":"narrative","position":1}`)
	taught := s.call("PUT", s.operator, s.unit, "/academic/classes/"+class+"/teaching", fmt.Sprintf(`{"schoolYearId":%q,"items":[{"subjectId":%q,"staffId":%q}]}`, s.year, subject, s.teacher), "If-Match", `"0"`)
	book := "/grading/gradebooks/" + taught["items"].([]any)[0].(map[string]any)["id"].(string) + "/" + semester.String()
	report := "/grading/class-reports/" + class + "/" + semester.String()
	change := func(who value.ID, method, path, action, body string) {
		t.Helper()
		r := s.get(who, s.unit, path)
		s.call(method, who, s.unit, path+action, body, "If-Match", fmt.Sprintf(`"%v"`, r["version"]))
	}
	change(home, "PATCH", book, "/scores", fmt.Sprintf(`{"scores":[],"descriptions":[{"studentId":%q,"description":"Berani mencoba warna baru."}]}`, pupil))
	change(home, "POST", book, "/submit", "")
	change(home, "PATCH", report, "", fmt.Sprintf(`{"items":[{"studentId":%q,"sick":0,"excused":0,"unexcused":0,"note":"Rajin membaca","cocurricular":"","activities":[]}]}`, pupil))
	change(home, "POST", report, "/submit", "")
	change(head, "POST", report, "/publish", "")
	cards := s.get(home, s.unit, report+"/cards")["items"].([]any)
	if len(cards) != 1 || cards[0].(map[string]any)["revision"] != float64(1) || cards[0].(map[string]any)["issuedOn"] != day.String() || cards[0].(map[string]any)["studentId"] != pupil {
		t.Fatal("pupil did not receive a report card")
	}
}
func confirmCalendar(b *pgx.Batch, unit value.ID, day value.Date) {
	b.Queue(`INSERT INTO setting.policy_change(id,unit_id,key,value,effective_from,status,reason,proposed_by,decided_by,decided_at)
 VALUES ($1,$2,'attendance.calendar_confirmed','{"boolean":true}',$3,'approved','synthetic','operator','principal',now())`, value.NewID(), unit, day)
}
