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
	preschoolToday = "2027-02-12"
	familyPermits  = "/preschool/family/collector-permits"
)

// preschoolWorld is a school with a portal where a teacher hands children over. "ibu" is the guardian of a1.
func preschoolWorld(t *testing.T) *familyWorld {
	t.Helper()
	w := portalWorld(t)
	w.exec(`INSERT INTO entitlement.activation(id,agreement_id,unit_id,module,starts_on,ends_on,created_by)
 SELECT $1,agreement_id,unit_id,'preschool',starts_on,ends_on,created_by FROM entitlement.activation WHERE unit_id=$2 AND module='finance'`, value.NewID(), w.unit)
	w.exec(`INSERT INTO flag.feature_flags(key,unit_id,enabled) VALUES ('preschool.daily_care',$1,true)`, w.unit)
	w.exec(`UPDATE roster.homeroom_assignment SET effective_from='2027-01-04' WHERE unit_id=$1`, w.unit)
	w.openDoor()
	return w
}

func (w *familyWorld) of(child, path string) string {
	return "/preschool/students/" + w.students[child].String() + path
}

func (w *familyWorld) inClass(role, path string) string {
	return "/preschool/class-groups/" + w.classes[role].String() + path
}

// linkAnother gives a child one more guardian and returns the guardian and the link.
func (w *familyWorld) linkAnother(child, name string, verified bool) (id value.ID, link map[string]any) {
	w.t.Helper()
	g := w.must(w.call(w.operators[w.unit], "POST", "/people/guardians", fmt.Sprintf(`{"fullName":"%s","phone":"+62813%08d","link":{"studentId":"%s","relationship":"father","isPrimary":false}}`, name, len(name), w.students[child])), 201)
	link = g["links"].([]any)[0].(map[string]any)
	if verified {
		w.authority(link, w.unit)
	}
	return w.id(g), link
}

func permitBody(name, first, last string) string {
	return fmt.Sprintf(`{"name":"%s","relationship":"relative","firstDay":"%s","lastDay":"%s"}`, name, first, last)
}

func (w *familyWorld) permit(user, child, name, first, last string, headers ...string) *httptest.ResponseRecorder {
	w.t.Helper()
	return w.as(user, "POST", familyPermits, permitBody(name, first, last), append(headers, tenancy.ChildHeader, w.students[child].String())...)
}

func (w *familyWorld) pickup(role, child, field string, id any, checked bool, headers ...string) *httptest.ResponseRecorder {
	w.t.Helper()
	body := fmt.Sprintf(`{"studentId":"%s","%s":"%v","identityChecked":%v}`, w.students[child], field, id, checked)
	return w.as(w.subjects[role], "POST", "/preschool/pickups", body, append(headers, tenancy.Header, w.unit.String())...)
}

func (w *familyWorld) pickups() int {
	w.t.Helper()
	return w.count(`SELECT count(*) FROM preschool.gate_record WHERE unit_id=$1 AND kind='pickup' AND voided_at IS NULL`, w.unit)
}

func (w *familyWorld) atGate(child string) map[string]any {
	w.t.Helper()
	for _, p := range rows(w.must(w.teacher("homeroom_a", "GET", w.inClass("homeroom_a", "/gate"), ""), 200), "pupils") {
		if p["studentId"] == w.students[child].String() {
			return p
		}
	}
	w.t.Fatalf("%s is not at the gate", child)
	return nil
}

func TestPreschoolIsOffByDefault(t *testing.T) {
	t.Parallel()
	w := portalWorld(t)
	w.exec(`INSERT INTO entitlement.activation(id,agreement_id,unit_id,module,starts_on,ends_on,created_by)
 SELECT $1,agreement_id,unit_id,'preschool',starts_on,ends_on,created_by FROM entitlement.activation WHERE unit_id=$2 AND module='finance'`, value.NewID(), w.unit)
	wantProblem(t, w.teacher("homeroom_a", "GET", "/preschool/classes", ""), 403, "preschool-off")
	wantProblem(t, w.about("ibu", "a1", "/preschool/family/pickup"), 403, "preschool-off")
}

