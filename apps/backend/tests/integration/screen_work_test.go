//go:build integration

package integration

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/ecdh"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/hkdf"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

const (
	studentExams = "/exam/family/exams"
	childTasks   = "/learning/family/assignments"
)

// screenWorld is a school with a portal in which a1 ("murid") and a2 ("teman") of 7A sign in themselves. "ibu" is the
// guardian of a1, "lain" of b1 in 7B. It is Friday 12 February 2027, 10:00.
type screenWorld struct {
	*studentWorld
	maths, semester, teaching string
}

func newScreenWorld(t *testing.T) screenWorld {
	t.Helper()
	s := newStudentWorld(t)
	for _, module := range []string{"academic", "exam", "learning"} {
		s.exec(`INSERT INTO entitlement.activation(id,agreement_id,unit_id,module,starts_on,ends_on,created_by)
 SELECT $1,agreement_id,unit_id,$3,starts_on,ends_on,created_by FROM entitlement.activation WHERE unit_id=$2 AND module='finance'`, value.NewID(), s.unit, module)
	}
	s.exec(`INSERT INTO flag.feature_flags(key,unit_id,enabled) VALUES ('exam.paper_exams',$1,true),('exam.screen_exams',$1,true),('learning.class_work',$1,true),('learning.online_work',$1,true)`, s.unit)
	r := reportWorld{savingsWorld: s.savingsWorld, classA: s.classes["homeroom_a"].String()}
	r.maths = r.member("maths", "teacher")
	s.subjects["maths"] = r.maths
	if err := s.db.Owner.QueryRow(t.Context(), `SELECT s.id::text,s.school_year_id::text FROM roster.semester s WHERE unit_id=$1 AND number=2`, s.unit).Scan(&r.semester, &r.year); err != nil {
		t.Fatal(err)
	}
	s.openDoor()
	s.enrol("murid", "a1")
	s.enrol("teman", "a2")
	// Through the new door: the first instance remembers which modules were on.
	office := func(method, path, body string) map[string]any {
		return s.must(s.as(s.subjects["operator"], method, path, body, tenancy.Header, s.unit.String(), "If-Match", `"0"`), map[string]int{"POST": 201, "PUT": 200}[method])
	}
	subject := office("POST", "/academic/subjects", `{"code":"MTK","name":"Matematika","category":"general","reporting":"score","position":1}`)["id"]
	taught := office("PUT", "/academic/classes/"+r.classA+"/teaching", fmt.Sprintf(`{"schoolYearId":"%s","items":[{"subjectId":"%s","staffId":"%s"}]}`, r.year, subject, r.staff["maths"]))
	return screenWorld{studentWorld: s, maths: r.maths, semester: r.semester, teaching: rows(taught, "items")[0]["id"].(string)}
}

// sends is a request of the maths teacher at a version.
func (w screenWorld) sends(method, path, body string, version any) *httptest.ResponseRecorder {
	return w.as(w.maths, method, path, body, tenancy.Header, w.unit.String(), "If-Match", fmt.Sprintf(`"%v"`, version))
}

func (w screenWorld) child(user, name, method, path, body string) *httptest.ResponseRecorder {
	return w.as(user, method, path, body, tenancy.ChildHeader, w.students[name].String())
}

// inFamily runs fn with the database role and scope of a family request.
func (w screenWorld) inFamily(name string, self bool, fn func(pgx.Tx) error) error {
	w.t.Helper()
	pool, err := pgxpool.New(w.t.Context(), w.db.AppURL)
	if err != nil {
		w.t.Fatal(err)
	}
	defer pool.Close()
	s := tenancy.Scope{Subject: value.NewID().String(), Unit: w.unit, Foundation: w.foundation, Child: w.students[name], ChildClass: w.classes["homeroom_a"], Self: self, Write: true}
	if !self {
		s.Guardian = w.guardians[name]
	}
	return db.InTenantTx(tenancy.With(w.t.Context(), s), pool, "family", func(tx db.TenantTx) error { return fn(tx) })
}

