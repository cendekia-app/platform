//go:build integration

package integration

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"image/png"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/admission"
)

// keptFiles is private storage in memory.
type keptFiles struct {
	mu   sync.Mutex
	kept map[string][]byte
}

func (f *keptFiles) Stage(_ context.Context, _ pgx.Tx, key string, data []byte) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.kept[key] = data
	return nil
}

func (f *keptFiles) Delete(_ context.Context, key string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	delete(f.kept, key)
	return nil
}

func (*keptFiles) DownloadURL(_ context.Context, key string) (string, error) {
	return "https://files.example.test/" + key, nil
}

func (f *keptFiles) count() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.kept)
}

const pageAddress = "sd-contoh"

// online switches the public page on for a wave that asks for a family card and has seats for a number of children.
func newOnlineWorld(t *testing.T, seats int) (admissionWorld, string) {
	t.Helper()
	w := newAdmissionWorld(t)
	w.on()
	w.exec(`INSERT INTO flag.feature_flags(key,unit_id,enabled) VALUES ('admission.online',$1,true)`, w.unit)
	wave := w.open(w.plan(w.first, seats, "registered", "2027-02-01", "2027-02-28", `"family_card"`))
	w.must(w.call(w.operator, "PUT", "/admission/portal", `{"address":"`+pageAddress+`","published":true}`), 200)
	return w, wave
}

