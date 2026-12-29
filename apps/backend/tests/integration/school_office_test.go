//go:build integration

package integration

import (
	"fmt"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

func newOfficeWorld(t *testing.T) reportWorld {
	t.Helper()
	w := newReportWorld(t, "administration")
	w.exec(`INSERT INTO flag.feature_flags(key,unit_id,enabled) VALUES ('administration.office',$1,true)`, w.unit)
	return w
}

func (w reportWorld) appointPrincipal() {
	w.exec(`INSERT INTO org.official_appointment(id,unit_id,position,name,identifier_kind,identifier,effective_from) VALUES($1,$2,'principal','Kepala Contoh','niy','123','2026-07-13')`, value.NewID(), w.unit)
}

// step posts a change of state at a version.
func (w reportWorld) step(who, path string, version int, body string) (string, string, string, string, string, string) {
	return who, "POST", path, body, "If-Match", fmt.Sprintf(`"%d"`, version)
}

// AC-001 and AC-002: only the principal issues, an issued letter never changes, a void one keeps its number.
func TestOutgoingLetters(t *testing.T) {
	t.Parallel()
	w := newOfficeWorld(t)
	const list = "/administration/letters"
	letter := `{"kind":"letter","subject":"Undangan rapat","addressee":"Wali murid kelas 7","attachment":"","body":"Rahasia isi surat"}`
	about := fmt.Sprintf(`{"kind":"certificate","subject":"Surat keterangan","addressee":"","attachment":"","body":"Benar siswa kami.","studentId":"%s"}`, w.students["a1"])
	w.refused(w.call(w.post(w.maths, list, "x", letter)), 403, "forbidden")
	w.refused(w.call(w.post(w.operator, list, "x", strings.Replace(about, w.students["a1"].String(), value.NewID().String(), 1))), 404, "not-found")
	first := w.must(w.call(w.post(w.operator, list, "one", letter)), 201)
	if again := w.must(w.call(w.post(w.operator, list, "one", letter)), 201); again["id"] != first["id"] {
		t.Error("a retry made a second letter")
	}
	w.refused(w.call(w.post(w.operator, list, "one", about)), 422, "idempotency-key-reused")
	one := list + "/" + first["id"].(string)
	w.must(w.call(w.step(w.operator, one+"/submission", 1, "")), 200)
	w.refused(w.call(w.put(w.operator, one, 2, letter)), 409, "administration-state")
	w.refused(w.call(w.step(w.operator, one+"/issue", 2, "")), 403, "forbidden")
	w.refused(w.call(w.step(w.head, one+"/issue", 1, "")), 412, "version-conflict")
	w.refused(w.call(w.step(w.head, one+"/issue", 2, "")), 409, "administration-no-principal")
	if back := w.must(w.call(w.step(w.head, one+"/return", 2, `{"reason":"Tanggal belum ada"}`)), 200); back["state"] != "draft" || back["reason"] != "Tanggal belum ada" || back["number"] != nil {
		t.Errorf("returned = %v", back)
	}
	w.appointPrincipal()
	w.must(w.call(w.put(w.operator, one, 3, letter)), 200)
	w.must(w.call(w.step(w.operator, one+"/submission", 4, "")), 200)
	issued := w.must(w.call(w.step(w.head, one+"/issue", 5, "")), 200)
	head, _ := issued["head"].(map[string]any)
	if issued["number"] != "001/II/2027" || issued["issuedOn"] != "2027-02-12" || head["principal"] != "Kepala Contoh" || head["principalId"] != "NIY. 123" {
		t.Errorf("issued = %v", issued)
	}

	// The letter keeps its principal, whoever follows.
	w.exec(`UPDATE org.official_appointment SET name='Kepala Baru' WHERE unit_id=$1`, w.unit)
	read := w.must(w.call(w.operator, "GET", one, ""), 200)
	if head, _ = read["head"].(map[string]any); head["principal"] != "Kepala Contoh" {
		t.Errorf("an issued letter changed its principal to %v", head["principal"])
	}
	w.refused(w.call(w.put(w.operator, one, 6, letter)), 409, "administration-state")
	w.refused(w.call(w.step(w.operator, one+"/discard", 6, "")), 409, "administration-state")
	if _, err := w.db.Owner.Exec(t.Context(), `UPDATE administration.letter SET subject='Lain' WHERE unit_id=$1`, w.unit); err == nil {
		t.Error("the database let an issued letter change")
	}
	if _, err := w.db.Owner.Exec(t.Context(), `DELETE FROM administration.letter WHERE unit_id=$1`, w.unit); err == nil {
		t.Error("the database let an issued letter go")
	}
	if void := w.must(w.call(w.step(w.head, one+"/void", 6, `{"reason":"Salah tujuan"}`)), 200); void["state"] != "void" || void["number"] != "001/II/2027" {
		t.Errorf("void = %v", void)
	}

	second := list + "/" + w.must(w.call(w.post(w.operator, list, "two", about)), 201)["id"].(string)
	next := w.must(w.call(w.step(w.head, second+"/issue", 1, "")), 200)
	if pupil, _ := next["pupil"].(map[string]any); next["number"] != "002/II/2027" || pupil["name"] != "Siswa a1" || pupil["className"] != "7A" {
		t.Errorf("the certificate = %v", next)
	}
	third := list + "/" + w.must(w.call(w.post(w.operator, list, "three", letter)), 201)["id"].(string)
	w.must(w.call(w.step(w.operator, third+"/discard", 1, "")), 204)

	found := func(query string) int {
		return len(rows(w.must(w.call(w.head, "GET", list+query, ""), 200), "items"))
	}
	if a, b, c, d := found(""), found("?state=issued"), found("?q=siswa%20A1"), found("?q=002/II"); a != 2 || b != 1 || c != 1 || d != 1 {
		t.Errorf("letters found: all %d, issued %d, by pupil %d, by number %d", a, b, c, d)
	}
	w.keepsQuiet(t, "Rahasia isi surat", "Undangan rapat", "Tanggal belum ada", "Siswa a1")
}

// keepsQuiet checks AC-007: neither the log nor an audit entry holds what a person wrote.
func (w reportWorld) keepsQuiet(t *testing.T, texts ...string) {
	t.Helper()
	var trail string
	if err := w.db.Owner.QueryRow(t.Context(), `SELECT coalesce(string_agg(e::text,' '),'') FROM audit.entry e WHERE unit_id=$1 AND action LIKE 'administration.%'`, w.unit).Scan(&trail); err != nil {
		t.Fatal(err)
	}
	if trail == "" {
		t.Error("nothing was audited")
	}
	for _, text := range texts {
		if strings.Contains(trail, text) || strings.Contains(w.logs.String(), text) {
			t.Errorf("%q reached the audit trail or the log", text)
		}
	}
	other := value.NewID()
	w.exec(`INSERT INTO org.unit SELECT (jsonb_populate_record(u, jsonb_build_object('id',$2::uuid,'npsn',NULL,'nsm',NULL))).* FROM org.unit u WHERE id=$1`, w.unit, other)
	pool := w.app()
	tx, err := pool.Begin(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(t.Context()) }()
	if _, err := tx.Exec(t.Context(), `SELECT set_config('app.unit_id',$1,true)`, other.String()); err != nil {
		t.Fatal(err)
	}
	for _, table := range []string{"letter", "incoming_letter", "graduation", "graduate"} {
		n := 1
		if err := tx.QueryRow(t.Context(), `SELECT count(*) FROM administration.`+table).Scan(&n); err != nil || n != 0 {
			t.Errorf("another unit reads %d rows of %s: %v", n, table, err)
		}
	}
}

// AC-003: incoming letters count in their own sequence.
func TestIncomingLetters(t *testing.T) {
	t.Parallel()
	w := newOfficeWorld(t)
	const list = "/administration/incoming-letters"
	entry := func(received, sender string) string {
		return fmt.Sprintf(`{"receivedOn":"%s","writtenOn":"2026-12-28","letterNumber":"421/7","sender":"%s","summary":"Undangan sosialisasi","addressee":"","note":""}`, received, sender)
	}
	w.refused(w.call(w.post(w.home, list, "x", entry("2027-02-12", "Dinas"))), 403, "forbidden")
	w.refused(w.call(w.post(w.operator, list, "x", entry("2027-02-13", "Dinas"))), 422, "validation-failed")
	first := w.must(w.call(w.post(w.operator, list, "one", entry("2027-01-05", "Dinas"))), 201)
	if again := w.must(w.call(w.post(w.operator, list, "one", entry("2027-01-05", "Dinas"))), 201); again["number"] != "0001/2027" || again["id"] != first["id"] {
		t.Errorf("retry = %v", again)
	}
	w.refused(w.call(w.post(w.operator, list, "one", entry("2027-01-05", "Yayasan"))), 422, "idempotency-key-reused")
	if last := w.must(w.call(w.post(w.head, list, "two", entry("2026-12-30", "Yayasan"))), 201); last["number"] != "0001/2026" {
		t.Errorf("a letter of last year got %v", last["number"])
	}
	one := list + "/" + first["id"].(string)
	w.refused(w.call(w.put(w.operator, one, 2, entry("2027-01-05", "Dinas"))), 412, "version-conflict")
	if saved := w.must(w.call(w.put(w.operator, one, 1, entry("2027-01-06", "Dinas Pendidikan"))), 200); saved["number"] != "0001/2027" || saved["sender"] != "Dinas Pendidikan" {
		t.Errorf("corrected = %v", saved)
	}
	page := w.must(w.call(w.operator, "GET", list+"?limit=1", ""), 200)
	if len(rows(page, "items")) != 1 || page["nextCursor"] == nil {
		t.Errorf("first page = %v", page)
	}
	if rest := w.must(w.call(w.operator, "GET", list+"?limit=1&cursor="+page["nextCursor"].(string), ""), 200); len(rows(rest, "items")) != 1 || rest["nextCursor"] != nil {
		t.Errorf("last page = %v", rest)
	}
	if n := len(rows(w.must(w.call(w.operator, "GET", list+"?q=dinas", ""), 200), "items")); n != 1 {
		t.Errorf("a search found %d letters", n)
	}
	w.keepsQuiet(t, "Undangan sosialisasi", "Dinas Pendidikan")
}

func (w reportWorld) graduationBody(decided string, subjects string, lines ...string) string {
	return fmt.Sprintf(`{"decidedOn":"%s","classIds":["%s"],"subjects":[%s],"pupils":[%s]}`, decided, w.classA, subjects, strings.Join(lines, ","))
}

func (w reportWorld) decided(pupil string, graduated bool, marks ...int) string {
	list := make([]string, len(marks))
	for i, m := range marks {
		list[i] = fmt.Sprintf(`{"hundredths":%d}`, m)
	}
	return fmt.Sprintf(`{"studentId":"%s","graduated":%t,"marks":[%s]}`, w.students[pupil], graduated, strings.Join(list, ","))
}

// AC-004 to AC-006: marks from issued report cards, refusal while something is missing, numbers given once, a visible correction.
func TestGraduation(t *testing.T) {
	t.Parallel()
	w := newOfficeWorld(t)
	w.appointPrincipal()
	for i, cards := range []string{`{"Matematika":80,"IPA":70}`, `{"Matematika":81}`} {
		w.exec(`INSERT INTO grading.report_card(id,unit_id,student_id,semester_id,class_group_id,revision,issued_on,issued_by,issued_at,content)
 SELECT uuidv7(),$1,$2,$3,$4,1,'2027-01-10',$2,now(),jsonb_build_object('schoolYear','2026/2027','semester',$5::int,'subjects',
  (SELECT jsonb_agg(jsonb_build_object('name',k,'score',v::int) ORDER BY k DESC) FROM jsonb_each_text($6::jsonb) AS x(k,v)))`,
			w.unit, w.students["a1"], value.NewID(), w.classA, 2-i, cards)
	}
	const list = "/administration/graduations"
	const subjects = `"Matematika","IPA"`
	w.refused(w.call(w.post(w.home, list, "x", w.graduationBody("2027-02-10", ""))), 403, "forbidden")
	w.refused(w.call(w.post(w.operator, list, "x", w.graduationBody("2028-02-10", ""))), 422, "validation-failed")
	started := w.must(w.call(w.post(w.operator, list, "one", w.graduationBody("2027-02-10", ""))), 201)
	if len(rows(started, "pupils")) != 3 || started["schoolYear"] != "2026/2027" || started["complete"] != false {
		t.Errorf("started = %v", started)
	}
	w.must(w.call(w.post(w.operator, list, "one", w.graduationBody("2027-02-10", ""))), 201)
	w.refused(w.call(w.post(w.operator, list, "two", w.graduationBody("2027-02-11", ""))), 409, "administration-year-taken")
	one := list + "/" + started["id"].(string)

	averages := w.must(w.call(w.operator, "GET", one+"/report-averages", ""), 200)
	for _, p := range rows(averages, "pupils") {
		marks := rows(p, "marks")
		if p["studentId"] == w.students["a1"].String() && (marks[0]["hundredths"] != float64(8050) || marks[1]["hundredths"] != float64(7000)) {
			t.Errorf("averages of a1 = %v", marks)
		}
		if p["studentId"] == w.students["a2"].String() && marks[0]["hundredths"] != nil {
			t.Errorf("a pupil without report cards got %v", marks)
		}
	}

	w.refused(w.call(w.step(w.operator, one+"/submission", 1, "")), 409, "administration-incomplete")
	complete := w.graduationBody("2027-02-10", subjects, w.decided("a1", true, 8050, 7000), w.decided("a2", true, 6000, 6001), w.decided("desk", false, 4000, 4000))
	w.must(w.call(w.put(w.operator, one, 1, complete)), 200)
	w.refused(w.call(w.step(w.operator, one+"/submission", 2, "")), 409, "administration-incomplete")
	w.exec(`UPDATE people.student SET nisn='00'||lpad((row_number*7)::text,8,'0'),birth_place='Sleman' FROM (SELECT id AS pupil,row_number() OVER (ORDER BY id) FROM people.student WHERE unit_id=$1) n WHERE id=pupil`, w.unit)
	w.must(w.call(w.step(w.operator, one+"/submission", 2, "")), 200)
	w.refused(w.call(w.step(w.operator, one+"/issue", 3, "")), 403, "forbidden")
	w.refused(w.call(w.put(w.operator, one+"/diploma-numbers", 3, fmt.Sprintf(`{"numbers":[{"studentId":"%s","number":"DN-1"}]}`, w.students["a1"]))), 409, "administration-state")

	of := func(out map[string]any, pupil string) map[string]any {
		for _, p := range rows(out, "pupils") {
			if who, _ := p["pupil"].(map[string]any); who["id"] == w.students[pupil].String() {
				return p
			}
		}
		t.Fatalf("no %s", pupil)
		return nil
	}
	issued := w.must(w.call(w.step(w.head, one+"/issue", 3, "")), 200)
	a1, a2 := of(issued, "a1"), of(issued, "a2")
	if issued["number"] != "001/II/2027" || issued["revision"] != float64(1) || a1["letterNumber"] != "002/II/2027" || a1["transcriptNumber"] != "TN/2027/0001" ||
		a2["letterNumber"] != "003/II/2027" || a2["average"] != float64(6001) || of(issued, "desk")["letterNumber"] != nil {
		t.Errorf("issued = %v", issued)
	}
	w.refused(w.call(w.step(w.head, one+"/issue", 4, "")), 409, "administration-state")
	w.must(w.call(w.put(w.operator, one+"/diploma-numbers", 4, fmt.Sprintf(`{"numbers":[{"studentId":"%s","number":"DN-1"}]}`, w.students["a1"]))), 200)

	register := func(pupil string) any {
		return w.must(w.call(w.operator, "GET", "/administration/pupils/"+w.students[pupil].String()+"/graduation", ""), 200)["graduation"]
	}
	if facts, _ := register("a1").(map[string]any); facts["transcriptNumber"] != "TN/2027/0001" || facts["diplomaNumber"] != "DN-1" || register("desk") != nil || register("b1") != nil {
		t.Errorf("register = %v, %v", facts, register("desk"))
	}

	// A new name in the pupil's record leaves the issued documents alone.
	w.exec(`UPDATE people.student SET full_name='Nama Baru' WHERE id=$1`, w.students["a1"])
	if who, _ := of(w.must(w.call(w.operator, "GET", one, ""), 200), "a1")["pupil"].(map[string]any); who["name"] != "Siswa a1" {
		t.Errorf("an issued document changed its name to %v", who["name"])
	}
	w.refused(w.call(w.step(w.operator, one+"/return", 5, `{"reason":"Nilai IPA tertukar"}`)), 403, "forbidden")
	w.must(w.call(w.step(w.head, one+"/return", 5, `{"reason":"Nilai IPA tertukar"}`)), 200)
	corrected := strings.Replace(strings.Replace(complete, `"hundredths":7000`, `"hundredths":7500`, 1), `"graduated":false`, `"graduated":true`, 1)
	w.must(w.call(w.put(w.operator, one, 6, corrected)), 200)
	again := w.must(w.call(w.step(w.head, one+"/issue", 7, "")), 200)
	if a1 = of(again, "a1"); again["number"] != "001/II/2027" || again["revision"] != float64(2) || a1["letterNumber"] != "002/II/2027" || a1["diplomaNumber"] != "DN-1" || of(again, "desk")["letterNumber"] != "004/II/2027" {
		t.Errorf("issued again = %v", again)
	}
	if all := rows(w.must(w.call(w.head, "GET", list, ""), 200), "items"); len(all) != 1 || all[0]["pupils"] != float64(3) || all[0]["graduated"] != float64(3) {
		t.Errorf("list = %v", all)
	}
	w.keepsQuiet(t, "Siswa a1", "Nilai IPA tertukar", "Matematika")
}

// Hold the first insert after numbering until both requests are in flight.
func TestIncomingLetterConcurrentRetry(t *testing.T) {
	t.Parallel()
	w := newOfficeWorld(t)
	const path = "/administration/incoming-letters"
	const form = `{"receivedOn":"2027-01-05","writtenOn":"2026-12-28","letterNumber":"421/7","sender":"Dinas","summary":"Undangan sosialisasi","addressee":"","note":""}`
	ctx := t.Context()
	hold, err := w.db.Owner.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = hold.Rollback(ctx) }()
	if _, err := hold.Exec(ctx, "LOCK TABLE administration.incoming_letter IN SHARE MODE"); err != nil {
		t.Fatal(err)
	}
	results := make(chan *httptest.ResponseRecorder, 2)
	for range 2 {
		go func() {
			own := *w.savingsWorld
			results <- own.call(w.post(w.operator, path, "same", form))
		}()
	}
	var waiting int
	for range 400 {
		err = w.db.Owner.QueryRow(ctx, `SELECT count(*) FROM pg_stat_activity WHERE datname=current_database() AND wait_event_type='Lock'`).Scan(&waiting)
		if err != nil {
			t.Fatal(err)
		}
		if waiting == 2 {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	if err := hold.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	first, second := <-results, <-results
	if waiting != 2 {
		t.Fatal("requests never overlapped")
	}
	if first.Code != 201 || second.Code != 201 {
		t.Fatalf("concurrent retry returned %d and %d", first.Code, second.Code)
	}
	if first.Body.String() != second.Body.String() || (first.Header().Get("Idempotent-Replayed") == "true") == (second.Header().Get("Idempotent-Replayed") == "true") {
		t.Error("expected one creation and one replay of its response")
	}
	if next := w.must(w.call(w.post(w.operator, path, "next", form)), 201); next["number"] != "0002/2027" {
		t.Error("retry consumed a number")
	}
}

// The seven-day receipt survives edits and discard without creating another draft.
func TestLetterRetryAfterDiscard(t *testing.T) {
	t.Parallel()
	w := newOfficeWorld(t)
	const path = "/administration/letters"
	const form = `{"kind":"letter","subject":"Undangan rapat","addressee":"Wali murid kelas 7","attachment":"","body":"Pertemuan kelas"}`
	post := func(body string) *httptest.ResponseRecorder { return w.call(w.post(w.operator, path, "draft", body)) }
	first := post(form)
	one := path + "/" + w.must(first, 201)["id"].(string)
	change := strings.Replace(form, "Pertemuan kelas", "Rapat kelas", 1)
	w.must(w.call(w.put(w.operator, one, 1, change)), 200)
	w.must(w.call(w.step(w.operator, one+"/discard", 2, "")), 204)
	again := post(form)
	if again.Code != 201 || again.Header().Get("Idempotent-Replayed") != "true" || again.Body.String() != first.Body.String() {
		t.Fatal("discarded draft was not replayed from the original receipt")
	}
	w.refused(post(change), 422, "idempotency-key-reused")
	if w.count("SELECT count(*) FROM administration.letter WHERE unit_id=$1", w.unit) != 0 {
		t.Error("retry recreated a discarded draft")
	}
	w.exec(`UPDATE administration.idempotency SET created_at=now()-interval '7 days' WHERE unit_id=$1`, w.unit)
	fresh := post(change)
	if w.must(fresh, 201)["id"] == w.must(first, 201)["id"] || fresh.Header().Get("Idempotent-Replayed") != "" {
		t.Error("expired key did not start a new draft")
	}
}

func TestSchoolOfficeCreationKeys(t *testing.T) {
	t.Parallel()
	w := newOfficeWorld(t)
	const incoming = `{"receivedOn":"2027-01-05","writtenOn":"2026-12-28","letterNumber":"421/7","sender":"Dinas","summary":"Undangan sosialisasi","addressee":"","note":""}`
	certificate := fmt.Sprintf(`{"kind":"certificate","subject":"Surat keterangan","addressee":"","attachment":"","body":"Benar siswa kami.","studentId":"%s"}`, w.students["a1"])
	for _, c := range []struct{ path, body, changed string }{
		{"letters", certificate, strings.Replace(certificate, w.students["a1"].String(), w.students["a2"].String(), 1)},
		{"incoming-letters", incoming, strings.Replace(incoming, "421/7", "421/8", 1)},
		{"graduations", w.graduationBody("2027-02-10", ""), w.graduationBody("2027-02-11", "")},
	} {
		t.Run(c.path, func(t *testing.T) {
			path := "/administration/" + c.path
			post := func(body string) *httptest.ResponseRecorder {
				return w.call(w.post(w.operator, path, "submission", body))
			}
			first := post(c.body)
			one := path + "/" + w.must(first, 201)["id"].(string)
			if got := post(c.changed); got.Code != 422 || !strings.Contains(got.Body.String(), "/problems/idempotency-key-reused") {
				t.Errorf("changed body returned %d", got.Code)
			}
			w.must(w.call(w.put(w.operator, one, 1, c.changed)), 200)
			w.refused(post(c.changed), 422, "idempotency-key-reused")
			again := post(c.body)
			if again.Code != 201 || again.Header().Get("Idempotent-Replayed") != "true" || again.Body.String() != first.Body.String() {
				t.Error("edit changed the original response")
			}
		})
	}
}