// screenExam gives 7A an exam of 10 points on screen that is open now by the clock of the database.
func (w screenWorld) screenExam() (at, code string) {
	t := w.t
	t.Helper()
	subject := ""
	if err := w.db.Owner.QueryRow(t.Context(), `SELECT id::text FROM academic.subject WHERE code='MTK'`).Scan(&subject); err != nil {
		t.Fatal(err)
	}
	pairs := `{"text":"ibu kota Jawa Barat","correct":false,"match":"Bandung"},{"text":"ibu kota Bali","correct":false,"match":"Denpasar"}`
	guided := strings.Replace(asked(subject, "essay", "Jelaskan", "", false), `"guide":""`, `"guide":"RAHASIA GURU"`, 1)
	made := rows(w.must(w.sends("POST", "/exam/questions", `{"items":[`+strings.Join([]string{asked(subject, "choice", "Setengah tambah setengah", twoOptions, false),
		asked(subject, "statement", "Benar atau salah", twoOptions, false), guided, asked(subject, "match", "Pasangkan", pairs, false)}, ",")+`]}`, 0), 201), "items")
	form := fmt.Sprintf(`{"subjectId":"%s","grade":"Seven","title":"Ulangan 1","minutes":30,"instructions":"Kerjakan sendiri","shared":false`, subject)
	paper := "/exam/papers/" + w.id(w.must(w.sends("POST", "/exam/papers", form+"}", 0), 201)).String()
	picks := make([]string, len(made))
	for i, points := range []int{4, 1, 2, 1} {
		picks[i] = fmt.Sprintf(`{"questionId":"%s","points":%d}`, made[i]["id"], points)
	}
	w.must(w.sends("PUT", paper, form+`,"items":[`+strings.Join(picks, ",")+`]}`, 1), 200)
	w.must(w.sends("POST", paper+"/finalize", "", 2), 200)
	sit := func(opens, closes string) *httptest.ResponseRecorder {
		return w.sends("POST", paper+"/sittings", fmt.Sprintf(`{"teachingId":"%s","semesterId":"%s","heldOn":"2027-02-12","screen":{"opensAt":"2027-02-12T%s:00+07:00","closesAt":"2027-02-12T%s:00+07:00","shuffled":true}}`, w.teaching, w.semester, opens, closes), 0)
	}
	wantProblem(t, sit("08:00", "08:20"), 422, "validation-failed") // shorter than the exam
	given := w.must(sit("08:00", "12:00"), 201)
	w.exec(`UPDATE exam.sitting SET opens_at=now()-interval '1 hour',closes_at=now()+interval '1 hour'`)
	return "/exam/sittings/" + w.id(given).String(), given["screen"].(map[string]any)["code"].(string)
}

// tab is a browser tab with the keys it never gives away.
type tab struct {
	sign *ecdsa.PrivateKey
	seal *ecdh.PrivateKey
}

func newTab(t *testing.T) tab {
	t.Helper()
	sign, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	seal, err := ecdh.P256().GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	return tab{sign, seal}
}

func b64(b []byte) string { return base64.StdEncoding.EncodeToString(b) }

func (x tab) public() []byte {
	out, err := x.sign.PublicKey.Bytes()
	if err != nil {
		panic(err)
	}
	return out
}

// signs returns the first fields of a body in which the tab does something with an exam.
func (x tab) signs(operation, at string, words ...string) string {
	sitting := at[strings.LastIndex(at, "/")+1:]
	sum := sha256.Sum256([]byte(strings.Join(append([]string{"cendekia-exam-1", operation, sitting}, words...), "\n")))
	r, s, err := ecdsa.Sign(rand.Reader, x.sign, sum[:])
	if err != nil {
		panic(err)
	}
	return fmt.Sprintf(`"key":"%s","signature":"%s"`, b64(x.public()), b64(append(r.FillBytes(make([]byte, 32)), s.FillBytes(make([]byte, 32))...)))
}

func (x tab) start(at, code, proof string) string {
	seal := b64(x.seal.PublicKey().Bytes())
	return fmt.Sprintf(`{%s,"seal":"%s","code":"%s","proof":"%s"}`, x.signs("start", at, seal, code, proof), seal, code, proof)
}

func (x tab) answer(at, item, text string) string {
	return fmt.Sprintf(`{%s,"answer":"%s"}`, x.signs("answer", at, item, text), text)
}

// noticed says that something happened; no seconds while it lasts.
func (x tab) noticed(at, id, kind, seconds string) string {
	field := ""
	if seconds != "" {
		field = `,"seconds":` + seconds
	}
	return fmt.Sprintf(`{%s,"events":[{"id":"%s","kind":"%s"%s,"ago":0}]}`, x.signs("presence", at, id, kind, seconds), id, kind, field)
}

func (x tab) finish(at string) string { return "{" + x.signs("finish", at) + "}" }

func (x tab) file(at, id string) string {
	seal := b64(x.seal.PublicKey().Bytes())
	return fmt.Sprintf(`{%s,"seal":"%s"}`, x.signs("file", at, id, seal), seal)
}

// opens reads what the server sealed for the tab.
func (x tab) opens(t *testing.T, at string, sealed any) []byte {
	t.Helper()
	field := func(name string) []byte {
		out, err := base64.StdEncoding.DecodeString(sealed.(map[string]any)[name].(string))
		if err != nil {
			t.Fatal(err)
		}
		return out
	}
	theirs, err := ecdh.P256().NewPublicKey(field("key"))
	if err != nil {
		t.Fatal(err)
	}
	shared, err := x.seal.ECDH(theirs)
	if err != nil {
		t.Fatal(err)
	}
	key, err := hkdf.Key(sha256.New, shared, nil, "cendekia-exam-seal-1", 32)
	if err != nil {
		t.Fatal(err)
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		t.Fatal(err)
	}
	box, err := cipher.NewGCMWithRandomNonce(block)
	if err != nil {
		t.Fatal(err)
	}
	plain, err := box.Open(nil, nil, field("data"), []byte(at[strings.LastIndex(at, "/")+1:]))
	if err != nil {
		t.Fatalf("the sealed answer does not open: %v", err)
	}
	return plain
}

// sheet is what the page shows after a start: the exam and its questions.
func (x tab) sheet(t *testing.T, at string, room map[string]any) (map[string]any, string) {
	t.Helper()
	plain := x.opens(t, at, room["sealed"])
	out := map[string]any{}
	if err := json.Unmarshal(plain, &out); err != nil {
		t.Fatal(err)
	}
	out["exam"] = room["exam"]
	return out, string(plain)
}

