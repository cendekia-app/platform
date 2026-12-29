//go:build integration

package integration

import (
	"fmt"
	"log/slog"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/fx"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/event"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules"
)

const keysPath, hooksPath, openPath = "/integration/keys", "/integration/webhooks", "/integration/open"

type integrationWorld struct {
	attendanceWorld
	operator, head string
}

func newIntegrationWorld(t *testing.T) integrationWorld {
	t.Helper()
	w := integrationWorld{attendanceWorld: newAttendanceWorld(t)}
	w.operator, w.head = w.subjects["operator"], w.principal("kepala")
	w.exec(`INSERT INTO flag.feature_flags(key,unit_id,enabled) VALUES ('integration.api',$1,true)`, w.unit)
	return w
}

func keyForm(receiver, expires string, test bool, data ...string) string {
	return fmt.Sprintf(`{"receiver":"%s","purpose":"Kartu anggota","data":["%s"],"test":%t,"expiresOn":"%s"}`, receiver, strings.Join(data, `","`), test, expires)
}

// key asks for a key and has the principal approve it. It returns the key's path and the key.
func (w integrationWorld) key(data ...string) (path, secret string) {
	w.t.Helper()
	made := w.must(w.call(w.operator, "POST", keysPath, keyForm("Perpustakaan Digital", "2027-06-30", false, data...)), 201)
	path = keysPath + "/" + made["key"].(map[string]any)["id"].(string)
	w.must(w.call(w.head, "POST", path+"/approve", ""), 200)
	return path, made["secret"].(string)
}

// program asks the open API as another system does: with a key and without a session.
func (w integrationWorld) program(path, secret string) *httptest.ResponseRecorder {
	w.t.Helper()
	w.last.Store("program: " + path)
	req := httptest.NewRequestWithContext(w.t.Context(), "GET", "/api/v1"+openPath+path, nil)
	if secret != "" {
		req.Header.Set("X-API-Key", secret)
	}
	rec := httptest.NewRecorder()
	w.router.ServeHTTP(rec, req)
	return rec
}

// AC-001: two people decide on a key, and nobody finds it in the database.
func TestAKeyNeedsTwoPeople(t *testing.T) {
	t.Parallel()
	w := newIntegrationWorld(t)
	form := keyForm("Perpustakaan Digital", "2027-06-30", false, "students", "classes")
	first := w.call(w.operator, "POST", keysPath, form, "Idempotency-Key", "one")
	made := w.must(first, 201)
	key, secret := made["key"].(map[string]any), made["secret"].(string)
	path := keysPath + "/" + key["id"].(string)
	if key["state"] != "waiting" || key["mine"] != true || key["askedBy"] != "Staf operator" || !strings.HasSuffix(secret, key["tail"].(string)) || first.Header().Get("Cache-Control") != "private, no-store" {
		t.Errorf("made %v", made)
	}
	again := w.must(w.call(w.operator, "POST", keysPath, form, "Idempotency-Key", "one"), 201)
	if again["key"].(map[string]any)["id"] != key["id"] || again["secret"] == secret {
		t.Errorf("a retry made %v", again)
	}
	w.refused(w.program("/school", secret), 401, "key-invalid") // the answer nobody got
	secret = again["secret"].(string)
	w.refused(w.program("/school", secret), 401, "key-invalid") // waits
	w.refused(w.call(w.operator, "POST", keysPath, keyForm("Lain", "2027-06-30", false, "classes"), "Idempotency-Key", "one"), 422, "idempotency-key-reused")

	for _, who := range []string{w.operator, w.subjects["homeroom_a"], w.subjects["treasurer"]} {
		if rec := w.call(who, "POST", path+"/approve", ""); rec.Code != 403 {
			t.Errorf("approved by the wrong person: %d", rec.Code)
		}
	}
	w.exec(`INSERT INTO access.membership_role(unit_id,account_id,role) VALUES ($1,$2,'principal')`, w.unit, w.operator)
	w.refused(w.call(w.operator, "POST", path+"/approve", ""), 403, "same-person")
	approved := w.must(w.call(w.head, "POST", path+"/approve", ""), 200)
	if approved["state"] != "active" || approved["approvedBy"] != "Staf kepala" || approved["mine"] != false {
		t.Errorf("approved %v", approved)
	}
	w.refused(w.call(w.head, "POST", path+"/approve", ""), 409, "key-state")
	w.must(w.program("/school", secret), 200)
	w.refused(w.call(w.operator, "POST", keysPath, form, "Idempotency-Key", "one"), 422, "idempotency-key-reused") // decided: no second key

	for _, table := range []string{"integration.api_key", "integration.api_call", "audit.entry"} {
		if n := w.count(`SELECT count(*) FROM `+table+` t WHERE t::text LIKE '%'||$1||'%'`, secret[9:]); n != 0 {
			t.Errorf("%s holds the key", table)
		}
	}
	if strings.Contains(w.logs.String(), secret[9:]) {
		t.Error("the log holds the key")
	}
	if n := w.count(`SELECT count(*) FROM audit.entry WHERE action LIKE 'integration.key.%' AND unit_id=$1`, w.unit); n != 2 {
		t.Errorf("%d audit entries, want the request and the approval", n)
	}
	if rec := w.call(w.subjects["teller"], "GET", keysPath, ""); rec.Code != 403 {
		t.Errorf("a teller reads the keys: %d", rec.Code)
	}
}

