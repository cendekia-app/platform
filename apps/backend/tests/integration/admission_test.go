//go:build integration

package integration

import (
	"fmt"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/admission"
)

// admissionWorld is the savings school with a principal, a next school year with two grade levels and the front office
// switched on. Its clock stands at Friday 12 February 2027.
type admissionWorld struct {
	*savingsWorld
	operator, head     string
	year, first, later value.ID
}

func newAdmissionWorld(t *testing.T) admissionWorld {
	t.Helper()
	w := admissionWorld{savingsWorld: savingsWorldOn(t, nil, "admission"), year: value.NewID(), first: value.NewID()}
	w.operator, w.head = w.subjects["operator"], w.principal("kepala")
	w.exec(`INSERT INTO roster.school_year(id,unit_id,name,starts_on,ends_on,status) VALUES ($1,$2,'2027/2028','2027-07-01','2028-06-30','planned')`, w.year, w.unit)
	w.exec(`INSERT INTO roster.semester(id,unit_id,school_year_id,number,starts_on,ends_on) VALUES ($1,$3,$4,1,'2027-07-12','2027-12-18'),($2,$3,$4,2,'2028-01-03','2028-06-30')`, value.NewID(), value.NewID(), w.unit, w.year)
	w.exec(`INSERT INTO roster.grade_level(id,unit_id,code,name,position) VALUES ($1,$2,'one','Kelas 1',1)`, w.first, w.unit)
	if err := w.db.Owner.QueryRow(t.Context(), `SELECT id FROM roster.grade_level WHERE unit_id=$1 AND code='seven'`, w.unit).Scan(&w.later); err != nil {
		t.Fatal(err)
	}
	return w
}

func (w admissionWorld) on() {
	w.exec(`INSERT INTO flag.feature_flags(key,unit_id,enabled) VALUES ('admission.office',$1,true)`, w.unit)
}

func (w admissionWorld) refused(rec *httptest.ResponseRecorder, status int, kind string) {
	w.t.Helper()
	if rec.Code != status || !strings.Contains(rec.Body.String(), "/problems/"+kind+`"`) {
		w.t.Errorf("%s: %d %s, want %d %s", w.last, rec.Code, rec.Body, status, kind)
	}
}

func (w admissionWorld) plan(grade value.ID, seats int, order, opens, ends, documents string) string {
	return fmt.Sprintf(`{"name":"Gelombang 1","schoolYearId":"%s","gradeLevelId":"%s","opensOn":"%s","endsOn":"%s","seats":%d,"order":"%s","documents":[%s]}`, w.year, grade, opens, ends, seats, order, documents)
}

func (w admissionWorld) read(path string) map[string]any {
	w.t.Helper()
	return w.must(w.call(w.operator, "GET", "/admission"+path, ""), 200)
}

func match(row map[string]any) string { return fmt.Sprintf(`"%v"`, row["version"]) }

// post acts on a wave or an application at the version it has now.
func (w admissionWorld) post(who, path, action, body string) *httptest.ResponseRecorder {
	w.t.Helper()
	return w.call(who, "POST", "/admission"+path+action, body, "If-Match", match(w.read(path)))
}

func (w admissionWorld) open(plan string) string {
	w.t.Helper()
	path := "/intakes/" + w.id(w.must(w.call(w.operator, "POST", "/admission/intakes", plan), 201)).String()
	w.must(w.post(w.head, path, "/open", ""), 200)
	return path
}

func family(name, born, seen, extra string) string {
	return fmt.Sprintf(`{"child":{"name":"%s","gender":"female","birthDate":"%s"%s},"guardian":{"name":"Wali %s","relationship":"mother","phone":"+6281234567890"},"documentsSeen":[%s],"consent":true}`, name, born, extra, name, seen)
}

func (w admissionWorld) register(wave, name, born, seen string) string {
	w.t.Helper()
	return "/applications/" + w.id(w.must(w.call(w.operator, "POST", "/admission"+wave+"/applications", family(name, born, seen, "")), 201)).String()
}