func ownExam(sitting string) string {
	return strings.Replace(sitting, "/exam/sittings", studentExams, 1)
}

// AC-003, AC-005, AC-007, AC-008 and FR-014, FR-015 of spec 0047: from the code to the mark.
func TestStudentTakesAnExamOnScreen(t *testing.T) {
	t.Parallel()
	w := newScreenWorld(t)
	must := w.must
	at, code := w.screenExam()
	mine, here := ownExam(at), newTab(t)

	// Before the start there is a title and nothing else, for the pupils of the class only.
	list := w.child("murid", "a1", "GET", studentExams, "")
	exam := rows(must(list, 200), "items")[0]
	if exam["state"] != "open" || exam["title"] != "Ulangan 1" || exam["subjectName"] != "Matematika" || exam["questions"] != float64(4) || strings.Contains(list.Body.String(), code) {
		t.Errorf("before the start: %s", list.Body)
	}
	wantProblem(t, w.child("ibu", "a1", "GET", studentExams, ""), 403, "forbidden")
	wantProblem(t, w.child("ibu", "a1", "POST", mine+"/start", here.start(at, code, "")), 403, "forbidden")
	wantProblem(t, w.child("murid", "a1", "POST", mine+"/start", here.start(at, "SALAH2", "")), 422, "exam-code")
	if n := w.count(`SELECT count(*) FROM exam.seat`); n != 0 {
		t.Fatalf("%d pupils started without the code", n)
	}
	hidden := func(self bool, query string, args ...any) int {
		t.Helper()
		n := -1
		if err := w.inFamily("a1", self, func(tx pgx.Tx) error { return tx.QueryRow(t.Context(), query, args...).Scan(&n) }); err != nil {
			t.Errorf("%s: %v", query, err)
		}
		return n
	}
	id := strings.TrimPrefix(at, "/exam/sittings/")
	if n := hidden(true, `SELECT count(*)::int FROM exam.family_questions($1,NULL,$2)`, id, value.NewID()); n != 0 {
		t.Errorf("the database hands out %d questions before the start", n)
	}
	for _, table := range []string{"question", "paper", "paper_item", "sitting", "response"} {
		if err := w.inFamily("a1", true, func(tx pgx.Tx) error { _, err := tx.Exec(t.Context(), `SELECT * FROM exam.`+table); return err }); err == nil {
			t.Errorf("a family reads exam.%s", table)
		}
	}

	// The start hands out the questions without a key, and a second one goes on at the same place.
	start := func(user, name, typed string) map[string]any {
		t.Helper()
		rec := w.child(user, name, "POST", mine+"/start", here.start(at, typed, ""))
		if room := must(rec, 200); strings.Contains(rec.Body.String(), "Setengah") || room["questions"] != nil {
			t.Errorf("the questions travel in the open: %s", rec.Body)
		}
		out, text := here.sheet(t, at, must(rec, 200))
		for _, secret := range []string{"correct", "RAHASIA", "guide", "indicator", code, `"key"`} {
			if strings.Contains(text, secret) {
				t.Errorf("a pupil reads %q: %s", secret, text)
			}
		}
		return out
	}
	room := start("murid", "a1", " "+strings.ToLower(code[:3]+" "+code[3:])) // as it stands on the board
	if e := room["exam"].(map[string]any); e["state"] != "running" || e["secondsLeft"].(float64) < 1700 || e["secondsLeft"].(float64) > 1800 {
		t.Errorf("after the start %v", e)
	}
	item := map[string]string{} // by kind
	asked := rows(room, "questions")
	order := make([]string, 0, len(asked))
	for _, q := range asked {
		item[q["kind"].(string)] = q["id"].(string)
		order = append(order, q["id"].(string))
		if q["kind"] == "choice" {
			for _, o := range rows(q, "options") {
				if want := map[any]string{"satu": "A", "dua": "B"}[o["text"]]; o["letter"] != want {
					t.Errorf("option %v travels as %v, want %s of the final paper", o["text"], o["letter"], want)
				}
			}
		}
	}
	answer := func(user, name, kind, text string) *httptest.ResponseRecorder {
		return w.child(user, name, "PUT", mine+"/answers/"+item[kind], here.answer(at, item[kind], text))
	}
	wantProblem(t, answer("teman", "a2", "choice", "A"), 409, "exam-closed") // has not started
	must(answer("murid", "a1", "choice", "B"), 204)
	must(answer("murid", "a1", "choice", "A"), 204)
	must(answer("murid", "a1", "statement", "BB"), 204)
	must(answer("murid", "a1", "match", "AB"), 204)
	must(answer("murid", "a1", "essay", "Karena dua bagian sama besar"), 204)
	wantProblem(t, answer("murid", "a1", "choice", "D"), 422, "validation-failed")
	other := value.NewID().String()
	wantProblem(t, w.child("murid", "a1", "PUT", mine+"/answers/"+other, here.answer(at, other, "A")), 404, "not-found")
	// A signature counts for one answer to one question, so neither can be changed on the way.
	wantProblem(t, w.child("murid", "a1", "PUT", mine+"/answers/"+item["choice"], strings.Replace(here.answer(at, item["choice"], "A"), `"answer":"A"`, `"answer":"B"`, 1)), 422, "exam-device")
	wantProblem(t, w.child("murid", "a1", "PUT", mine+"/answers/"+item["choice"], here.answer(at, item["essay"], "A")), 422, "exam-device")
	must(w.child("murid", "a1", "POST", mine+"/presence", here.noticed(at, value.NewID().String(), "left", "")), 200)
	again := start("murid", "a1", "")
	asked = rows(again, "questions")
	second := make([]string, 0, len(asked))
	for _, q := range asked {
		second = append(second, q["id"].(string))
		if q["kind"] == "choice" && q["answer"] != "A" {
			t.Errorf("the answer did not come back: %v", q)
		}
	}
	if !slices.Equal(order, second) || again["exam"].(map[string]any)["endsAt"] != room["exam"].(map[string]any)["endsAt"] {
		t.Error("going on changed the order or the end")
	}

	// The teacher follows the class, but cannot mark or change what is still being written.
	progress := must(w.sends("GET", at+"/progress", "", 0), 200)
	states := map[any]map[string]any{}
	for _, p := range rows(progress, "items") {
		states[p["studentId"]] = p
	}
	a1 := states[w.students["a1"].String()]
	if a1["answered"] != float64(4) || a1["seat"].(map[string]any)["away"] != float64(1) || states[w.students["a2"].String()]["seat"] != nil || progress["started"] != float64(1) {
		t.Errorf("progress %v", progress)
	}
	essay := fmt.Sprintf(`{"items":[{"studentId":"%s","absent":false,"answers":[{"number":3,"points":1}]}]}`, w.students["a1"])
	wantProblem(t, w.sends("PATCH", at+"/answers", essay, 1), 422, "validation-failed")
	wantProblem(t, w.sends("PUT", at, `{"heldOn":"2027-02-12"}`, 1), 409, "exam-has-answers")
	wantProblem(t, w.sends("POST", at+"/discard", "", 1), 409, "exam-has-answers")

	if done := must(w.child("murid", "a1", "POST", mine+"/finish", here.finish(at)), 200); done["state"] != "finished" || done["mark"] != nil {
		t.Errorf("after handing in %v", done)
	}
	must(w.child("murid", "a1", "POST", mine+"/finish", here.finish(at)), 200)
	wantProblem(t, answer("murid", "a1", "choice", "B"), 409, "exam-closed")
	wantProblem(t, w.child("murid", "a1", "POST", mine+"/start", here.start(at, code, "")), 409, "exam-closed")

	// Marked as on paper: 4 for the choice, 1 of 2 statements, 2 pairs; the essay is the teacher's.
	pupil := func(out map[string]any, name string) map[string]any {
		for _, p := range rows(out, "items") {
			if p["studentId"] == w.students[name].String() {
				return p
			}
		}
		return nil
	}
	sheet := must(w.sends("GET", at, "", 0), 200)
	if p := pupil(sheet, "a1"); len(rows(p, "answers")) != 3 || rows(p, "texts")[0]["text"] != "Karena dua bagian sama besar" || p["complete"] != false {
		t.Errorf("the teacher reads %v", p)
	}
	wantProblem(t, w.sends("PATCH", at+"/answers", strings.Replace(essay, `"number":3,"points":1`, `"number":1,"answer":"B"`, 1), 1), 422, "validation-failed")
	absent := fmt.Sprintf(`{"studentId":"%s","absent":true,"answers":[]}`, w.students["desk"])
	must(w.sends("PATCH", at+"/answers", strings.Replace(essay, "]}]}", "]},"+absent+"]}", 1), 1), 200)

	// a2 missed it and gets time of their own; blanks give nothing and need no marking.
	must(w.sends("POST", at+"/extra-time", fmt.Sprintf(`{"studentId":"%s","minutes":10}`, w.students["a2"]), 2), 200)
	wantProblem(t, w.sends("POST", at+"/extra-time", fmt.Sprintf(`{"studentId":"%s","minutes":10}`, w.students["a2"]), 2), 412, "version-conflict")
	start("teman", "a2", "")
	must(answer("teman", "a2", "choice", "A"), 204)
	must(w.child("teman", "a2", "POST", mine+"/finish", here.finish(at)), 200)
	marks := must(w.sends("GET", at, "", 0), 200)
	if a, b := pupil(marks, "a1")["mark"], pupil(marks, "a2")["mark"]; a != float64(80) || b != float64(40) {
		t.Errorf("marks %v and %v, want 80 (4+1+2+1 of 10) and 40", a, b)
	}
	if facts := must(w.sends("GET", "/exam/papers/"+marks["paper"].(map[string]any)["id"].(string)+"/analysis", "", 0), 200); facts["pupils"] != float64(2) {
		t.Errorf("the analysis counts %v pupils", facts["pupils"])
	}
	must(w.sends("POST", at+"/send", `{"title":"Ulangan 1","topic":"pecahan","kind":"topic","weight":50}`, 3), 200)
	if got := rows(must(w.child("murid", "a1", "GET", studentExams, ""), 200), "items")[0]["mark"]; got != float64(80) {
		t.Errorf("the pupil sees %v", got)
	}

	// The trail names the student and holds nothing they wrote. The teacher started the time of a2.
	var trail []string
	if err := w.db.Owner.QueryRow(t.Context(), `SELECT array_agg(actor_kind||' '||action ORDER BY seq) FROM audit.entry WHERE action LIKE 'exam.seat%'`).Scan(&trail); err != nil ||
		!slices.Equal(trail, []string{"student exam.seat.start", "student exam.seat.finish", "student exam.seat.finish"}) {
		t.Errorf("audited %v, %v", trail, err)
	}
	if n := w.count(`SELECT count(*) FROM audit.entry WHERE changes::text ~ 'Karena|RAHASIA' OR changes::text LIKE '%'||$1||'%'`, code); n != 0 {
		t.Errorf("the trail holds %d answers or codes", n)
	}
}