// AC-001: only a verified guardian or a permit of today collects; every refusal records nothing.
func TestPickupIsDeniedByDefault(t *testing.T) {
	t.Parallel()
	w := preschoolWorld(t)
	unverified, _ := w.linkAnother("a1", "Bapak Belum", false)
	for _, day := range []string{"2027-02-11", "2027-02-13"} {
		w.exec(`INSERT INTO preschool.collector_permit(id,unit_id,student_id,guardian_id,name,relationship,first_day,last_day,given_via,created_by,created_at,submission_key)
 VALUES($1,$2,$3,$4,$5::text,'relative',$5::text::date,$5::text::date,'portal',$1,now(),$5::text)`, value.NewID(), w.unit, w.students["a1"], w.guardians["a1"], day)
	}
	permitOn := func(name string) value.ID {
		var id value.ID
		if err := w.db.Owner.QueryRow(t.Context(), `SELECT id FROM preschool.collector_permit WHERE name=$1`, name).Scan(&id); err != nil {
			t.Fatal(err)
		}
		return id
	}
	stopped := w.must(w.permit("ibu", "a1", "Bibi Berhenti", preschoolToday, preschoolToday), 201)["id"]
	w.must(w.teacher("homeroom_a", "POST", fmt.Sprintf("/preschool/collector-permits/%v/withdraw", stopped), ""), 204)
	elsewhere := w.must(w.permit("lain", "b1", "Bibi Lain", preschoolToday, preschoolToday), 201)["id"]
	for name, c := range map[string]struct {
		field string
		id    any
	}{
		"an unverified guardian":             {"guardianId", unverified},
		"a guardian of another child":        {"guardianId", w.guardians["b1"]},
		"a permit of yesterday":              {"permitId", permitOn("2027-02-11")},
		"a permit of tomorrow":               {"permitId", permitOn("2027-02-13")},
		"a withdrawn permit":                 {"permitId", stopped},
		"a permit for another child":         {"permitId", elsewhere},
		"an unknown ID":                      {"permitId", value.NewID()},
		"a verified guardian as if a permit": {"permitId", w.guardians["a1"]},
	} {
		if rec := w.pickup("homeroom_a", "a1", c.field, c.id, true); rec.Code != 409 || !strings.Contains(rec.Body.String(), "collector-not-allowed") {
			t.Errorf("%s: %d %s", name, rec.Code, rec.Body)
		}
	}
	if n := w.pickups(); n != 0 {
		t.Fatalf("%d pickups recorded for people who may not collect", n)
	}
	list := w.must(w.teacher("homeroom_a", "GET", w.of("a1", "/collectors"), ""), 200)
	if allowed := rows(list, "allowed"); len(allowed) != 1 || allowed[0]["guardianId"] != w.guardians["a1"].String() || len(rows(list, "guardians")) != 2 {
		t.Errorf("who may collect %v", list)
	}
	w.must(w.pickup("homeroom_a", "a1", "guardianId", w.guardians["a1"], false, "Idempotency-Key", "pulang"), 201)
	w.must(w.pickup("homeroom_a", "a1", "guardianId", w.guardians["a1"], false, "Idempotency-Key", "pulang"), 201)
	wantProblem(t, w.pickup("homeroom_a", "a1", "guardianId", w.guardians["a1"], false), 409, "gate-already-recorded")
	if n := w.pickups(); n != 1 {
		t.Errorf("%d pickups, want 1", n)
	}
}

// AC-002: the identity check, and whose word staff may take.
func TestStaffNameCollectorOnAVerifiedWord(t *testing.T) {
	t.Parallel()
	w := preschoolWorld(t)
	unverified, _ := w.linkAnother("a1", "Bapak Belum", false)
	body := func(guardian value.ID) string {
		return strings.TrimSuffix(permitBody("Kakek Budi", preschoolToday, preschoolToday), "}") + fmt.Sprintf(`,"guardianId":"%s","via":"phone"}`, guardian)
	}
	for _, who := range []value.ID{unverified, w.guardians["b1"], value.NewID()} {
		wantProblem(t, w.teacher("homeroom_a", "POST", w.of("a1", "/collector-permits"), body(who)), 422, "validation-failed")
	}
	id := w.must(w.teacher("homeroom_a", "POST", w.of("a1", "/collector-permits"), body(w.guardians["a1"])), 201)["id"]
	wantProblem(t, w.pickup("homeroom_a", "a1", "permitId", id, false), 422, "identity-not-checked")
	if n := w.pickups(); n != 0 {
		t.Fatalf("%d pickups without the identity check", n)
	}
	w.must(w.pickup("homeroom_a", "a1", "permitId", id, true), 201)
	permits := rows(w.must(w.about("ibu", "a1", "/preschool/family/pickup"), 200), "permits")
	if len(permits) != 1 || permits[0]["givenBy"] != "school" {
		t.Errorf("the guardian sees %v", permits)
	}
}