func (w admissionWorld) decide(wave string) {
	w.t.Helper()
	w.must(w.post(w.operator, wave, "/selection", `{"offerUntil":"2027-02-20"}`), 200)
	w.must(w.call(w.head, "POST", "/admission"+wave+"/selection/approve", "", "If-Match", match(w.read(wave+"/selection"))), 200)
}

func (w admissionWorld) counts(wave, want string) {
	w.t.Helper()
	got := w.read(wave)
	c := got["counts"].(map[string]any)
	if s := fmt.Sprintf("free %v registered %v ready %v offered %v reserve %v accepted %v enrolled %v", got["freeSeats"], c["registered"], c["ready"], c["offered"], c["reserve"], c["accepted"], c["enrolled"]); s != want {
		w.t.Errorf("after %s: %s, want %s", w.last, s, want)
	}
}

func TestAdmissionIsOffByDefault(t *testing.T) {
	t.Parallel()
	w := newAdmissionWorld(t)
	w.refused(w.call(w.operator, "GET", "/admission/intakes", ""), 403, "admission-off")
}

// AC-001: who prepares a wave, who opens it and what is fixed then.
func TestAdmissionWaveNeedsTwoPeople(t *testing.T) {
	t.Parallel()
	w := newAdmissionWorld(t)
	good := w.plan(w.first, 2, "registered", "2027-02-01", "2027-02-28", `"family_card"`)
	w.on()
	for name, c := range map[string]struct{ plan, kind string }{
		"reversed days":        {w.plan(w.first, 2, "registered", "2027-03-02", "2027-03-01", ""), "validation-failed"},
		"past":                 {w.plan(w.first, 2, "registered", "2027-01-02", "2027-02-11", ""), "validation-failed"},
		"first grade by score": {w.plan(w.first, 2, "score", "2027-02-01", "2027-02-28", ""), "intake-score-forbidden"},
		"grade of nobody":      {w.plan(value.NewID(), 2, "age", "2027-02-01", "2027-02-28", ""), "validation-failed"},
	} {
		t.Run(name, func(*testing.T) { w.refused(w.call(w.operator, "POST", "/admission/intakes", c.plan), 422, c.kind) })
	}
	first := w.must(w.call(w.operator, "POST", "/admission/intakes", good, "Idempotency-Key", "one"), 201)
	again := w.call(w.operator, "POST", "/admission/intakes", good, "Idempotency-Key", "one")
	if again.Header().Get("Idempotent-Replayed") != "true" || w.must(again, 201)["id"] != first["id"] {
		t.Errorf("a retry: %s", again.Body)
	}
	w.refused(w.call(w.operator, "POST", "/admission/intakes", w.plan(w.first, 3, "registered", "2027-02-01", "2027-02-28", ""), "Idempotency-Key", "one"), 422, "idempotency-key-reused")

	wave := "/intakes/" + w.id(first).String()
	w.refused(w.call(w.operator, "POST", "/admission"+wave+"/applications", family("Sari", "2020-01-01", "", "")), 409, "intake-state")
	if rec := w.post(w.operator, wave, "/open", ""); rec.Code != 403 {
		t.Errorf("an operator opened a wave: %d", rec.Code)
	}
	if rec := w.call(w.subjects["treasurer"], "GET", "/admission"+wave, ""); rec.Code != 403 {
		t.Errorf("a treasurer read a wave: %d", rec.Code)
	}
	// Someone who is both operator and principal still cannot open their own wave.
	both := w.principal("rangkap")
	w.exec(`INSERT INTO access.membership_role(unit_id,account_id,role) VALUES ($1,$2,'operator')`, w.unit, both)
	own := "/intakes/" + w.id(w.must(w.call(both, "POST", "/admission/intakes", good), 201)).String()
	w.refused(w.post(both, own, "/open", ""), 422, "same-person-refused")

	w.refused(w.call(w.head, "POST", "/admission"+wave+"/open", "", "If-Match", `"9"`), 412, "version-conflict")
	if rec := w.call(w.head, "POST", "/admission"+wave+"/open", ""); rec.Code != 428 {
		t.Errorf("opening without a version: %d", rec.Code)
	}
	w.must(w.post(w.head, wave, "/open", ""), 200)
	w.refused(w.call(w.operator, "PATCH", "/admission"+wave, good, "If-Match", match(w.read(wave))), 409, "intake-state")
	w.must(w.post(w.head, wave, "/close", ""), 200)
	w.refused(w.call(w.operator, "POST", "/admission"+wave+"/applications", family("Sari", "2020-01-01", "", "")), 409, "intake-state")
}