// AC-004 and AC-006: the clock of the database decides, for one pupil at a time.
func TestExamTimeIsKeptByTheDatabase(t *testing.T) {
	t.Parallel()
	w := newScreenWorld(t)
	must := w.must
	at, code := w.screenExam()
	mine, id, here := ownExam(at), strings.TrimPrefix(at, "/exam/sittings/"), newTab(t)
	typed := here.start(at, code, "")

	w.exec(`UPDATE exam.sitting SET opens_at=now()+interval '1 hour',closes_at=now()+interval '2 hours'`)
	wantProblem(t, w.child("murid", "a1", "POST", mine+"/start", typed), 409, "exam-closed")
	w.exec(`UPDATE exam.sitting SET opens_at=now()-interval '1 hour',closes_at=now()+interval '10 minutes'`)
	room := must(w.child("murid", "a1", "POST", mine+"/start", typed), 200)
	must(w.child("teman", "a2", "POST", mine+"/start", typed), 200)
	if left := room["exam"].(map[string]any)["secondsLeft"].(float64); left > 600 {
		t.Errorf("%v seconds left, but the exam closes in 10 minutes", left)
	}
	sheet, _ := here.sheet(t, at, room)
	first := rows(sheet, "questions")[0]["id"].(string)
	put := func(name string) error {
		return w.inFamily(name, true, func(tx pgx.Tx) error {
			_, err := tx.Exec(t.Context(), `INSERT INTO exam.screen_answer(unit_id,sitting_id,student_id,item_id,answer,saved_at) VALUES(tenancy.family_unit(),$1,$2,$3,'A',now())
 ON CONFLICT (unit_id,sitting_id,student_id,item_id) DO UPDATE SET answer='A'`, id, w.students["a1"], first)
			return err
		})
	}
	if err := put("a1"); err != nil {
		t.Errorf("an open seat takes no answer: %v", err)
	}
	if put("a2") == nil {
		t.Error("a classmate answered for a1")
	}
	w.exec(`UPDATE exam.seat SET started_at=now()-interval '1 hour',ends_at=now()-interval '10 seconds'`)
	if err := put("a1"); err != nil {
		t.Errorf("within 15 seconds: %v", err)
	}
	w.exec(`UPDATE exam.seat SET ends_at=now()-interval '20 seconds'`)
	if put("a1") == nil {
		t.Error("the database took an answer after the end")
	}
	save := func(user, name string) *httptest.ResponseRecorder {
		return w.child(user, name, "PUT", mine+"/answers/"+first, here.answer(at, first, ""))
	}
	wantProblem(t, save("murid", "a1"), 409, "exam-closed")
	if now := must(w.child("murid", "a1", "POST", mine+"/presence", "{"+here.signs("presence", at)+`,"events":[]}`), 200); now["standing"] != "over" {
		t.Errorf("after the end the device hears %v", now)
	}

	must(w.sends("POST", at+"/extra-time", fmt.Sprintf(`{"studentId":"%s","minutes":5}`, w.students["a1"]), 1), 200)
	must(save("murid", "a1"), 204)
	wantProblem(t, save("teman", "a2"), 409, "exam-closed")

	// The other class and a unit without the flag have no such exam.
	w.agree("b1", w.guardians["b1"], "given")
	w.enrol("seberang", "b1")
	if n := len(rows(must(w.child("seberang", "b1", "GET", studentExams, ""), 200), "items")); n != 0 {
		t.Errorf("another class sees %d exams", n)
	}
	wantProblem(t, w.child("seberang", "b1", "POST", mine+"/start", typed), 404, "not-found")
	w.exec(`UPDATE flag.feature_flags SET enabled=false WHERE key='exam.screen_exams'`)
	w.openDoor()
	wantProblem(t, w.child("murid", "a1", "GET", studentExams, ""), 403, "exam-off")
}

