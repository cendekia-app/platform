//go:build integration

package integration

import (
	"fmt"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// governanceWorld is an office (second) and two schools (first and hidden) with one principal. today is 12 February 2027.
type governanceWorld struct{ foundationWorld }

func newGovernanceWorld(t *testing.T) *governanceWorld {
	t.Helper()
	w := &governanceWorld{newFoundationWorld(t)}
	w.exec(`UPDATE org.unit SET level='office' WHERE id=$1`, w.second)
	for _, u := range []value.ID{w.first, w.second, w.hidden} {
		w.exec(`INSERT INTO flag.feature_flags(key,unit_id,enabled) VALUES ('consolidation.governance',$1,true)`, u)
		if u != w.first {
			w.exec(`INSERT INTO access.membership(unit_id,account_id,foundation_id,read_only) VALUES ($1,$2,$3,false)`, u, w.head, w.foundation)
			w.exec(`INSERT INTO access.membership_role(unit_id,account_id,role) VALUES ($1,$2,'principal')`, u, w.head)
		}
	}
	return w
}

// change writes as the principal of a unit at the version of a record.
func (w *governanceWorld) change(unit value.ID, method, path string, record map[string]any, body string, want int) map[string]any {
	w.t.Helper()
	w.unit = unit
	return w.must(w.call(w.head, method, path, body, "If-Match", fmt.Sprintf(`"%v"`, record["version"])), want)
}

func (w *governanceWorld) add(unit value.ID, path, key, body string, want int) map[string]any {
	w.t.Helper()
	w.unit = unit
	return w.must(w.call(w.post(w.head, path, key, body)), want)
}

func (w *governanceWorld) list(unit value.ID, path string) []map[string]any {
	w.t.Helper()
	w.unit = unit
	return rows(w.must(w.call(w.head, "GET", path, ""), 200), "items")
}

// raw writes in the database as one unit, past the service, and undoes it.
func (w *governanceWorld) raw(unit value.ID, query string) (int64, error) {
	w.t.Helper()
	pool, err := pgxpool.New(w.t.Context(), w.db.AppURL)
	if err != nil {
		w.t.Fatal(err)
	}
	defer pool.Close()
	tx, err := pool.Begin(w.t.Context())
	if err != nil {
		w.t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(w.t.Context()) }()
	if _, err := tx.Exec(w.t.Context(), `SELECT set_config('app.unit_id',$1,true),set_config('app.unit_ids',$1,true),set_config('app.tenant_foundation_id',$2,true)`, unit.String(), w.foundation.String()); err != nil {
		w.t.Fatal(err)
	}
	tag, err := tx.Exec(w.t.Context(), query)
	return tag.RowsAffected(), err
}

// rawRefused expects the database itself to refuse a write.
func (w *governanceWorld) rawRefused(unit value.ID, query string) {
	w.t.Helper()
	if n, err := w.raw(unit, query); err == nil {
		w.t.Errorf("the database changed %d rows for %s", n, query)
	}
}

func (w *governanceWorld) governance() map[string]any {
	w.t.Helper()
	return w.must(w.read(w.board, "/consolidation/foundation/governance", w.foundation), 200)
}

// AC-001: the office keeps the profile, the board reads it and a school does not.
func TestFoundationProfile(t *testing.T) {
	t.Parallel()
	w := newGovernanceWorld(t)
	const path = "/consolidation/profile"
	const body = `{"deed":{"number":"12","on":"2010-05-04"},"decree":{"number":"AHU-1"},"taxNumber":"012345678901234","address":"Jl. Contoh 1","phone":"0231 123456","email":"kantor@example.test","website":"",
 "members":[{"organ":"management","name":"Hasan","position":" Ketua ","from":"2022-03-01","until":"2027-02-28"}]}`
	if w.governance()["profile"] != nil {
		t.Error("the board reads a profile nobody wrote")
	}
	w.unit = w.second
	empty := w.must(w.call(w.head, "GET", path, ""), 200)
	saved := w.change(w.second, "PUT", path, empty, body, 200)
	if m := rows(saved, "members"); len(m) != 1 || m[0]["position"] != "Ketua" || saved["today"] != "2027-02-12" {
		t.Errorf("saved = %v", saved)
	}
	w.change(w.second, "PUT", path, empty, body, 412)
	w.change(w.second, "PUT", path, saved, strings.Replace(body, "2027-02-28", "2021-02-28", 1), 422)
	w.change(w.second, "PUT", path, saved, body, 200)
	w.unit = w.first
	w.refused(w.call(w.head, "GET", path, ""), 409, "office-only")
	w.refused(w.call(w.treasurer, "GET", path, ""), 403, "forbidden")
	if seen := w.governance()["profile"].(map[string]any); seen["taxNumber"] != "012345678901234" {
		t.Errorf("the board reads %v", seen)
	}
	w.refused(w.read(w.head, "/consolidation/foundation/governance", w.foundation), 403, "forbidden")
}

// AC-002: a policy goes to the schools it names, each confirms once, and its text never changes.
func TestFoundationPolicy(t *testing.T) {
	t.Parallel()
	w := newGovernanceWorld(t)
	const path = "/consolidation/policies"
	const body = `{"title":"Tata tertib kas","number":"01/YCH/2027","body":"Kas dihitung dua orang.","startsOn":"2027-03-01"}`
	w.add(w.first, path, "own", body, 409)
	draft := w.add(w.second, path, "new", body, 201)
	one := path + "/" + draft["id"].(string)
	if again := w.add(w.second, path, "new", body, 201); again["id"] != draft["id"] {
		t.Errorf("a retry wrote another policy: %v", again)
	}
	w.add(w.second, path, "new", strings.Replace(body, "dua", "tiga", 1), 422)
	draft = w.change(w.second, "PUT", one, draft, strings.Replace(body, "dua orang", "dua orang setiap hari", 1), 200)
	if len(w.list(w.first, path)) != 0 || len(rows(w.governance(), "policies")) != 0 {
		t.Error("a draft left the office")
	}
	w.change(w.second, "POST", one+"/issue", draft, fmt.Sprintf(`{"schoolIds":["%s"]}`, value.NewID()), 422)
	issued := w.change(w.second, "POST", one+"/issue", draft, fmt.Sprintf(`{"schoolIds":["%s","%s"]}`, w.first, w.first), 200)
	w.change(w.second, "PUT", one, issued, body, 409)

	w.unit = w.first
	w.refused(w.call(w.treasurer, "POST", one+"/confirm", "", "If-Match", `"3"`), 403, "forbidden")
	got := w.list(w.first, path)
	if len(got) != 1 || !strings.Contains(got[0]["body"].(string), "setiap hari") {
		t.Fatalf("the school reads %v", got)
	}
	for range 2 {
		if done := w.change(w.first, "POST", one+"/confirm", got[0], "", 200); rows(done, "receipts")[0]["confirmedOn"] != "2027-02-12" {
			t.Errorf("confirmed = %v", done)
		}
	}
	if len(w.list(w.hidden, path)) != 0 {
		t.Error("a school reads a policy that did not go to it")
	}
	w.change(w.hidden, "POST", one+"/confirm", got[0], "", 404)
	if seen := rows(w.governance(), "policies"); len(seen) != 1 || rows(seen[0], "receipts")[0]["confirmedOn"] != "2027-02-12" {
		t.Errorf("the board reads %v", seen)
	}
	if n, err := w.raw(w.first, `UPDATE consolidation.policy SET title='x',version=version+1`); n != 0 {
		t.Errorf("a school changed %d policies (%v)", n, err)
	}
	gone := w.change(w.second, "POST", one+"/withdraw", issued, `{"reason":"Diganti aturan baru"}`, 200)
	if again := w.list(w.first, path); again[0]["state"] != "withdrawn" || gone["reason"] != "Diganti aturan baru" {
		t.Errorf("withdrawn = %v", again)
	}
	w.change(w.second, "POST", one+"/withdraw", gone, `{"reason":"Lagi"}`, 409)
	w.quiet("Kas dihitung", "Diganti aturan")
}

// quiet checks that the audit log of the office does not carry a text.
func (w *governanceWorld) quiet(texts ...string) {
	w.t.Helper()
	var trail string
	if err := w.db.Owner.QueryRow(w.t.Context(), `SELECT string_agg(e::text,' ') FROM audit.entry e WHERE action LIKE 'consolidation.%'`).Scan(&trail); err != nil {
		w.t.Fatal(err)
	}
	for _, text := range texts {
		if strings.Contains(trail, text) {
			w.t.Errorf("the audit log carries %q", text)
		}
	}
}

// AC-003: a finding goes back and forth until the office accepts it, and only its own school sees it.
func TestInternalAudit(t *testing.T) {
	t.Parallel()
	w := newGovernanceWorld(t)
	const path = "/consolidation/audits"
	plan := func(starts string) string {
		return fmt.Sprintf(`{"schoolId":"%s","subject":"Kas sekolah","checkedFrom":"2026-07-01","checkedTo":"2026-12-31","startsOn":"%s","endsOn":"2027-03-05","lead":"Hasan"}`, w.first, starts)
	}
	const finding = `{"title":"Kas tidak dihitung","condition":"Rahasia kondisi","criterion":"Dihitung tiap hari","cause":"","effect":"","recommendation":"Hitung tiap sore","weight":"high","dueOn":"2027-02-20"}`
	w.add(w.first, path, "own", plan("2027-02-10"), 409)
	audit := w.add(w.second, path, "plan", plan("2027-03-01"), 201)
	one := path + "/" + audit["id"].(string)
	if len(w.list(w.first, path)) != 0 {
		t.Error("the school knows about an audit that has not begun")
	}
	w.unit = w.first
	w.must(w.call(w.head, "GET", one, ""), 404)
	audit = w.change(w.second, "PUT", one, audit, plan("2027-02-10"), 200)
	f := w.add(w.second, one+"/findings", "f1", finding, 201)
	at := "/consolidation/findings/" + f["id"].(string)
	if seen := w.list(w.first, path); len(seen) != 1 || len(rows(seen[0], "findings")) != 0 {
		t.Errorf("the school reads a draft: %v", seen)
	}
	w.change(w.first, "POST", at+"/answer", f, `{"answer":"Sudah"}`, 404)
	w.change(w.second, "POST", one+"/close", audit, `{"conclusion":"Baik"}`, 409)
	f = w.change(w.second, "POST", at+"/send", f, "", 200)
	w.change(w.second, "PUT", at, f, finding, 409)
	w.change(w.second, "POST", at+"/answer", f, `{"answer":"Sudah"}`, 404)
	w.change(w.hidden, "POST", at+"/answer", f, `{"answer":"Sudah"}`, 404)
	if len(w.list(w.hidden, path)) != 0 {
		t.Error("another school reads the audit")
	}
	w.unit = w.first
	w.refused(w.call(w.treasurer, "POST", at+"/answer", `{"answer":"Sudah"}`, "If-Match", fmt.Sprintf(`"%v"`, f["version"])), 403, "forbidden")
	// Past the service, a school can neither accept its own finding nor change its words.
	w.rawRefused(w.first, `UPDATE consolidation.finding SET state='accepted',answer='x',answered_on='2027-02-12',version=version+1`)
	w.rawRefused(w.first, `UPDATE consolidation.finding SET state='answered',answer='x',answered_on='2027-02-12',weight='low',version=version+1`)

	f = w.change(w.first, "POST", at+"/answer", f, `{"answer":"Dihitung tiap sore"}`, 200)
	w.change(w.first, "POST", at+"/decide", f, `{"accept":true,"reason":""}`, 409)
	w.change(w.second, "POST", at+"/decide", f, `{"accept":false,"reason":" "}`, 422)
	f = w.change(w.second, "POST", at+"/decide", f, `{"accept":false,"reason":"Kirim berita acaranya"}`, 200)
	f = w.change(w.first, "POST", at+"/answer", f, `{"answer":"Berita acara di map kas"}`, 200)
	w.change(w.second, "POST", one+"/close", audit, `{"conclusion":"Baik"}`, 409)
	f = w.change(w.second, "POST", at+"/decide", f, `{"accept":true,"reason":""}`, 200)
	if f["state"] != "accepted" || f["late"] != false {
		t.Errorf("accepted = %v", f)
	}
	draft := w.add(w.second, one+"/findings", "f2", finding, 201)
	w.change(w.second, "POST", "/consolidation/findings/"+draft["id"].(string)+"/withdraw", draft, `{"reason":"Salah tulis"}`, 200)
	closed := w.change(w.second, "POST", one+"/close", audit, `{"conclusion":"Kas sudah tertib"}`, 200)
	if closed["closedOn"] != "2027-02-12" {
		t.Errorf("closed = %v", closed)
	}
	w.add(w.second, one+"/findings", "f3", finding, 409)
	seen := w.list(w.first, path)
	board := rows(w.governance(), "audits")
	if len(rows(seen[0], "findings")) != 1 || len(rows(board[0], "findings")) != 1 || board[0]["conclusion"] != "Kas sudah tertib" {
		t.Errorf("school = %v, board = %v", seen, board)
	}
	w.quiet("Rahasia kondisi", "Dihitung tiap sore", "Berita acara", "Kas sudah tertib")
}

// BR-002 for the board: it reads nothing about a school outside its own membership.
func TestBoardReadsOnlyItsSchools(t *testing.T) {
	t.Parallel()
	w := newGovernanceWorld(t)
	w.exec(`DELETE FROM access.membership_role WHERE unit_id=$1 AND account_id=$2`, w.hidden, w.board)
	w.exec(`DELETE FROM access.membership WHERE unit_id=$1 AND account_id=$2`, w.hidden, w.board)
	issue := func(key string, schools ...value.ID) {
		draft := w.add(w.second, "/consolidation/policies", strings.ReplaceAll(key, " ", "-"), fmt.Sprintf(`{"title":"%s","number":"","body":"Isi","startsOn":"2027-03-01"}`, key), 201)
		ids := make([]string, len(schools))
		for i, s := range schools {
			ids[i] = `"` + s.String() + `"`
		}
		w.change(w.second, "POST", "/consolidation/policies/"+draft["id"].(string)+"/issue", draft, `{"schoolIds":[`+strings.Join(ids, ",")+`]}`, 200)
	}
	issue("Untuk dua", w.first, w.hidden)
	issue("Untuk satu", w.hidden)
	for _, school := range []value.ID{w.first, w.hidden} {
		w.add(w.second, "/consolidation/audits", school.String(), fmt.Sprintf(`{"schoolId":"%s","subject":"Kas","checkedFrom":"2026-07-01","checkedTo":"2026-12-31","startsOn":"2027-02-10","endsOn":"2027-03-05","lead":"Hasan"}`, school), 201)
	}
	seen := w.governance()
	if p := rows(seen, "policies"); len(p) != 1 || p[0]["title"] != "Untuk dua" || len(rows(p[0], "receipts")) != 1 {
		t.Errorf("policies = %v", p)
	}
	if a := rows(seen, "audits"); len(a) != 1 || a[0]["schoolId"] != w.first.String() {
		t.Errorf("audits = %v", a)
	}
}

// FR-023: an audit cannot close while somebody is writing a finding into it, and a confirmation is recorded once.
func TestGovernanceAtTheSameMoment(t *testing.T) {
	t.Parallel()
	w := newGovernanceWorld(t)
	audit := w.add(w.second, "/consolidation/audits", "plan", fmt.Sprintf(`{"schoolId":"%s","subject":"Kas","checkedFrom":"2026-07-01","checkedTo":"2026-12-31","startsOn":"2027-02-10","endsOn":"2027-03-05","lead":"Hasan"}`, w.first), 201)
	one := "/consolidation/audits/" + audit["id"].(string)
	// Another request holds the audit: it adds a finding and commits later.
	other, err := w.db.Owner.Begin(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = other.Rollback(t.Context()) }()
	if _, err := other.Exec(t.Context(), `SELECT FROM consolidation.audit WHERE id=$1 FOR UPDATE`, audit["id"]); err != nil {
		t.Fatal(err)
	}
	if _, err := other.Exec(t.Context(), `INSERT INTO consolidation.finding(id,audit_id,unit_id,foundation_id,school_id,title,condition,criterion,recommendation,weight,due_on,submission_key)
 VALUES (gen_random_uuid(),$1,$2,$3,$4,'a','b','c','d','low','2027-03-01','k')`, audit["id"], w.second, w.foundation, w.first); err != nil {
		t.Fatal(err)
	}
	w.unit = w.second
	closing := make(chan *httptest.ResponseRecorder)
	go func() {
		closing <- w.call(w.head, "POST", one+"/close", `{"conclusion":"Baik"}`, "If-Match", `"1"`)
	}()
	waitForLock(t, w.db.Owner)
	if err := other.Commit(t.Context()); err != nil {
		t.Fatal(err)
	}
	w.refused(<-closing, 409, "findings-open")

	draft := w.add(w.second, "/consolidation/policies", "p", `{"title":"Kas","number":"","body":"Isi","startsOn":"2027-03-01"}`, 201)
	policy := "/consolidation/policies/" + draft["id"].(string)
	w.change(w.second, "POST", policy+"/issue", draft, fmt.Sprintf(`{"schoolIds":["%s"]}`, w.first), 200)
	w.unit = w.first
	var both sync.WaitGroup
	for range 4 {
		both.Go(func() { w.call(w.head, "POST", policy+"/confirm", "", "If-Match", `"2"`) })
	}
	both.Wait()
	var n int
	if err := w.db.Owner.QueryRow(t.Context(), `SELECT count(*) FROM audit.entry WHERE action='consolidation.policy.confirm'`).Scan(&n); err != nil || n != 1 {
		t.Errorf("confirmed %d times in the audit log (%v)", n, err)
	}
}