// AC-003: any guardian stops a collector, and a permit falls with the authority behind it.
func TestStricterWordWins(t *testing.T) {
	t.Parallel()
	w := preschoolWorld(t)
	father, link := w.linkAnother("a1", "Bapak Siswa", true)
	w.consent("a1", father, w.unit, "given")
	w.must(w.call(w.operators[w.unit], "POST", "/people/guardians/"+father.String()+"/pin", fmt.Sprintf(`{"pin":"%s","pinConfirmation":"%s"}`, familyPIN, familyPIN)), 200)
	w.idp.email["bapak"] = "bapak@example.test"
	w.must(w.accept("bapak", w.invite(father, "bapak@example.test", w.unit), familyPIN), 200)

	byMother := w.must(w.permit("ibu", "a1", "Bibi Sari", preschoolToday, preschoolToday), 201)["id"]
	seen := rows(w.must(w.about("bapak", "a1", "/preschool/family/pickup"), 200), "permits")
	if len(seen) != 1 || seen[0]["givenBy"] != "guardian" || strings.Contains(fmt.Sprint(seen), w.guardians["a1"].String()) {
		t.Errorf("the father sees %v", seen)
	}
	w.must(w.as("bapak", "POST", fmt.Sprintf("%s/%v/withdraw", familyPermits, byMother), "", tenancy.ChildHeader, w.students["a1"].String()), 204)
	wantProblem(t, w.pickup("homeroom_a", "a1", "permitId", byMother, true), 409, "collector-not-allowed")

	byFather := w.must(w.permit("bapak", "a1", "Paman Joko", preschoolToday, preschoolToday), 201)["id"]
	version := w.count(`SELECT version FROM people.guardian_link WHERE guardian_id=$1`, father)
	w.must(w.call(w.operators[w.unit], "PATCH", "/people/guardian-links/"+fmt.Sprint(link["id"]), `{"revokeAuthority":true}`, "If-Match", fmt.Sprintf(`"%d"`, version)), 200)
	wantProblem(t, w.pickup("homeroom_a", "a1", "permitId", byFather, true), 409, "collector-not-allowed")
	wantProblem(t, w.pickup("homeroom_a", "a1", "guardianId", father, true), 409, "collector-not-allowed")
	if n := w.pickups(); n != 0 {
		t.Errorf("%d pickups after both were stopped", n)
	}
}

// AC-004: concurrent handovers record one; a withdrawal during a handover ends in one of the two orders.
func TestConcurrentHandovers(t *testing.T) {
	t.Parallel()
	w := preschoolWorld(t)
	permit := w.must(w.permit("ibu", "a1", "Bibi Sari", preschoolToday, preschoolToday), 201)["id"]
	codes := make([]int, 6)
	var wg sync.WaitGroup
	for i := range codes {
		wg.Go(func() {
			codes[i] = w.pickup("homeroom_a", "a1", "permitId", permit, true, "Idempotency-Key", fmt.Sprint("k", i)).Code
		})
	}
	wg.Go(func() {
		w.teacher("homeroom_a", "POST", fmt.Sprintf("/preschool/collector-permits/%v/withdraw", permit), "")
	})
	wg.Wait()
	created := 0
	for _, c := range codes {
		if c == 201 {
			created++
		} else if c != 409 {
			t.Errorf("status %d, want 201 or 409", c)
		}
	}
	if n := w.pickups(); n != created || n > 1 {
		t.Errorf("%d pickups for %d confirmations", n, created)
	}
	late := w.count(`SELECT count(*) FROM audit.entry e JOIN audit.entry p ON p.unit_id=e.unit_id AND p.action='preschool.pickup.create' AND p.seq>e.seq WHERE e.unit_id=$1 AND e.action='preschool.collector.withdraw'`, w.unit)
	if late != 0 {
		t.Error("a pickup was recorded after the withdrawal")
	}
}