// Spec 0048: one device, a code that changes, and an exam that locks until the teacher lets the pupil go on.
func TestGuardedExamLocks(t *testing.T) {
	t.Parallel()
	w := newScreenWorld(t)
	must := w.must
	at, plain := w.screenExam()
	mine, firstDevice, secondDevice := ownExam(at), newTab(t), newTab(t)
	w.exec(`UPDATE exam.sitting SET guard='focus'`)
	screen := func() map[string]any {
		return must(w.sends("GET", at+"/progress", "", 0), 200)["screen"].(map[string]any)
	}
	code := screen()["code"].(string)
	if screen()["guard"] != "focus" || code == plain {
		t.Fatalf("a guarded exam shows %v", screen())
	}
	begin := func(device tab, typed string) *httptest.ResponseRecorder {
		return w.child("murid", "a1", "POST", mine+"/start", device.start(at, typed, ""))
	}
	wantProblem(t, begin(firstDevice, plain), 422, "exam-code")
	old := func(minutes int) (out string) {
		if err := w.db.Owner.QueryRow(t.Context(), `SELECT exam.code_at(code,id,guard,now()-make_interval(mins=>$1)) FROM exam.sitting`, minutes).Scan(&out); err != nil {
			t.Fatal(err)
		}
		return out
	}
	wantProblem(t, begin(firstDevice, old(15)), 422, "exam-code")
	room := must(begin(firstDevice, old(5)), 200)
	if e := room["exam"].(map[string]any); e["guard"] != "focus" || e["held"] != false {
		t.Errorf("the pupil hears %v", e)
	}
	sheet, _ := firstDevice.sheet(t, at, room)
	first := rows(sheet, "questions")[0]["id"].(string)
	save := func(device tab) *httptest.ResponseRecorder {
		return w.child("murid", "a1", "PUT", mine+"/answers/"+first, device.answer(at, first, ""))
	}
	report := func(device tab, id, kind, seconds string) map[string]any {
		t.Helper()
		return must(w.child("murid", "a1", "POST", mine+"/presence", device.noticed(at, id, kind, seconds)), 200)
	}
	release := func() *httptest.ResponseRecorder {
		return w.sends("POST", at+"/release", fmt.Sprintf(`{"studentId":"%s"}`, w.students["a1"]), 0)
	}
	wantProblem(t, release(), 409, "exam-state")
	wantProblem(t, save(secondDevice), 409, "exam-moved")

	// The same departure sent twice counts once; copying is noted and locks nothing; the third departure locks.
	one := value.NewID().String()
	report(firstDevice, one, "left", "")
	if now := report(firstDevice, one, "left", "7"); now["leaves"] != float64(1) || now["standing"] != "working" {
		t.Errorf("after one departure %v", now)
	}
	report(firstDevice, value.NewID().String(), "copied", "")
	report(firstDevice, value.NewID().String(), "windowed", "")
	must(save(firstDevice), 204)
	if now := report(firstDevice, value.NewID().String(), "left", ""); now["standing"] != "held" || now["leaves"] != float64(3) {
		t.Errorf("after the third departure %v", now)
	}
	wantProblem(t, save(firstDevice), 409, "exam-held")
	wantProblem(t, begin(firstDevice, ""), 409, "exam-held")
	if err := w.inFamily("a1", true, func(tx pgx.Tx) error {
		_, err := tx.Exec(t.Context(), `UPDATE exam.seat SET held_at=NULL`)
		return err
	}); err == nil {
		t.Error("the database let the pupil unlock their own exam")
	}
	if err := w.inFamily("a1", true, func(tx pgx.Tx) error { _, err := tx.Exec(t.Context(), `SELECT * FROM exam.seat_event`); return err }); err == nil {
		t.Error("a family reads the events")
	}

	// The teacher sees why, lets the pupil go on, and the count begins again.
	seat := func(progress map[string]any) map[string]any {
		for _, p := range rows(progress, "items") {
			if p["studentId"] == w.students["a1"].String() {
				return p["seat"].(map[string]any)
			}
		}
		return nil
	}
	if s := seat(must(w.sends("GET", at+"/progress", "", 0), 200)); s["heldAt"] == nil || s["away"] != float64(3) || s["signals"] != float64(1) || s["connected"] != true {
		t.Errorf("the teacher sees %v", s)
	}
	if s := seat(must(release(), 200)); s["heldAt"] != nil {
		t.Errorf("still locked: %v", s)
	}
	must(save(firstDevice), 204)
	if now := report(firstDevice, value.NewID().String(), "left", ""); now["leaves"] != float64(1) || now["standing"] != "working" {
		t.Errorf("after the release %v", now)
	}

	// Another device takes over only with the teacher, and the first one is out.
	wantProblem(t, begin(secondDevice, ""), 409, "exam-held")
	if now := report(firstDevice, value.NewID().String(), "left", ""); now["standing"] != "moved" {
		t.Errorf("the first device hears %v", now)
	}
	wantProblem(t, w.child("murid", "a1", "POST", mine+"/finish", firstDevice.finish(at)), 409, "exam-moved")
	must(release(), 200)
	must(begin(secondDevice, ""), 200)
	must(save(secondDevice), 204)

	events := at + "/seats/" + w.students["a1"].String() + "/events"
	happened := rows(must(w.sends("GET", events, "", 0), 200), "items")
	kinds := make([]string, 0, len(happened))
	for _, e := range happened {
		kinds = append(kinds, e["kind"].(string))
	}
	if want := []string{"released", "moved", "left", "released", "held", "left", "windowed", "copied", "left"}; !slices.Equal(kinds, want) {
		t.Errorf("events %v, want %v", kinds, want)
	}
	if res := w.child("murid", "a1", "GET", events, ""); res.Code != 400 && res.Code != 403 {
		t.Errorf("a pupil asks for the events: %d", res.Code)
	}
	if n := w.count(`SELECT count(*) FROM audit.entry WHERE action='exam.sitting.release'`); n != 2 {
		t.Errorf("%d releases audited, want 2", n)
	}
}