// anyone sends a request without an account or a unit.
func (w admissionWorld) anyone(method, path, body string, headers ...string) *httptest.ResponseRecorder {
	w.t.Helper()
	w.last.Store("anyone: " + method + " " + path)
	req := httptest.NewRequestWithContext(w.t.Context(), method, "/api/v1/admission"+path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	for i := 0; i+1 < len(headers); i += 2 {
		req.Header.Set(headers[i], headers[i+1])
	}
	rec := httptest.NewRecorder()
	w.router.ServeHTTP(rec, req)
	return rec
}

func own(name, born string) string {
	return fmt.Sprintf(`"child":{"name":"%s","gender":"female","birthDate":"%s"},"guardian":{"name":"Wali %s","relationship":"mother","phone":"+6281234567890"}`, name, born, name)
}

func ownForm(wave, name, born string) string {
	return `{"intakeId":"` + strings.TrimPrefix(wave, "/intakes/") + `",` + own(name, born) + `,"consent":true}`
}

// start saves the first step of a form and returns its code.
func (w admissionWorld) start(wave, name, born string) string {
	w.t.Helper()
	out := w.must(w.anyone("POST", "/pages/"+pageAddress+"/submissions", ownForm(wave, name, born), "Idempotency-Key", value.NewID().String()), 201)
	return out["code"].(string)
}

// apply sends a whole form and returns its code.
func (w admissionWorld) apply(wave, name, born string) string {
	w.t.Helper()
	code := w.start(wave, name, born)
	w.must(w.send(code), 200)
	return code
}

func (w admissionWorld) send(code string) *httptest.ResponseRecorder {
	w.t.Helper()
	return w.anyone("POST", "/own-application/send", "", "X-Application-Code", code)
}

func (w admissionWorld) follow(code string) map[string]any {
	w.t.Helper()
	return w.must(w.anyone("GET", "/own-application", "", "X-Application-Code", code), 200)
}

func (w admissionWorld) form(wave, name string) string {
	w.t.Helper()
	for _, x := range w.read(wave + "/submissions")["items"].([]any) {
		if row := x.(map[string]any); row["name"] == name {
			return "/submissions/" + row["id"].(string)
		}
	}
	w.t.Fatalf("no form of %s", name)
	return ""
}

func photo(t *testing.T, size int) string {
	t.Helper()
	var out bytes.Buffer
	if err := png.Encode(&out, image.NewGray(image.Rect(0, 0, size, size))); err != nil {
		t.Fatal(err)
	}
	return photoBody(out.Bytes())
}

func photoBody(data []byte) string {
	return `{"data":"` + base64.StdEncoding.EncodeToString(data) + `"}`
}

// AC-001: until the flag is on, no page opens and the office sees no part of it.
func TestOnlinePageIsOffByDefault(t *testing.T) {
	t.Parallel()
	w := newAdmissionWorld(t)
	w.on()
	w.exec(`INSERT INTO admission.portal(unit_id,address,unit_name,published) VALUES ($1,$2,'Sekolah',true)`, w.unit, pageAddress)
	w.refused(w.call(w.operator, "GET", "/admission/portal", ""), 403, "admission-off")
	w.refused(w.anyone("GET", "/pages/"+pageAddress, ""), 404, "page-not-found")
}

// AC-001: nobody can tell an unknown page from one that is closed or switched off.
func TestOnlinePageOpensOnlyWhenPublished(t *testing.T) {
	t.Parallel()
	w := newAdmissionWorld(t)
	w.on()
	w.exec(`INSERT INTO flag.feature_flags(key,unit_id,enabled) VALUES ('admission.online',$1,true)`, w.unit)
	wave := w.open(w.plan(w.first, 2, "registered", "2027-02-01", "2027-02-28", ""))

	missing := w.anyone("GET", "/pages/tidak-ada", "")
	w.refused(missing, 404, "page-not-found")
	w.must(w.call(w.operator, "PUT", "/admission/portal", `{"address":"`+pageAddress+`","published":false}`), 200)
	closed := w.anyone("GET", "/pages/"+pageAddress, "")
	w.refused(closed, 404, "page-not-found")
	w.refused(w.call(w.operator, "PUT", "/admission/portal", `{"address":"-a","published":true}`), 422, "validation-failed")
	if rec := w.call(w.subjects["treasurer"], "PUT", "/admission/portal", `{"address":"lain","published":true}`); rec.Code != 403 {
		t.Errorf("a treasurer opened the page: %d", rec.Code)
	}

	other := value.NewID()
	seedOrgUnits(t, w.db.Owner, value.NewID(), other)
	w.exec(`INSERT INTO admission.portal(unit_id,address,unit_name,published) VALUES ($1,'sekolah-lain','Sekolah Lain',true)`, other)
	w.refused(w.call(w.operator, "PUT", "/admission/portal", `{"address":"sekolah-lain","published":true}`), 409, "address-taken")
	w.refused(w.anyone("GET", "/pages/sekolah-lain", ""), 404, "page-not-found") // its unit has no flag

	w.must(w.call(w.operator, "PUT", "/admission/portal", `{"address":"`+pageAddress+`","published":true}`), 200)
	page := w.must(w.anyone("GET", "/pages/"+pageAddress, ""), 200)
	waves := page["waves"].([]any)
	if len(waves) != 1 || page["schoolName"] == "" || waves[0].(map[string]any)["id"] != strings.TrimPrefix(wave, "/intakes/") {
		t.Errorf("the page shows %v", page)
	}
	w.must(w.post(w.head, wave, "/close", ""), 200)
	if page := w.must(w.anyone("GET", "/pages/"+pageAddress, ""), 200); len(page["waves"].([]any)) != 0 {
		t.Errorf("a closed wave is still on the page: %v", page)
	}
}

// AC-002 and AC-003: a code opens its own form, and no answer tells who applied.
func TestOnlineFormReturnsACode(t *testing.T) {
	t.Parallel()
	w, wave := newOnlineWorld(t, 2)
	w.register(wave, "Sari Dewi", "2020-01-01", `"family_card"`)
	path := "/pages/" + pageAddress + "/submissions"

	known := w.anyone("POST", path, ownForm(wave, "Sari Dewi", "2020-01-01"), "Idempotency-Key", "one")
	fresh := w.anyone("POST", path, ownForm(wave, "Bima", "2020-02-02"), "Idempotency-Key", "two")
	if known.Code != 201 || fresh.Code != 201 || known.Body.Len() != fresh.Body.Len() {
		t.Fatalf("a known child gets %d %s, another %d %s", known.Code, known.Body, fresh.Code, fresh.Body)
	}
	first := w.must(fresh, 201)["code"].(string)
	second := w.must(w.anyone("POST", path, ownForm(wave, "Bima", "2020-02-02"), "Idempotency-Key", "two"), 201)["code"].(string)
	if n := w.count(`SELECT count(*) FROM admission.submission WHERE unit_id=$1`, w.unit); n != 2 || first == second {
		t.Errorf("a retry made %d forms", n)
	}
	w.refused(w.anyone("GET", "/own-application", "", "X-Application-Code", first), 404, "own-application-not-found")
	got := w.follow(strings.ToLower(second))
	if got["state"] != "draft" || got["child"].(map[string]any)["name"] != "Bima" || got["guardian"].(map[string]any)["phone"] != "+6281234567890" {
		t.Errorf("the family sees %v", got)
	}
	w.refused(w.anyone("GET", "/own-application", "", "X-Application-Code", "0000-0000-0000-0000"), 404, "own-application-not-found")
	w.refused(w.anyone("GET", "/own-application", "", "X-Application-Code", "abc"), 404, "own-application-not-found")

	w.refused(w.anyone("POST", path, strings.Replace(ownForm(wave, "Cici", "2020-02-02"), `"consent":true`, `"consent":false`, 1), "Idempotency-Key", "3"), 422, "validation-failed")
	w.refused(w.anyone("POST", path, ownForm("/intakes/"+value.NewID().String(), "Cici", "2020-02-02"), "Idempotency-Key", "4"), 409, "online-closed")
	w.exec(`INSERT INTO admission.submission(id,unit_id,intake_id,consent_at,sent_at,erased_at) SELECT gen_random_uuid(),$1,$2,now(),now(),now() FROM generate_series(1,198)`, w.unit, strings.TrimPrefix(wave, "/intakes/"))
	w.refused(w.anyone("POST", path, ownForm(wave, "Cici", "2020-02-02"), "Idempotency-Key", "5"), 409, "online-closed")
	// The last draft may have reached the school even if its code never reached the family.
	retry := w.anyone("POST", path, ownForm(wave, "Bima", "2020-02-02"), "Idempotency-Key", "two")
	if retry.Code != 201 {
		t.Fatalf("retry at capacity got %d, want a replacement code", retry.Code)
	}
	if n := w.count(`SELECT count(*) FROM admission.submission WHERE unit_id=$1`, w.unit); n != 200 {
		t.Fatalf("retry at capacity left %d forms", n)
	}

	log := w.logs.String()
	for _, private := range []string{second, "Bima", "81234567890"} {
		if strings.Contains(log, private) {
			t.Errorf("the log holds %q", private)
		}
	}
}

// AC-002. A form sent again after the office decided gets a refusal it can read, not a fault.
func TestOnlineFormSentAgainAfterTheDecision(t *testing.T) {
	t.Parallel()
	w, wave := newOnlineWorld(t, 1)
	send := func() *httptest.ResponseRecorder {
		return w.anyone("POST", "/pages/"+pageAddress+"/submissions", ownForm(wave, "Bima", "2020-02-02"), "Idempotency-Key", "once")
	}
	w.must(w.send(w.must(send(), 201)["code"].(string)), 200)
	w.must(w.post(w.operator, w.form(wave, "Bima"), "/refuse", `{"reason":"Kelas penuh"}`), 200)
	w.refused(send(), 409, "submission-state")
}

// BR-003. Two different families compete for the last place in the queue.
func TestOnlineLastDraft(t *testing.T) {
	t.Parallel()
	w, wave := newOnlineWorld(t, 2)
	w.exec(`INSERT INTO admission.submission(id,unit_id,intake_id,consent_at,sent_at,erased_at)
 SELECT gen_random_uuid(),$1,$2,now(),now(),now() FROM generate_series(1,199)`, w.unit, strings.TrimPrefix(wave, "/intakes/"))
	start := make(chan struct{})
	var wait sync.WaitGroup
	var codes [2]int
	for i, name := range []string{"Rani", "Dita"} {
		wait.Go(func() {
			<-start
			codes[i] = w.anyone("POST", "/pages/"+pageAddress+"/submissions", ownForm(wave, name, "2020-02-02"), "Idempotency-Key", fmt.Sprint(i)).Code
		})
	}
	close(start)
	wait.Wait()
	slices.Sort(codes[:])
	if codes != [2]int{201, 409} {
		t.Fatalf("last place got %v", codes)
	}
}

// AC-003, NFR-001: the role of a public request reads one form and nothing beside it.
func TestApplicantRoleSeesOneForm(t *testing.T) {
	t.Parallel()
	w, wave := newOnlineWorld(t, 2)
	w.apply(wave, "Bima", "2020-02-02")
	w.apply(wave, "Cici", "2020-02-02")
	w.register(wave, "Dodi", "2020-03-03", "")
	w.exec(`INSERT INTO admission.answer(unit_id,submission_id,part,ciphertext,key_version,saved_at) SELECT unit_id,id,'child','x',1,now() FROM admission.submission WHERE unit_id=$1`, w.unit)
	pool, err := pgxpool.New(t.Context(), w.db.AppURL)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	as := func(page, code string, fn func(pgx.Tx) error) error {
		return pgx.BeginFunc(t.Context(), pool, func(tx pgx.Tx) error {
			if _, err := tx.Exec(t.Context(), `SELECT set_config('app.applicant_page',$1,true),set_config('app.applicant_code',$2,true),set_config('role','cendekia_applicant',true)`, page, code); err != nil {
				return err
			}
			return fn(tx)
		})
	}
	var code string
	if err := w.db.Owner.QueryRow(t.Context(), `SELECT encode(code_digest,'hex') FROM admission.submission WHERE child_name='Bima'`).Scan(&code); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		page, code, table string
		want              int
	}{
		{"", "", "submission", 0}, {pageAddress, "", "submission", 0}, {"", code, "submission", 1},
		{"", "", "portal", 0}, {pageAddress, "", "portal", 1}, {"", code, "portal", 1},
		{"", "", "intake", 0}, {pageAddress, "", "intake", 1}, {"", code, "intake", 1},
		{pageAddress, code, "application", 0}, {"", code, "submission_document", 0},
		{"", "", "answer", 0}, {pageAddress, "", "answer", 0}, {"", code, "answer", 1},
	} {
		var n int
		err := as(c.page, c.code, func(tx pgx.Tx) error {
			return tx.QueryRow(t.Context(), "SELECT count(id_) FROM (SELECT unit_id AS id_ FROM admission."+c.table+") x").Scan(&n)
		})
		if err != nil || n != c.want {
			t.Errorf("page %q, code %t, %s: %d rows (%v), want %d", c.page, c.code != "", c.table, n, err, c.want)
		}
	}
	for _, sql := range []string{
		"SELECT child_name FROM admission.application", "SELECT * FROM admission.application_event", "SELECT made_by FROM admission.intake",
		"UPDATE admission.application SET status='accepted'", "UPDATE admission.submission SET application_id=gen_random_uuid()", "DELETE FROM admission.submission",
		"SELECT * FROM people.student", "SELECT * FROM people.guardian", "SELECT * FROM auth.account", "SELECT * FROM audit.entry", "UPDATE admission.submission SET state='taken'",
	} {
		err := as(pageAddress, code, func(tx pgx.Tx) error {
			_, err := tx.Exec(t.Context(), sql)
			return err
		})
		var pg *pgconn.PgError
		if !errors.As(err, &pg) || pg.Code != "42501" {
			t.Errorf("%s: %v, want permission denied", sql, err)
		}
	}
}