// AC-002 to AC-008: a wave of two seats from the counter to the class list.
func TestAdmissionFromCounterToStudent(t *testing.T) {
	t.Parallel()
	w := newAdmissionWorld(t)
	w.on()
	wave := w.open(w.plan(w.first, 2, "registered", "2027-02-01", "2027-02-28", `"family_card","birth_certificate"`))
	const both = `"family_card","birth_certificate"`

	w.refused(w.call(w.operator, "POST", "/admission"+wave+"/applications", strings.Replace(family("Sari", "2020-01-01", "", ""), `"consent":true`, `"consent":false`, 1)), 422, "validation-failed")
	a := w.register(wave, "Sari Dewi", "2020-01-01", both)
	b := w.register(wave, "Budi", "2020-02-01", both)
	c := w.register(wave, "Cahya", "2020-03-01", both)
	d := w.register(wave, "Dian", "2020-04-01", `"family_card"`)
	w.refused(w.call(w.operator, "POST", "/admission"+wave+"/applications", family("sari  dewi", "2020-01-01", "", "")), 409, "application-duplicate")
	if got := w.read(c); got["number"] != float64(3) || got["ready"] != true || got["guardian"].(map[string]any)["phone"] != "+6281234567890" {
		t.Errorf("the third application: %v", got)
	}
	w.counts(wave, "free 2 registered 4 ready 3 offered 0 reserve 0 accepted 0 enrolled 0")

	// A change after the proposal makes it stale; the operator proposes again.
	w.refused(w.call(w.operator, "GET", "/admission"+wave+"/selection", ""), 404, "not-found")
	w.must(w.post(w.operator, wave, "/selection", `{"offerUntil":"2027-02-20"}`), 200)
	w.refused(w.post(w.operator, wave, "/selection", `{"offerUntil":"2027-02-20"}`), 409, "selection-waiting")
	w.must(w.call(w.operator, "PATCH", "/admission"+b, strings.Replace(family("Budi", "2020-02-02", both, ""), `,"consent":true`, "", 1), "If-Match", match(w.read(b))), 200)
	proposal := w.read(wave + "/selection")
	if proposal["stale"] != true || len(proposal["rows"].([]any)) != 3 {
		t.Errorf("the proposal after a correction: %v", proposal)
	}
	approve := func(who string) *httptest.ResponseRecorder {
		return w.call(who, "POST", "/admission"+wave+"/selection/approve", "", "If-Match", match(w.read(wave+"/selection")))
	}
	w.refused(approve(w.head), 409, "selection-stale")
	w.must(w.call(w.head, "POST", "/admission"+wave+"/selection/reject", `{"reason":"Data berubah"}`, "If-Match", match(proposal)), 200)
	w.must(w.post(w.operator, wave, "/selection", `{"offerUntil":"2027-02-20"}`), 200)
	if rec := approve(w.operator); rec.Code != 403 {
		t.Errorf("the operator approved: %d", rec.Code)
	}
	w.must(approve(w.head), 200)
	w.counts(wave, "free 0 registered 1 ready 0 offered 2 reserve 1 accepted 0 enrolled 0")

	// Who comes later never passes a waiting reserve.
	w.must(w.call(w.operator, "PATCH", "/admission"+d, strings.Replace(family("Dian", "2020-04-01", both, ""), `,"consent":true`, "", 1), "If-Match", match(w.read(d))), 200)
	w.must(w.post(w.operator, a, "/accept", ""), 200)
	w.refused(w.post(w.operator, a, "/accept", ""), 409, "application-state")
	w.refused(w.post(w.operator, wave, "/offers", `{"offerUntil":"2027-02-25"}`), 409, "no-free-seat")
	w.must(w.post(w.operator, b, "/withdraw", `{"reason":"Pindah kota"}`), 200)
	w.decide(wave)
	w.counts(wave, "free 1 registered 0 ready 0 offered 0 reserve 2 accepted 1 enrolled 0")

	// NFR-002: two desks offer the last seat at once.
	version := match(w.read(wave))
	var desk sync.WaitGroup
	codes := make([]int, 2)
	for i := range codes {
		one := *w.savingsWorld // call notes its last request, so each desk needs its own
		desk.Go(func() {
			codes[i] = one.call(w.operator, "POST", "/admission"+wave+"/offers", `{"offerUntil":"2027-02-25"}`, "If-Match", version).Code
		})
	}
	desk.Wait()
	if codes[0]+codes[1] != 200+412 {
		t.Errorf("two desks offered at once: %v", codes)
	}
	if got := w.read(c); got["status"] != "offered" || got["offerUntil"] != "2027-02-25" {
		t.Errorf("the first reserve: %v", got["status"])
	}
	w.must(w.post(w.operator, c, "/accept", ""), 200)

	// The school already has a pupil who looks like Cahya, so people asks first.
	w.must(w.call(w.operator, "POST", "/people/students", `{"fullName":"Cahya","nis":"77","gender":"female","birthDate":"2020-03-01","admission":{"kind":"new"}}`), 201)
	ids := strings.TrimPrefix(a, "/applications/") + `","` + strings.TrimPrefix(c, "/applications/")
	out := w.must(w.post(w.operator, wave, "/enrolments", `{"applicationIds":["`+ids+`"]}`), 200)
	rows := out["rows"].([]any)
	student := fmt.Sprint(rows[0].(map[string]any)["studentId"])
	if rows[1].(map[string]any)["problem"] != "possible-duplicate" || rows[1].(map[string]any)["studentId"] != nil {
		t.Errorf("a child who looks like a pupil: %v", rows[1])
	}
	w.counts(wave, "free 0 registered 0 ready 0 offered 0 reserve 1 accepted 1 enrolled 1")
	students := w.count(`SELECT count(*) FROM people.student WHERE unit_id=$1`, w.unit)
	out = w.must(w.post(w.operator, wave, "/enrolments", `{"applicationIds":["`+ids+`"],"confirmedIds":["`+strings.TrimPrefix(c, "/applications/")+`"]}`), 200)
	if rows = out["rows"].([]any); fmt.Sprint(rows[0].(map[string]any)["studentId"]) != student || rows[1].(map[string]any)["studentId"] == nil {
		t.Errorf("repeating with the child confirmed: %v", rows)
	}
	if n := w.count(`SELECT count(*) FROM people.student WHERE unit_id=$1`, w.unit) - students; n != 1 {
		t.Errorf("repeating made %d students, want the confirmed one", n)
	}
	if n := w.count(`SELECT count(*) FROM people.guardian_link l JOIN people.student s ON s.id=l.student_id WHERE s.id=$1 AND l.is_primary AND s.full_name='Sari Dewi' AND s.admission_kind='new'`, student); n != 1 {
		t.Errorf("the student has %d primary guardians", n)
	}
	if n := w.count(`SELECT count(*) FROM people.outbox WHERE name='people.student_created' AND payload->>'studentId'=$1`, student); n != 1 {
		t.Errorf("%d student_created events, want one so that finance opens the account", n)
	}
	// AC-008: the trail names nobody, and neither does the log.
	if n := w.count(`SELECT count(*) FROM audit.entry WHERE unit_id=$1 AND action LIKE 'admission.%'`, w.unit); n < 15 {
		t.Errorf("only %d audit entries", n)
	}
	if n := w.count(`SELECT count(*) FROM audit.entry e WHERE unit_id=$1 AND action LIKE 'admission.%' AND (e::text ILIKE '%sari%' OR e::text ILIKE '%pindah kota%' OR e::text LIKE '%8123456%')`, w.unit); n != 0 {
		t.Errorf("%d audit entries hold a name, reason or phone", n)
	}
	if n := w.count(`SELECT count(*) FROM admission.application a WHERE a::text LIKE '%81234567890%'`); n != 0 {
		t.Errorf("%d phone numbers are stored readable", n)
	}
	if strings.Contains(w.logs.String(), "Sari") {
		t.Error("the log names a child")
	}
}