// AC-005: a wrong pickup is voided the same day and stays readable.
func TestVoidPickup(t *testing.T) {
	t.Parallel()
	w := preschoolWorld(t)
	arrive := fmt.Sprintf(`{"classGroupId":"%s","studentIds":["%s"]}`, w.classes["homeroom_a"], w.students["a1"])
	w.must(w.teacher("homeroom_a", "POST", "/preschool/arrivals", arrive), 204)
	w.must(w.teacher("homeroom_a", "POST", "/preschool/arrivals", arrive), 204)
	first := w.must(w.pickup("homeroom_a", "a1", "guardianId", w.guardians["a1"], false), 201)["id"]
	void := func() *httptest.ResponseRecorder {
		return w.teacher("homeroom_a", "POST", fmt.Sprintf("/preschool/gate-records/%v/void", first), `{"reason":"Salah anak"}`)
	}
	w.must(void(), 204)
	wantProblem(t, void(), 409, "gate-record-closed")
	p := w.atGate("a1")
	if voided := rows(p, "voided"); p["pickup"] != nil || p["arrival"] == nil || len(voided) != 1 || voided[0]["voidReason"] != "Salah anak" {
		t.Errorf("at the gate %v", p)
	}
	if records := rows(w.must(w.about("ibu", "a1", "/preschool/family/pickup"), 200), "records"); len(records) != 1 || records[0]["kind"] != "arrival" {
		t.Errorf("the guardian sees %v", records)
	}
	first = w.must(w.pickup("homeroom_a", "a1", "guardianId", w.guardians["a1"], false), 201)["id"]
	w.clock.now = w.clock.now.Add(24 * time.Hour)
	wantProblem(t, void(), 409, "gate-record-closed")
}

// AC-006: everybody else gets nothing.
func TestPreschoolRefusesEverybodyElse(t *testing.T) {
	t.Parallel()
	w := preschoolWorld(t)
	w.must(w.permit("ibu", "a1", "Bibi Sari", preschoolToday, preschoolToday), 201)
	semester := w.semester()
	for _, path := range []string{w.inClass("homeroom_a", "/gate"), w.of("a1", "/collectors"), w.inClass("homeroom_a", "/diary"), w.inClass("homeroom_a", "/observations?semesterId="+semester), w.of("a1", "/observations?semesterId="+semester)} {
		w.must(w.teacher("homeroom_a", "GET", path, ""), 200)
		for _, role := range []string{"homeroom_b", "treasurer", "teller"} {
			if rec := w.teacher(role, "GET", path, ""); rec.Code != 403 && rec.Code != 404 {
				t.Errorf("%s reads %s: %d %s", role, path, rec.Code, rec.Body)
			}
		}
		if rec := w.as("ibu", "GET", path, "", tenancy.Header, w.unit.String()); rec.Code < 400 {
			t.Errorf("a guardian reads the staff page %s: %d", path, rec.Code)
		}
	}
	if rec := w.pickup("homeroom_b", "a1", "guardianId", w.guardians["a1"], true); rec.Code != 404 && rec.Code != 403 {
		t.Errorf("another class's teacher hands the child over: %d", rec.Code)
	}
	for _, path := range []string{"/preschool/family/pickup", "/preschool/family/diary"} {
		wantProblem(t, w.about("lain", "a1", path), 404, "child-not-found")
	}
	wantProblem(t, w.permit("lain", "a1", "Orang Lain", preschoolToday, preschoolToday), 404, "child-not-found")

	// The database itself limits a guardian to the child of the request.
	for table, want := range map[string]int{"collector_permit": 1} {
		sql := `SELECT count(*) FROM preschool.` + table
		if n, err := w.familyCount("a1", w.guardians["a1"], sql); err != nil || n != want {
			t.Errorf("%s for the own child: %d %v", table, n, err)
		}
		if n, err := w.familyCount("b1", w.guardians["b1"], sql); err != nil || n != 0 {
			t.Errorf("%s for another child: %d %v", table, n, err)
		}
	}
	for _, table := range []string{"gate_record", "class_day", "child_note", "observation"} {
		if _, err := w.familyCount("a1", w.guardians["a1"], `SELECT count(*) FROM preschool.`+table); err == nil || !strings.Contains(err.Error(), "42501") {
			t.Errorf("a guardian's request reads %s: %v", table, err)
		}
	}
	other := tenancy.Scope{Subject: "x", Unit: value.NewID(), Foundation: w.foundation, Write: true}
	if n, err := w.scopedCount(other, `SELECT count(*) FROM preschool.collector_permit`); err != nil || n != 0 {
		t.Errorf("another unit: %d %v", n, err)
	}
	board := tenancy.Scope{Subject: "x", Unit: w.unit, Foundation: w.foundation}
	if n, err := w.scopedCount(board, `SELECT count(*) FROM preschool.collector_permit`); err != nil || n != 0 {
		t.Errorf("a read-only scope: %d %v", n, err)
	}
}