// AC-004: one photo per document the wave asks for, checked by its content.
func TestOnlinePhotos(t *testing.T) {
	t.Parallel()
	w, wave := newOnlineWorld(t, 2)
	code := w.apply(wave, "Bima", "2020-02-02")
	put := func(document, body string) *httptest.ResponseRecorder {
		return w.anyone("PUT", "/own-application/documents/"+document, body, "X-Application-Code", code)
	}
	for name, data := range map[string][]byte{"pdf": []byte("%PDF-1.7 x"), "page": []byte("<html></html>")} {
		t.Run(name, func(*testing.T) { w.refused(put("family_card", photoBody(data)), 422, "photo-invalid") })
	}
	w.refused(put("birth_certificate", photo(t, 8)), 422, "validation-failed")
	if rec := put("family_card", photoBody(make([]byte, 3<<20))); rec.Code != 413 && rec.Code != 422 {
		t.Errorf("a large file: %d", rec.Code)
	}
	if n := w.files.count(); n != 0 {
		t.Errorf("%d refused files were kept", n)
	}
	w.must(put("family_card", photo(t, 8)), 200)
	if got := w.must(put("family_card", photo(t, 9)), 200); !slices.Equal(got["photos"].([]any), []any{"family_card"}) || w.files.count() != 1 {
		t.Errorf("after replacing: %v, %d files", got["photos"], w.files.count())
	}
	sent := w.read(w.form(wave, "Bima"))
	if links := sent["links"].([]any); len(links) != 1 || !strings.Contains(links[0].(map[string]any)["url"].(string), "/admission.family_card/") {
		t.Errorf("the office sees %v", links)
	}
	if n := w.count(`SELECT count(*) FROM audit.read_entry WHERE unit_id=$1 AND operation='getSubmission'`, w.unit); n != 1 {
		t.Errorf("%d reads audited", n)
	}
	got := w.must(w.anyone("DELETE", "/own-application/documents/family_card", "", "X-Application-Code", code), 200)
	if len(got["photos"].([]any)) != 0 || w.files.count() != 0 {
		t.Errorf("after removing: %v, %d files", got["photos"], w.files.count())
	}
}

