//go:build integration

package integration

import (
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/cendekia-app/platform/apps/backend/modules/admission"
)

// askingForm asks a nickname and special needs now, the city of the old school later, and which programme the child wants.
const askingForm = `"form":{"asks":[{"part":"child","field":"nickname","required":true},{"part":"health","field":"needs","required":true},` +
	`{"part":"previous_school","field":"city","later":true,"required":true}],"questions":[{"kind":"choice","label":"Pilihan program","choices":["Tahfizh","Reguler"],"required":true}],"ownPapers":["Surat RT"]}`

func (w admissionWorld) asking(more string) string {
	return strings.TrimSuffix(w.plan(w.first, 3, "registered", "2027-02-01", "2027-02-28", `"family_card","own_a"`), "}") + "," + more + "}"
}

func newFormWorld(t *testing.T) (admissionWorld, string) {
	t.Helper()
	w := newAdmissionWorld(t)
	w.on()
	w.exec(`INSERT INTO flag.feature_flags(key,unit_id,enabled) VALUES ('admission.online',$1,true)`, w.unit)
	wave := w.open(w.asking(askingForm + `,"track":"Prestasi","information":"Uang pangkal Rp 1.500.000"`))
	w.must(w.call(w.operator, "PUT", "/admission/portal", `{"address":"`+pageAddress+`","published":true}`), 200)
	return w, wave
}

func (w admissionWorld) fill(code, part, body string) *httptest.ResponseRecorder {
	w.t.Helper()
	return w.anyone("PUT", "/own-application/answers/"+part, body, "X-Application-Code", code)
}

func written(key, value, agreed string) string {
	return fmt.Sprintf(`{"answers":[{"key":"%s","value":"%s"}]%s}`, key, value, agreed)
}

const yes = `,"agreed":true`

// part finds one section of a form.
func part(t *testing.T, form map[string]any, key string) map[string]any {
	t.Helper()
	for _, x := range form["sections"].([]any) {
		if s := x.(map[string]any); s["key"] == key {
			return s
		}
	}
	t.Fatalf("no part %s in %v", key, form["sections"])
	return nil
}

// AC-003: the form of every kind of school opens, and nobody changes it afterwards. AC-002: tracks have their own seats and papers.
func TestWavesAskWhatTheSchoolPicked(t *testing.T) {
	t.Parallel()
	w := newAdmissionWorld(t)
	w.on()
	catalogue := w.read("/form-catalogue")
	presets := rows(catalogue, "presets")
	if len(presets) != 10 {
		t.Fatalf("%d presets", len(presets))
	}
	for _, p := range presets {
		body := mustJSON(t, map[string]any{
			"name": "Gelombang 1", "track": p["key"], "schoolYearId": w.year, "gradeLevelId": w.first, "opensOn": "2027-02-01", "endsOn": "2027-02-28", "seats": 2, "order": "registered",
			"documents": p["documents"], "laterDocuments": p["laterDocuments"], "form": p["form"],
		})
		if p["key"] == "vocational" { // the school names its own programmes
			w.refused(w.call(w.operator, "POST", "/admission/intakes", body), 422, "validation-failed")
			body = strings.ReplaceAll(body, `"kind":"choice"`, `"choices":["TKJ","Akuntansi"],"kind":"choice"`)
		}
		wave := w.open(body)
		got := w.read(wave)
		if got["track"] != p["key"] || !slices.Equal(sorted(got["laterDocuments"]), sorted(p["laterDocuments"])) || mustJSON(t, got["form"].(map[string]any)["asks"]) != mustJSON(t, p["form"].(map[string]any)["asks"]) {
			t.Errorf("%s: the wave reads %v", p["key"], got)
		}
		w.refused(w.call(w.operator, "PATCH", "/admission"+wave, body, "If-Match", match(got)), 409, "intake-state")
	}
	for name, form := range map[string]string{
		"unknown question": `"form":{"asks":[{"part":"child","field":"salary"}],"questions":[],"ownPapers":[]}`,
		"unnamed paper":    `"form":{"asks":[],"questions":[],"ownPapers":[]}`,
		"paper twice":      askingForm + `,"laterDocuments":["family_card"]`,
	} {
		t.Run(name, func(*testing.T) {
			w.refused(w.call(w.operator, "POST", "/admission/intakes", w.asking(form)), 422, "validation-failed")
		})
	}
}