// AC-004 for the orders that compare everyone, and a transfer into a later grade level.
func TestAdmissionByScoreWaitsForEveryone(t *testing.T) {
	t.Parallel()
	w := newAdmissionWorld(t)
	w.on()
	w.level("smp")
	wave := w.open(w.plan(w.later, 1, "score", "2027-02-01", "2027-02-28", ""))
	score := func(name, points string) string {
		body := strings.Replace(family(name, "2014-01-01", "", `,"previousSchool":"SD Lama"`), `"consent":true`, `"consent":true,"score":`+points, 1)
		return "/applications/" + w.id(w.must(w.call(w.operator, "POST", "/admission"+wave+"/applications", body), 201)).String()
	}
	a, b := score("Ani", "87.5"), score("Beni", "87.5")
	if got := w.read(a); got["score"] != 87.5 {
		t.Errorf("score: %v", got["score"])
	}
	w.refused(w.post(w.operator, wave, "/selection", `{"offerUntil":"2027-03-10"}`), 409, "selection-early")
	w.must(w.post(w.head, wave, "/close", ""), 200)
	tie := w.post(w.operator, wave, "/selection", `{"offerUntil":"2027-03-10"}`)
	w.refused(tie, 409, "selection-tie")
	if !strings.Contains(tie.Body.String(), "Nomor 1, 2") {
		t.Errorf("a tie names the numbers: %s", tie.Body)
	}
	order := `"tieOrder":["` + strings.TrimPrefix(b, "/applications/") + `","` + strings.TrimPrefix(a, "/applications/") + `"]`
	w.refused(w.post(w.operator, wave, "/selection", `{"offerUntil":"2027-03-10",`+order+`}`), 422, "validation-failed")
	w.must(w.post(w.operator, wave, "/selection", `{"offerUntil":"2027-03-10",`+order+`,"tieReason":"Kakaknya sudah di sekolah ini"}`), 200)
	w.must(w.call(w.head, "POST", "/admission"+wave+"/selection/approve", "", "If-Match", match(w.read(wave+"/selection"))), 200)
	w.must(w.post(w.operator, b, "/accept", ""), 200)
	out := w.must(w.post(w.operator, wave, "/enrolments", `{"applicationIds":["`+strings.TrimPrefix(b, "/applications/")+`"]}`), 200)
	if n := w.count(`SELECT count(*) FROM people.student WHERE id=$1 AND admission_kind='transfer_in' AND origin_school_name='SD Lama'`, out["rows"].([]any)[0].(map[string]any)["studentId"]); n != 1 {
		t.Error("a child from another school enters a later grade level as a transfer")
	}
}