// AC-005 and AC-007: the office answers, and whoever applied first ranks first.
func TestOfficeAnswersOnlineForms(t *testing.T) {
	t.Parallel()
	w, wave := newOnlineWorld(t, 1)
	code := w.apply(wave, "Bima", "2020-02-02")
	w.clock.now = w.clock.now.Add(60e9)
	w.register(wave, "Di Loket", "2020-03-03", `"family_card"`)
	twin := w.apply(wave, "di loket", "2020-03-03")

	form := w.form(wave, "Bima")
	if got := w.read(form); got["possibleDouble"] != false {
		t.Errorf("a new child is called a double: %v", got)
	}
	w.must(w.post(w.operator, form, "/return", `{"reason":"Foto kartu keluarga buram"}`), 200)
	if got := w.follow(code); got["state"] != "returned" || got["reason"] != "Foto kartu keluarga buram" {
		t.Errorf("the family sees %v", got)
	}
	if got := w.must(w.anyone("PUT", "/own-application", `{`+own("Bima Sakti", "2020-02-02")+`}`, "X-Application-Code", code), 200); got["state"] != "returned" {
		t.Errorf("after the correction: %v", got)
	}
	if got := w.must(w.send(code), 200); got["state"] != "waiting" || got["reason"] != nil {
		t.Errorf("after sending again: %v", got)
	}
	taken := w.must(w.post(w.operator, form, "/take", `{"documentsSeen":["family_card"]}`), 200)
	application := w.read("/applications/" + taken["applicationId"].(string))
	if application["number"] != float64(2) || application["online"] != true || application["ready"] != true {
		t.Errorf("the application: %v", application)
	}
	w.refused(w.post(w.operator, form, "/refuse", `{"reason":"Terlambat"}`), 409, "submission-state")
	w.refused(w.anyone("PUT", "/own-application", `{`+own("Lain", "2020-02-02")+`}`, "X-Application-Code", code), 409, "submission-state")

	double := w.form(wave, "di loket")
	if got := w.read(double); got["possibleDouble"] != true {
		t.Errorf("the office is not told about the double: %v", got)
	}
	w.refused(w.post(w.operator, double, "/take", `{"documentsSeen":[]}`), 409, "application-duplicate")
	w.must(w.post(w.operator, double, "/refuse", `{"reason":"Sudah terdaftar di loket"}`), 200)
	if got := w.follow(twin); got["state"] != "refused" || got["reason"] != "Sudah terdaftar di loket" {
		t.Errorf("the refused family sees %v", got)
	}

	w.decide(wave)
	if got := w.follow(code); got["state"] != "offered" || got["offerUntil"] != "2027-02-20" {
		t.Errorf("number 2 applied first but sees %v", got)
	}
}