// AC-002: every key that does not work gets one answer.
func TestEveryWrongKeyGetsOneAnswer(t *testing.T) {
	t.Parallel()
	w := newIntegrationWorld(t)
	path, secret := w.key("classes")
	want := w.program("/school", "")
	w.refused(want, 401, "key-invalid")
	same := func(name, token string) {
		t.Helper()
		if rec := w.program("/school", token); rec.Code != want.Code || rec.Body.String() != want.Body.String() {
			t.Errorf("%s: %d %s", name, rec.Code, rec.Body)
		}
	}
	same("unknown", secret[:len(secret)-2]+"zz")
	same("not a key", "abc")
	w.must(w.program("/school", secret), 200)
	w.must(w.call(w.operator, "POST", path+"/revoke", ""), 200)
	same("ended", secret)
	w.refused(w.call(w.head, "POST", path+"/revoke", ""), 409, "key-state")

	_, other := w.key("classes")
	w.clock.now = w.clock.now.AddDate(0, 5, 0)
	same("expired", other)
	w.clock.now = w.clock.now.AddDate(0, -5, 0)
	w.must(w.program("/school", other), 200)
	off := value.NewID() // a school without the flag
	w.exec(`DELETE FROM integration.api_call`)
	w.exec(`UPDATE integration.api_key SET unit_id=$1 WHERE ended_at IS NULL`, off)
	same("off", other)
}

// BR-005: staff of a school without the flag get no further.
func TestIntegrationsAreOffByDefault(t *testing.T) {
	t.Parallel()
	w := newAttendanceWorld(t)
	for _, path := range []string{keysPath, hooksPath} {
		w.refused(w.call(w.subjects["operator"], "GET", path, ""), 409, "integration-off")
	}
	w.refused(w.call(w.subjects["operator"], "POST", keysPath, keyForm("a", "2027-06-30", true, "classes")), 409, "integration-off")
}

