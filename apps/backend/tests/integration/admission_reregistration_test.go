//go:build integration

package integration

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/cendekia-app/platform/apps/backend/modules/admission"
)

// seatForm asks a nickname now. Once a child has the seat it asks the city of the old school, allergies, a photo and two statements.
const seatForm = `"laterDocuments":["photo"],"form":{"asks":[{"part":"child","field":"nickname","required":true},{"part":"previous_school","field":"city","later":true,"required":true},` +
	`{"part":"health","field":"allergy","later":true,"required":true},{"part":"entry","field":"habits","later":true}],"questions":[],"ownPapers":[],` +
	`"statements":[{"title":"Data benar","text":"Data yang saya isi benar."},{"title":"Tata tertib","text":"Saya sudah membaca tata tertib."}]}`

func newSeatWorld(t *testing.T) (admissionWorld, string) {
	t.Helper()
	w := newAdmissionWorld(t)
	w.on()
	w.exec(`INSERT INTO flag.feature_flags(key,unit_id,enabled) VALUES ('admission.online',$1,true),('people.biodata',$1,true)`, w.unit)
	plan := strings.TrimSuffix(w.plan(w.first, 2, "registered", "2027-02-01", "2027-02-28", `"family_card"`), "}") + "," + seatForm + "}"
	wave := w.open(plan)
	w.must(w.call(w.operator, "PUT", "/admission/portal", `{"address":"`+pageAddress+`","published":true}`), 200)
	return w, wave
}

// byCode acts for a family that has nothing but its code.
func (w admissionWorld) byCode(code, method, path, body string) *httptest.ResponseRecorder {
	w.t.Helper()
	return w.anyone(method, "/own-application"+path, body, "X-Application-Code", code)
}

func (w admissionWorld) biodata(student, part string) string {
	w.t.Helper()
	kind := "biodata"
	if part == "health" {
		kind = "sensitive-biodata/health"
	}
	return mustJSON(w.t, w.must(w.call(w.operator, "GET", "/people/students/"+student+"/"+kind, ""), 200))
}

func (w admissionWorld) unfinished(wave, application string) any {
	w.t.Helper()
	for _, row := range rows(w.read(wave+"/applications"), "items") {
		if "/applications/"+row["id"].(string) == application {
			return row["unfinished"]
		}
	}
	w.t.Fatalf("no application %s", application)
	return nil
}

