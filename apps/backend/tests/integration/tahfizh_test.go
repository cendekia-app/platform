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

const childTahfizh = "/tahfizh/family/progress"

// tahfizhWorld is a school with a portal and one circle: homeroom_b's teacher hears a1, who sits in homeroom_a's class.
func tahfizhWorld(t *testing.T) (*studentWorld, map[string]any) {
	t.Helper()
	w := newStudentWorld(t)
	w.exec(`INSERT INTO entitlement.activation(id,agreement_id,unit_id,module,starts_on,ends_on,created_by)
 SELECT $1,agreement_id,unit_id,'tahfizh',starts_on,ends_on,created_by FROM entitlement.activation WHERE unit_id=$2 AND module='finance'`, value.NewID(), w.unit)
	w.exec(`INSERT INTO flag.feature_flags(key,unit_id,enabled) VALUES ('tahfizh.progress',$1,true)`, w.unit)
	w.exec(`UPDATE roster.homeroom_assignment SET effective_from='2027-01-04' WHERE unit_id=$1`, w.unit)
	w.openDoor()
	w.subjects["principal"] = w.principal("kepala")
	return w, w.must(w.circle("Halaqah Abu Bakar", "homeroom_b", "a1"), 201)
}

func (w *familyWorld) circleBody(name, role string, archived bool, children ...string) string {
	ids := make([]string, len(children))
	for i, c := range children {
		ids[i] = `"` + w.students[c].String() + `"`
	}
	return fmt.Sprintf(`{"name":"%s","staffId":"%s","studentIds":[%s],"archived":%t}`, name, w.staff[role], strings.Join(ids, ","), archived)
}

func (w *familyWorld) circle(name, role string, children ...string) *httptest.ResponseRecorder {
	w.t.Helper()
	return w.teacher("principal", "POST", "/tahfizh/halaqahs", strings.Replace(w.circleBody(name, role, false, children...), `,"archived":false`, "", 1))
}

func (w *familyWorld) tahfizh(child, path string) string {
	return "/tahfizh/students/" + w.students[child].String() + path
}

// recite records verses of one surah, such as recite("homeroom_b", "a1", "new", "fluent", "2027-02-12", 78, 1, 40).
func (w *familyWorld) recite(role, child, kind, fluency, day string, surah, first, last int, headers ...string) *httptest.ResponseRecorder {
	w.t.Helper()
	body := fmt.Sprintf(`{"studentId":"%s","heardOn":"%s","kind":"%s","fluency":"%s","first":{"surah":%d,"ayah":%d},"last":{"surah":%d,"ayah":%d},"note":"Makhraj sudah baik"}`,
		w.students[child], day, kind, fluency, surah, first, surah, last)
	return w.as(w.subjects[role], "POST", "/tahfizh/deposits", body, append(headers, tenancy.Header, w.unit.String())...)
}

func (w *familyWorld) memorised(role, child string) map[string]any {
	w.t.Helper()
	return w.must(w.teacher(role, "GET", w.tahfizh(child, "/progress"), ""), 200)
}

func TestTahfizhIsOffByDefault(t *testing.T) {
	t.Parallel()
	w := portalWorld(t)
	w.exec(`INSERT INTO entitlement.activation(id,agreement_id,unit_id,module,starts_on,ends_on,created_by)
 SELECT $1,agreement_id,unit_id,'tahfizh',starts_on,ends_on,created_by FROM entitlement.activation WHERE unit_id=$2 AND module='finance'`, value.NewID(), w.unit)
	wantProblem(t, w.teacher("homeroom_a", "GET", "/tahfizh/halaqahs", ""), 403, "tahfizh-off")
	wantProblem(t, w.about("ibu", "a1", childTahfizh), 403, "tahfizh-off")
}