// AC-003, AC-004 and AC-006: a key reads its own school, only what it was given for, and the school sees that it did.
func TestAKeyReadsItsOwnSchool(t *testing.T) {
	t.Parallel()
	w := newIntegrationWorld(t)
	w.policy("calendar_confirmed", `{"boolean":true}`, "2027-01-04")
	path, secret := w.key("classes", "students", "attendance")
	const day = "2027-02-12"
	p := w.preview("homeroom_a", "homeroom_a", day)
	w.must(w.call(w.subjects["homeroom_a"], "POST", "/attendance/registers", w.body("homeroom_a", day, p["basis"], "", w.mark("a1", "sakit", false), w.mark("a2", "hadir", false), w.mark("desk", "hadir", false))), 201)

	school := w.must(w.program("/school", secret), 200)
	if school["id"] != w.unit.String() || school["schoolYear"] != "2026/2027" || school["semester"] != float64(2) {
		t.Errorf("school %v", school)
	}
	classes := rows(w.must(w.program("/class-groups", secret), 200), "items")
	if len(classes) != 2 || classes[0]["name"] != "7A" || classes[0]["grade"] != "Seven" {
		t.Errorf("classes %v", classes)
	}
	seven := "/class-groups/" + w.classes["homeroom_a"].String()
	pupils := rows(w.must(w.program(seven+"/students", secret), 200), "items")
	if len(pupils) != 3 || pupils[0]["name"] != "Siswa a1" || pupils[0]["nis"] != "1a1" || pupils[0]["status"] != "active" || len(pupils[0]) != 4 {
		t.Errorf("students %v", pupils)
	}
	days := w.must(w.program("/school-days?from=2027-02-08&to=2027-02-14", secret), 200)
	if days["confirmed"] != true || len(days["days"].([]any)) < 5 {
		t.Errorf("school days %v", days)
	}
	away := rows(w.must(w.program(seven+"/absences?from="+day+"&to="+day, secret), 200), "items")
	sick := 0.0
	for _, a := range away {
		sick += a["sick"].(float64)
		if a["studentId"] == w.students["a1"].String() && a["sick"] != float64(1) {
			t.Errorf("a1 was sick: %v", a)
		}
	}
	if len(away) != 3 || sick != 1 {
		t.Errorf("absences %v", away)
	}
	w.refused(w.program(seven+"/absences?from="+day+"&to=2027-02-01", secret), 422, "validation-failed")

	other, year, grade, class := value.NewID(), value.NewID(), value.NewID(), value.NewID()
	seedOrgUnits(t, w.db.Owner, value.NewID(), other)
	w.exec(`INSERT INTO roster.school_year(id,unit_id,name,starts_on,ends_on,status) VALUES ($1,$2,'2026/2027','2026-07-01','2027-06-30','active')`, year, other)
	w.exec(`INSERT INTO roster.grade_level(id,unit_id,code,name,position) VALUES ($1,$2,'seven','Seven',7)`, grade, other)
	w.exec(`INSERT INTO roster.class_group(id,unit_id,school_year_id,grade_level_id,name) VALUES ($1,$2,$3,$4,'7Z')`, class, other, year, grade)
	for _, what := range []string{"/students", "/absences?from=" + day + "&to=" + day} {
		w.refused(w.program("/class-groups/"+class.String()+what, secret), 404, "not-found")
		w.refused(w.program("/class-groups/"+value.NewID().String()+what, secret), 404, "not-found")
	}

	_, narrow := w.key("classes")
	w.refused(w.program(seven+"/students", narrow), 403, "key-lacks-data")
	w.refused(w.program(seven+"/absences?from="+day+"&to="+day, narrow), 403, "key-lacks-data")

	calls := rows(w.must(w.call(w.head, "GET", path+"/calls", ""), 200), "items")
	if len(calls) != 10 || calls[len(calls)-1]["operation"] != "readOpenSchool" || calls[0]["status"] != float64(404) {
		t.Errorf("%d calls: %v", len(calls), calls)
	}
	if n := w.count(`SELECT count(*) FROM integration.api_call c WHERE c::text ~ 'Siswa|2027-02-01|class-groups'`); n != 0 {
		t.Errorf("%d calls say what was read", n)
	}
	for _, k := range rows(w.must(w.call(w.operator, "GET", keysPath, ""), 200), "items") {
		if k["lastUsedOn"] != day {
			t.Errorf("last use %v", k["lastUsedOn"])
		}
	}
	w.refused(w.call(w.head, "GET", keysPath+"/"+value.NewID().String()+"/calls", ""), 404, "not-found")
}

// AC-005 and NFR-002: a test key reads the sample and nothing of the school. Wrong keys and a runaway program are slowed down.
func TestATestKeyAndTheLimits(t *testing.T) {
	t.Parallel()
	w := newIntegrationWorld(t)
	secret := w.must(w.call(w.operator, "POST", keysPath, keyForm("Pengembang", "2027-06-30", true, "classes", "students")), 201)["secret"].(string)
	if school := w.must(w.program("/school", secret), 200); school["id"] == w.unit.String() || school["name"] != "SD Contoh Cendekia" {
		t.Errorf("a test key read %v", school)
	}
	w.refused(w.program("/class-groups/"+w.classes["homeroom_a"].String()+"/students", secret), 404, "not-found")
	if n := w.count(`SELECT count(*) FROM integration.api_call`); n != 0 {
		t.Errorf("%d calls of a test key are kept", n)
	}
	for range 118 {
		w.must(w.program("/school", secret), 200)
	}
	over := w.program("/school", secret)
	w.refused(over, 429, "rate-limited")
	if over.Header().Get("Retry-After") == "" {
		t.Error("no Retry-After")
	}
	for range 30 {
		w.refused(w.program("/school", "wrong"), 401, "key-invalid")
	}
	w.refused(w.program("/school", "wrong"), 429, "rate-limited")
	w.clock.now = w.clock.now.Add(time.Minute)
	w.must(w.program("/school", secret), 200)
}

// deliver hands every waiting event to the handlers of the worker.
func (w integrationWorld) deliver() {
	w.t.Helper()
	mods := make([]fx.Option, 0, len(servingModules)+2)
	mods = append(mods, modules.BindRelations, fx.Replace(fx.Annotate(w.clock, fx.As(new(value.Clock)))))
	for _, m := range servingModules {
		mods = append(mods, m)
	}
	log := slog.New(slog.NewJSONHandler(w.logs, nil))
	relay := event.Relay{Log: log, Schemas: []string{"people", "roster"}}
	worker := fx.New(app.Kernel(w.t.Context(), testConfig(w.db.WorkerURL), log), fx.NopLogger, testAuth, fx.Options(mods...), fx.Populate(&relay.Bus))
	if err := worker.Start(w.t.Context()); err != nil {
		w.t.Fatal(err)
	}
	defer func() { _ = worker.Stop(w.t.Context()) }()
	pool, err := pgxpool.New(w.t.Context(), w.db.WorkerURL)
	if err != nil {
		w.t.Fatal(err)
	}
	defer pool.Close()
	relay.Pool = pool
	for n := 1; n > 0; {
		if n, err = relay.RunOnce(w.t.Context()); err != nil {
			w.t.Fatal(err)
		}
	}
}

