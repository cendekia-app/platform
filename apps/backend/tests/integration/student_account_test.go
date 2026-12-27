//go:build integration

package integration

import (
	"fmt"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"
	"testing"

	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// studentWorld is a school with a portal that lets students sign in.
type studentWorld struct {
	*familyWorld
	accountPurpose value.ID // the consent purpose student_account
}

func newStudentWorld(t *testing.T) *studentWorld {
	t.Helper()
	w := &studentWorld{familyWorld: portalWorld(t), accountPurpose: value.NewID()}
	w.exec(`INSERT INTO flag.feature_flags(key,unit_id,enabled) VALUES ('access.student_accounts',$1,true)`, w.unit)
	w.exec(`INSERT INTO privacy.consent_purpose(id,foundation_id,code,title,description,submission_key) VALUES($1,$2,'student_account','Akun siswa','Siswa masuk dengan akun sendiri','sa')`, w.accountPurpose, w.foundation)
	w.openDoor()
	return w
}

// agree records what a guardian says about the child's own account.
func (w *studentWorld) agree(child string, guardian value.ID, decision string) {
	w.t.Helper()
	view := w.purpose
	w.purpose = w.accountPurpose
	w.consent(child, guardian, w.unit, decision)
	w.purpose = view
}

func (w *studentWorld) born(child string) string {
	w.t.Helper()
	var day string
	if err := w.db.Owner.QueryRow(w.t.Context(), `SELECT birth_date::text FROM people.student WHERE id=$1`, w.students[child]).Scan(&day); err != nil {
		w.t.Fatal(err)
	}
	return day
}

func (w *studentWorld) ask(child, email string) *httptest.ResponseRecorder {
	w.t.Helper()
	return w.operator("POST", "/auth/student-invitations", fmt.Sprintf(`{"studentId":"%s","email":"%s"}`, w.students[child], email), w.unit)
}

func (w *studentWorld) ticket(child, email string) string {
	w.t.Helper()
	w.must(w.ask(child, email), 201)
	link, err := url.Parse(w.idp.links[len(w.idp.links)-1])
	if err != nil || link.Path != "/undangan-siswa" {
		w.t.Fatalf("invitation link %v %v", link, err)
	}
	return strings.TrimPrefix(link.Fragment, "token=")
}

func (w *studentWorld) enter(user, token, born string) *httptest.ResponseRecorder {
	w.t.Helper()
	return w.as(user, "POST", "/auth/student-invitations/accept", fmt.Sprintf(`{"token":"%s","birthDate":"%s"}`, token, born))
}

// enrol brings child in as user, with the consent of a guardian, who is returned.
func (w *studentWorld) enrol(user, child string) value.ID {
	w.t.Helper()
	g, known := w.guardians[child]
	if !known {
		g = w.guardian(child, w.unit)
	}
	w.agree(child, g, "given")
	w.idp.email[user] = user + "@example.test"
	w.must(w.enter(user, w.ticket(child, user+"@example.test"), w.born(child)), 200)
	return g
}

func (w *studentWorld) standing(child string) any {
	w.t.Helper()
	return w.must(w.operator("GET", "/auth/student-access/"+w.students[child].String(), "", w.unit), 200)["standing"]
}

func TestStudentAccountsAreOffByDefault(t *testing.T) {
	t.Parallel()
	w := newFamilyWorld(t)
	rec := w.operator("POST", "/auth/student-invitations", fmt.Sprintf(`{"studentId":"%s","email":"murid@example.test"}`, w.students["a1"]), w.unit)
	wantProblem(t, rec, 422, "student-account-not-ready")
	if got := w.must(w.operator("GET", "/auth/student-access/"+w.students["a1"].String(), "", w.unit), 200)["standing"]; got != "off" {
		t.Errorf("standing %v, want off", got)
	}
}

// AC-001, AC-002 and AC-007 of spec 0038.
func TestStudentInvitation(t *testing.T) {
	t.Parallel()
	w := newStudentWorld(t)
	g := w.guardians["a1"]
	wantProblem(t, w.ask("a1", "murid@example.test"), 422, "student-account-not-ready") // agreeing to look is not agreeing to an account
	if got := w.standing("a1"); got != "consent_missing" {
		t.Errorf("standing %v", got)
	}
	w.agree("a1", g, "given")
	w.agree("a1", g, "withdrawn")
	wantProblem(t, w.ask("a1", "murid@example.test"), 422, "student-account-not-ready")
	w.agree("a1", g, "given")
	wantProblem(t, w.as(w.subjects["homeroom_a"], "POST", "/auth/student-invitations", fmt.Sprintf(`{"studentId":"%s","email":"murid@example.test"}`, w.students["a1"]), tenancy.Header, w.unit.String()), 403, "forbidden")
	if rec := w.operator("GET", "/auth/student-access/"+value.NewID().String(), "", w.unit); rec.Code != 404 {
		t.Errorf("unknown student: %d", rec.Code)
	}

	first := w.ticket("a1", "murid@example.test")
	token := w.ticket("a1", "Murid@Example.test")
	w.idp.email["murid"], w.idp.email["asing"] = "murid@example.test", "asing@example.test"
	wantProblem(t, w.enter("murid", first, w.born("a1")), 409, "invitation-revoked")
	wantProblem(t, w.enter("asing", token, w.born("a1")), 403, "invitation-email-mismatch")
	w.exec(`UPDATE auth.student_invitation SET expires_at=expires_at-interval '90 days' WHERE status='pending'`)
	wantProblem(t, w.enter("murid", token, w.born("a1")), 409, "invitation-expired")
	w.exec(`UPDATE auth.student_invitation SET expires_at=expires_at+interval '90 days' WHERE status='pending'`)
	if p := w.must(w.as("", "POST", "/auth/student-invitations/inspect", "", "X-Invitation-Token", token), 200); strings.Contains(fmt.Sprint(p), "Siswa a1") {
		t.Errorf("preview names the student: %v", p)
	}
	for left := 4; left > 0; left-- {
		rec := w.enter("murid", token, "2001-01-01")
		wantProblem(t, rec, 422, "birth-date-incorrect")
		if !strings.Contains(rec.Body.String(), fmt.Sprintf("Sisa %d percobaan", left)) {
			t.Errorf("%d left: %s", left, rec.Body)
		}
	}
	wantProblem(t, w.enter("murid", token, "2001-01-01"), 409, "invitation-revoked")
	wantProblem(t, w.enter("murid", token, w.born("a1")), 409, "invitation-revoked")
	if me := w.must(w.as("murid", "GET", "/auth/me", ""), 200); me["linked"] != false {
		t.Errorf("a refused acceptance made an account: %v", me)
	}

	token = w.ticket("a1", "murid@example.test")
	got := w.must(w.enter("murid", token, w.born("a1")), 200)["account"].(map[string]any)
	if got["kind"] != "student" {
		t.Errorf("account %v", got)
	}
	w.must(w.enter("murid", token, "2001-01-01"), 200) // a repeated acceptance answers the same
	wantProblem(t, w.enter("asing", token, w.born("a1")), 409, "invitation-used")
	wantProblem(t, w.ask("a1", "murid@example.test"), 409, "student-has-account")

	var stored int
	if err := w.db.Owner.QueryRow(t.Context(), `SELECT (SELECT count(*) FROM auth.student_invitation i WHERE i::text ILIKE '%murid@example%')
 +(SELECT count(*) FROM audit.entry e WHERE action LIKE 'auth.student%' AND (e::text ILIKE '%murid@example%' OR e::text LIKE '%'||$1||'%'))`, w.born("a1")).Scan(&stored); err != nil || stored != 0 {
		t.Errorf("address or date of birth stored %d times, %v", stored, err)
	}
	var trail []string
	if err := w.db.Owner.QueryRow(t.Context(), `SELECT array_agg(actor_kind||' '||action ORDER BY seq) FROM audit.entry WHERE action LIKE 'auth.student%'`).Scan(&trail); err != nil ||
		!slices.Equal(trail, []string{"staff auth.student_invitation.create", "staff auth.student_invitation.create", "system auth.student_invitation.revoke",
			"staff auth.student_invitation.create", "student auth.student_account_link.create"}) {
		t.Errorf("audited %v, %v", trail, err)
	}
}

// AC-001: an adult student needs nobody's consent, and one day earlier still does.
func TestAdultStudentNeedsNoConsent(t *testing.T) {
	t.Parallel()
	w := newStudentWorld(t)
	today := value.DayOf(w.clock.now).MidnightUTC()
	for _, tc := range []struct{ born, want string }{
		{today.AddDate(-18, 0, 1).Format("2006-01-02"), "consent_missing"},
		{today.AddDate(-18, 0, 0).Format("2006-01-02"), "ready"},
	} {
		w.exec(`UPDATE people.student SET birth_date=$2::date WHERE id=$1`, w.students["a2"], tc.born)
		if got := w.standing("a2"); got != tc.want {
			t.Errorf("born %s: %v, want %s", tc.born, got, tc.want)
		}
	}
}

// AC-003: a student's account and an adult's account never become the same one.
func TestStudentAccountIsNobodyElses(t *testing.T) {
	t.Parallel()
	w := newStudentWorld(t)
	w.agree("a1", w.guardians["a1"], "given")
	wantProblem(t, w.enter("ibu", w.ticket("a1", "ibu@example.test"), w.born("a1")), 409, "account-not-a-student")
	teacher := w.subjects["homeroom_a"]
	w.idp.email[teacher] = "guru@example.test"
	wantProblem(t, w.enter(teacher, w.ticket("a1", "guru@example.test"), w.born("a1")), 409, "account-not-a-student")

	w.enrol("murid", "a2")
	wantProblem(t, w.accept("murid", w.invite(w.guardians["a2"], "murid@example.test", w.unit), familyPIN), 409, "account-is-a-student")
	w.agree("b1", w.guardians["b1"], "given")
	wantProblem(t, w.enter("murid", w.ticket("b1", "murid@example.test"), w.born("b1")), 409, "account-linked-to-other-student")
	staff := w.id(w.must(w.call(w.subjects["operator"], "POST", "/people/staff", `{"fullName":"Guru baru","gender":"female","assignment":{"position":"teacher","startsOn":"2026-07-13"}}`), 201))
	w.must(w.operator("POST", "/auth/invitations", fmt.Sprintf(`{"staffId":"%s","email":"murid@example.test","roles":["teacher"]}`, staff), w.unit), 201)
	_, token, _ := strings.Cut(w.idp.links[len(w.idp.links)-1], "token=")
	if rec := w.as("murid", "POST", "/auth/invitations/accept", fmt.Sprintf(`{"token":"%s"}`, token)); rec.Code != 409 {
		t.Errorf("a student took a staff invitation: %d %s", rec.Code, rec.Body)
	}
}

// AC-004: every condition is asked again on the next request.
func TestStudentAccessEnds(t *testing.T) {
	t.Parallel()
	w := newStudentWorld(t)
	mother := w.enrol("murid", "a1")
	check := func(why string, want bool) {
		t.Helper()
		if got := w.resolves("murid", "a1"); got != want {
			t.Errorf("%s: open %v, want %v", why, got, want)
		}
		if seen := len(w.sees("murid")) == 1; seen != want {
			t.Errorf("%s: listed %v, want %v", why, seen, want)
		}
	}
	check("linked", true)
	w.agree("a1", mother, "withdrawn")
	check("consent withdrawn", false)
	w.agree("a1", mother, "given")
	check("consent again", true)
	w.exec(`UPDATE people.student SET status='withdrawn' WHERE id=$1`, w.students["a1"])
	check("left the school", false)
	w.exec(`UPDATE people.student SET status='active' WHERE id=$1`, w.students["a1"])
	w.exec(`UPDATE flag.feature_flags SET enabled=false WHERE key='access.student_accounts'`)
	w.openDoor() // an instance remembers a flag for a minute
	check("flag off", false)
	w.exec(`UPDATE flag.feature_flags SET enabled=true WHERE key='access.student_accounts'`)
	w.openDoor()
	check("flag on", true)
	link := w.must(w.operator("GET", "/auth/student-access/"+w.students["a1"].String(), "", w.unit), 200)["link"].(map[string]any)["id"]
	w.must(w.operator("POST", fmt.Sprintf("/auth/student-access/%v/revoke", link), "", w.unit), 200)
	check("link ended", false)
}

// AC-005 and AC-007: what a student reads, and everything else that stays closed.
func TestStudentReadsOnlyOwnRecord(t *testing.T) {
	t.Parallel()
	w := newStudentWorld(t)
	w.enrol("murid", "a1")
	w.register("homeroom_a", "2027-02-11", 1, "a1", "alpa")
	if got := w.must(w.about("murid", "a1", "/attendance/family/attendance"), 200); got["alpa"] != float64(1) || len(got["unexplained"].([]any)) != 0 {
		t.Errorf("attendance %v, want the alpa day and no question about it", got)
	}
	for _, path := range []string{"/attendance/family/attendance", "/grading/family/report-cards", "/communication/family/announcements"} {
		w.must(w.about("murid", "a1", path), 200)
		wantProblem(t, w.about("murid", "a2", path), 404, "child-not-found")
	}
	me := rows(w.must(w.as("murid", "GET", "/access/my-children", ""), 200), "items")
	if len(me) != 1 || me[0]["self"] != true {
		t.Errorf("my children %v", me)
	}
	for _, path := range []string{"/finance/family/savings", "/communication/family/messages", "/attendance/family/leave-notices"} {
		wantProblem(t, w.about("murid", "a1", path), 403, "forbidden")
	}
	wantProblem(t, w.as("murid", "GET", "/people/students", "", tenancy.Header, w.unit.String()), 403, "no-membership")
	var kinds []string
	if err := w.db.Owner.QueryRow(t.Context(), `SELECT array_agg(DISTINCT actor_kind||' '||coalesce(role,'')) FROM audit.read_entry WHERE operation IN ('getChildAttendance','listChildReportCards')`).Scan(&kinds); err != nil ||
		!slices.Equal(kinds, []string{"student student"}) {
		t.Errorf("reads logged as %v, %v", kinds, err)
	}
}

// AC-006: the database names the student only to the student.
func TestFamilyPupilIsTheStudentOnly(t *testing.T) {
	t.Parallel()
	w := newStudentWorld(t)
	mother := w.enrol("murid", "a1")
	scope := tenancy.Scope{Subject: "x", Unit: w.unit, Foundation: w.foundation, Child: w.students["a1"], Write: true}
	named := fmt.Sprintf(`SELECT count(*) FROM (SELECT tenancy.family_pupil() AS id) p WHERE p.id='%s'`, w.students["a1"])
	self, guardian := scope, scope
	self.Self, guardian.Guardian = true, mother
	for _, tc := range []struct {
		who   string
		scope tenancy.Scope
		want  int
	}{{"the student", self, 1}, {"the mother", guardian, 0}} {
		if n, err := w.scopedCount(tc.scope, named); err != nil || n != tc.want {
			t.Errorf("%s: %d %v, want %d", tc.who, n, err, tc.want)
		}
	}
	resolved, err := w.families.ResolveChild(t.Context(), w.account("murid"), w.students["a1"])
	pupil, ok := tenancy.PupilFrom(tenancy.With(t.Context(), resolved))
	if err != nil || !ok || pupil.ID != w.students["a1"] || pupil.Class == (value.ID{}) {
		t.Errorf("pupil %+v %v %v", pupil, ok, err)
	}
}

func TestStudentOpensAnnouncementWithoutGuardianReceipt(t *testing.T) {
	t.Parallel()
	w := newStudentWorld(t)
	w.enrol("murid", "a1")
	const path = "/communication/family/announcements"
	id := value.NewID()
	w.exec(`INSERT INTO communication.announcement(id,unit_id,title,body,audience,status,author_id,submission_key,published_by,published_at)
 VALUES($1::uuid,$2,'Libur sekolah','Isi','school','published',$1,$1::text,$1,now())`, id, w.unit)
	items := rows(w.must(w.about("murid", "a1", path), 200), "items")
	if len(items) != 1 || items[0]["body"] != "Isi" {
		t.Fatal("the pupil could not read the announcement")
	}
	open := func(id value.ID) *httptest.ResponseRecorder {
		return w.as("murid", "POST", path+"/"+id.String()+"/open", "", tenancy.ChildHeader, w.students["a1"].String())
	}
	w.must(open(id), 204)
	wantProblem(t, open(value.NewID()), 404, "not-found")
	if n := w.count(`SELECT count(*) FROM communication.announcement_opening WHERE unit_id=$1`, w.unit); n != 0 {
		t.Errorf("the school counted %d guardian openings", n)
	}
}