// AC-001, AC-004: what counts, which days are open, and one record per key.
func TestDepositsAddUp(t *testing.T) {
	t.Parallel()
	w, _ := tahfizhWorld(t)
	const today = "2027-02-12"
	w.must(w.recite("homeroom_b", "a1", "new", "fluent", today, 78, 1, 40, "Idempotency-Key", "satu"), 201)
	w.must(w.recite("homeroom_b", "a1", "new", "fluent", today, 78, 1, 40, "Idempotency-Key", "satu"), 201)
	wantProblem(t, w.recite("homeroom_b", "a1", "new", "hesitant", today, 78, 1, 40, "Idempotency-Key", "satu"), 422, "idempotency-key-reused")
	w.must(w.recite("homeroom_b", "a1", "new", "hesitant", today, 78, 31, 40), 201)   // the same verses again
	w.must(w.recite("homeroom_b", "a1", "new", "repeat", today, 79, 1, 46), 201)      // not known yet
	w.must(w.recite("homeroom_b", "a1", "revision", "fluent", today, 78, 1, 40), 201) // adds nothing
	w.must(w.recite("homeroom_b", "a1", "earlier", "fluent", "2020-01-01", 1, 1, 7), 201)
	got := w.memorised("homeroom_b", "a1")
	if got["verses"] != 47.0 || got["completeJuz"] != 0.0 || len(rows(got, "deposits")) != 5 || got["canWrite"] != true {
		t.Errorf("progress %v", got)
	}
	if last := rows(got, "juz")[29]; last["memorised"] != 40.0 || last["size"] != 564.0 || last["revisedOn"] != today {
		t.Errorf("juz 30 %v", last)
	}
	wantProblem(t, w.recite("homeroom_b", "a1", "new", "fluent", "2027-01-12", 80, 1, 5), 409, "tahfizh-closed-day")
	w.must(w.recite("homeroom_b", "a1", "new", "fluent", "2027-01-13", 80, 1, 5), 201)
	wantProblem(t, w.recite("homeroom_b", "a1", "new", "fluent", "2027-02-13", 80, 1, 5), 409, "tahfizh-closed-day")
	if rec := w.recite("homeroom_b", "a1", "new", "fluent", today, 1, 1, 8); rec.Code != 422 || !strings.Contains(rec.Body.String(), "body.last") {
		t.Errorf("verse 8 of Al-Fatihah: %d %s", rec.Code, rec.Body)
	}
	list := w.must(w.teacher("homeroom_b", "GET", "/tahfizh/progress?halaqahId="+w.halaqahOf("a1"), ""), 200)
	if pupils := rows(list, "pupils"); len(pupils) != 1 || pupils[0]["verses"] != 52.0 || pupils[0]["last"].(map[string]any)["heardOn"] != today {
		t.Errorf("circle %v", list)
	}

	key := []string{"Idempotency-Key", "bersamaan"}
	var wait sync.WaitGroup
	for range 4 {
		wait.Go(func() { w.recite("homeroom_b", "a1", "new", "fluent", today, 112, 1, 4, key...) })
	}
	wait.Wait()
	if n := w.count(`SELECT count(*) FROM tahfizh.deposit WHERE submission_key='bersamaan'`); n != 1 {
		t.Errorf("%d deposits for one key", n)
	}
	if n := w.count(`SELECT count(*) FROM audit.entry WHERE action LIKE 'tahfizh.%' AND entry::text ILIKE '%makhraj%'`); n != 0 {
		t.Errorf("%d audit entries hold a note", n)
	}
}

func (w *familyWorld) halaqahOf(child string) string {
	w.t.Helper()
	var id value.ID
	if err := w.db.Owner.QueryRow(w.t.Context(), `SELECT halaqah_id FROM tahfizh.membership WHERE student_id=$1 AND left_at IS NULL`, w.students[child]).Scan(&id); err != nil {
		w.t.Fatal(err)
	}
	return id.String()
}

