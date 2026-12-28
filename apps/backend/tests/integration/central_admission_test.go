//go:build integration

package integration

import (
	"fmt"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// centralWorld is a school with four pupils (origin), the next school of the same foundation, and the office of the foundation.
// today is 12 February 2027.
type centralWorld struct {
	*familyWorld
	origin, next, office   value.ID
	operator, head, board  string // operator and head work in all three units
	year, grade            value.ID
	onlyOwn, everyone      string // open waves of the next school
	nextAddress, foundPage string
}

func newCentralWorld(t *testing.T, base *familyWorld) *centralWorld {
	t.Helper()
	w := &centralWorld{familyWorld: base, origin: base.unit, next: value.NewID(), office: value.NewID(), operator: base.subjects["operator"], board: value.NewID().String(),
		year: value.NewID(), grade: value.NewID(), nextAddress: "smp-contoh", foundPage: "yayasan-contoh"}
	w.head = w.principal("kepala")
	units := []value.ID{w.origin, w.next, w.office}
	for n, u := range units {
		if u != w.origin {
			w.exec(`INSERT INTO org.unit(id,name,institution_id,level) SELECT $1,$3,institution_id,$4 FROM org.unit WHERE id=$2`, u, w.origin, []string{"", "SMP Contoh", "Kantor Yayasan"}[n], []string{"", "smp", "office"}[n])
			w.exec(`INSERT INTO entitlement.activation(id,agreement_id,unit_id,module,starts_on,ends_on,created_by)
 SELECT gen_random_uuid(),agreement_id,$1,module,starts_on,ends_on,created_by FROM entitlement.activation WHERE unit_id=$2`, u, w.origin)
			for who, role := range map[string]string{w.operator: "operator", w.head: "principal"} {
				w.exec(`INSERT INTO access.membership(unit_id,account_id,foundation_id,read_only) VALUES ($1,$2,$3,false)`, u, who, w.foundation)
				w.exec(`INSERT INTO access.membership_role(unit_id,account_id,role) VALUES ($1,$2,$3)`, u, who, role)
				w.exec(`INSERT INTO people.staff_assignment(id,unit_id,foundation_id,staff_id,position,starts_on) SELECT gen_random_uuid(),$1,foundation_id,staff_id,$3,'2026-07-13' FROM auth.account WHERE id=$2`, u, who, role)
			}
		}
	}
	// Only the next school runs an intake of its own: sending pupils and the foundation's page need no more than admission.central (BR-005).
	w.exec(`INSERT INTO flag.feature_flags(key,unit_id,enabled) VALUES ('admission.office',$1,true),('admission.online',$1,true),('admission.central',$1,true),('admission.central',$2,true),('admission.central',$3,true)`, w.next, w.origin, w.office)
	w.exec(`INSERT INTO auth.account(id,clerk_user_id,kind,foundation_id) VALUES ($1,'board','board',$2)`, w.board, w.foundation)
	for _, u := range units {
		w.exec(`INSERT INTO access.membership(unit_id,account_id,foundation_id,read_only) VALUES ($1,$2,$3,true)`, u, w.board, w.foundation)
		w.exec(`INSERT INTO access.membership_role(unit_id,account_id,role) VALUES ($1,$2,'foundation_board')`, u, w.board)
	}
	w.exec(`INSERT INTO roster.school_year(id,unit_id,name,starts_on,ends_on,status) VALUES ($1,$2,'2027/2028','2027-07-01','2028-06-30','planned')`, w.year, w.next)
	w.exec(`INSERT INTO roster.semester(id,unit_id,school_year_id,number,starts_on,ends_on) VALUES ($1,$3,$4,1,'2027-07-12','2027-12-18'),($2,$3,$4,2,'2028-01-03','2028-06-30')`, value.NewID(), value.NewID(), w.next, w.year)
	w.exec(`INSERT INTO roster.grade_level(id,unit_id,code,name,position) VALUES ($1,$2,'seven','Kelas 7',7)`, w.grade, w.next)
	w.unit = w.next
	if rec := w.call(w.operator, "POST", "/admission/intakes", w.wave("Jalur yayasan", true)); rec.Code != 422 {
		t.Errorf("a wave for own pupils without a page: %d %s", rec.Code, rec.Body)
	}
	w.must(w.call(w.operator, "PUT", "/admission/portal", `{"address":"`+w.nextAddress+`","published":true}`), 200)
	w.onlyOwn, w.everyone = w.openWave("Jalur yayasan", true), w.openWave("Umum", false)
	w.unit = w.origin
	return w
}

func (w *centralWorld) wave(name string, own bool) string {
	return fmt.Sprintf(`{"name":"%s","schoolYearId":"%s","gradeLevelId":"%s","opensOn":"2027-02-01","endsOn":"2027-02-28","seats":5,"order":"registered","documents":[],"ownPupils":%t}`, name, w.year, w.grade, own)
}

func (w *centralWorld) openWave(name string, own bool) string {
	w.t.Helper()
	made := w.must(w.call(w.operator, "POST", "/admission/intakes", w.wave(name, own)), 201)
	return w.must(w.call(w.head, "POST", "/admission/intakes/"+made["id"].(string)+"/open", "", "If-Match", match(made)), 200)["id"].(string)
}

func (w *centralWorld) class(wave string, consent bool, children ...string) string {
	ids := make([]string, len(children))
	for n, c := range children {
		ids[n] = w.students[c].String()
	}
	return fmt.Sprintf(`{"schoolId":"%s","intakeId":"%s","consent":%t,"studentIds":["%s"]}`, w.next, wave, consent, strings.Join(ids, `","`))
}

func (w *centralWorld) send(key, body string) *httptest.ResponseRecorder {
	w.t.Helper()
	w.unit = w.origin
	return w.call(w.operator, "POST", "/admission/onward-applications", body, "Idempotency-Key", key)
}

// check asks who can go to the wave for own pupils, without sending anyone.
func (w *centralWorld) check(children ...string) map[string]any {
	w.t.Helper()
	w.unit = w.origin
	path := "/admission/onward-checks?schoolId=" + w.next.String() + "&intakeId=" + w.onlyOwn
	for _, c := range children {
		path += "&studentId=" + w.students[c].String()
	}
	return w.must(w.call(w.operator, "GET", path, ""), 200)
}

func (w *centralWorld) outcome(out map[string]any, child string) map[string]any {
	return lineOf(rows(out, "items"), "studentId", w.students[child].String())
}

func (w *centralWorld) sentRow(child string) map[string]any {
	w.t.Helper()
	w.unit = w.origin
	return w.outcome(w.must(w.call(w.operator, "GET", "/admission/onward-applications", ""), 200), child)
}

// anyone calls a public operation, without an account or a unit.
func (w *centralWorld) anyone(method, path, body string, headers ...string) *httptest.ResponseRecorder {
	w.t.Helper()
	return admissionWorld{savingsWorld: w.savingsWorld}.anyone(method, path, body, headers...)
}

func (w *centralWorld) refused(rec *httptest.ResponseRecorder, status int, kind string) {
	w.t.Helper()
	reportWorld{savingsWorld: w.savingsWorld}.refused(rec, status, kind)
}

// phone gives a pupil a primary guardian, with or without a phone number.
func (w *centralWorld) phone(child, number string) {
	w.t.Helper()
	if number != "" {
		number = `"phone":"` + number + `",`
	}
	w.must(w.call(w.operator, "POST", "/people/guardians", fmt.Sprintf(`{"fullName":"Wali %s",%s"link":{"studentId":"%s","relationship":"father","isPrimary":true}}`, child, number, w.students[child])), 201)
}

// AC-001, AC-002 and AC-006 of 0057: what an unknown visitor, the office and the board see.
func TestCentralPages(t *testing.T) {
	t.Parallel()
	w := newCentralWorld(t, newFamilyWorld(t, "admission"))
	open := rows(w.must(w.anyone("GET", "/pages/"+w.nextAddress, ""), 200), "waves")
	if len(open) != 1 || open[0]["id"] != w.everyone {
		t.Errorf("the public page shows %v", open)
	}
	w.refused(w.anyone("POST", "/pages/"+w.nextAddress+"/submissions", ownForm(w.onlyOwn, "Ana", "2014-05-06"), "Idempotency-Key", "own"), 409, "online-closed")
	pool, err := pgxpool.New(t.Context(), w.db.AppURL)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	tx, err := pool.Begin(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	var seen int
	if _, err := tx.Exec(t.Context(), `SELECT set_config('app.applicant_page',$1,true),set_config('role','cendekia_applicant',true)`, w.nextAddress); err != nil {
		t.Fatal(err)
	}
	if err := tx.QueryRow(t.Context(), `SELECT (SELECT count(*) FROM admission.intake)+(SELECT count(*) FROM admission.central_page)`).Scan(&seen); err != nil || seen != 1 {
		t.Errorf("the visitor's role reads %d rows: %v", seen, err)
	}
	_ = tx.Rollback(t.Context())

	page := fmt.Sprintf(`{"address":"%s","name":"Yayasan Contoh","published":true}`, w.foundPage)
	w.refused(w.call(w.operator, "PUT", "/admission/central-page", page), 409, "not-the-office")
	w.refused(w.anyone("GET", "/central-pages/"+w.foundPage, ""), 404, "page-not-found")
	w.unit = w.office
	w.refused(w.call(w.head, "PUT", "/admission/central-page", page), 403, "forbidden")
	w.must(w.call(w.operator, "PUT", "/admission/central-page", page), 200)
	if saved := w.must(w.call(w.operator, "GET", "/admission/central-page", ""), 200); saved["name"] != "Yayasan Contoh" || saved["published"] != true {
		t.Errorf("saved %v", saved)
	}
	shown := rows(w.must(w.anyone("GET", "/central-pages/"+w.foundPage, ""), 200), "schools")
	if len(shown) != 1 || shown[0]["address"] != w.nextAddress || len(rows(shown[0], "waves")) != 1 {
		t.Errorf("the foundation's page shows %v", shown)
	}
	w.must(w.call(w.operator, "PUT", "/admission/central-page", strings.Replace(page, "true", "false", 1)), 200)
	w.refused(w.anyone("GET", "/central-pages/"+w.foundPage, ""), 404, "page-not-found")

	const overview = "/admission/foundation/admissions"
	schools := rows(w.must(w.call(w.board, "GET", overview, "", tenancy.FoundationHeader, w.foundation.String()), 200), "schools")
	if waves := rows(lineOf(schools, "unitId", w.next.String()), "waves"); len(schools) != 3 || len(waves) != 2 || number(lineOf(waves, "id", w.onlyOwn), "seats") != 5 {
		t.Errorf("the board reads %v", schools)
	}
	w.refused(w.call(w.operator, "GET", overview, "", tenancy.FoundationHeader, w.foundation.String()), 403, "forbidden")
}

// AC-003, AC-005 and AC-006: a class goes on, once each, and both offices see their own side of it.
func TestSendAClassOnward(t *testing.T) {
	t.Parallel()
	w := newCentralWorld(t, newFamilyWorld(t, "admission"))
	w.phone("a1", "+6281200000001")
	w.phone("a2", "")
	w.phone("desk", "+6281200000003")
	waves := rows(w.must(w.call(w.operator, "GET", "/admission/onward-waves", ""), 200), "items")
	if len(waves) != 2 || lineOf(waves, "id", w.onlyOwn)["ownPupils"] != true || waves[0]["schoolName"] != "SMP Contoh" {
		t.Fatalf("waves = %v", waves)
	}
	w.must(w.send("no", w.class(w.onlyOwn, false, "a1")), 422)
	w.refused(w.send("gone", w.class(value.NewID().String(), true, "a1")), 404, "not-found")
	body := w.class(w.onlyOwn, true, "a1", "a2", "b1", "a1")
	if seen := w.check("a1", "a2", "b1"); w.outcome(seen, "a1")["gap"] != nil || w.outcome(seen, "a1")["code"] != nil || w.outcome(seen, "a2")["gap"] != "no_phone" || w.outcome(seen, "b1")["gap"] != "no_guardian" || w.count(`SELECT count(*) FROM admission.submission`) != 0 {
		t.Errorf("checked = %v", seen)
	}
	first := w.must(w.send("one", body), 201)
	if len(rows(first, "items")) != 3 || w.outcome(first, "a2")["gap"] != "no_phone" || w.outcome(first, "b1")["gap"] != "no_guardian" {
		t.Fatalf("sent = %v", first)
	}
	code, _ := w.outcome(first, "a1")["code"].(string)
	if seen := w.check("a1"); w.outcome(seen, "a1")["gap"] != "already_sent" {
		t.Errorf("checked after sending = %v", seen)
	}
	again := w.must(w.send("one", body), 201)
	fresh, _ := w.outcome(again, "a1")["code"].(string)
	if fresh == "" || fresh == code || w.count(`SELECT count(*) FROM admission.submission`) != 1 || w.count(`SELECT count(*) FROM admission.onward`) != 1 {
		t.Errorf("a repeat gave %v", again)
	}
	w.refused(w.anyone("GET", "/own-application", "", "X-Application-Code", code), 404, "own-application-not-found")
	own := w.must(w.anyone("GET", "/own-application", "", "X-Application-Code", fresh), 200)
	if child := own["child"].(map[string]any); child["name"] != "Siswa a1" || child["previousSchool"] == nil || own["guardian"].(map[string]any)["phone"] != "+6281200000001" {
		t.Errorf("the family reads %v", own)
	}
	if other := w.outcome(w.must(w.send("two", w.class(w.onlyOwn, true, "a1", "desk")), 201), "a1"); other["gap"] != "already_sent" || other["code"] != nil {
		t.Errorf("a second request sent the pupil again: %v", other)
	}

	// The next school names the origin and works as with any online form. The origin sees the state and the reason only.
	w.unit = w.next
	forms := rows(w.must(w.call(w.operator, "GET", "/admission/intakes/"+w.onlyOwn+"/submissions", ""), 200), "items")
	form := lineOf(forms, "name", "Siswa a1")
	if len(forms) != 2 || form["fromSchool"] != "tk" {
		t.Fatalf("the next school reads %v", forms)
	}
	w.must(w.call(w.operator, "POST", "/admission/submissions/"+form["id"].(string)+"/return", `{"reason":"Tanggal lahir berbeda"}`, "If-Match", match(form)), 200)
	row := w.sentRow("a1")
	if row["state"] != "returned" || row["reason"] != "Tanggal lahir berbeda" || row["studentName"] != "Siswa a1" || row["byFamily"] != false {
		t.Errorf("the origin reads %v", row)
	}
	w.unit = w.next
	if other := rows(w.must(w.call(w.operator, "GET", "/admission/onward-applications", ""), 200), "items"); len(other) != 0 {
		t.Errorf("the next school reads what the origin keeps: %v", other)
	}
	schools := rows(w.must(w.call(w.board, "GET", "/admission/foundation/admissions", "", tenancy.FoundationHeader, w.foundation.String()), 200), "schools")
	if wave := lineOf(rows(lineOf(schools, "unitId", w.next.String()), "waves"), "id", w.onlyOwn); number(wave, "fromFoundation") != 2 || number(wave, "waitingOnline") != 1 {
		t.Errorf("the board reads %v", wave)
	}

	// After a withdrawal the pupil can go again (BR-004).
	w.must(w.anyone("POST", "/own-application/answer", `{"answer":"withdraw"}`, "X-Application-Code", fresh), 200)
	if back := w.outcome(w.must(w.send("three", w.class(w.onlyOwn, true, "a1")), 201), "a1"); back["code"] == nil {
		t.Errorf("after a withdrawal: %v", back)
	}
	if n := w.count(`SELECT count(*) FROM admission.onward WHERE student_id=$1`, w.students["a1"]); n != 2 {
		t.Errorf("%d rows for the pupil", n)
	}
	w.refused(w.call(w.head, "POST", "/admission/onward-applications", body), 403, "forbidden")
}

// AC-007: with the flag off nothing opens and nothing crosses.
func TestCentralAdmissionsAreOffByDefault(t *testing.T) {
	t.Parallel()
	w := newCentralWorld(t, newFamilyWorld(t, "admission"))
	w.phone("a1", "+6281200000001")
	w.exec(`UPDATE flag.feature_flags SET enabled=false WHERE key='admission.central' AND unit_id=$1`, w.origin)
	w.openDoor()
	w.router = w.door
	for _, path := range []string{"/admission/onward-waves", "/admission/onward-applications", "/admission/central-page"} {
		w.refused(w.as(w.operator, "GET", path, "", tenancy.Header, w.origin.String()), 409, "central-off")
	}
	w.refused(w.as(w.operator, "POST", "/admission/onward-applications", w.class(w.onlyOwn, true, "a1"), tenancy.Header, w.origin.String()), 409, "central-off")
	if n := w.count(`SELECT count(*) FROM admission.submission`); n != 0 {
		t.Errorf("%d submissions crossed", n)
	}
}

// AC-004: a guardian sends their own child and takes the seat. Another guardian and the student cannot.
func TestGuardianSendsAChildOnward(t *testing.T) {
	t.Parallel()
	s := newStudentWorld(t)
	s.exec(`INSERT INTO entitlement.activation(id,agreement_id,unit_id,module,starts_on,ends_on,created_by)
 SELECT gen_random_uuid(),agreement_id,unit_id,'admission',starts_on,ends_on,created_by FROM entitlement.activation WHERE unit_id=$1 AND module='finance'`, s.unit)
	s.enrol("siswa", "a1")
	w := newCentralWorld(t, s.familyWorld)
	w.openDoor()
	const path = "/admission/family/onward-applications"
	child := w.students["a1"].String()
	target := fmt.Sprintf(`{"schoolId":"%s","intakeId":"%s","consent":true}`, w.next, w.onlyOwn)
	as := func(who, method, path, body string, child string) *httptest.ResponseRecorder {
		return w.as(who, method, path, body, tenancy.ChildHeader, child)
	}
	if out := w.must(as("ibu", "GET", path, "", child), 200); len(rows(out, "waves")) != 2 || len(rows(out, "applications")) != 0 {
		t.Fatalf("the guardian reads %v", out)
	}
	w.refused(as("siswa", "GET", path, "", child), 403, "forbidden")
	w.refused(as("siswa", "POST", path, target, child), 403, "forbidden")
	w.refused(as("lain", "POST", path, target, child), 404, "child-not-found")
	w.must(as("ibu", "POST", path, strings.Replace(target, "true", "false", 1), child), 422)
	out := w.must(as("ibu", "POST", path, target, child), 201)
	sent := rows(out, "applications")
	if len(sent) != 1 || sent[0]["state"] != "waiting" || sent[0]["byFamily"] != true || out["code"] == nil {
		t.Fatalf("sent = %v", out)
	}
	w.refused(as("ibu", "POST", path, target, child), 409, "onward-refused")
	if n := w.count(`SELECT count(*) FROM audit.entry WHERE action='admission.onward.create' AND actor_kind='guardian'`); n != 1 {
		t.Errorf("%d audit entries", n)
	}

	// The next school takes the form in and offers the seat.
	w.unit = w.next
	form := rows(w.must(w.call(w.operator, "GET", "/admission/intakes/"+w.onlyOwn+"/submissions", ""), 200), "items")[0]
	w.must(w.call(w.operator, "POST", "/admission/submissions/"+form["id"].(string)+"/take", `{"documentsSeen":[]}`, "If-Match", match(form)), 200)
	a := admissionWorld{savingsWorld: w.savingsWorld}
	a.operator, a.head = w.operator, w.head
	wave := "/intakes/" + w.onlyOwn
	w.must(a.post(w.head, wave, "/close", ""), 200)
	a.decide(wave)

	answer := path + "/" + sent[0]["id"].(string) + "/answer"
	if now := rows(w.must(as("ibu", "GET", path, "", child), 200), "applications")[0]; now["state"] != "offered" || now["offerUntil"] != "2027-02-20" {
		t.Errorf("the guardian reads %v", now)
	}
	w.refused(as("lain", "POST", answer, `{"answer":"accept"}`, child), 404, "child-not-found")
	w.refused(as("lain", "POST", answer, `{"answer":"accept"}`, w.students["b1"].String()), 404, "not-found")
	w.refused(as("siswa", "POST", answer, `{"answer":"accept"}`, child), 403, "forbidden")
	if now := rows(w.must(as("ibu", "POST", answer, `{"answer":"accept"}`, child), 200), "applications")[0]; now["state"] != "accepted" {
		t.Errorf("after the answer: %v", now)
	}
	// The door started after the module was switched on for the origin; the other instance still remembers it without.
	if row := w.outcome(w.must(w.as(w.operator, "GET", "/admission/onward-applications", "", tenancy.Header, w.origin.String()), 200), "a1"); row["state"] != "accepted" {
		t.Errorf("the origin reads %v", row)
	}
}

// NFR-002. A class retry needs room only for new forms, even when a pupil has a gap.
func TestOnwardLastDraft(t *testing.T) {
	t.Parallel()
	w := newCentralWorld(t, newFamilyWorld(t, "admission"))
	w.phone("a1", "+6281200000001")
	w.phone("a2", "")
	w.exec(`INSERT INTO admission.submission(id,unit_id,intake_id,consent_at,sent_at,erased_at)
 SELECT gen_random_uuid(),$1,$2,now(),now(),now() FROM generate_series(1,199)`, w.next, w.onlyOwn)
	body := w.class(w.onlyOwn, true, "a1", "a2")
	for range 2 {
		if sent := w.send("one", body); sent.Code != 201 {
			t.Fatalf("sending one eligible pupil got %d", sent.Code)
		}
	}
	if n := w.count(`SELECT count(*) FROM admission.submission WHERE unit_id=$1`, w.next); n != 200 {
		t.Fatalf("sent %d forms in total", n)
	}
}

// NFR-001 of 0057: a large class goes in one request without a wait.
func TestSendFortyPupilsAtOnce(t *testing.T) {
	t.Parallel()
	w := newCentralWorld(t, newFamilyWorld(t, "admission"))
	class := make([]string, 40)
	for n := range class {
		class[n] = fmt.Sprintf("p%d", n)
		made := w.must(w.call(w.operator, "POST", "/people/students", fmt.Sprintf(`{"fullName":"Siswa %s","nis":"90%04d","gender":"female","birthDate":"2016-03-04","admission":{"kind":"new"}}`, class[n], n)), 201)
		id, err := value.ParseID(made["id"].(string))
		if err != nil {
			t.Fatal(err)
		}
		w.students[class[n]] = id
		w.phone(class[n], fmt.Sprintf("+62812%08d", 5000+n))
	}
	w.unit = w.next
	made := w.must(w.call(w.operator, "POST", "/admission/intakes", strings.Replace(w.wave("Besar", true), `"seats":5`, `"seats":60`, 1)), 201)
	wave := w.must(w.call(w.head, "POST", "/admission/intakes/"+made["id"].(string)+"/open", "", "If-Match", match(made)), 200)["id"].(string)
	started := time.Now()
	sent := rows(w.must(w.send("class", w.class(wave, true, class...)), 201), "items")
	took := time.Since(started)
	t.Logf("40 pupils in %s", took)
	for _, one := range sent {
		if one["code"] == nil {
			t.Errorf("left out: %v", one)
		}
	}
	if len(sent) != 40 || took > 5*time.Second {
		t.Errorf("%d pupils in %s", len(sent), took)
	}
}