// AC-006: the family answers its offer once, on time.
func TestFamilyAnswersItsOffer(t *testing.T) {
	t.Parallel()
	w, wave := newOnlineWorld(t, 2)
	answer := func(code, what string) *httptest.ResponseRecorder {
		return w.anyone("POST", "/own-application/answer", `{"answer":"`+what+`"}`, "X-Application-Code", code)
	}
	codes := map[string]string{}
	for n, name := range []string{"Bima", "Cici", "Dodi", "Eka"} {
		codes[name] = w.apply(wave, name, fmt.Sprintf("2020-02-0%d", n+1))
	}
	w.refused(answer(codes["Bima"], "accept"), 409, "submission-state")
	for _, name := range []string{"Bima", "Cici", "Dodi"} {
		w.must(w.post(w.operator, w.form(wave, name), "/take", `{"documentsSeen":["family_card"]}`), 200)
	}
	if got := w.must(answer(codes["Eka"], "withdraw"), 200); got["state"] != "withdrawn" {
		t.Errorf("Eka: %v", got["state"])
	}
	w.refused(answer(codes["Dodi"], "accept"), 409, "application-state")
	w.decide(wave)
	if got := w.must(answer(codes["Bima"], "accept"), 200); got["state"] != "accepted" {
		t.Errorf("Bima: %v", got["state"])
	}
	w.refused(answer(codes["Bima"], "accept"), 409, "application-state")
	taken := w.read(w.form(wave, "Bima"))
	history := w.read("/applications/" + taken["applicationId"].(string))["history"].([]any)
	if by := history[len(history)-1].(map[string]any)["by"].(map[string]any); by["family"] != true || by["name"] != nil {
		t.Errorf("the change is written to %v", by)
	}
	if n := w.count(`SELECT count(*) FROM audit.entry WHERE unit_id=$1 AND actor_kind='system' AND actor_subject='system:applicant'`, w.unit); n != 1 {
		t.Errorf("%d audit entries of a family", n)
	}
	if got := w.follow(codes["Dodi"]); got["state"] != "reserve" || got["reservePlace"] != float64(1) {
		t.Errorf("Dodi: %v", got)
	}
	w.exec(`UPDATE admission.application SET offer_until='2027-02-11' WHERE unit_id=$1 AND number=2`, w.unit)
	w.refused(answer(codes["Cici"], "accept"), 409, "offer-expired")
	if got := w.follow(codes["Cici"]); got["state"] != "expired" {
		t.Errorf("Cici: %v", got["state"])
	}
}