// AC-006, AC-009, AC-010 and AC-013: the later part opens with the seat and closes with the pupil, whose biodata it becomes.
func TestFamilyReRegistersAndItsAnswersBecomeBiodata(t *testing.T) {
	t.Parallel()
	w, wave := newSeatWorld(t)
	code := w.start(wave, "Bima", "2020-02-02")
	w.must(w.byCode(code, "PUT", "", `{"child":{"name":"Bima","gender":"male","birthDate":"2020-02-02","previousSchool":"TK Melati"},"guardian":{"name":"Wali Bima","relationship":"mother","phone":"+6281234567890"}}`), 200)
	w.must(w.fill(code, "child", written("nickname", "Bim", "")), 200)
	w.must(w.send(code), 200)
	application := "/applications/" + w.must(w.post(w.operator, w.form(wave, "Bima"), "/take", `{"documentsSeen":["family_card"]}`), 200)["applicationId"].(string)

	closed := func(state, kind string) {
		t.Helper()
		if got := w.follow(code); got["state"] != state || got["later"] != nil {
			t.Errorf("%s: %v", state, got)
		}
		w.refused(w.fill(code, "previous_school", written("city", "Depok", "")), 409, "submission-state")
		w.refused(w.byCode(code, "PUT", "/documents/photo", photo(t, 8)), 409, "submission-state")
		w.refused(w.byCode(code, "DELETE", "/documents/photo", ""), 409, "submission-state")
		w.refused(w.byCode(code, "PUT", "/statements", `{"statements":[1]}`), 409, "application-state")
		w.refused(w.call(w.operator, "PUT", "/admission"+application+"/re-registration", `{"documentsSeen":[],"statements":[]}`, "If-Match", match(w.read(application))), 409, kind)
	}
	closed("registered", "application-state")
	w.decide(wave)
	closed("offered", "application-state")
	if got := w.follow(code); got["decidedOn"] != "2027-02-12" || got["offerUntil"] != "2027-02-20" || mustJSON(t, got["wave"].(map[string]any)["laterDocuments"]) != `["photo"]` {
		t.Errorf("the letter: %v", got)
	}

	seat := w.must(w.byCode(code, "POST", "/answer", `{"answer":"accept"}`), 200)
	later := seat["later"].(map[string]any)
	if mustJSON(t, later["missing"]) != `["previous_school.city","health.allergy"]` || len(rows(later, "statements")) != 2 || len(rows(later, "sections")) != 3 || rows(later, "statements")[0]["agreedAt"] != nil {
		t.Fatalf("after taking the seat: %v", later)
	}
	if n := w.unfinished(wave, application); n != float64(5) { // two answers, a photo and two statements
		t.Errorf("%v things are open, want 5", n)
	}
	w.refused(w.fill(code, "child", written("nickname", "Lain", "")), 404, "not-found") // what the school decided on stays
	w.refused(w.fill(code, "health", written("allergy", "Kacang", "")), 422, "validation-failed")
	w.must(w.fill(code, "health", written("allergy", "Kacang", yes)), 200)
	w.must(w.fill(code, "previous_school", written("city", "Depok", "")), 200)
	w.must(w.fill(code, "entry", written("habits", "Tidur siang", "")), 200)
	w.refused(w.byCode(code, "PUT", "/documents/family_card", photo(t, 8)), 422, "validation-failed")
	w.must(w.byCode(code, "PUT", "/documents/photo", photo(t, 8)), 200)
	w.refused(w.byCode(code, "PUT", "/statements", `{"statements":[3]}`), 422, "validation-failed")
	w.must(w.byCode(code, "PUT", "/statements", `{"statements":[1]}`), 200)
	w.clock.now = w.clock.now.Add(60e9)
	got := w.must(w.byCode(code, "PUT", "/statements", `{"statements":[1,2]}`), 200)["later"].(map[string]any)
	if first, second := rows(got, "statements")[0]["agreedAt"], rows(got, "statements")[1]["agreedAt"]; first == nil || second == nil || first == second || len(got["missing"].([]any)) != 0 {
		t.Errorf("the statements: %v", got)
	}

	seen := w.read(application)
	if agreed := rows(seen, "agreements"); len(agreed) != 2 || agreed[0]["name"] != "Wali Bima" || agreed[0]["by"].(map[string]any)["family"] != true || seen["unfinished"] != float64(1) {
		t.Errorf("the office reads %v", seen)
	}
	seen = w.must(w.call(w.operator, "PUT", "/admission"+application+"/re-registration", `{"documentsSeen":["photo"],"statements":[]}`, "If-Match", match(seen)), 200)
	if mustJSON(t, seen["seen"]) != `["family_card","photo"]` || seen["unfinished"] != float64(0) || seen["documentsSeen"] != float64(1) {
		t.Errorf("after the photo: %v", seen)
	}

	out := w.must(w.post(w.operator, wave, "/enrolments", `{"applicationIds":["`+strings.TrimPrefix(application, "/applications/")+`"]}`), 200)
	student := rows(out, "rows")[0]["studentId"].(string)
	open := w.biodata(student, "")
	for _, want := range []string{"Bim", "Depok", "TK Melati"} {
		if !strings.Contains(open, want) {
			t.Errorf("the biodata lacks %s: %s", want, open)
		}
	}
	if strings.Contains(open, "Kacang") || strings.Contains(open, "Tidur siang") || !strings.Contains(w.biodata(student, "health"), "Kacang") {
		t.Errorf("the biodata: %s", open)
	}
	if n := w.count(`SELECT count(*) FROM audit.entry WHERE unit_id=$1 AND changes::text ~ 'Kacang|Depok|Melati'`, w.unit); n != 0 {
		t.Errorf("%d audit entries hold an answer", n)
	}
	closed("enrolled", "application-state")
	w.applicantCannotWrite(code)
}