// FR-014 and FR-015 of spec 0048: the settings file, and an exam that asks for the locked browser.
func TestLockedBrowserExam(t *testing.T) {
	t.Parallel()
	w := newScreenWorld(t)
	at, _ := w.screenExam()
	wantProblem(t, w.sends("GET", "/exam/locked-browser", "", 0), 403, "exam-off")
	w.exec(`INSERT INTO flag.feature_flags(key,unit_id,enabled) VALUES ('exam.locked_browser',$1,true)`, w.unit)
	w.openDoor()
	packed, err := base64.StdEncoding.DecodeString(w.must(w.sends("GET", "/exam/locked-browser", "", 0), 200)["file"].(string))
	if err != nil || !bytes.HasPrefix(packed, []byte{0x1f, 0x8b}) {
		t.Fatalf("not a packed file: %v", err)
	}
	w.exec(`UPDATE exam.sitting SET guard='locked'`)
	code := w.must(w.sends("GET", at+"/progress", "", 0), 200)["screen"].(map[string]any)["code"].(string)
	start := func(proof string) *httptest.ResponseRecorder {
		return w.child("murid", "a1", "POST", ownExam(at)+"/start", newTab(t).start(at, code, proof))
	}
	wantProblem(t, start(""), 409, "exam-browser")
	wantProblem(t, start(strings.Repeat("a", 64)), 409, "exam-browser")
	if n := w.count(`SELECT count(*) FROM exam.seat`); n != 0 {
		t.Errorf("%d seats after refused starts", n)
	}
}