// AC-006 and AC-009: an expired offer frees its seat, and the details of who was not enrolled go after 180 days.
func TestAdmissionExpiryAndErasure(t *testing.T) {
	t.Parallel()
	w := newAdmissionWorld(t)
	w.on()
	wave := w.open(w.plan(w.first, 1, "registered", "2027-02-01", "2027-02-28", ""))
	a, b := w.register(wave, "Eka", "2020-01-01", ""), w.register(wave, "Fajar", "2020-02-01", "")
	w.decide(wave)
	w.exec(`UPDATE admission.application SET offer_until='2027-02-11' WHERE unit_id=$1 AND number=1`, w.unit)
	if got := w.read(a); got["status"] != "expired" {
		t.Errorf("a passed last day: %v", got["status"])
	}
	w.refused(w.post(w.operator, a, "/accept", ""), 409, "offer-expired")
	w.counts(wave, "free 1 registered 0 ready 0 offered 0 reserve 1 accepted 0 enrolled 0")
	w.must(w.post(w.operator, wave, "/offers", `{"offerUntil":"2027-02-25"}`), 200)
	w.must(w.post(w.operator, b, "/accept", ""), 200)
	w.must(w.post(w.operator, wave, "/enrolments", `{"applicationIds":["`+strings.TrimPrefix(b, "/applications/")+`"]}`), 200)
	c, late := w.register(wave, "Gita", "2020-03-01", ""), w.register(wave, "Hana", "2020-04-01", "")
	w.exec(`UPDATE admission.application SET status='reserve', reserve_place=9 WHERE unit_id=$1 AND id=$2`, w.unit, strings.TrimPrefix(late, "/applications/"))
	w.must(w.post(w.head, wave, "/close", ""), 200)
	w.exec(`UPDATE admission.intake SET seats=9 WHERE unit_id=$1`, w.unit)

	w.exec(`UPDATE admission.intake SET closed_at=now()-interval '179 days' WHERE unit_id=$1`, w.unit)
	erase := func() {
		t.Helper()
		if err := admission.EraseApplications(t.Context(), w.db.ReconcileURL, w.files); err != nil {
			t.Fatal(err)
		}
	}
	erase()
	if got := w.read(a); got["erased"] != false || got["child"] == nil {
		t.Errorf("erased too early: %v", got)
	}
	w.exec(`UPDATE admission.intake SET closed_at=now()-interval '181 days' WHERE unit_id=$1`, w.unit)
	erase()
	if got := w.read(a); got["erased"] != true || got["child"] != nil || got["guardian"] != nil || got["name"] != "" || got["number"] != float64(1) {
		t.Errorf("after the retention period: %v", got)
	}
	// A hash of the form would still let someone confirm a guess about the child.
	if n := w.count(`SELECT count(*) FROM admission.application WHERE unit_id=$1 AND erased_at IS NOT NULL AND fingerprint=repeat('0',64)`, w.unit); n != 3 {
		t.Error("the hash of an erased form must go too")
	}
	if got := w.read(b); got["erased"] != false || got["studentId"] == nil {
		t.Errorf("the enrolled child: %v", got)
	}
	// Nobody can say who an erased form was about, so it takes no seat, by ranking or from the reserve list.
	if got := w.read(c); got["ready"] != false {
		t.Errorf("an erased form is ready to be decided: %v", got)
	}
	w.counts(wave, "free 8 registered 1 ready 0 offered 0 reserve 1 accepted 0 enrolled 1")
	w.refused(w.post(w.operator, wave, "/selection", `{"offerUntil":"2027-02-25"}`), 422, "selection-empty")
	w.refused(w.post(w.operator, wave, "/offers", `{"offerUntil":"2027-02-25"}`), 409, "no-reserve")
}

// FR-006: the principal answers the proposal on their screen, never one that replaced it.
func TestAdmissionAnswersTheProposalThatWasRead(t *testing.T) {
	t.Parallel()
	w := newAdmissionWorld(t)
	w.on()
	wave := w.open(w.plan(w.first, 1, "registered", "2027-02-01", "2027-02-28", ""))
	w.register(wave, "Eka", "2020-01-01", "")
	w.must(w.post(w.operator, wave, "/selection", `{"offerUntil":"2027-02-20"}`), 200)
	read := match(w.read(wave + "/selection"))
	back := func(version string) *httptest.ResponseRecorder {
		return w.call(w.head, "POST", "/admission"+wave+"/selection/reject", `{"reason":"Ubah batasnya"}`, "If-Match", version)
	}
	w.must(back(read), 200)
	w.must(w.post(w.operator, wave, "/selection", `{"offerUntil":"2027-02-27"}`), 200)
	w.refused(w.call(w.head, "POST", "/admission"+wave+"/selection/approve", "", "If-Match", read), 412, "version-conflict")
	w.refused(back(read), 412, "version-conflict")
	w.must(back(match(w.read(wave+"/selection"))), 200)
}
