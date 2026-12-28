//go:build integration

package integration

import (
	"fmt"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

const (
	supportTeachers = "/inclusive/support-teachers"
	accommodations  = "/inclusive/accommodations"
	childPlans      = "/inclusive/family/plans"
	extraTime       = "Tambah 15 menit saat ulangan"
	noDrafts        = `"0"`
)

// inclusiveWorld is a school with a portal. homeroom_b is the special support teacher, homeroom_a leads the class of a1
// and maths teaches a subject there. It is Friday 12 February 2027, 10:00.
func inclusiveWorld(t *testing.T) *studentWorld {
	t.Helper()
	w := newStudentWorld(t)
	for _, module := range []string{"inclusive", "academic"} {
		w.exec(`INSERT INTO entitlement.activation(id,agreement_id,unit_id,module,starts_on,ends_on,created_by)
 SELECT $1,agreement_id,unit_id,$3,starts_on,ends_on,created_by FROM entitlement.activation WHERE unit_id=$2 AND module='finance'`, value.NewID(), w.unit, module)
	}
	w.exec(`INSERT INTO flag.feature_flags(key,unit_id,enabled) VALUES ('inclusive.learning_plans',$1,true)`, w.unit)
	w.exec(`UPDATE roster.homeroom_assignment SET effective_from='2027-01-04' WHERE unit_id=$1`, w.unit)
	w.openDoor()
	w.subjects["principal"] = w.principal("kepala")
	w.subjects["maths"] = reportWorld{savingsWorld: w.savingsWorld}.member("maths", "teacher")
	subject := value.NewID()
	w.exec(`INSERT INTO academic.subject(id,unit_id,code,name,category,reporting,position) VALUES($1,$2,'MTK','Matematika','general','score',1)`, subject, w.unit)
	w.exec(`INSERT INTO academic.teaching(id,unit_id,school_year_id,class_group_id,subject_id,staff_id)
 SELECT $1,$2,school_year_id,$3,$4,$5 FROM roster.semester WHERE unit_id=$2 AND number=2`, value.NewID(), w.unit, w.classes["homeroom_a"], subject, w.staff["maths"])
	w.must(w.nameSupport("principal", "homeroom_b"), 204)
	return w
}

func (w *familyWorld) nameSupport(role string, teachers ...string) *httptest.ResponseRecorder {
	w.t.Helper()
	ids := make([]string, len(teachers))
	for i, t := range teachers {
		ids[i] = `"` + w.staff[t].String() + `"`
	}
	return w.teacher(role, "PUT", supportTeachers, `{"staffIds":[`+strings.Join(ids, ",")+`]}`)
}

func planText(needs, goals, helps string) string {
	return fmt.Sprintf(`{"assessedOn":"2027-02-10","strengths":"Lancar berhitung","barriers":"Huruf kecil sulit terbaca","needs":"%s",
 "begins":"2027-02-12","review":"2027-06-18","goals":[%s],"accommodations":[%s]}`, needs, goals, helps)
}

func wholePlan() string {
	return planText("Teks besar", `{"aim":"Membaca satu paragraf","steps":"Mulai dari satu kalimat","measure":"Tiga dari empat kali"}`, `{"kind":"time","detail":"`+extraTime+`"}`)
}

func (w *familyWorld) draft(role, child, version, body string) *httptest.ResponseRecorder {
	w.t.Helper()
	return w.as(w.subjects[role], "PUT", "/inclusive/students/"+w.students[child].String()+"/draft", body, tenancy.Header, w.unit.String(), "If-Match", version)
}

// plans reads the plans of a child as the support teacher, the one in the making first.
func (w *familyWorld) plans(child string) []map[string]any {
	w.t.Helper()
	return rows(w.must(w.teacher("homeroom_b", "GET", "/inclusive/students/"+w.students[child].String()+"/plans", ""), 200), "plans")
}

func (w *familyWorld) share(child string) *httptest.ResponseRecorder {
	w.t.Helper()
	p := w.plans(child)[0]
	return w.as(w.subjects["homeroom_b"], "POST", fmt.Sprintf("/inclusive/plans/%v/share", p["id"]), "", tenancy.Header, w.unit.String(), "If-Match", fmt.Sprintf(`"%v"`, p["version"]))
}

// proposed writes a whole plan, shares it and returns its ID.
func (w *familyWorld) proposed(child string) any {
	w.t.Helper()
	w.must(w.draft("homeroom_b", child, noDrafts, wholePlan()), 204)
	w.must(w.share(child), 204)
	return w.plans(child)[0]["id"]
}

func (w *familyWorld) planStep(role string, plan any, step, body string) *httptest.ResponseRecorder {
	w.t.Helper()
	return w.teacher(role, "POST", fmt.Sprintf("/inclusive/plans/%v/%s", plan, step), body)
}

func (w *familyWorld) said(guardian any, agreed bool) string {
	return fmt.Sprintf(`{"version":2,"guardianId":"%v","agreed":%t,"via":"in_person","note":""}`, guardian, agreed)
}

func (w *familyWorld) parentAnswers(user, child string, plan any, body string) *httptest.ResponseRecorder {
	w.t.Helper()
	return w.as(user, "POST", fmt.Sprintf("%s/%v/answer", childPlans, plan), body, tenancy.ChildHeader, w.students[child].String())
}

func (w *familyWorld) helps(role string) []map[string]any {
	w.t.Helper()
	return rows(w.must(w.teacher(role, "GET", accommodations, ""), 200), "items")
}

const agrees = `{"version":2,"agreed":true,"note":""}`

func TestLearningPlansAreOffByDefault(t *testing.T) {
	t.Parallel()
	w := inclusiveWorld(t)
	w.exec(`UPDATE flag.feature_flags SET enabled=false WHERE key='inclusive.learning_plans' AND unit_id=$1`, w.unit)
	w.openDoor()
	wantProblem(t, w.teacher("principal", "GET", supportTeachers, ""), 403, "inclusive-off")
	wantProblem(t, w.teacher("homeroom_a", "GET", accommodations, ""), 403, "inclusive-off")
	wantProblem(t, w.teacher("homeroom_b", "GET", "/inclusive/pupils", ""), 403, "inclusive-off")
	wantProblem(t, w.about("ibu", "a1", childPlans), 403, "inclusive-off")
}

// AC-001 and AC-008: a plan belongs to the support teachers and the guardian.
func TestOnlySupportTeachersReadPlans(t *testing.T) {
	t.Parallel()
	w := inclusiveWorld(t)
	plan := w.proposed("a1")
	w.must(w.planStep("homeroom_b", plan, "answer", w.said(w.guardians["a1"], true)), 204)
	student := "/inclusive/students/" + w.students["a1"].String() + "/plans"
	for _, path := range []string{"/inclusive/pupils", student} {
		for _, role := range []string{"homeroom_a", "maths"} {
			wantProblem(t, w.teacher(role, "GET", path, ""), 403, "support-teachers-only")
		}
		for _, role := range []string{"principal", "operator", "treasurer", "teller"} {
			if rec := w.teacher(role, "GET", path, ""); rec.Code != 403 {
				t.Errorf("%s reads %s: %d", role, path, rec.Code)
			}
		}
	}
	wantProblem(t, w.draft("homeroom_a", "a1", noDrafts, wholePlan()), 403, "support-teachers-only")
	if rec := w.nameSupport("homeroom_b", "homeroom_a"); rec.Code != 403 {
		t.Errorf("a teacher names support teachers: %d", rec.Code)
	}

	staff := tenancy.Scope{Subject: "x", Unit: w.unit, Foundation: w.foundation, Write: true}
	as := func(role string) string {
		return `SELECT count(*) FROM set_config('inclusive.teacher','` + w.staff[role].String() + `',true), inclusive.plan`
	}
	other := tenancy.Scope{Subject: "x", Unit: value.NewID(), Foundation: w.foundation, Write: true}
	for name, c := range map[string]struct {
		scope tenancy.Scope
		sql   string
		want  int
	}{
		"without the check":   {staff, `SELECT count(*) FROM inclusive.plan`, 0},
		"a teacher's name":    {staff, as("homeroom_a"), 0},
		"the support teacher": {staff, as("homeroom_b"), 1},
		"another unit":        {other, as("homeroom_b"), 0},
	} {
		if n, err := w.scopedCount(c.scope, c.sql); err != nil || n != c.want {
			t.Errorf("%s opens %d plans, want %d: %v", name, n, c.want, err)
		}
	}
	if n, err := w.scopedCount(other, `SELECT count(*) FROM inclusive.accommodations(ARRAY['`+w.students["a1"].String()+`']::uuid[],'2027-02-12')`); err != nil || n != 0 {
		t.Errorf("another unit reads %d accommodations: %v", n, err)
	}

	w.must(w.nameSupport("principal"), 204)
	wantProblem(t, w.teacher("homeroom_b", "GET", student, ""), 403, "support-teachers-only")
	if n, err := w.scopedCount(staff, as("homeroom_b")); err != nil || n != 0 {
		t.Errorf("a former support teacher opens %d plans: %v", n, err)
	}
	if n := w.count(`SELECT count(*) FROM audit.entry WHERE action LIKE 'inclusive.%'`); n < 4 {
		t.Errorf("%d audit entries", n)
	}
	if n := w.count(`SELECT count(*) FROM audit.entry WHERE entry::text ILIKE '%berhitung%' OR entry::text ILIKE '%teks besar%' OR entry::text ILIKE '%paragraf%' OR entry::text ILIKE '%15 menit%'`); n != 0 {
		t.Errorf("%d audit entries hold words of a plan", n)
	}
}

// AC-002: a draft, its versions and what sharing needs.
func TestADraftIsSharedWhenComplete(t *testing.T) {
	t.Parallel()
	w := inclusiveWorld(t)
	w.must(w.draft("homeroom_b", "a1", noDrafts, planText("", "", "")), 204)
	wantProblem(t, w.draft("homeroom_b", "a1", noDrafts, wholePlan()), 412, "version-conflict")
	wantProblem(t, w.share("a1"), 409, "plan-incomplete")
	edit := editPlan(w.plans("a1")[0], wholePlan())
	w.must(w.draft("homeroom_b", "a1", `"1"`, edit), 204)
	wantProblem(t, w.draft("homeroom_b", "a1", `"1"`, edit), 412, "version-conflict")
	w.must(w.share("a1"), 204)
	p := w.plans("a1")[0]
	if rec := w.draft("homeroom_b", "a1", fmt.Sprintf(`"%v"`, p["version"]), editPlan(p, wholePlan())); rec.Code != 412 && rec.Code != 409 {
		t.Errorf("a shared plan changes: %d %s", rec.Code, rec.Body)
	}
	wantProblem(t, w.share("a1"), 409, "plan-moved-on")
	wantProblem(t, w.draft("homeroom_b", "a2", noDrafts, strings.Replace(wholePlan(), "2027-06-18", "2028-06-18", 1)), 422, "validation-failed")
	stranger := w.as(w.subjects["homeroom_b"], "PUT", "/inclusive/students/"+value.NewID().String()+"/draft", wholePlan(), tenancy.Header, w.unit.String(), "If-Match", noDrafts)
	wantProblem(t, stranger, 404, "not-found")
}

// AC-003 and AC-004: what reaches the teachers of the class, and when.
func TestTeachersOfTheClassReadAccommodations(t *testing.T) {
	t.Parallel()
	w := inclusiveWorld(t)
	father, link := w.linkAnother("a1", "Bapak Siswa", false)
	plan := w.proposed("a1")
	for _, role := range []string{"homeroom_a", "maths", "principal"} {
		if got := w.helps(role); len(got) != 0 {
			t.Errorf("%s reads what nobody agreed to: %v", role, got)
		}
	}
	wantProblem(t, w.planStep("homeroom_b", plan, "answer", w.said(father, true)), 409, "guardian-not-verified")
	wantProblem(t, w.planStep("homeroom_b", plan, "answer", w.said(w.guardians["b1"], true)), 409, "guardian-not-verified")
	w.authority(link, w.unit)
	w.must(w.planStep("homeroom_b", plan, "answer", w.said(father, true)), 204)
	wantProblem(t, w.planStep("homeroom_b", plan, "answer", w.said(father, true)), 409, "plan-moved-on")
	for _, role := range []string{"homeroom_a", "maths", "principal"} {
		rec := w.teacher(role, "GET", accommodations, "")
		if got := rows(w.must(rec, 200), "items"); len(got) != 1 || !strings.Contains(rec.Body.String(), extraTime) {
			t.Errorf("%s reads %v", role, got)
		}
		for _, secret := range []string{"berhitung", "Huruf kecil", "Teks besar", "paragraf"} {
			if strings.Contains(rec.Body.String(), secret) {
				t.Errorf("%s reads %q", role, secret)
			}
		}
	}
	if got := w.helps("homeroom_b"); len(got) != 0 {
		t.Errorf("a teacher of another class reads %v", got)
	}
	for _, role := range []string{"operator", "treasurer", "teller"} {
		if rec := w.teacher(role, "GET", accommodations, ""); rec.Code != 403 {
			t.Errorf("%s reads accommodations: %d", role, rec.Code)
		}
	}

	// A new plan takes over only when it is agreed to.
	w.must(w.draft("homeroom_b", "a1", noDrafts, strings.Replace(wholePlan(), extraTime, "Cetak soal dengan huruf besar", 1)), 204)
	w.must(w.share("a1"), 204)
	if rec := w.teacher("maths", "GET", accommodations, ""); !strings.Contains(rec.Body.String(), extraTime) {
		t.Errorf("the plan in use is gone while a new one waits: %s", rec.Body)
	}
	w.must(w.parentAnswers("ibu", "a1", w.plans("a1")[0]["id"], agrees), 204)
	if rec := w.teacher("maths", "GET", accommodations, ""); strings.Contains(rec.Body.String(), extraTime) || !strings.Contains(rec.Body.String(), "huruf besar") {
		t.Errorf("after the new agreement a teacher reads %s", rec.Body)
	}
	if got := w.plans("a1"); len(got) != 2 || got[0]["state"] != "agreed" || got[1]["state"] != "ended" {
		t.Errorf("plans %v", got)
	}

	// Teachers who leave the class lose sight of it.
	w.exec(`UPDATE academic.teaching SET active=false WHERE staff_id=$1`, w.staff["maths"])
	w.lead("homeroom_a", nil)
	for _, role := range []string{"homeroom_a", "maths"} {
		if got := w.helps(role); len(got) != 0 {
			t.Errorf("%s left the class and reads %v", role, got)
		}
	}
	w.must(w.planStep("homeroom_b", w.plans("a1")[0]["id"], "end", `{"reason":"Tidak perlu lagi"}`), 204)
	if got := w.helps("principal"); len(got) != 0 {
		t.Errorf("an ended plan reaches the principal: %v", got)
	}
}

// AC-005 and AC-007: the guardian's side.
func TestGuardianAnswersAPlan(t *testing.T) {
	t.Parallel()
	w := inclusiveWorld(t)
	w.enrol("murid", "a1")
	w.must(w.draft("homeroom_b", "a1", noDrafts, wholePlan()), 204)
	plan := w.plans("a1")[0]["id"]
	if got := rows(w.must(w.about("ibu", "a1", childPlans), 200), "items"); len(got) != 0 {
		t.Errorf("a draft reaches the guardian: %v", got)
	}
	wantProblem(t, w.parentAnswers("ibu", "a1", plan, agrees), 409, "plan-moved-on")
	w.must(w.share("a1"), 204)
	wantProblem(t, w.about("lain", "a1", childPlans), 404, "child-not-found")
	wantProblem(t, w.parentAnswers("lain", "b1", plan, agrees), 409, "plan-moved-on")
	if rec := w.about("murid", "a1", childPlans); rec.Code == 200 {
		t.Errorf("the pupil reads the plan: %s", rec.Body)
	}
	if rec := w.parentAnswers("murid", "a1", plan, agrees); rec.Code < 400 {
		t.Errorf("the pupil answers: %d", rec.Code)
	}
	wantProblem(t, w.parentAnswers("ibu", "a1", plan, `{"version":2,"agreed":false,"note":" "}`), 422, "validation-failed")
	w.must(w.parentAnswers("ibu", "a1", plan, `{"version":2,"agreed":false,"note":"Boleh pakai kacamata?"}`), 204)
	if p := w.plans("a1")[0]; p["state"] != "draft" || p["answerNote"] != "Boleh pakai kacamata?" {
		t.Errorf("after a no the plan is %v", p)
	}
	if got := rows(w.must(w.teacher("homeroom_b", "GET", "/inclusive/pupils", ""), 200), "items"); len(got) == 0 || !strings.Contains(fmt.Sprint(got), "returned") {
		t.Errorf("the list shows %v", got)
	}
	w.must(w.share("a1"), 204)
	w.must(w.parentAnswers("ibu", "a1", plan, `{"version":4,"agreed":true,"note":""}`), 204)
	wantProblem(t, w.parentAnswers("ibu", "a1", plan, agrees), 409, "plan-moved-on")
	w.progressReachesTheGuardian(plan)

	for guardian, want := range map[string]int{"a1": 1, "b1": 0} {
		if n, err := w.familyCount(guardian, w.guardians[guardian], `SELECT count(*) FROM inclusive.family_plans('2026-01-01')`); err != nil || n != want {
			t.Errorf("the guardian of %s reads %d plans, want %d: %v", guardian, n, want, err)
		}
	}
	for _, table := range []string{"plan", "progress", "support_teacher"} {
		if _, err := w.familyCount("a1", w.guardians["a1"], `SELECT count(*) FROM inclusive.`+table); err == nil || !strings.Contains(err.Error(), "42501") {
			t.Errorf("a family reads the table %s: %v", table, err)
		}
	}
}

func (w *studentWorld) progressReachesTheGuardian(plan any) {
	t := w.t
	t.Helper()
	goal := rows(w.plans("a1")[0], "goals")[0]["id"]
	note := func(goal any, key string) *httptest.ResponseRecorder {
		return w.as(w.subjects["homeroom_b"], "POST", fmt.Sprintf("/inclusive/plans/%v/progress", plan), fmt.Sprintf(`{"goalId":"%v","level":"partly","note":"Dua kalimat"}`, goal),
			tenancy.Header, w.unit.String(), "Idempotency-Key", key)
	}
	first := w.must(note(goal, "satu"), 201)["id"]
	if again := w.must(note(goal, "satu"), 201)["id"]; again != first {
		t.Error("a retry made a second note")
	}
	wantProblem(t, note(value.NewID(), "dua"), 404, "not-found")
	if text := w.about("ibu", "a1", childPlans).Body.String(); !strings.Contains(text, "Dua kalimat") || strings.Contains(text, "staffName") {
		t.Errorf("the guardian reads %s", text)
	}
	void := func(role string) *httptest.ResponseRecorder {
		return w.teacher(role, "POST", fmt.Sprintf("/inclusive/progress/%v/void", first), `{"reason":"Salah murid"}`)
	}
	w.must(w.nameSupport("principal", "homeroom_b", "homeroom_a"), 204)
	wantProblem(t, void("homeroom_a"), 404, "not-found")
	w.must(void("homeroom_b"), 204)
	wantProblem(t, void("homeroom_b"), 409, "progress-voided")
	if text := w.about("ibu", "a1", childPlans).Body.String(); strings.Contains(text, "Dua kalimat") || strings.Contains(text, "Salah murid") {
		t.Errorf("a voided note reaches the guardian: %s", text)
	}
}

// AC-006: the guardian agrees in the portal while staff write down a talk.
func TestTwoAnswersLeaveOneOutcome(t *testing.T) {
	t.Parallel()
	w := inclusiveWorld(t)
	w.must(w.planStep("homeroom_b", w.proposed("a1"), "answer", w.said(w.guardians["a1"], true)), 204)
	plan := w.proposed("a1")
	codes := make([]int, 2)
	var wait sync.WaitGroup
	wait.Go(func() { codes[0] = w.parentAnswers("ibu", "a1", plan, agrees).Code })
	wait.Go(func() {
		codes[1] = w.planStep("homeroom_b", plan, "answer", `{"version":2,"guardianId":"`+w.guardians["a1"].String()+`","agreed":false,"via":"phone","note":"Nanti dulu"}`).Code
	})
	wait.Wait()
	if codes[0]+codes[1] != 204+409 {
		t.Errorf("two answers gave %v", codes)
	}
	if n := w.count(`SELECT count(*) FROM inclusive.plan WHERE state='agreed'`); n != 1 {
		t.Errorf("%d plans in use", n)
	}
}

func TestDraftEditNamesThePlanRead(t *testing.T) {
	t.Parallel()
	w := inclusiveWorld(t)
	w.must(w.draft("homeroom_b", "a1", noDrafts, wholePlan()), 204)
	old := w.plans("a1")[0]
	w.must(w.share("a1"), 204)
	w.must(w.planStep("homeroom_b", old["id"], "answer", w.said(w.guardians["a1"], true)), 204)
	w.must(w.draft("homeroom_b", "a1", noDrafts, wholePlan()), 204)
	next := w.plans("a1")[0]
	if next["id"] == old["id"] || next["version"] != old["version"] {
		t.Fatal("expected a new plan with the same initial version")
	}
	wantProblem(t, w.draft("homeroom_b", "a1", `"1"`, editPlan(old, strings.Replace(wholePlan(), extraTime, "Teks lebih besar", 1))), 412, "version-conflict")
	if got := w.plans("a1")[0]; got["version"] != next["version"] {
		t.Fatal("replacement draft changed")
	}
}

func editPlan(plan map[string]any, body string) string {
	return fmt.Sprintf(`{"planId":"%v",`, plan["id"]) + body[1:]
}

func TestAnswersNameTheShareRead(t *testing.T) {
	t.Parallel()
	w := inclusiveWorld(t)
	active := w.proposed("a1")
	w.must(w.planStep("homeroom_b", active, "answer", w.said(w.guardians["a1"], true)), 204)
	plan := w.proposed("a1")
	var version any
	for _, shared := range rows(w.must(w.about("ibu", "a1", childPlans), 200), "items") {
		if shared["id"] == plan {
			version = shared["version"]
		}
	}
	if fmt.Sprint(version) != "2" {
		t.Fatal("guardian did not receive the shared version")
	}
	w.must(w.parentAnswers("ibu", "a1", plan, `{"version":2,"agreed":false,"note":"Baca lagi"}`), 204)
	w.must(w.draft("homeroom_b", "a1", `"3"`, editPlan(w.plans("a1")[0], strings.Replace(wholePlan(), extraTime, "Teks lebih besar", 1))), 204)
	w.must(w.share("a1"), 204)
	wantProblem(t, w.parentAnswers("ibu", "a1", plan, agrees), 409, "plan-moved-on")
	wantProblem(t, w.planStep("homeroom_b", plan, "answer", w.said(w.guardians["a1"], true)), 409, "plan-moved-on")
	if got := w.plans("a1"); got[0]["state"] != "shared" || got[1]["id"] != active || got[1]["state"] != "agreed" {
		t.Fatal("stale answer displaced the plan in use")
	}
	w.must(w.parentAnswers("ibu", "a1", plan, `{"version":5,"agreed":true,"note":""}`), 204)
}
