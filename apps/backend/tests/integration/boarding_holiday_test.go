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

const holidays = "/boarding/holidays"

func holidayBody(dormitory any, due string) string {
	return fmt.Sprintf(`{"name":"Libur Ramadan","message":"Tunggu di aula.","dormitoryIds":["%v"],"from":"2027-02-13T08:00:00+07:00","dueAt":"%s"}`, dormitory, due)
}

func (w *familyWorld) fetchedBy(user, child string, holiday any, body string) *httptest.ResponseRecorder {
	w.t.Helper()
	return w.as(user, "PUT", fmt.Sprintf("/boarding/family/holidays/%v/pickup", holiday), body, tenancy.ChildHeader, w.students[child].String())
}

func (w *familyWorld) goesHome(role, child string, holiday, guardian any, company string, checked bool) *httptest.ResponseRecorder {
	w.t.Helper()
	name, relationship := "", ""
	if company == "named" {
		name, relationship = "Paman Joko", "relative"
	}
	return w.teacher(role, "POST", fmt.Sprintf("%s/%v/departures", holidays, holiday), fmt.Sprintf(
		`{"studentId":"%s","guardianId":"%v","via":"in_person","company":"%s","companionName":"%s","companionRelationship":"%s","identityChecked":%t}`,
		w.students[child], guardian, company, name, relationship, checked))
}

func (w *familyWorld) pupilsOf(role string, holiday any, step string, children ...string) *httptest.ResponseRecorder {
	w.t.Helper()
	ids := make([]string, len(children))
	for i, c := range children {
		ids[i] = `"` + w.students[c].String() + `"`
	}
	return w.teacher(role, "POST", fmt.Sprintf("%s/%v/%s", holidays, holiday, step), `{"studentIds":[`+strings.Join(ids, ",")+`]}`)
}

func (w *familyWorld) changeHoliday(id any, version int, body string, cancelled bool) *httptest.ResponseRecorder {
	w.t.Helper()
	return w.as(w.subjects["operator"], "PUT", fmt.Sprintf("%s/%v", holidays, id), strings.TrimSuffix(body, "}")+fmt.Sprintf(`,"cancelled":%t}`, cancelled), tenancy.Header, w.unit.String(), "If-Match", fmt.Sprintf(`"%d"`, version))
}