// AC-008: a new code ends the old one, and erasing leaves nothing of a closed wave.
func TestOnlineCodeAndErasure(t *testing.T) {
	t.Parallel()
	w, wave := newOnlineWorld(t, 2)
	code := w.apply(wave, "Bima", "2020-02-02")
	w.must(w.anyone("PUT", "/own-application/documents/family_card", photo(t, 8), "X-Application-Code", code), 200)
	form := w.form(wave, "Bima")
	fresh := w.must(w.post(w.operator, form, "/code", ""), 200)["code"].(string)
	w.refused(w.anyone("GET", "/own-application", "", "X-Application-Code", code), 404, "own-application-not-found")
	w.follow(fresh)

	w.must(w.post(w.head, wave, "/close", ""), 200)
	erase := func(days int) {
		t.Helper()
		w.exec(`UPDATE admission.intake SET closed_at=now()-make_interval(days=>$2) WHERE unit_id=$1`, w.unit, days)
		if err := admission.EraseApplications(t.Context(), w.db.ReconcileURL, w.files); err != nil {
			t.Fatal(err)
		}
	}
	erase(179)
	w.follow(fresh)
	erase(181)
	w.refused(w.anyone("GET", "/own-application", "", "X-Application-Code", fresh), 404, "own-application-not-found")
	if got := w.read(form); got["erased"] != true || got["name"] != "" || got["child"] != nil || w.files.count() != 0 {
		t.Errorf("after the retention period: %v, %d files", got, w.files.count())
	}
	var row []byte
	if err := w.db.Owner.QueryRow(t.Context(), `SELECT row_to_json(s) FROM admission.submission s WHERE unit_id=$1`, w.unit).Scan(&row); err != nil || !json.Valid(row) || bytes.Contains(row, []byte("Bima")) {
		t.Errorf("the row keeps %s (%v)", row, err)
	}
}