// AC-007: what happens to a student waits for each address that asked for it, with IDs only.
func TestStudentEventsWaitForTheirWebhooks(t *testing.T) {
	t.Parallel()
	w := newIntegrationWorld(t)
	w.deliver() // what happened before anybody listened
	w.refused(w.call(w.operator, "POST", hooksPath, `{"address":"https://localhost/x","events":["student.created"]}`), 422, "address-forbidden")
	w.refused(w.call(w.operator, "POST", hooksPath, `{"address":"http://contoh.id/x","events":["student.created"]}`), 422, "address-forbidden")
	const form = `{"address":"https://belajar.contoh.sch.id/hook","events":["student.created","student.class_changed"]}`
	made := w.must(w.call(w.operator, "POST", hooksPath, form, "Idempotency-Key", "one"), 201)
	if again := w.must(w.call(w.operator, "POST", hooksPath, form, "Idempotency-Key", "one"), 201); again["secret"] != made["secret"] {
		t.Error("a retry has another secret")
	}
	w.refused(w.call(w.operator, "POST", hooksPath, `{"address":"https://belajar.contoh.sch.id/hook","events":["student.status_changed"]}`, "Idempotency-Key", "one"), 422, "idempotency-key-reused")
	hook := hooksPath + "/" + made["webhook"].(map[string]any)["id"].(string)
	w.must(w.call(w.operator, "POST", hooksPath, `{"address":"https://lain.contoh.sch.id/hook","events":["student.status_changed"]}`), 201)
	stopped := w.must(w.call(w.operator, "POST", hooksPath, `{"address":"https://henti.contoh.sch.id/hook","events":["student.created"]}`), 201)["webhook"].(map[string]any)["id"].(string)
	w.must(w.call(w.operator, "POST", hooksPath+"/"+stopped+"/switch", `{"on":false}`), 200)
	w.refused(w.call(w.operator, "POST", hooksPath+"/"+stopped+"/test", ""), 409, "webhook-stopped")
	if rec := w.call(w.head, "POST", hook+"/test", ""); rec.Code != 403 {
		t.Errorf("the principal tested an address: %d", rec.Code)
	}
	if n := w.count(`SELECT count(*) FROM integration.webhook w WHERE w::text LIKE '%'||$1||'%'`, made["secret"].(string)[6:]); n != 0 {
		t.Error("the table holds the signing secret")
	}

	student := w.id(w.must(w.call(w.operator, "POST", "/people/students", `{"fullName":"Siswa Baru","nis":"n1","gender":"male","birthDate":"2012-03-04","admission":{"kind":"new"}}`), 201))
	var semester string
	if err := w.db.Owner.QueryRow(t.Context(), `SELECT id::text FROM roster.semester WHERE unit_id=$1 AND number=2`, w.unit).Scan(&semester); err != nil {
		t.Fatal(err)
	}
	class := w.classes["homeroom_b"].String()
	w.must(w.call(w.operator, "POST", "/roster/enrolments", fmt.Sprintf(`{"studentId":"%s","semesterId":"%s","classGroupId":"%s","effectiveFrom":"2027-02-12"}`, student, semester, class)), 201)
	w.deliver()
	w.deliver() // a redelivered event adds nothing

	got := map[string]string{}
	all, err := w.db.Owner.Query(t.Context(), `SELECT w.address||' '||v.event_type, v.data::text FROM integration.webhook_delivery v JOIN integration.webhook w ON w.id=v.webhook_id`)
	if err != nil {
		t.Fatal(err)
	}
	for all.Next() {
		var where, data string
		if err := all.Scan(&where, &data); err != nil {
			t.Fatal(err)
		}
		got[where] = data
	}
	want := map[string]string{
		"https://belajar.contoh.sch.id/hook student.created":       fmt.Sprintf(`{"studentId": "%s"}`, student),
		"https://belajar.contoh.sch.id/hook student.class_changed": fmt.Sprintf(`{"studentId": "%s", "classGroupId": "%s"}`, student, class),
	}
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Errorf("waiting %v\nwant    %v", got, want)
	}
	list := rows(w.must(w.call(w.head, "GET", hook+"/deliveries", ""), 200), "items")
	if len(list) != 2 || list[0]["outcome"] != "pending" || !strings.HasPrefix(list[0]["id"].(string), "msg_") {
		t.Errorf("deliveries %v", list)
	}
	if test := w.must(w.call(w.operator, "POST", hook+"/test", ""), 200); test["event"] != "webhook.test" || test["outcome"] != "pending" {
		t.Errorf("test message %v", test)
	}
}