// AC-003: a pupil is in one circle, and a teacher who lost them can do nothing more.
func TestPupilChangesCircle(t *testing.T) {
	t.Parallel()
	w, first := tahfizhWorld(t)
	w.must(w.recite("homeroom_b", "a1", "new", "fluent", "2027-02-12", 112, 1, 4), 201)
	wantProblem(t, w.circle("halaqah abu bakar", "homeroom_a"), 409, "halaqah-name-taken")
	second := w.must(w.circle("Halaqah Umar", "homeroom_a", "a1", "a2"), 201)
	if n := len(rows(second, "pupils")); n != 2 {
		t.Fatalf("%d pupils in the new circle", n)
	}
	wantProblem(t, w.recite("homeroom_b", "a1", "new", "fluent", "2027-02-12", 113, 1, 5), 404, "not-found")
	wantProblem(t, w.teacher("homeroom_b", "GET", w.tahfizh("a1", "/progress"), ""), 404, "not-found")
	if got := w.memorised("homeroom_a", "a1"); got["verses"] != 4.0 || got["canWrite"] != true {
		t.Errorf("the new teacher sees %v", got)
	}
	if n := w.count(`SELECT count(*) FROM tahfizh.membership WHERE student_id=$1`, w.students["a1"]); n != 2 {
		t.Errorf("%d memberships, want the old one kept", n)
	}

	// Archived: everybody is free, the history stays, nobody adds to it.
	change := func(c map[string]any, body string) *httptest.ResponseRecorder {
		return w.as(w.subjects["principal"], "PUT", "/tahfizh/halaqahs/"+w.id(c).String(), body, tenancy.Header, w.unit.String(), "If-Match", fmt.Sprintf(`"%v"`, c["version"]))
	}
	w.must(change(second, w.circleBody("Halaqah Umar", "homeroom_a", true)), 200)
	wantProblem(t, w.recite("homeroom_a", "a1", "new", "fluent", "2027-02-12", 113, 1, 5), 409, "tahfizh-no-circle")
	if got := w.memorised("homeroom_a", "a1"); got["verses"] != 4.0 || got["canWrite"] != false || got["halaqah"] != nil {
		t.Errorf("a pupil without a circle %v", got)
	}
	first["version"] = 9
	wantProblem(t, change(first, w.circleBody("Baru", "homeroom_b", false)), 412, "version-conflict")
}

// AC-005 and AC-007 for the database.
func TestTahfizhRefusesEverybodyElse(t *testing.T) {
	t.Parallel()
	w, circle := tahfizhWorld(t)
	w.must(w.recite("homeroom_b", "a1", "new", "fluent", "2027-02-12", 112, 1, 4), 201)
	w.must(w.recite("principal", "a1", "revision", "fluent", "2027-02-12", 112, 1, 4), 201)
	path := w.tahfizh("a1", "/progress")
	for _, role := range []string{"homeroom_a", "homeroom_b", "principal"} {
		w.memorised(role, "a1")
	}
	if got := w.memorised("homeroom_a", "a1"); got["canWrite"] != false {
		t.Error("the homeroom teacher may write in another teacher's circle")
	}
	w.must(w.teacher("homeroom_a", "GET", "/tahfizh/progress?classGroupId="+w.classes["homeroom_a"].String(), ""), 200)
	for role, open := range map[string]string{
		"treasurer": path, "teller": path, "operator": path,
		"homeroom_a": "/tahfizh/progress?halaqahId=" + w.id(circle).String(),
		"homeroom_b": "/tahfizh/progress?classGroupId=" + w.classes["homeroom_a"].String(),
	} {
		if rec := w.teacher(role, "GET", open, ""); rec.Code != 403 && rec.Code != 404 {
			t.Errorf("%s reads %s: %d %s", role, open, rec.Code, rec.Body)
		}
	}
	if rec := w.recite("homeroom_a", "a1", "new", "fluent", "2027-02-12", 113, 1, 5); rec.Code != 404 {
		t.Errorf("a teacher of another circle writes: %d", rec.Code)
	}
	if rec := w.teacher("homeroom_a", "POST", "/tahfizh/halaqahs", `{"name":"Sendiri","staffId":"`+w.staff["homeroom_a"].String()+`","studentIds":[]}`); rec.Code != 403 {
		t.Errorf("a teacher makes a circle: %d", rec.Code)
	}
	if got := rows(w.must(w.teacher("operator", "GET", "/tahfizh/halaqahs", ""), 200), "halaqahs"); len(got) != 1 {
		t.Errorf("the office sees %d circles", len(got))
	}
	if got := rows(w.must(w.teacher("homeroom_a", "GET", "/tahfizh/halaqahs", ""), 200), "halaqahs"); len(got) != 0 {
		t.Errorf("a teacher sees %d circles of others", len(got))
	}
	wantProblem(t, w.about("lain", "a1", childTahfizh), 404, "child-not-found")

	for _, table := range []string{"halaqah", "membership", "deposit", "juz_exam", "goal"} {
		if _, err := w.familyCount("a1", w.guardians["a1"], `SELECT count(*) FROM tahfizh.`+table); err == nil || !strings.Contains(err.Error(), "42501") {
			t.Errorf("a guardian's request reads %s: %v", table, err)
		}
	}
	for child, want := range map[string]int{"a1": 2, "b1": 0} {
		if n, err := w.familyCount(child, w.guardians[child], `SELECT count(*) FROM tahfizh.family_deposits()`); err != nil || n != want {
			t.Errorf("deposits of %s: %d %v", child, n, err)
		}
	}
	for name, scope := range map[string]tenancy.Scope{
		"another unit":      {Subject: "x", Unit: value.NewID(), Foundation: w.foundation, Write: true},
		"a read-only scope": {Subject: "x", Unit: w.unit, Foundation: w.foundation},
	} {
		if n, err := w.scopedCount(scope, `SELECT count(*) FROM tahfizh.deposit`); err != nil || n != 0 {
			t.Errorf("%s: %d %v", name, n, err)
		}
	}
}

