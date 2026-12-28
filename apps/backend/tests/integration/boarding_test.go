//go:build integration

package integration

import (
	"fmt"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

const (
	dormitories  = "/boarding/dormitories"
	childLeaves  = "/boarding/family/leaves"
	keepersPath  = "/boarding/health/keepers"
	visitsPath   = "/boarding/health/visits"
	tomorrowNoon = "2027-02-13T12:00:00+07:00"
)

// boardingWorld is a school with a portal. homeroom_b takes care of the boys' dormitory, homeroom_a keeps the health post.
// a1 and a2 are boys, b1 is a girl. It is Friday 12 February 2027, 10:00.
func boardingWorld(t *testing.T) *studentWorld {
	t.Helper()
	w := newStudentWorld(t)
	w.exec(`INSERT INTO entitlement.activation(id,agreement_id,unit_id,module,starts_on,ends_on,created_by)
 SELECT $1,agreement_id,unit_id,'boarding',starts_on,ends_on,created_by FROM entitlement.activation WHERE unit_id=$2 AND module='finance'`, value.NewID(), w.unit)
	w.exec(`INSERT INTO flag.feature_flags(key,unit_id,enabled) VALUES ('boarding.residence',$1,true),('boarding.health_post',$1,true)`, w.unit)
	w.exec(`UPDATE people.student SET gender=CASE WHEN id=$2 THEN 'female' ELSE 'male' END WHERE unit_id=$1`, w.unit, w.students["b1"])
	w.openDoor()
	w.subjects["principal"] = w.principal("kepala")
	w.must(w.teacher("operator", "POST", dormitories, w.dormitory("Asrama Putra", "male", "homeroom_b", `{"name":"Kamar 1","beds":1},{"name":"Kamar 2","beds":4}`)), 201)
	w.must(w.teacher("principal", "PUT", keepersPath, fmt.Sprintf(`{"staffIds":["%s"]}`, w.staff["homeroom_a"])), 204)
	return w
}

func (w *familyWorld) dormitory(name, gender, role, rooms string) string {
	return fmt.Sprintf(`{"name":"%s","gender":"%s","staffId":"%s","rooms":[%s]}`, name, gender, w.staff[role], rooms)
}

func (w *familyWorld) house(role string) map[string]any {
	w.t.Helper()
	list := rows(w.must(w.teacher(role, "GET", dormitories, ""), 200), "items")
	if len(list) != 1 {
		w.t.Fatalf("%s sees %d dormitories", role, len(list))
	}
	return list[0]
}

func (w *familyWorld) room(i int) string {
	return fmt.Sprint(rows(w.house("operator"), "rooms")[i]["id"])
}

func (w *familyWorld) sleep(role, child, room string) *httptest.ResponseRecorder {
	w.t.Helper()
	body := "{}"
	if room != "" {
		body = `{"roomId":"` + room + `"}`
	}
	return w.teacher(role, "PUT", "/boarding/students/"+w.students[child].String()+"/room", body)
}

func leavePlan(kind, begins, due, company string) string {
	name, relationship := "", ""
	if company == "named" {
		name, relationship = "Paman Joko", "relative"
	}
	return fmt.Sprintf(`"kind":"%s","reason":"Acara keluarga","begins":"%s","dueAt":"%s","company":"%s","companionName":"%s","companionRelationship":"%s"`, kind, begins, due, company, name, relationship)
}

func (w *familyWorld) askFor(role, child, plan string, guardian any, headers ...string) *httptest.ResponseRecorder {
	w.t.Helper()
	body := fmt.Sprintf(`{"studentId":"%s",%s`, w.students[child], plan)
	if guardian != nil {
		body += fmt.Sprintf(`,"guardianId":"%v","via":"phone"`, guardian)
	}
	return w.as(w.subjects[role], "POST", "/boarding/leaves", body+"}", append(headers, tenancy.Header, w.unit.String())...)
}

func (w *familyWorld) parentAsks(user, child, plan string, headers ...string) *httptest.ResponseRecorder {
	w.t.Helper()
	return w.as(user, "POST", childLeaves, "{"+plan+"}", append(headers, tenancy.ChildHeader, w.students[child].String())...)
}

func (w *familyWorld) step(role string, leave any, step, body string) *httptest.ResponseRecorder {
	w.t.Helper()
	return w.teacher(role, "POST", fmt.Sprintf("/boarding/leaves/%v/%s", leave, step), body)
}

func (w *familyWorld) visit(role, child, outcome string, headers ...string) *httptest.ResponseRecorder {
	w.t.Helper()
	body := fmt.Sprintf(`{"studentId":"%s","visitedAt":"%s","complaint":"Demam sejak subuh","care":"Kompres","medicine":"Parasetamol",%s}`, w.students[child], w.clock.now.Format(time.RFC3339), outcome)
	return w.as(w.subjects[role], "POST", visitsPath, body, append(headers, tenancy.Header, w.unit.String())...)
}

const (
	restsUntilSunday = `"outcome":"rest","restUntil":"2027-02-14","facility":""`
	recovered        = `"outcome":"well","facility":""`
	approve          = `{"approved":true,"note":""}`
)

func TestBoardingIsOffByDefault(t *testing.T) {
	t.Parallel()
	w := boardingWorld(t)
	w.exec(`UPDATE flag.feature_flags SET enabled=false WHERE key='boarding.health_post' AND unit_id=$1`, w.unit)
	w.openDoor()
	w.must(w.teacher("operator", "GET", dormitories, ""), 200)
	wantProblem(t, w.teacher("homeroom_a", "GET", visitsPath, ""), 403, "boarding-off")
	wantProblem(t, w.teacher("principal", "GET", keepersPath, ""), 403, "boarding-off")
	wantProblem(t, w.about("ibu", "a1", "/boarding/family/health-visits"), 403, "boarding-off")
	w.exec(`UPDATE flag.feature_flags SET enabled=false WHERE key='boarding.residence' AND unit_id=$1`, w.unit)
	w.openDoor()
	wantProblem(t, w.teacher("operator", "GET", dormitories, ""), 403, "boarding-off")
	wantProblem(t, w.about("ibu", "a1", "/boarding/family/stay"), 403, "boarding-off")
}

// AC-001 and AC-002: beds.
func TestOneBedPerPupil(t *testing.T) {
	t.Parallel()
	w := boardingWorld(t)
	one, two := w.room(0), w.room(1)
	var wait sync.WaitGroup
	for _, child := range []string{"a1", "a2"} {
		wait.Go(func() { w.sleep("homeroom_b", child, one) })
	}
	wait.Wait()
	if n := w.count(`SELECT count(*) FROM boarding.resident WHERE until IS NULL`); n != 1 {
		t.Fatalf("%d residents in the last bed", n)
	}
	wantProblem(t, w.sleep("operator", "b1", two), 409, "room-other-gender")
	w.must(w.sleep("operator", "a1", two), 204)
	w.must(w.sleep("operator", "a2", one), 204)
	w.must(w.sleep("operator", "a2", one), 204) // the bed they have
	wantProblem(t, w.sleep("operator", "a1", one), 409, "room-full")
	if n := w.count(`SELECT count(*) FROM boarding.resident WHERE until IS NOT NULL`); n < 1 {
		t.Error("the earlier stay is gone")
	}

	house := w.house("operator")
	change := func(version any, rooms, gender string, archived bool) *httptest.ResponseRecorder {
		body := strings.TrimSuffix(w.dormitory("Asrama Putra", gender, "homeroom_b", rooms), "}") + fmt.Sprintf(`,"archived":%t}`, archived)
		return w.as(w.subjects["operator"], "PUT", dormitories+"/"+fmt.Sprint(house["id"]), body, tenancy.Header, w.unit.String(), "If-Match", fmt.Sprintf(`"%v"`, version))
	}
	both := fmt.Sprintf(`{"id":"%s","name":"Kamar 1","beds":1},{"id":"%s","name":"Kamar 2","beds":4}`, one, two)
	wantProblem(t, change(1, fmt.Sprintf(`{"id":"%s","name":"Kamar 1","beds":1}`, one), "male", false), 409, "room-occupied")
	wantProblem(t, change(1, both, "female", false), 409, "room-occupied")
	wantProblem(t, change(1, both, "male", true), 409, "room-occupied")
	wantProblem(t, change(1, both+`,{"id":"`+value.NewID().String()+`","name":"Kamar 3","beds":4}`, "male", false), 404, "not-found")
	wantProblem(t, change(7, both, "male", false), 412, "version-conflict")
	w.must(change(1, both+`,{"name":"Kamar 3","beds":4}`, "male", false), 200)
	w.must(w.sleep("operator", "a1", ""), 204)
	wantProblem(t, w.sleep("operator", "a1", ""), 409, "not-resident")
	w.must(change(2, fmt.Sprintf(`{"id":"%s","name":"Kamar 1","beds":1}`, one), "male", false), 200)
	if left := rows(w.house("operator"), "rooms"); len(left) != 1 || len(rows(left[0], "residents")) != 1 {
		t.Errorf("rooms after the change %v", left)
	}
	wantProblem(t, w.teacher("operator", "POST", dormitories, w.dormitory("asrama putra", "male", "homeroom_b", `{"name":"1","beds":1}`)), 409, "dormitory-name-taken")
}

// AC-003 to AC-006: from the word of a guardian to the return.
func TestLeaveFromWordToReturn(t *testing.T) {
	t.Parallel()
	w := boardingWorld(t)
	w.must(w.sleep("operator", "a1", w.room(1)), 204)
	mother := w.guardians["a1"]
	father, _ := w.linkAnother("a1", "Bapak Siswa", false)
	trip := leavePlan("home", "2027-02-12", tomorrowNoon, "named")

	options := rows(w.must(w.teacher("homeroom_b", "GET", "/boarding/students/"+w.students["a1"].String()+"/leave-options", ""), 200), "guardians")
	if len(options) != 2 {
		t.Fatalf("guardians %v", options)
	}
	wantProblem(t, w.askFor("homeroom_b", "a1", trip, father), 409, "guardian-not-verified")
	wantProblem(t, w.askFor("homeroom_b", "a1", trip, nil), 409, "guardian-not-verified")
	wantProblem(t, w.askFor("operator", "a2", trip, mother), 409, "not-resident")
	leave := w.must(w.askFor("operator", "a1", trip, mother, "Idempotency-Key", "satu"), 201)["id"]
	if again := w.must(w.askFor("operator", "a1", trip, mother, "Idempotency-Key", "satu"), 201)["id"]; again != leave {
		t.Error("a retry made a second leave")
	}
	wantProblem(t, w.askFor("operator", "a1", leavePlan("home", "2027-02-13", "2027-02-14T12:00:00+07:00", "alone"), mother, "Idempotency-Key", "satu"), 422, "idempotency-key-reused")
	wantProblem(t, w.askFor("operator", "a1", strings.Replace(trip, "Paman Joko", "Paman Budi", 1), mother, "Idempotency-Key", "satu"), 422, "idempotency-key-reused")
	wantProblem(t, w.askFor("operator", "a1", trip, mother), 409, "leave-open")
	wantProblem(t, w.sleep("operator", "a1", ""), 409, "leave-open")

	wantProblem(t, w.step("homeroom_b", leave, "departure", `{"identityChecked":true}`), 409, "leave-not-allowed")
	if rec := w.step("operator", leave, "decision", approve); rec.Code != 403 {
		t.Errorf("the office approves: %d", rec.Code)
	}
	if rec := w.step("homeroom_b", leave, "decision", `{"approved":false,"note":""}`); rec.Code != 422 {
		t.Errorf("a refusal without a word: %d", rec.Code)
	}
	w.must(w.step("homeroom_b", leave, "decision", approve), 204)
	wantProblem(t, w.step("principal", leave, "decision", approve), 409, "leave-moved-on")
	wantProblem(t, w.step("operator", leave, "departure", `{"identityChecked":false}`), 422, "identity-not-checked")

	w.must(w.step("operator", leave, "departure", `{"identityChecked":true}`), 204)
	away := func() map[string]any {
		for _, r := range rows(w.house("homeroom_b"), "rooms") {
			for _, p := range rows(r, "residents") {
				if a, ok := p["away"].(map[string]any); ok {
					return a
				}
			}
		}
		return nil
	}
	if a := away(); a == nil || a["late"] != false {
		t.Errorf("away %v", a)
	}
	w.clock.now = w.clock.now.Add(28 * time.Hour) // Saturday 14:00
	if a := away(); a == nil || a["late"] != true {
		t.Errorf("late %v", a)
	}
	w.must(w.step("operator", leave, "return", ""), 204)
	wantProblem(t, w.step("operator", leave, "return", ""), 409, "leave-moved-on")
	got := rows(w.must(w.teacher("homeroom_b", "GET", "/boarding/leaves", ""), 200), "items")
	if len(got) != 1 || got[0]["state"] != "returned" || got[0]["late"] != true {
		t.Errorf("leaves %v", got)
	}
	if n := w.count(`SELECT count(*) FROM audit.entry WHERE action LIKE 'boarding.%' AND (entry::text ILIKE '%joko%' OR entry::text ILIKE '%acara%')`); n != 0 {
		t.Errorf("%d audit entries hold a name or a reason", n)
	}
}

// AC-004 for a guardian whose authority ended after the approval, and AC-005 for the clinic.
func TestAChildStaysOrGoesToAClinic(t *testing.T) {
	t.Parallel()
	w := boardingWorld(t)
	w.must(w.sleep("operator", "a1", w.room(1)), 204)
	father, link := w.linkAnother("a1", "Bapak Siswa", true)
	leave := w.must(w.askFor("homeroom_b", "a1", leavePlan("home", "2027-02-12", tomorrowNoon, "guardian"), father), 201)["id"]
	w.must(w.step("homeroom_b", leave, "decision", approve), 204)
	version := w.count(`SELECT version FROM people.guardian_link WHERE guardian_id=$1`, father)
	w.must(w.call(w.operators[w.unit], "PATCH", "/people/guardian-links/"+fmt.Sprint(link["id"]), `{"revokeAuthority":true}`, "If-Match", fmt.Sprintf(`"%d"`, version)), 200)
	wantProblem(t, w.step("homeroom_b", leave, "departure", `{"identityChecked":true}`), 409, "guardian-not-verified")

	// The approved leave does not hold up a child who is ill.
	clinic := w.must(w.askFor("homeroom_b", "a1", leavePlan("medical", "2027-02-12", "2027-02-12T18:00:00+07:00", "staff"), nil), 201)
	if clinic["state"] != "outside" || clinic["wentAt"] == nil {
		t.Errorf("the clinic %v", clinic)
	}
	wantProblem(t, w.askFor("homeroom_b", "a1", leavePlan("medical", "2027-02-12", "2027-02-12T19:00:00+07:00", "staff"), nil), 409, "leave-open")
	if rec := w.askFor("homeroom_b", "a1", leavePlan("home", "2027-02-12", tomorrowNoon, "staff"), nil); rec.Code != 422 {
		t.Errorf("staff take a pupil home: %d", rec.Code)
	}
	w.must(w.step("homeroom_b", clinic["id"], "return", ""), 204)

	// A leave nobody used is over by itself and makes room for the next.
	w.clock.now = w.clock.now.Add(48 * time.Hour)
	wantProblem(t, w.step("homeroom_b", leave, "cancel", ""), 409, "leave-moved-on")
	w.must(w.askFor("homeroom_b", "a1", leavePlan("home", "2027-02-14", "2027-02-15T12:00:00+07:00", "guardian"), w.guardians["a1"]), 201)
}

// AC-007: the health post belongs to its keepers.
func TestHealthRecordsBelongToKeepers(t *testing.T) {
	t.Parallel()
	w := boardingWorld(t)
	wantProblem(t, w.visit("homeroom_a", "a1", recovered), 409, "not-resident")
	w.must(w.sleep("operator", "a1", w.room(1)), 204)
	pupil := "/boarding/health/students/" + w.students["a1"].String()
	note := func(role, version string) *httptest.ResponseRecorder {
		return w.as(w.subjects[role], "PUT", pupil+"/note", `{"note":"Alergi penisilin"}`, tenancy.Header, w.unit.String(), "If-Match", version)
	}
	w.must(note("homeroom_a", `"0"`), 204)
	wantProblem(t, note("homeroom_a", `"0"`), 412, "version-conflict")
	first := w.must(w.visit("homeroom_a", "a1", restsUntilSunday, "Idempotency-Key", "satu"), 201)["id"]
	if again := w.must(w.visit("homeroom_a", "a1", restsUntilSunday, "Idempotency-Key", "satu"), 201)["id"]; again != first {
		t.Error("a retry made a second visit")
	}
	wantProblem(t, w.visit("homeroom_a", "a1", strings.Replace(restsUntilSunday, "2027-02-14", "2027-02-15", 1), "Idempotency-Key", "satu"), 422, "idempotency-key-reused")
	got := w.must(w.teacher("homeroom_a", "GET", pupil, ""), 200)
	if got["note"] != "Alergi penisilin" || len(rows(got, "visits")) != 1 || rows(got, "visits")[0]["mine"] != true {
		t.Errorf("the keeper reads %v", got)
	}

	// The caretaker learns that the pupil rests, and nothing else.
	rec := w.teacher("homeroom_b", "GET", dormitories, "")
	if text := rec.Body.String(); !strings.Contains(text, `"outcome":"rest"`) || !strings.Contains(text, "2027-02-14") || strings.Contains(text, "Demam") || strings.Contains(text, "Parasetamol") {
		t.Errorf("the caretaker reads %s", text)
	}
	for _, path := range []string{visitsPath, pupil} {
		wantProblem(t, w.teacher("homeroom_b", "GET", path, ""), 403, "health-keepers-only")
		for _, role := range []string{"principal", "operator", "treasurer", "teller"} {
			if rec := w.teacher(role, "GET", path, ""); rec.Code != 403 {
				t.Errorf("%s reads %s: %d", role, path, rec.Code)
			}
		}
	}
	staff := tenancy.Scope{Subject: "x", Unit: w.unit, Foundation: w.foundation, Write: true}
	for table, name := range map[string]string{"health_visit": "visits", "health_note": "notes"} {
		if n, err := w.scopedCount(staff, `SELECT count(*) FROM boarding.`+table); err != nil || n != 0 {
			t.Errorf("without the check the database returns %d %s: %v", n, name, err)
		}
	}
	if n, err := w.scopedCount(staff, `SELECT count(*) FROM set_config('boarding.keeper','`+w.staff["homeroom_b"].String()+`',true), boarding.health_visit`); err != nil || n != 0 {
		t.Errorf("a caretaker's name opens %d visits: %v", n, err)
	}

	// Only the writer voids, and the last visit that counts decides who rests.
	void := func(role string) *httptest.ResponseRecorder {
		return w.teacher(role, "POST", fmt.Sprintf("%s/%v/void", visitsPath, first), `{"reason":"Salah murid"}`)
	}
	w.must(w.teacher("principal", "PUT", keepersPath, fmt.Sprintf(`{"staffIds":["%s","%s"]}`, w.staff["homeroom_a"], w.staff["homeroom_b"])), 204)
	wantProblem(t, void("homeroom_b"), 404, "not-found")
	w.must(void("homeroom_a"), 204)
	wantProblem(t, void("homeroom_a"), 409, "health-voided")
	if text := w.teacher("homeroom_b", "GET", dormitories, "").Body.String(); strings.Contains(text, `"outcome"`) {
		t.Errorf("a voided visit still shows: %s", text)
	}
	if text := w.about("ibu", "a1", "/boarding/family/health-visits").Body.String(); strings.Contains(text, "Demam") {
		t.Errorf("a voided visit reaches the guardian: %s", text)
	}

	// Somebody who no longer keeps the post opens nothing.
	w.must(w.teacher("principal", "PUT", keepersPath, `{"staffIds":[]}`), 204)
	wantProblem(t, w.teacher("homeroom_a", "GET", pupil, ""), 403, "health-keepers-only")
	wantProblem(t, w.visit("homeroom_a", "a1", recovered), 403, "health-keepers-only")
	if n := w.count(`SELECT count(*) FROM audit.entry WHERE entry::text ILIKE '%demam%' OR entry::text ILIKE '%penisilin%' OR entry::text ILIKE '%salah murid%'`); n != 0 {
		t.Errorf("%d audit entries hold health data", n)
	}
}

// AC-008: the guardian's side.
func TestGuardianAsksForLeave(t *testing.T) {
	t.Parallel()
	w := boardingWorld(t)
	trip := leavePlan("family", "2027-02-12", tomorrowNoon, "guardian")
	if got := w.must(w.about("ibu", "a1", "/boarding/family/stay"), 200); got["bed"] != nil {
		t.Errorf("a day pupil sleeps in %v", got)
	}
	wantProblem(t, w.parentAsks("ibu", "a1", trip), 409, "not-resident")
	w.must(w.sleep("operator", "a1", w.room(1)), 204)
	w.must(w.sleep("operator", "a2", w.room(1)), 204)
	if rec := w.parentAsks("ibu", "a1", leavePlan("medical", "2027-02-12", tomorrowNoon, "staff")); rec.Code != 422 {
		t.Errorf("a guardian sends staff: %d", rec.Code)
	}
	wantProblem(t, w.parentAsks("ibu", "b1", trip), 404, "child-not-found")
	leave := w.must(w.parentAsks("ibu", "a1", trip), 201)
	if leave["askedBy"] != "you" || leave["state"] != "asked" {
		t.Errorf("asked %v", leave)
	}
	w.must(w.step("homeroom_b", leave["id"], "decision", `{"approved":false,"note":"Ada ujian tahfizh"}`), 204)
	seen := rows(w.must(w.about("ibu", "a1", childLeaves), 200), "items")
	if len(seen) != 1 || seen[0]["state"] != "refused" || seen[0]["note"] != "Ada ujian tahfizh" {
		t.Errorf("the guardian reads %v", seen)
	}
	second := w.must(w.parentAsks("ibu", "a1", trip), 201)["id"]
	cancel := func(user, child string, id any) *httptest.ResponseRecorder {
		return w.as(user, "POST", fmt.Sprintf("%s/%v/cancel", childLeaves, id), "", tenancy.ChildHeader, w.students[child].String())
	}
	other := w.must(w.askFor("operator", "a2", trip, w.guardianOf("a2")), 201)["id"]
	wantProblem(t, cancel("ibu", "a1", other), 404, "not-found")
	w.must(cancel("ibu", "a1", second), 204)
	wantProblem(t, cancel("ibu", "a1", second), 409, "leave-moved-on")
	w.must(w.visit("homeroom_a", "a1", restsUntilSunday), 201)
	w.must(w.visit("homeroom_a", "a2", recovered), 201)
	if got := rows(w.must(w.about("ibu", "a1", "/boarding/family/health-visits"), 200), "items"); len(got) != 1 || got[0]["complaint"] != "Demam sejak subuh" {
		t.Errorf("the guardian reads %v", got)
	}

	// The pupil's own account sees the room only.
	w.enrol("murid", "a1")
	if got := w.must(w.about("murid", "a1", "/boarding/family/stay"), 200); got["bed"].(map[string]any)["room"] != "Kamar 2" {
		t.Errorf("the pupil sleeps in %v", got)
	}
	for _, path := range []string{childLeaves, "/boarding/family/health-visits"} {
		if rec := w.about("murid", "a1", path); rec.Code != 403 {
			t.Errorf("a pupil reads %s: %d", path, rec.Code)
		}
	}

	// As cendekia_family the database keeps the same lines.
	mother := w.guardians["a1"]
	for sql, want := range map[string]int{
		`SELECT count(*) FROM boarding.leave`:                                                       2,
		`SELECT count(*) FROM boarding.family_health('2027-01-01')`:                                 1,
		`SELECT count(*) FROM boarding.leave WHERE student_id<>'` + w.students["a1"].String() + `'`: 0,
	} {
		if n, err := w.familyCount("a1", mother, sql); err != nil || n != want {
			t.Errorf("%s: %d %v", sql, n, err)
		}
	}
	third := w.must(w.parentAsks("ibu", "a1", trip), 201)["id"]
	for _, sql := range []string{
		`WITH x AS (UPDATE boarding.leave SET state='approved' WHERE id='` + fmt.Sprint(third) + `' RETURNING 1) SELECT count(*) FROM x`,
		`WITH x AS (UPDATE boarding.leave SET decided_at=now() RETURNING 1) SELECT count(*) FROM x`,
		`SELECT count(*) FROM boarding.dormitory`, `SELECT count(*) FROM boarding.resident`, `SELECT count(*) FROM boarding.health_visit`,
		`SELECT count(*) FROM boarding.health_note`, `SELECT count(*) FROM boarding.health_keeper`,
	} {
		if n, err := w.familyCount("a1", mother, sql); err == nil || !strings.Contains(err.Error(), "42501") {
			t.Errorf("a guardian's request may run %s: %d %v", sql, n, err)
		}
	}
}

// guardianOf links a verified guardian to a child who has none in this world.
func (w *familyWorld) guardianOf(child string) value.ID {
	w.t.Helper()
	id, _ := w.linkAnother(child, "Wali "+child, true)
	return id
}

// AC-009: everybody else.
func TestBoardingRefusesEverybodyElse(t *testing.T) {
	t.Parallel()
	w := boardingWorld(t)
	w.must(w.sleep("operator", "a1", w.room(1)), 204)
	leave := w.must(w.askFor("operator", "a1", leavePlan("home", "2027-02-12", tomorrowNoon, "alone"), w.guardians["a1"]), 201)["id"]
	for _, path := range []string{dormitories, "/boarding/leaves"} {
		if got := rows(w.must(w.teacher("homeroom_a", "GET", path, ""), 200), "items"); len(got) != 0 {
			t.Errorf("a teacher without a dormitory reads %s: %v", path, got)
		}
		for _, role := range []string{"treasurer", "teller"} {
			if rec := w.teacher(role, "GET", path, ""); rec.Code != 403 {
				t.Errorf("%s reads %s: %d", role, path, rec.Code)
			}
		}
		if got := rows(w.must(w.teacher("homeroom_b", "GET", path, ""), 200), "items"); len(got) != 1 {
			t.Errorf("the caretaker reads %d rows of %s", len(got), path)
		}
	}
	wantProblem(t, w.step("homeroom_a", leave, "decision", approve), 404, "not-found")
	wantProblem(t, w.sleep("homeroom_a", "a1", ""), 404, "not-found")
	wantProblem(t, w.sleep("homeroom_a", "a2", w.room(1)), 404, "not-found")
	wantProblem(t, w.askFor("homeroom_a", "a1", leavePlan("home", "2027-02-12", tomorrowNoon, "alone"), w.guardians["a1"]), 404, "not-found")
	if rec := w.teacher("homeroom_b", "PUT", keepersPath, `{"staffIds":[]}`); rec.Code != 403 {
		t.Errorf("a caretaker names keepers: %d", rec.Code)
	}
	wantProblem(t, w.about("lain", "a1", childLeaves), 404, "child-not-found")
	for name, scope := range map[string]tenancy.Scope{
		"another unit":      {Subject: "x", Unit: value.NewID(), Foundation: w.foundation, Write: true},
		"a read-only scope": {Subject: "x", Unit: w.unit, Foundation: w.foundation},
	} {
		for _, table := range []string{"dormitory", "room", "resident", "leave", "health_keeper"} {
			if n, err := w.scopedCount(scope, `SELECT count(*) FROM boarding.`+table); err != nil || n != 0 {
				t.Errorf("%s reads %s: %d %v", name, table, n, err)
			}
		}
	}
}