func (w *familyWorld) semester() string {
	w.t.Helper()
	var id value.ID
	if err := w.db.Owner.QueryRow(w.t.Context(), `SELECT id FROM roster.semester WHERE unit_id=$1 AND number=2`, w.unit).Scan(&id); err != nil {
		w.t.Fatal(err)
	}
	return id.String()
}

// AC-007: a draft stays with the teacher; a sent day shows each guardian their own child only.
func TestClassDiaryReachesGuardians(t *testing.T) {
	t.Parallel()
	w := preschoolWorld(t)
	path := w.inClass("homeroom_a", "/diary?day="+preschoolToday)
	save := func(version int, send bool, note string) *httptest.ResponseRecorder {
		body := fmt.Sprintf(`{"activity":"Melukis daun","send":%v,"notes":[{"studentId":"%s","note":"%s","meal":"all","mood":"happy"},{"studentId":"%s","note":"Rahasia a2"}]}`, send, w.students["a1"], note, w.students["a2"])
		return w.as(w.subjects["homeroom_a"], "PUT", path, body, tenancy.Header, w.unit.String(), "If-Match", fmt.Sprintf(`"%d"`, version))
	}
	read := func(user, child string) []map[string]any {
		return rows(w.must(w.about(user, child, "/preschool/family/diary"), 200), "items")
	}
	w.must(save(0, false, "Berani maju"), 200)
	if got := read("ibu", "a1"); len(got) != 0 {
		t.Errorf("a draft reaches the guardian: %v", got)
	}
	wantProblem(t, save(0, true, "Basi"), 412, "version-conflict")
	w.must(save(1, true, "Berani maju"), 200)
	got := read("ibu", "a1")
	if len(got) != 1 || got[0]["activity"] != "Melukis daun" || got[0]["note"] != "Berani maju" || got[0]["meal"] != "all" || strings.Contains(fmt.Sprint(got), "Rahasia") {
		t.Errorf("the guardian reads %v", got)
	}
	if other := read("lain", "b1"); len(other) != 0 {
		t.Errorf("another class reads %v", other)
	}
	w.must(save(2, false, "Berani maju dan bernyanyi"), 200)
	if got := read("ibu", "a1"); got[0]["note"] != "Berani maju dan bernyanyi" {
		t.Errorf("after a change: %v", got)
	}
	old := w.inClass("homeroom_a", "/diary?day=2027-02-04")
	wantProblem(t, w.as(w.subjects["homeroom_a"], "PUT", old, `{"activity":"x","send":false,"notes":[]}`, tenancy.Header, w.unit.String(), "If-Match", `"0"`), 409, "preschool-day-closed")
	if n := w.count(`SELECT count(*) FROM audit.entry WHERE unit_id=$1 AND action LIKE 'preschool.%' AND changes::text ~ 'Berani|Rahasia|Melukis'`, w.unit); n != 0 {
		t.Errorf("%d audit entries hold the text", n)
	}
}