// AC-006 and AC-007: exams, goals and voided records, as staff, a guardian and the pupil see them.
func TestFamilyReadsMemorisation(t *testing.T) {
	t.Parallel()
	w, _ := tahfizhWorld(t)
	wrong := w.must(w.recite("homeroom_b", "a1", "new", "fluent", "2027-02-12", 2, 1, 286), 201)
	w.must(w.recite("homeroom_b", "a1", "new", "fluent", "2027-02-12", 114, 1, 6), 201)
	exam := fmt.Sprintf(`{"studentId":"%s","heldOn":"2027-02-12","firstJuz":30,"lastJuz":30,"mark":88,"passed":true,"note":"Lancar"}`, w.students["a1"])
	w.must(w.teacher("homeroom_b", "POST", "/tahfizh/exams", exam), 201)
	bad := w.must(w.teacher("homeroom_b", "POST", "/tahfizh/exams", strings.Replace(exam, `"mark":88`, `"mark":8`, 1)), 201)
	w.must(w.teacher("homeroom_b", "PUT", w.tahfizh("a1", "/goal"), `{"goal":{"juz":2,"by":"2027-06-20"}}`), 204)
	void := func(kind string, record map[string]any) *httptest.ResponseRecorder {
		return w.teacher("homeroom_b", "POST", fmt.Sprintf("/tahfizh/%s/%v/void", kind, record["id"]), `{"reason":"Salah murid"}`)
	}
	w.must(void("deposits", wrong), 204)
	wantProblem(t, void("deposits", wrong), 409, "tahfizh-voided")
	w.must(void("exams", bad), 204)

	staff := w.memorised("homeroom_b", "a1")
	if staff["verses"] != 6.0 || len(rows(staff, "deposits")) != 2 || len(rows(staff, "exams")) != 2 || !strings.Contains(fmt.Sprint(staff), "Salah murid") {
		t.Errorf("staff read %v", staff)
	}
	w.enrol("murid", "a1")
	for _, who := range []string{"ibu", "murid"} {
		rec := w.about(who, "a1", childTahfizh)
		got := w.must(rec, 200)
		if got["verses"] != 6.0 || len(rows(got, "deposits")) != 1 || len(rows(got, "exams")) != 1 || got["goal"].(map[string]any)["juz"] != 2.0 {
			t.Errorf("%s reads %v", who, got)
		}
		if text := rec.Body.String(); strings.Contains(text, "Salah murid") || strings.Contains(text, "staffName") {
			t.Errorf("%s reads what stays with the school: %s", who, text)
		}
	}
	w.must(w.teacher("homeroom_b", "PUT", w.tahfizh("a1", "/goal"), `{}`), 204)
	if got := w.memorised("homeroom_b", "a1"); got["goal"] != nil {
		t.Errorf("goal %v after it was removed", got["goal"])
	}
}