// applicantCannotWrite checks what the database itself refuses once the child is a pupil.
func (w admissionWorld) applicantCannotWrite(code string) {
	w.t.Helper()
	for _, sql := range []string{
		`DELETE FROM admission.answer`, `DELETE FROM admission.submission_document`,
		`UPDATE admission.answer SET saved_at=now()`, `UPDATE admission.submission_document SET added_at=now()`,
		`INSERT INTO admission.agreement(unit_id,application_id,statement,text_version,agreed_by,agreed_at) SELECT unit_id,id,3,decode(repeat('00',32),'hex'),'x',now() FROM admission.application`,
		`UPDATE admission.agreement SET agreed_by='x'`, `DELETE FROM admission.agreement`,
	} {
		n, err := w.asApplicant(code, sql)
		var pg *pgconn.PgError
		if err == nil && n != 0 || err != nil && (!errors.As(err, &pg) || pg.Code != "42501") {
			w.t.Errorf("%s changed %d rows (%v)", sql, n, err)
		}
	}
}

// asApplicant runs one statement with the role and the settings of a request by code.
func (w admissionWorld) asApplicant(code, sql string) (int64, error) {
	conn, err := pgx.Connect(w.t.Context(), w.db.AppURL)
	if err != nil {
		return 0, err
	}
	defer func() { _ = conn.Close(w.t.Context()) }()
	digest := sha256.Sum256([]byte(strings.ReplaceAll(code, "-", "")))
	var tag pgconn.CommandTag
	err = pgx.BeginFunc(w.t.Context(), conn, func(tx pgx.Tx) error {
		if _, err := tx.Exec(w.t.Context(), `SELECT set_config('app.applicant_code',$1,true),set_config('role','cendekia_applicant',true)`, hex.EncodeToString(digest[:])); err != nil {
			return err
		}
		var forms int
		if err := tx.QueryRow(w.t.Context(), `SELECT count(*) FROM admission.submission`).Scan(&forms); err != nil || forms != 1 {
			return fmt.Errorf("the code opens %d forms: %w", forms, err)
		}
		tag, err = tx.Exec(w.t.Context(), sql)
		return err
	})
	return tag.RowsAffected(), err
}

// The counter does what a family does online, and the office notes who agreed.
func TestOfficeReRegistersAtTheCounter(t *testing.T) {
	t.Parallel()
	w, wave := newSeatWorld(t)
	application := w.register(wave, "Dodi", "2020-03-03", `"family_card"`)
	put := func(path, body string) *httptest.ResponseRecorder {
		return w.call(w.operator, "PUT", "/admission"+application+path, body, "If-Match", match(w.read(application)))
	}
	w.must(put("/answers/child", written("nickname", "Dod", "")), 200)
	if n := w.unfinished(wave, application); n != nil {
		t.Errorf("before the seat: %v", n)
	}
	w.decide(wave)
	w.refused(put("/answers/previous_school", written("city", "Bogor", "")), 404, "not-found")
	w.must(w.post(w.operator, application, "/accept", ""), 200)
	if got := w.read(application + "/answers"); mustJSON(t, got["missing"]) != `["previous_school.city","health.allergy"]` {
		t.Errorf("after the seat: %v", got["missing"])
	}
	w.must(put("/answers/previous_school", written("city", "Bogor", "")), 200)
	w.must(put("/answers/health", written("allergy", "Tidak ada", yes)), 200)

	w.refused(put("/re-registration", `{"documentsSeen":[],"statements":[1]}`), 422, "validation-failed")
	w.refused(put("/re-registration", `{"documentsSeen":[],"statements":[3],"agreedBy":"Wali Dodi"}`), 422, "validation-failed")
	w.refused(put("/re-registration", `{"documentsSeen":["family_card"],"statements":[]}`), 422, "validation-failed")
	w.refused(w.call(w.operator, "PUT", "/admission"+application+"/re-registration", `{"documentsSeen":[],"statements":[]}`, "If-Match", `"1"`), 412, "version-conflict")
	if rec := w.call(w.head, "PUT", "/admission"+application+"/re-registration", `{"documentsSeen":[],"statements":[]}`, "If-Match", `"9"`); rec.Code != 403 {
		t.Errorf("the head did the work of the office: %d", rec.Code)
	}
	w.must(put("/re-registration", `{"documentsSeen":["photo"],"statements":[1,2],"agreedBy":" Ayah  Dodi "}`), 200)
	got := w.must(put("/re-registration", `{"documentsSeen":[],"statements":[]}`), 200) // the photo went back, the agreements stay
	agreed := rows(got, "agreements")
	if len(agreed) != 2 || agreed[1]["name"] != "Ayah Dodi" || agreed[1]["by"].(map[string]any)["you"] != true || mustJSON(t, got["seen"]) != `["family_card"]` || got["unfinished"] != float64(1) {
		t.Errorf("after the counter: %v", got)
	}
	// A child who is not complete still becomes a pupil: the office decides.
	out := w.must(w.post(w.operator, wave, "/enrolments", `{"applicationIds":["`+strings.TrimPrefix(application, "/applications/")+`"]}`), 200)
	if student := rows(out, "rows")[0]["studentId"].(string); !strings.Contains(w.biodata(student, ""), "Bogor") {
		t.Error("the biodata lacks what the counter wrote")
	}
}