// AC-008: counts per aspect, and only the writer changes an observation.
func TestObservations(t *testing.T) {
	t.Parallel()
	w := preschoolWorld(t)
	semester := w.semester()
	body := func(child, aspects, text string) string {
		return fmt.Sprintf(`{"studentId":"%s","observedOn":"%s","aspects":[%s],"text":"%s"}`, w.students[child], preschoolToday, aspects, text)
	}
	one := w.must(w.teacher("homeroom_a", "POST", "/preschool/observations", body("a1", `"motor","social"`, "Melompat bersama teman")), 201)
	w.must(w.teacher("homeroom_a", "POST", "/preschool/observations", body("a1", `"motor"`, "Menggunting garis lurus")), 201)
	if rec := w.teacher("homeroom_b", "POST", "/preschool/observations", body("a1", `"motor"`, "x")); rec.Code != 404 && rec.Code != 403 {
		t.Errorf("another class's teacher observes: %d", rec.Code)
	}
	counts := func() string {
		for _, p := range rows(w.must(w.teacher("homeroom_a", "GET", w.inClass("homeroom_a", "/observations?semesterId="+semester), ""), 200), "pupils") {
			if p["studentId"] == w.students["a1"].String() {
				c := p["counts"].(map[string]any)
				return fmt.Sprint(c["motor"], c["social"], c["language"])
			}
		}
		return "missing"
	}
	if got := counts(); got != "2 1 0" {
		t.Errorf("counts %s", got)
	}
	path := fmt.Sprintf("/preschool/observations/%v", one["id"])
	revise := func(role, version string) *httptest.ResponseRecorder {
		return w.as(w.subjects[role], "PUT", path, fmt.Sprintf(`{"observedOn":"%s","aspects":["language"],"text":"Bercerita"}`, preschoolToday), tenancy.Header, w.unit.String(), "If-Match", version)
	}
	// A new homeroom teacher reads what the last one wrote and cannot change it.
	w.exec(`UPDATE roster.homeroom_assignment SET staff_id=$2 WHERE unit_id=$1 AND staff_id=$3`, w.unit, value.NewID(), w.staff["homeroom_b"])
	w.exec(`UPDATE roster.homeroom_assignment SET staff_id=$2 WHERE unit_id=$1 AND staff_id=$3`, w.unit, w.staff["homeroom_b"], w.staff["homeroom_a"])
	list := rows(w.must(w.teacher("homeroom_b", "GET", w.of("a1", "/observations?semesterId="+semester), ""), 200), "items")
	if len(list) != 2 || list[0]["mine"] != false {
		t.Errorf("the next teacher reads %v", list)
	}
	if rec := revise("homeroom_b", `"1"`); rec.Code != 404 {
		t.Errorf("the next teacher changes it: %d %s", rec.Code, rec.Body)
	}
	w.exec(`UPDATE roster.homeroom_assignment SET staff_id=$2 WHERE unit_id=$1 AND staff_id=$3`, w.unit, w.staff["homeroom_a"], w.staff["homeroom_b"])
	w.must(revise("homeroom_a", `"1"`), 200)
	wantProblem(t, revise("homeroom_a", `"1"`), 412, "version-conflict")
	if got := counts(); got != "1 0 1" {
		t.Errorf("counts after a change %s", got)
	}
	w.must(w.as(w.subjects["homeroom_a"], "POST", path+"/discard", "", tenancy.Header, w.unit.String(), "If-Match", `"2"`), 204)
	if got := counts(); got != "1 0 0" {
		t.Errorf("counts after discarding %s", got)
	}
}

// AC-009: the guardian names somebody, the teacher hands the child over, the guardian reads it.
func TestGuardianNamesACollector(t *testing.T) {
	t.Parallel()
	w := preschoolWorld(t)
	first := w.must(w.permit("ibu", "a1", "Bibi  Sari", preschoolToday, "2027-02-20", "Idempotency-Key", "bibi"), 201)
	again := w.must(w.permit("ibu", "a1", "Bibi Sari", preschoolToday, "2027-02-20", "Idempotency-Key", "bibi"), 201)
	if first["id"] != again["id"] || first["name"] != "Bibi Sari" || first["givenBy"] != "you" {
		t.Errorf("first %v, repeated %v", first, again)
	}
	allowed := rows(w.must(w.teacher("homeroom_a", "GET", w.of("a1", "/collectors"), ""), 200), "allowed")
	if len(allowed) != 2 || allowed[1]["name"] != "Bibi Sari" || allowed[1]["permitId"] != first["id"] {
		t.Fatalf("the teacher sees %v", allowed)
	}
	w.must(w.pickup("homeroom_a", "a1", "permitId", first["id"], true), 201)
	records := rows(w.must(w.about("ibu", "a1", "/preschool/family/pickup"), 200), "records")
	if len(records) != 1 || records[0]["collectorName"] != "Bibi Sari" || records[0]["kind"] != "pickup" {
		t.Errorf("the guardian reads %v", records)
	}
	for i := range 9 {
		w.must(w.permit("ibu", "a1", fmt.Sprint("Orang ", i), preschoolToday, preschoolToday), 201)
	}
	wantProblem(t, w.permit("ibu", "a1", "Kebanyakan", preschoolToday, preschoolToday), 409, "collector-limit")
	if n := w.count(`SELECT count(*) FROM audit.entry WHERE unit_id=$1 AND action LIKE 'preschool.%' AND changes::text ~ 'Sari|Orang'`, w.unit); n != 0 {
		t.Errorf("%d audit entries hold a name", n)
	}
	for _, op := range []string{"listCollectors", "getChildPickup"} {
		if n := w.count(`SELECT count(*) FROM audit.read_entry WHERE unit_id=$1 AND operation=$2 AND target_ids=ARRAY[$3::uuid]`, w.unit, op, w.students["a1"]); n != 1 {
			t.Errorf("%s logged %d times", op, n)
		}
	}
}