// AC-011 to AC-013: a whole dormitory goes home and comes back.
func TestADormitoryGoesHomeTogether(t *testing.T) {
	t.Parallel()
	w := boardingWorld(t)
	boys, room := w.house("operator")["id"], w.room(1)
	w.must(w.sleep("operator", "a1", room), 204)
	w.must(w.sleep("operator", "a2", room), 204)
	girls := w.must(w.teacher("operator", "POST", dormitories, w.dormitory("Asrama Putri", "female", "homeroom_a", `{"name":"Kamar 1","beds":4}`)), 201)["id"]
	body := holidayBody(boys, "2027-02-28T17:00:00+07:00")

	if rec := w.teacher("homeroom_b", "POST", holidays, body); rec.Code != 403 {
		t.Errorf("a caretaker lets everybody go: %d", rec.Code)
	}
	wantProblem(t, w.teacher("operator", "POST", holidays, holidayBody(value.NewID(), "2027-02-28T17:00:00+07:00")), 404, "not-found")
	holiday := w.must(w.teacher("operator", "POST", holidays, body), 201)["id"]
	wantProblem(t, w.teacher("operator", "POST", holidays, body), 409, "holiday-exists")
	other := w.must(w.teacher("operator", "POST", holidays, holidayBody(girls, "2027-02-27T17:00:00+07:00")), 201)["id"]
	if got := rows(w.must(w.teacher("homeroom_b", "GET", "/boarding/leaves", ""), 200), "holidays"); len(got) != 1 || got[0]["id"] != holiday {
		t.Errorf("the caretaker of the boys reads %v", got)
	}

	// The guardian reads it and names who comes; the last word counts.
	if got := rows(w.must(w.about("ibu", "a1", "/boarding/family/stay"), 200), "holidays"); len(got) != 1 || got[0]["message"] != "Tunggu di aula." {
		t.Errorf("the guardian reads %v", got)
	}
	named := `{"company":"named","companionName":"Paman Joko","companionRelationship":"relative"}`
	w.must(w.fetchedBy("ibu", "a1", holiday, `{"company":"guardian","companionName":"","companionRelationship":""}`), 204)
	w.must(w.fetchedBy("ibu", "a1", holiday, named), 204)
	wantProblem(t, w.fetchedBy("ibu", "a1", other, named), 404, "not-found")
	waiting := func() (out []map[string]any) {
		for _, l := range rows(w.must(w.about("ibu", "a1", childLeaves), 200), "items") {
			if l["state"] == "asked" {
				out = append(out, l)
			}
		}
		return out
	}
	mine := waiting()
	if len(mine) != 1 || mine[0]["companionName"] != "Paman Joko" || mine[0]["holidayId"] != holiday {
		t.Fatalf("pickups %v", mine)
	}

	// Nobody goes a day early; from the first day on no approval is needed, but the rest of the checks stay.
	father, _ := w.linkAnother("a2", "Bapak Siswa", false)
	mother := w.guardianOf("a2")
	// BR-008. The boundary is local midnight even when the announcement says 08:00.
	w.clock.now = time.Date(2027, 2, 12, 16, 59, 59, 0, time.UTC)
	wantProblem(t, w.step("homeroom_b", mine[0]["id"], "departure", `{"identityChecked":true}`), 409, "leave-not-allowed")
	wantProblem(t, w.goesHome("homeroom_b", "a2", holiday, mother, "guardian", false), 409, "leave-not-allowed")
	w.clock.now = w.clock.now.Add(time.Second)
	wantProblem(t, w.step("homeroom_b", mine[0]["id"], "departure", `{"identityChecked":false}`), 422, "identity-not-checked")
	w.must(w.step("homeroom_b", mine[0]["id"], "departure", `{"identityChecked":true}`), 204)
	wantProblem(t, w.fetchedBy("ibu", "a1", holiday, named), 409, "leave-moved-on")
	wantProblem(t, w.goesHome("homeroom_b", "a2", holiday, father, "guardian", false), 409, "guardian-not-verified")
	wantProblem(t, w.goesHome("homeroom_b", "a2", holiday, mother, "named", false), 422, "identity-not-checked")
	wantProblem(t, w.goesHome("homeroom_a", "a2", holiday, mother, "guardian", false), 404, "not-found")
	wantProblem(t, w.goesHome("homeroom_b", "a2", other, mother, "guardian", false), 409, "leave-not-allowed")
	if gone := w.must(w.goesHome("homeroom_b", "a2", holiday, mother, "named", true), 201); gone["state"] != "outside" || gone["kind"] != "holiday" {
		t.Errorf("a2 %v", gone)
	}
	wantProblem(t, w.goesHome("homeroom_b", "a2", holiday, mother, "guardian", false), 409, "leave-open")

	// The school moves the day of return for everybody who is away, and cannot take the holiday back.
	later := holidayBody(boys, "2027-03-02T17:00:00+07:00")
	wantProblem(t, w.changeHoliday(holiday, 1, body, true), 409, "holiday-in-use")
	w.must(w.changeHoliday(holiday, 1, later, false), 200)
	wantProblem(t, w.changeHoliday(holiday, 1, later, false), 412, "version-conflict")
	w.clock.now = time.Date(2027, 3, 1, 3, 0, 0, 0, time.UTC)
	state := func(late bool) int {
		n := 0
		for _, l := range rows(w.must(w.teacher("homeroom_b", "GET", "/boarding/leaves", ""), 200), "items") {
			if l["state"] == "outside" && l["late"] == late {
				n++
			}
		}
		return n
	}
	if state(false) != 2 {
		t.Error("the new day of return did not reach the pupils")
	}
	w.clock.now = time.Date(2027, 3, 2, 10, 1, 0, 0, time.UTC)
	if state(true) != 2 {
		t.Error("nobody is late a minute after the end")
	}

	back := func(role string, children ...string) *httptest.ResponseRecorder {
		return w.pupilsOf(role, holiday, "returns", children...)
	}
	wantProblem(t, back("homeroom_a", "a1"), 404, "not-found")
	w.must(back("homeroom_b", "a1"), 204)
	wantProblem(t, back("homeroom_b", "a2", "a1"), 409, "leave-moved-on")
	if state(true) != 1 {
		t.Error("a refused list still brought somebody back")
	}
	w.must(back("homeroom_b", "a2"), 204)
	if n := w.count(`SELECT count(*) FROM audit.entry WHERE action LIKE 'boarding.%' AND (entry::text ILIKE '%joko%' OR entry::text ILIKE '%ramadan%')`); n != 0 {
		t.Errorf("%d audit entries hold a name", n)
	}

	// As cendekia_family the database takes no pickup for the holiday of another dormitory.
	sql := fmt.Sprintf(`WITH x AS (INSERT INTO boarding.leave(id,unit_id,student_id,holiday_id,kind,reason,begins_on,due_at,company,guardian_id,given_via,state,submission_key,asked_by,asked_at)
 VALUES (gen_random_uuid(),'%[1]s','%[2]s','%[3]v','holiday','x','2027-02-13','2027-02-27','guardian','%[4]s','portal','asked','x','%[4]s','2027-02-12') RETURNING 1) SELECT count(*) FROM x`, w.unit, w.students["a1"], other, w.guardians["a1"])
	if n, err := w.familyCount("a1", w.guardians["a1"], sql); err == nil || !strings.Contains(err.Error(), "42501") {
		t.Errorf("a pickup for another dormitory: %d %v", n, err)
	}
	if n, err := w.familyCount("a1", w.guardians["a1"], `SELECT count(*) FROM boarding.holiday`); err == nil || !strings.Contains(err.Error(), "42501") {
		t.Errorf("a guardian reads the table: %d %v", n, err)
	}
}