// AC-011: a draft goes 30 days after its wave closed, a sent form and an agreement after 180.
func TestDraftsLapseBeforeSentForms(t *testing.T) {
	t.Parallel()
	w, wave := newSeatWorld(t)
	draft, sent := w.start(wave, "Bima", "2020-02-02"), w.start(wave, "Cici", "2020-02-02")
	w.must(w.fill(draft, "child", written("nickname", "Bim", "")), 200)
	w.must(w.fill(sent, "child", written("nickname", "Ci", "")), 200)
	w.must(w.send(sent), 200)
	w.must(w.byCode(draft, "PUT", "/documents/family_card", photo(t, 8)), 200)
	w.must(w.byCode(sent, "PUT", "/documents/family_card", photo(t, 8)), 200)
	application := w.register(wave, "Dodi", "2020-03-03", `"family_card"`)
	w.must(w.call(w.operator, "PUT", "/admission"+application+"/answers/child", written("nickname", "Dod", ""), "If-Match", match(w.read(application))), 200)
	w.decide(wave)
	w.must(w.post(w.operator, application, "/accept", ""), 200)
	w.must(w.call(w.operator, "PUT", "/admission"+application+"/re-registration", `{"documentsSeen":[],"statements":[1],"agreedBy":"Wali Dodi"}`, "If-Match", match(w.read(application))), 200)
	w.must(w.post(w.head, wave, "/close", ""), 200)

	left := func(days, forms, answers, agreements, files int) {
		t.Helper()
		w.exec(`UPDATE admission.intake SET closed_at=now()-make_interval(days=>$2) WHERE unit_id=$1`, w.unit, days)
		if err := admission.EraseApplications(t.Context(), w.db.ReconcileURL, w.files); err != nil {
			t.Fatal(err)
		}
		got := fmt.Sprint(w.count(`SELECT count(*) FROM admission.submission WHERE unit_id=$1 AND child_name IS NOT NULL`, w.unit), w.count(`SELECT count(*) FROM admission.answer WHERE unit_id=$1`, w.unit),
			w.count(`SELECT count(*) FROM admission.agreement WHERE unit_id=$1`, w.unit), w.files.count())
		if want := fmt.Sprint(forms, answers, agreements, files); got != want {
			t.Errorf("after %d days: forms, answers, agreements and files %s, want %s", days, got, want)
		}
	}
	left(29, 2, 3, 1, 2)
	left(31, 1, 2, 1, 1)
	w.refused(w.byCode(draft, "GET", "", ""), 404, "own-application-not-found")
	w.follow(sent)
	left(181, 0, 0, 0, 0)
}