// AC-009: one address cannot send forms without end.
func TestOnlineFormsAreLimited(t *testing.T) {
	t.Parallel()
	w, wave := newOnlineWorld(t, 2)
	for n := range 10 {
		w.apply(wave, fmt.Sprintf("Anak %d", n), "2020-02-02")
	}
	rec := w.anyone("POST", "/pages/"+pageAddress+"/submissions", ownForm(wave, "Anak lain", "2020-02-02"), "Idempotency-Key", "x")
	w.refused(rec, 429, "rate-limited")
	if rec.Header().Get("Retry-After") != "600" {
		t.Errorf("Retry-After %q", rec.Header().Get("Retry-After"))
	}
}

// The family has written its withdrawal but has not committed it yet. An office read can still see version one.
func TestTakeInWaitsForFamilyWithdrawal(t *testing.T) {
	t.Parallel()
	w, wave := newOnlineWorld(t, 1)
	code := w.apply(wave, "Bima", "2020-02-02")
	form := w.form(wave, "Bima")
	version := match(w.read(form))
	ctx := t.Context()
	family, err := w.db.Owner.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = family.Rollback(ctx) }()
	if _, err := family.Exec(ctx, `UPDATE admission.submission SET state='withdrawn', version=version+1
 WHERE unit_id=$1 AND id=$2`, w.unit, strings.TrimPrefix(form, "/submissions/")); err != nil {
		t.Fatal(err)
	}
	result := make(chan *httptest.ResponseRecorder, 1)
	go func() {
		result <- w.call(w.operator, "POST", "/admission"+form+"/take", `{"documentsSeen":["family_card"]}`, "If-Match", version)
	}()
	waitForLock(t, w.db.Owner)
	if err := family.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	got := <-result
	if got.Code != 412 {
		t.Errorf("stale take returned %d", got.Code)
	}
	if w.follow(code)["state"] != "withdrawn" || w.count("SELECT count(*) FROM admission.application WHERE unit_id=$1", w.unit) != 0 {
		t.Error("a successful withdrawal must leave no application")
	}
}