// AC-012: a bus takes the pupils whose guardians said so, all of them or none.
func TestAGroupGoesHomeTogether(t *testing.T) {
	t.Parallel()
	w := boardingWorld(t)
	boys, room := w.house("operator")["id"], w.room(1)
	w.must(w.sleep("operator", "a1", room), 204)
	w.must(w.sleep("operator", "a2", room), 204)
	w.clock.now = w.clock.now.Add(24 * time.Hour)
	holiday := w.must(w.teacher("operator", "POST", holidays, holidayBody(boys, "2027-04-30T17:00:00+07:00")), 201)["id"]
	leave := func(role string, children ...string) *httptest.ResponseRecorder {
		return w.pupilsOf(role, holiday, "groups", children...)
	}
	alone := `{"company":"alone","companionName":"","companionRelationship":""}`
	w.must(w.fetchedBy("ibu", "a1", holiday, `{"company":"guardian","companionName":"","companionRelationship":""}`), 204)
	wantProblem(t, leave("homeroom_b", "a1"), 409, "leave-not-allowed")
	w.must(w.fetchedBy("ibu", "a1", holiday, alone), 204)
	wantProblem(t, leave("homeroom_b", "a1", "a2"), 409, "leave-moved-on")
	wantProblem(t, leave("homeroom_a", "a1"), 404, "not-found")
	if n := w.count(`SELECT count(*) FROM boarding.leave WHERE state='outside'`); n != 0 {
		t.Errorf("%d pupils left with a refused list", n)
	}
	w.must(leave("homeroom_b", "a1"), 204)
	if n := w.count(`SELECT count(*) FROM boarding.leave WHERE state='outside' AND company='alone'`); n != 1 {
		t.Errorf("%d pupils left", n)
	}

	// Who is back early stays on the list of a long holiday.
	w.clock.now = w.clock.now.Add(24 * time.Hour)
	w.must(w.pupilsOf("homeroom_b", holiday, "returns", "a1"), 204)
	w.clock.now = w.clock.now.Add(40 * 24 * time.Hour)
	if got := rows(w.must(w.teacher("homeroom_b", "GET", "/boarding/leaves", ""), 200), "items"); len(got) != 1 || got[0]["state"] != "returned" {
		t.Errorf("after 40 days the caretaker reads %v", got)
	}
}

// NFR-001: calling a holiday off and letting a pupil go at once leaves nobody away on a holiday that is off.
func TestAHolidayIsCalledOffOrUsed(t *testing.T) {
	t.Parallel()
	w := boardingWorld(t)
	boys := w.house("operator")["id"]
	w.must(w.sleep("operator", "a1", w.room(1)), 204)
	w.clock.now = w.clock.now.Add(24 * time.Hour)
	body := holidayBody(boys, "2027-02-28T17:00:00+07:00")
	holiday := w.must(w.teacher("operator", "POST", holidays, body), 201)["id"]
	w.must(w.fetchedBy("ibu", "a1", holiday, `{"company":"guardian","companionName":"","companionRelationship":""}`), 204)
	var wait sync.WaitGroup
	wait.Go(func() { w.changeHoliday(holiday, 1, body, true) })
	wait.Go(func() { w.goesHome("homeroom_b", "a1", holiday, w.guardians["a1"], "guardian", false) })
	wait.Wait()
	away := w.count(`SELECT count(*) FROM boarding.leave WHERE state='outside'`)
	off := w.count(`SELECT count(*) FROM boarding.holiday WHERE cancelled`)
	if away+off != 1 {
		t.Fatalf("%d away, %d called off", away, off)
	}
	if off == 1 {
		if n := w.count(`SELECT count(*) FROM boarding.leave WHERE state='asked'`); n != 0 {
			t.Error("a pickup waits for a holiday that is off")
		}
		wantProblem(t, w.goesHome("homeroom_b", "a1", holiday, w.guardians["a1"], "guardian", false), 409, "leave-not-allowed")
	}
}