// FR-020 to FR-024 of spec 0048: a picture goes from the bank into a sealed exam, and to nobody who is not taking it.
func TestExamShowsPictures(t *testing.T) {
	t.Parallel()
	w := newScreenWorld(t)
	must, here := w.must, newTab(t)
	png := append([]byte("\x89PNG\r\n\x1a\n"), "gambar segitiga"...)
	send := func(data []byte) *httptest.ResponseRecorder {
		return w.sends("POST", "/exam/files", fmt.Sprintf(`{"data":"%s"}`, b64(data)), 0)
	}
	wantProblem(t, send([]byte("<svg onload=alert(1)>")), 422, "validation-failed")
	file := must(send(png), 201)["id"].(string)
	if again := must(send(png), 201)["id"]; again != file {
		t.Errorf("the same picture is kept twice: %v and %v", file, again)
	}
	if got := must(w.sends("GET", "/exam/files/"+file, "", 0), 200); got["mediaType"] != "image/png" || got["data"] != b64(png) {
		t.Errorf("the teacher gets %v", got)
	}

	subject := ""
	if err := w.db.Owner.QueryRow(t.Context(), `SELECT id::text FROM academic.subject WHERE code='MTK'`).Scan(&subject); err != nil {
		t.Fatal(err)
	}
	options := func(id string) string {
		return fmt.Sprintf(`{"text":"","correct":true,"picture":{"fileId":"%s","alt":"Segitiga"}},{"text":"مثلث","correct":false}`, id)
	}
	wantProblem(t, w.sends("POST", "/exam/questions", `{"items":[`+asked(subject, "choice", "Mana segitiga?", options(value.NewID().String()), false)+`]}`, 0), 422, "validation-failed")
	question := rows(must(w.sends("POST", "/exam/questions", `{"items":[`+asked(subject, "choice", "Mana segitiga?", options(file), false)+`]}`, 0), 201), "items")[0]
	loose := must(send(append(png, '2')), 201)["id"].(string) // in no exam

	at, code := w.screenExam()
	mine := ownExam(at)
	w.exec(`UPDATE exam.paper_item SET frozen=(SELECT jsonb_build_object('kind',kind,'content',content) FROM exam.question WHERE id=$1) WHERE position=1`, question["id"])
	open := func(user, name, id string, x tab) *httptest.ResponseRecorder {
		return w.child(user, name, "POST", mine+"/files/"+id+"/open", x.file(at, id))
	}
	wantProblem(t, open("murid", "a1", file, here), 404, "not-found") // not started
	sheet, _ := here.sheet(t, at, must(w.child("murid", "a1", "POST", mine+"/start", here.start(at, code, "")), 200))
	shown := false
	for _, q := range rows(sheet, "questions") {
		for _, o := range rows(q, "options") {
			if p, ok := o["picture"].(map[string]any); ok {
				shown = p["fileId"] == file && p["alt"] == "Segitiga"
			}
		}
	}
	if !shown {
		t.Errorf("the option has no picture: %v", sheet)
	}
	res := open("murid", "a1", file, here)
	if got := here.opens(t, at, must(res, 200)["sealed"]); !bytes.Equal(got, png) {
		t.Errorf("the pupil opens %q", got)
	}
	wantProblem(t, open("murid", "a1", loose, here), 404, "not-found")
	wantProblem(t, open("murid", "a1", file, newTab(t)), 404, "not-found") // another device
	wantProblem(t, open("teman", "a2", file, here), 404, "not-found")      // a classmate who has not started
	if err := w.inFamily("a1", true, func(tx pgx.Tx) error { _, err := tx.Exec(t.Context(), `SELECT * FROM exam.file`); return err }); err == nil {
		t.Error("a family reads exam.file")
	}
	must(w.child("murid", "a1", "POST", mine+"/finish", here.finish(at)), 200)
	wantProblem(t, open("murid", "a1", file, here), 404, "not-found")
}