// An operator replaces a lost code while the request made with it is waiting to answer the offer.
func TestSeatAnswerWaitsForRenewal(t *testing.T) {
	t.Parallel()
	w, wave := newOnlineWorld(t, 1)
	code := w.apply(wave, "Bima", "2020-02-02")
	form := w.form(wave, "Bima")
	taken := w.must(w.post(w.operator, form, "/take", `{"documentsSeen":["family_card"]}`), 200)
	w.decide(wave)
	application := "/applications/" + taken["applicationId"].(string)
	before := w.read(application)
	ctx := t.Context()
	office, err := w.db.Owner.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = office.Rollback(ctx) }()
	if _, err := office.Exec(ctx, `SELECT id FROM admission.intake WHERE unit_id=$1 AND id=$2 FOR UPDATE`, w.unit, strings.TrimPrefix(wave, "/intakes/")); err != nil {
		t.Fatal(err)
	}
	result := make(chan *httptest.ResponseRecorder, 1)
	go func() {
		result <- w.anyone("POST", "/own-application/answer", `{"answer":"accept"}`, "X-Application-Code", code)
	}()
	waitForLock(t, w.db.Owner)
	if _, err := office.Exec(ctx, `UPDATE admission.submission SET code_digest=sha256(id::text::bytea), version=version+1 WHERE unit_id=$1 AND id=$2`, w.unit, strings.TrimPrefix(form, "/submissions/")); err != nil {
		t.Fatal(err)
	}
	if err := office.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	w.refused(<-result, 404, "own-application-not-found")
	after := w.read(application)
	if after["version"] != before["version"] || after["status"] != before["status"] || len(rows(after, "history")) != len(rows(before, "history")) {
		t.Error("the old code changed the offer after renewal")
	}
}

func TestReturnedFormRetryKeepsOfficeAnswer(t *testing.T) {
	t.Parallel()
	w, wave := newOnlineWorld(t, 1)
	send := func() *httptest.ResponseRecorder {
		return w.anyone("POST", "/pages/"+pageAddress+"/submissions", ownForm(wave, "Bima", "2020-02-02"), "Idempotency-Key", "again")
	}
	old := w.must(send(), 201)["code"].(string)
	w.must(w.send(old), 200)
	form := w.form(wave, "Bima")
	w.must(w.post(w.operator, form, "/return", `{"reason":"Foto kartu keluarga buram"}`), 200)
	before := w.read(form)
	retry := send()
	if retry.Code != 201 {
		t.Fatalf("returned form retry gave %d", retry.Code)
	}
	fresh := w.must(retry, 201)["code"].(string)
	w.refused(w.anyone("GET", "/own-application", "", "X-Application-Code", old), 404, "own-application-not-found")
	if got := w.follow(fresh); got["state"] != "returned" || got["reason"] != "Foto kartu keluarga buram" || w.read(form)["version"] != before["version"] {
		t.Error("a retry must only replace the follow-up code")
	}
}

// With the original request, replacing a code still cannot return a form or rewrite the office's reason.
func TestReturnedFormRetryCannotEdit(t *testing.T) {
	t.Parallel()
	w, wave := newOnlineWorld(t, 1)
	w.apply(wave, "Bima", "2020-02-02")
	form := w.form(wave, "Bima")
	pool, err := pgxpool.New(t.Context(), w.db.AppURL)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	var code, request string
	if err := w.db.Owner.QueryRow(t.Context(), `SELECT encode(code_digest,'hex'),encode(request_digest,'hex')
 FROM admission.submission WHERE unit_id=$1`, w.unit).Scan(&code, &request); err != nil {
		t.Fatal(err)
	}
	for _, state := range []string{"waiting", "returned"} {
		if state == "returned" {
			w.must(w.post(w.operator, form, "/return", `{"reason":"Foto kartu keluarga buram"}`), 200)
		}
		err := pgx.BeginFunc(t.Context(), pool, func(tx pgx.Tx) error {
			if _, err := tx.Exec(t.Context(), `SELECT set_config('app.applicant_code',$1,true),set_config('app.applicant_request',$2,true),set_config('role','cendekia_applicant',true)`, code, request); err != nil {
				return err
			}
			_, err := tx.Exec(t.Context(), `UPDATE admission.submission SET state='returned',reason='Perlu koreksi'`)
			return err
		})
		var pg *pgconn.PgError
		if !errors.As(err, &pg) || pg.Code != "42501" {
			t.Errorf("applicant could change the office response while %s", state)
		}
	}
}