// sorted reads a list of papers. The API leaves an empty list out.
func sorted(list any) []string {
	papers, _ := list.([]any)
	out := make([]string, 0, len(papers))
	for _, x := range papers {
		out = append(out, x.(string))
	}
	slices.Sort(out)
	return out
}

// AC-005 and AC-013: a family saves step by step, comes back with its code and sends once nothing is missing.
func TestFamilyFillsTheFormStepByStep(t *testing.T) {
	t.Parallel()
	w, wave := newFormWorld(t)
	page := rows(w.must(w.anyone("GET", "/pages/"+pageAddress, ""), 200), "waves")[0]
	if page["track"] != "Prestasi" || page["information"] != "Uang pangkal Rp 1.500.000" || mustJSON(t, page["ownPapers"]) != `["Surat RT"]` {
		t.Errorf("the page shows %v", page)
	}
	code, other := w.start(wave, "Bima", "2020-02-02"), w.start(wave, "Cici", "2020-02-02")

	got := w.follow(code)
	if got["state"] != "draft" || mustJSON(t, got["missing"]) != `["child.nickname","health.needs","own.q1"]` || len(got["sections"].([]any)) != 3 {
		t.Fatalf("a new form: %v", got)
	}
	if n := len(rows(w.read(wave+"/submissions"), "items")); n != 0 {
		t.Errorf("the office sees %d drafts", n)
	}
	w.must(w.fill(code, "child", written("nickname", "Bim", "")), 200)
	rec := w.send(code)
	w.refused(rec, 422, "answers-missing")
	if !strings.Contains(rec.Body.String(), "health.needs") || strings.Contains(rec.Body.String(), "child.nickname") {
		t.Errorf("the missing answers: %s", rec.Body)
	}

	w.refused(w.fill(code, "health", written("needs", "Disleksia", "")), 422, "validation-failed")
	w.refused(w.fill(code, "own", written("q1", "Tahfizh", "")), 422, "validation-failed") // the key is c1
	w.refused(w.fill(code, "previous_school", written("city", "Depok", "")), 404, "not-found")
	w.refused(w.fill(code, "identity", written("nik", "3201010101010001", "")), 404, "not-found")
	w.must(w.fill(code, "health", written("needs", "Disleksia", yes)), 200)
	w.must(w.fill(code, "own", written("q1", "c1", "")), 200)

	if got := w.follow(other); strings.Contains(mustJSON(t, got), "Disleksia") || len(got["missing"].([]any)) != 3 {
		t.Errorf("another code reads %v", got)
	}
	got = w.must(w.send(code), 200)
	if got["state"] != "waiting" || len(got["missing"].([]any)) != 0 || part(t, got, "health")["agreed"] != true {
		t.Errorf("after sending: %v", got)
	}
	w.refused(w.send(code), 409, "submission-state")
	w.refused(w.fill(code, "own", `{"answers":[]}`), 422, "answers-missing") // what the office has stays complete
	w.must(w.fill(code, "own", written("q1", "c2", "")), 200)

	var plain int
	if err := w.db.Owner.QueryRow(t.Context(), `SELECT count(*) FROM admission.answer WHERE position('Disleksia'::bytea IN ciphertext)>0`).Scan(&plain); err != nil || plain != 0 {
		t.Errorf("%d answers stand open in the table (%v)", plain, err)
	}
	if log := w.logs.String(); strings.Contains(log, "Disleksia") || strings.Contains(log, code) {
		t.Error("the log holds an answer or a code")
	}
	w.must(w.post(w.head, wave, "/close", ""), 200)
	w.refused(w.send(other), 409, "online-closed")
}