// AC-001, AC-002 and AC-008: work handed in on screen.
func TestStudentHandsInWork(t *testing.T) {
	t.Parallel()
	w := newScreenWorld(t)
	must := w.must
	give := func(title, given, due string, onScreen bool) string {
		t.Helper()
		out := must(w.sends("POST", "/learning/assignments", fmt.Sprintf(`{"title":"%s","topic":"pecahan","instructions":"Halaman 12","givenOn":"%s","dueOn":"%s","scored":true,"onScreen":%t,"semesterId":"%s","teachingIds":["%s"]}`, title, given, due, onScreen, w.semester, w.teaching), 0), 201)
		return rows(out, "items")[0]["id"].(string)
	}
	late, screen, paper := give("PR kemarin", "2027-02-08", "2027-02-11", true), give("PR hari ini", "2027-02-10", "2027-02-12", true), give("PR di buku", "2027-02-10", "2027-02-13", false)
	give("PR besok", "2027-02-13", "2027-02-15", true)
	tasks := func(user, name string) map[string]map[string]any {
		t.Helper()
		out := map[string]map[string]any{}
		for _, x := range rows(must(w.child(user, name, "GET", childTasks, ""), 200), "items") {
			out[x["title"].(string)] = x
		}
		return out
	}
	if got := tasks("ibu", "a1"); len(got) != 3 || got["PR hari ini"]["subjectName"] != "Matematika" || got["PR hari ini"]["open"] != true || got["PR di buku"]["open"] != false {
		t.Errorf("the guardian reads %v", got)
	}
	if got := tasks("lain", "b1"); len(got) != 0 {
		t.Errorf("another class reads %v", got)
	}
	hand := func(user, id, text string) *httptest.ResponseRecorder {
		return w.child(user, "a1", "PUT", childTasks+"/"+id+"/answer", fmt.Sprintf(`{"text":"%s"}`, text))
	}
	wantProblem(t, hand("ibu", screen, "Jawaban ibu"), 403, "forbidden")
	if err := w.inFamily("a1", false, func(tx pgx.Tx) error {
		_, err := tx.Exec(t.Context(), `INSERT INTO learning.answer(unit_id,assignment_id,student_id,body,handed_in_at) VALUES(tenancy.family_unit(),$1,tenancy.family_child(),'x',now())`, screen)
		return err
	}); err == nil {
		t.Error("the database let a guardian hand in")
	}
	wantProblem(t, hand("murid", paper, "Tiga perempat"), 409, "learning-closed")
	wantProblem(t, hand("murid", screen, "   "), 422, "validation-failed")
	must(hand("murid", screen, "Setengah"), 200)
	if got := must(hand("murid", screen, "Tiga perempat"), 200); got["state"] != "handed_in" || got["open"] != true {
		t.Errorf("handed in %v", got)
	}
	if got := must(hand("murid", late, "Maaf terlambat"), 200); got["state"] != "late" {
		t.Errorf("a day late is %v", got["state"])
	}

	one := "/learning/assignments/" + screen
	sheet := must(w.sends("GET", one, "", 0), 200)
	var row map[string]any
	for _, p := range rows(sheet, "items") {
		if p["studentId"] == w.students["a1"].String() {
			row = p
		}
	}
	if sent, _ := row["sent"].(map[string]any); sheet["handedIn"] != float64(1) || sheet["unscored"] != float64(1) || row["state"] != "handed_in" || sent["text"] != "Tiga perempat" {
		t.Errorf("the teacher reads %v", sheet)
	}
	if n := rows(must(w.sends("GET", "/learning/assignments?semesterId="+w.semester, "", 0), 200), "items"); n[2]["title"] != "PR hari ini" || n[2]["unscored"] != float64(1) {
		t.Errorf("the list counts %v", n)
	}
	off := `{"title":"PR hari ini","topic":"pecahan","instructions":"","givenOn":"2027-02-10","dueOn":"2027-02-12","scored":true,"onScreen":false}`
	wantProblem(t, w.sends("PUT", one, off, 1), 409, "learning-has-work")
	wantProblem(t, w.sends("POST", one+"/discard", "", 1), 409, "learning-has-work")
	must(w.sends("PATCH", one+"/work", fmt.Sprintf(`{"items":[{"studentId":"%s","state":"handed_in","score":90,"note":"Rapi"}]}`, w.students["a1"]), 1), 200)
	wantProblem(t, hand("murid", screen, "Diganti"), 409, "learning-closed")
	if got := tasks("ibu", "a1")["PR hari ini"]; got["score"] != float64(90) || got["note"] != "Rapi" || got["open"] != false || got["sent"].(map[string]any)["text"] != "Tiga perempat" {
		t.Errorf("after marking the guardian reads %v", got)
	}
	if n := w.count(`SELECT count(*) FROM audit.entry WHERE action='learning.assignment.hand_in' AND actor_kind='student'`); n != 3 {
		t.Errorf("%d entries for handing in, want 3", n)
	}
	if n := w.count(`SELECT count(*) FROM audit.entry WHERE changes::text ~ 'perempat|Setengah|Rapi'`); n != 0 {
		t.Errorf("the trail holds %d texts", n)
	}
}