// AC-005, AC-011 and AC-013: the office reads what was written, health only on purpose, and erasing leaves none of it.
func TestOfficeReadsAndWritesAnswers(t *testing.T) {
	t.Parallel()
	w, wave := newFormWorld(t)
	code := w.start(wave, "Bima", "2020-02-02")
	w.must(w.fill(code, "child", written("nickname", "Bim", "")), 200)
	w.must(w.fill(code, "health", written("needs", "Disleksia", yes)), 200)
	w.must(w.fill(code, "own", written("q1", "c1", "")), 200)
	w.must(w.send(code), 200)

	form := w.form(wave, "Bima")
	sent := w.read(form + "/answers")
	if strings.Contains(mustJSON(t, sent), "Disleksia") || part(t, sent, "health")["hidden"] != true || !strings.Contains(mustJSON(t, part(t, sent, "child")), "Bim") {
		t.Errorf("without asking for it: %v", sent)
	}
	if got := w.read(form + "/answers?sensitive=true"); !strings.Contains(mustJSON(t, part(t, got, "health")), "Disleksia") {
		t.Errorf("health on purpose: %v", got)
	}
	if n := w.count(`SELECT count(*) FROM audit.read_entry WHERE unit_id=$1 AND operation='getSubmissionAnswersSensitive'`, w.unit); n != 1 {
		t.Errorf("%d reads of health audited", n)
	}
	if rec := w.call(w.subjects["treasurer"], "GET", "/admission"+form+"/answers", ""); rec.Code != 403 {
		t.Errorf("a treasurer read a form: %d", rec.Code)
	}

	online := "/applications/" + w.must(w.post(w.operator, form, "/take", `{"documentsSeen":["family_card","own_a"]}`), 200)["applicationId"].(string)
	if got := w.read(online + "/answers"); !strings.Contains(mustJSON(t, part(t, got, "child")), "Bim") || len(got["missing"].([]any)) != 0 {
		t.Errorf("the application lost the answers: %v", got)
	}
	w.refused(w.fill(code, "child", written("nickname", "Lain", "")), 409, "submission-state")

	counter := w.register(wave, "Dodi", "2020-03-03", `"family_card"`)
	write := func(who, path, key, body string) *httptest.ResponseRecorder {
		return w.call(who, "PUT", "/admission"+path+"/answers/"+key, body, "If-Match", match(w.read(path)))
	}
	if got := w.read(counter + "/answers"); len(got["missing"].([]any)) != 3 {
		t.Errorf("a new application at the counter: %v", got)
	}
	got := w.must(write(w.operator, counter, "child", written("nickname", "Dod", "")), 200)
	if got["version"] != w.read(counter)["version"] || len(got["missing"].([]any)) != 2 {
		t.Errorf("after the first part: %v", got)
	}
	w.refused(w.call(w.operator, "PUT", "/admission"+counter+"/answers/child", written("nickname", "X", ""), "If-Match", `"1"`), 412, "version-conflict")
	w.refused(write(w.operator, counter, "health", written("needs", "Alergi", "")), 422, "validation-failed")
	w.must(write(w.operator, counter, "health", written("needs", "Alergi", yes)), 200)
	// What is asked at re-registration stays closed until the family took a seat (0059/FR-012).
	w.refused(write(w.operator, counter, "previous_school", written("city", "Depok", "")), 404, "not-found")
	if rec := write(w.head, counter, "child", written("nickname", "X", "")); rec.Code != 403 {
		t.Errorf("the head wrote a form: %d", rec.Code)
	}
	if n := w.count(`SELECT count(*) FROM audit.entry WHERE unit_id=$1 AND (changes::text LIKE '%Alergi%' OR changes::text LIKE '%Disleksia%')`, w.unit); n != 0 {
		t.Errorf("%d audit entries hold an answer", n)
	}

	w.must(w.post(w.head, wave, "/close", ""), 200)
	w.exec(`UPDATE admission.intake SET closed_at=now()-interval '181 days' WHERE unit_id=$1`, w.unit)
	if n := w.count(`SELECT count(*) FROM admission.answer WHERE unit_id=$1`, w.unit); n != 5 {
		t.Fatalf("%d answers before erasing", n)
	}
	if err := admission.EraseApplications(t.Context(), w.db.ReconcileURL, w.files); err != nil {
		t.Fatal(err)
	}
	if n := w.count(`SELECT count(*) FROM admission.answer WHERE unit_id=$1`, w.unit); n != 0 {
		t.Errorf("%d answers after erasing", n)
	}
}

func mustJSON(t *testing.T, x any) string {
	t.Helper()
	out, err := json.Marshal(x)
	if err != nil {
		t.Fatal(err)
	}
	return string(out)
}
