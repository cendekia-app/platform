//go:build integration

package integration

import (
	"context"
	"fmt"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// qualityWorld is a private school of a level on 12 February 2027.
type qualityWorld struct {
	reportWorld
	treasurer string
}

func newQualityWorld(t *testing.T, level string) *qualityWorld {
	t.Helper()
	w := &qualityWorld{reportWorld: newReportWorld(t, "quality")}
	w.treasurer = w.subjects["treasurer"]
	w.exec(`INSERT INTO flag.feature_flags(key,unit_id,enabled) VALUES ('quality.leadership',$1,true)`, w.unit)
	w.exec(`UPDATE org.unit SET level=$2 WHERE id=$1`, w.unit, level)
	return w
}

// do moves a plan or an evaluation one step at a version.
func (w *qualityWorld) do(who, path string, version int, body string) *httptest.ResponseRecorder {
	return w.call(who, "POST", "/quality"+path, body, "If-Match", fmt.Sprintf("%q", fmt.Sprint(version)))
}

const (
	booksItem = `{"component":"library","name":"Buku teks","books":true,"quantity":10,"unit":"buah","price":10000,"firstMonth":1,"lastMonth":1}`
	netItem   = `{"component":"utilities","name":"Internet rahasia","books":false,"quantity":1,"unit":"bulan","price":50000,"firstMonth":1,"lastMonth":4}`
)

// planned adds a grant of 1.000.000 with books for 100.000 and internet for 200.000.
func (w *qualityWorld) planned(programme string) map[string]any {
	w.t.Helper()
	made := w.must(w.call(w.post(w.treasurer, "/quality/grants", "grant-"+programme, `{"year":2027,"programme":"`+programme+`","stateSchool":false,"granted":1000000,"carried":0}`)), 201)
	return w.must(w.call(w.put(w.treasurer, w.of(made)+"/items", 1, `{"items":[`+booksItem+`,`+netItem+`]}`)), 200)
}

func (w *qualityWorld) of(grant map[string]any) string {
	return "/quality/grants/" + grant["id"].(string)
}

func (w *qualityWorld) approved() map[string]any {
	w.t.Helper()
	return w.approve(w.planned("regular"))
}

func (w *qualityWorld) approve(g map[string]any) map[string]any {
	w.t.Helper()
	return w.must(w.do(w.head, strings.TrimPrefix(w.of(g), "/quality")+"/approve", 2, `{"metOn":"2027-01-10"}`), 200)
}

func income(amount int) string {
	return fmt.Sprintf(`{"day":"2027-02-01","amount":%d,"stage":1,"proof":"SP2D-1"}`, amount)
}

func spending(item map[string]any, amount int) string {
	return fmt.Sprintf(`{"day":"2027-02-02","amount":%d,"itemId":"%s","party":"Toko Rahasia","proof":"N-1"}`, amount, item["id"])
}

// AC-002: the items follow the level, an evaluation finishes only when every item has a level, and stays as it is after.
func TestSelfEvaluation(t *testing.T) {
	t.Parallel()
	w := newQualityWorld(t, "smk")
	const year = "/quality/evaluations/2027"
	empty := w.must(w.call(w.head, "GET", year, ""), 200)
	if len(rows(empty, "items")) != 16 || empty["finishedOn"] != nil || number(empty, "version") != 1 {
		t.Fatalf("a new evaluation = %v", empty)
	}
	w.refused(w.call(w.put(w.treasurer, year+"/items/1", 1, `{"level":3,"evidence":""}`)), 403, "forbidden")
	w.refused(w.call(w.maths, "GET", year, ""), 403, "forbidden")
	w.must(w.call(w.put(w.operator, year+"/items/1", 1, `{"level":3,"evidence":"Bukti rahasia"}`)), 200)
	w.refused(w.call(w.put(w.operator, year+"/items/1", 1, `{"level":4,"evidence":""}`)), 412, "version-conflict")
	w.refused(w.call(w.put(w.operator, year+"/items/17", 1, `{"level":4,"evidence":""}`)), 404, "not-found")
	w.refused(w.call(w.put(w.operator, "/quality/evaluations/2030/items/1", 1, `{"level":4,"evidence":""}`)), 404, "not-found")
	w.refused(w.do(w.head, "/evaluations/2027/finish", 1, ""), 409, "evaluation-incomplete")
	for n := 2; n <= 16; n++ {
		w.must(w.call(w.put(w.head, fmt.Sprintf("%s/items/%d", year, n), 1, `{"level":2,"evidence":""}`)), 200)
	}
	w.refused(w.do(w.operator, "/evaluations/2027/finish", 1, ""), 403, "forbidden")

	fix := `{"item":1,"plan":"Perbaikan rahasia","lead":"Wakil kepala","dueOn":"2027-06-30"}`
	made := w.must(w.call(w.post(w.operator, year+"/improvements", "fix", fix)), 201)
	if again := w.must(w.call(w.post(w.operator, year+"/improvements", "fix", fix)), 201); again["id"] != made["id"] {
		t.Error("a retry added the improvement twice")
	}
	w.refused(w.call(w.post(w.operator, year+"/improvements", "fix", strings.Replace(fix, "Wakil", "Kepala", 1))), 422, "idempotency-key-reused")

	done := w.must(w.do(w.head, "/evaluations/2027/finish", 1, ""), 200)
	if done["finishedOn"] != "2027-02-12" {
		t.Errorf("finished = %v", done["finishedOn"])
	}
	w.refused(w.call(w.put(w.head, year+"/items/1", 2, `{"level":4,"evidence":""}`)), 409, "evaluation-finished")
	w.must(w.call(w.put(w.operator, "/quality/improvements/"+made["id"].(string), 1, strings.Replace(fix, `"dueOn"`, `"doneOn":"2027-02-11","doneNote":"Beres","dueOn"`, 1))), 200)
	list := rows(w.must(w.call(w.treasurer, "GET", "/quality/evaluations", ""), 200), "items")
	if len(list) != 1 || number(list[0], "judged") != 16 || number(list[0], "done") != 1 || number(list[0], "open") != 0 {
		t.Errorf("years = %v", list)
	}
	w.must(w.do(w.head, "/evaluations/2027/reopen", 2, ""), 200)
	w.refused(w.do(w.head, "/evaluations/2027/reopen", 3, ""), 409, "evaluation-open")
	w.keepsQualityQuiet("quality.evaluation.finish", "rahasia")
}

// AC-003: who plans does not approve, and a plan needs a meeting, enough money and a reason for a broken limit.
func TestGrantPlan(t *testing.T) {
	t.Parallel()
	w := newQualityWorld(t, "sd")
	g := w.planned("regular")
	path := strings.TrimPrefix(w.of(g), "/quality")
	if g["title"] != "BOS Reguler" || g["source"] != "Permendikdasmen 8 Tahun 2026" || number(g, "totals", "planned") != 300000 || len(rows(g, "reports")) != 2 {
		t.Errorf("plan = %v", g)
	}
	if books := lineOf(rows(g, "limits"), "use", "books"); number(books, "bound") != 100000 || number(books, "planned") != 100000 || books["broken"] != false {
		t.Errorf("books = %v", books)
	}
	w.refused(w.call(w.post(w.treasurer, "/quality/grants", "second", `{"year":2027,"programme":"regular","stateSchool":false,"granted":5,"carried":0}`)), 409, "grant-exists")
	w.refused(w.do(w.treasurer, path+"/approve", 2, `{"metOn":"2027-01-10"}`), 403, "forbidden")
	w.refused(w.call(w.put(w.head, w.of(g)+"/items", 2, `{"items":[]}`)), 403, "forbidden")
	w.refused(w.do(w.head, path+"/approve", 2, `{"metOn":"2027-02-13"}`), 422, "validation-failed")

	few := strings.Replace(booksItem, `"quantity":10`, `"quantity":9`, 1)
	w.must(w.call(w.put(w.treasurer, w.of(g)+"/items", 2, `{"items":[`+few+`]}`)), 200)
	w.refused(w.do(w.head, path+"/approve", 3, `{"metOn":"2027-01-10"}`), 409, "grant-breaks-limit")
	w.must(w.call(w.put(w.treasurer, w.of(g)+"/items", 3, `{"items":[`+strings.Replace(booksItem, `"quantity":10`, `"quantity":101`, 1)+`]}`)), 200)
	w.refused(w.do(w.head, path+"/approve", 4, `{"metOn":"2027-01-10"}`), 409, "grant-over-money")
	w.must(w.call(w.put(w.treasurer, w.of(g)+"/items", 4, `{"items":[`+few+`]}`)), 200)
	done := w.must(w.do(w.head, path+"/approve", 5, `{"metOn":"2027-01-10","reason":"Buku dibantu dinas"}`), 200)
	if done["approved"] != true || done["reason"] != "Buku dibantu dinas" {
		t.Errorf("approved = %v", done)
	}
	w.refused(w.call(w.put(w.treasurer, w.of(g)+"/items", 6, `{"items":[]}`)), 409, "grant-approved")
	w.refused(w.call(w.put(w.treasurer, w.of(g), 6, `{"stateSchool":false,"granted":5,"carried":0}`)), 409, "grant-approved")
	w.must(w.do(w.head, path+"/reopen", 6, ""), 200)
	w.refused(w.do(w.head, path+"/reopen", 7, ""), 409, "grant-draft")
	sent := w.must(w.do(w.treasurer, path+"/reports", 7, `{"stage":"half","sentOn":"2027-02-10"}`), 200)
	if lineOf(rows(sent, "reports"), "stage", "half")["sentOn"] != "2027-02-10" {
		t.Errorf("reports = %v", sent["reports"])
	}

	// A madrasah plans without the limits and dates of another ministry.
	w.exec(`UPDATE org.unit SET level='mi' WHERE id=$1`, w.unit)
	if g := w.must(w.call(w.head, "GET", w.of(g), ""), 200); g["title"] != "BOS Madrasah Reguler" || g["source"] != "" || len(rows(g, "limits")) != 0 || len(rows(g, "reports")) != 0 {
		t.Errorf("a madrasah = %v", g)
	}
}

// AC-004: money is spent after approval, inside the item and the money, and a record is cancelled once.
func TestGrantCashBook(t *testing.T) {
	t.Parallel()
	w := newQualityWorld(t, "sd")
	g := w.planned("regular")
	w.refused(w.call(w.post(w.treasurer, w.of(g)+"/records", "x", spending(rows(g, "items")[0], 5))), 409, "grant-draft")
	w.approve(g)
	records := w.of(g) + "/records"
	books, net := rows(g, "items")[0], rows(g, "items")[1]
	w.refused(w.call(w.post(w.treasurer, records, "x", spending(books, 5))), 409, "grant-short")
	w.refused(w.call(w.post(w.head, records, "x", income(5))), 403, "forbidden")
	in := w.must(w.call(w.post(w.treasurer, records, "in", income(120000))), 201)
	if again := w.must(w.call(w.post(w.treasurer, records, "in", income(120000))), 201); len(rows(again, "records")) != 1 {
		t.Error("a retry recorded the money twice")
	}
	w.refused(w.call(w.post(w.treasurer, records, "in", income(1))), 422, "idempotency-key-reused")
	w.refused(w.call(w.post(w.treasurer, records, "x", spending(books, 100001))), 409, "item-over-plan")
	w.must(w.call(w.post(w.treasurer, records, "books", spending(books, 100000))), 201)
	w.refused(w.call(w.post(w.treasurer, records, "x", spending(net, 20001))), 409, "grant-short")
	out := w.must(w.call(w.post(w.treasurer, records, "net", spending(net, 20000))), 201)
	if number(out, "totals", "left") != 0 || number(out, "totals", "spent") != 120000 {
		t.Errorf("totals = %v", out["totals"])
	}

	money, bought := rows(in, "records")[0]["id"].(string), rows(out, "records")[2]["id"].(string)
	w.refused(w.call(w.post(w.treasurer, records+"/"+money+"/reverse", "x", `{"reason":"Salah"}`)), 409, "grant-short")
	back := w.must(w.call(w.post(w.treasurer, records+"/"+bought+"/reverse", "back", `{"reason":"Salah catat"}`)), 201)
	if number(back, "totals", "left") != 20000 || len(rows(back, "records")) != 4 {
		t.Errorf("after cancelling = %v", back["totals"])
	}
	w.refused(w.call(w.post(w.treasurer, records+"/"+bought+"/reverse", "x", `{"reason":"Salah"}`)), 409, "record-reversed")

	// A revision keeps what was spent, and the item that has a cancelled record.
	w.must(w.do(w.head, strings.TrimPrefix(w.of(g), "/quality")+"/reopen", 3, ""), 200)
	known := func(item string, id any) string { return strings.Replace(item, "{", fmt.Sprintf(`{"id":"%s",`, id), 1) }
	keep := func(quantity int, more string) string {
		return fmt.Sprintf(`{"items":[%s%s]}`, strings.Replace(known(booksItem, books["id"]), `"quantity":10`, fmt.Sprintf(`"quantity":%d`, quantity), 1), more)
	}
	netLine := "," + known(netItem, net["id"])
	w.refused(w.call(w.put(w.treasurer, w.of(g)+"/items", 4, keep(9, netLine))), 409, "item-spent")
	w.refused(w.call(w.put(w.treasurer, w.of(g)+"/items", 4, keep(10, ""))), 409, "item-spent")
	w.must(w.call(w.put(w.treasurer, w.of(g)+"/items", 4, keep(11, netLine))), 200)
	w.keepsQualityQuiet("quality.grant_record.create", "rahasia", "Toko Rahasia", "120000")
}

// The database holds the money rules for whoever writes past the service.
func TestGrantRulesInTheDatabase(t *testing.T) {
	t.Parallel()
	w := newQualityWorld(t, "sd")
	g := w.approved()
	books := rows(g, "items")[0]["id"]
	w.must(w.call(w.post(w.treasurer, w.of(g)+"/records", "in", income(150000))), 201)
	bought := rows(w.must(w.call(w.post(w.treasurer, w.of(g)+"/records", "out", spending(rows(g, "items")[0], 90000))), 201), "records")[1]["id"]
	record := `INSERT INTO quality.grant_record(id,grant_id,item_id,day,amount,stage,party,proof,cash,reverses,reason,recorded_by,submission_key) VALUES(uuidv7(),$1,$2,'2027-02-03',$3,0,'x','x',false,$4,$5,$1,$6)`
	pool := w.app()
	ctx := tenancy.With(t.Context(), tenancy.Scope{Subject: "test", Unit: w.unit, Write: true})
	run := func(query string, args ...any) error {
		return pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error { //nolint:wrapcheck // the test reads the refusal
			if err := db.ScopeTx(ctx, tx); err != nil {
				return err
			}
			_, err := tx.Exec(ctx, query, args...)
			return err
		})
	}
	for name, c := range map[string]struct {
		say   string
		query string
		args  []any
	}{
		"more than the item":        {"above the plan of its item", record, []any{g["id"], books, 10001, nil, "", "a"}},
		"half a mirror":             {"cancels one whole record", record, []any{g["id"], books, -1, bought, "x", "b"}},
		"a changed record":          {"permission denied", `UPDATE quality.grant_record SET amount=1`, nil},
		"a removed record":          {"permission denied", `DELETE FROM quality.grant_record`, nil},
		"an item of a frozen plan":  {"keeps its items", `UPDATE quality.grant_item SET price=20000`, nil},
		"less money than was spent": {"above the money", `INSERT INTO quality.grant_record(id,grant_id,day,amount,stage,party,proof,cash,reverses,reason,recorded_by,submission_key) SELECT uuidv7(),grant_id,day,-amount,stage,'','',false,id,'x',$1,'c' FROM quality.grant_record WHERE item_id IS NULL`, []any{g["id"]}},
	} {
		if err := run(c.query, c.args...); err == nil || !strings.Contains(err.Error(), c.say) {
			t.Errorf("%s: %v", name, err)
		}
	}
	if err := run(record, g["id"], books, 10000, nil, "", "d"); err != nil {
		t.Errorf("the rest of the item: %v", err)
	}
	if _, err := w.db.Owner.Exec(t.Context(), `UPDATE quality.grant_record SET party='Lain'`); err == nil {
		t.Error("the owner changed a record")
	}
	w.must(w.do(w.head, strings.TrimPrefix(w.of(g), "/quality")+"/reopen", 3, ""), 200)
	if err := run(`UPDATE quality.grant_item SET quantity=1`); err == nil || !strings.Contains(err.Error(), "above the plan of its item") {
		t.Errorf("a plan below its spending: %v", err)
	}
	if err := run(record, g["id"], books, 1, nil, "", "e"); err == nil || !strings.Contains(err.Error(), "only an approved plan pays") {
		t.Errorf("spending on a draft: %v", err)
	}
}

// AC-006: two people who spend the last rest at the same moment: one is refused.
func TestLastRestIsSpentOnce(t *testing.T) {
	t.Parallel()
	w := newQualityWorld(t, "sd")
	g := w.approved()
	books := rows(g, "items")[0]
	w.must(w.call(w.post(w.treasurer, w.of(g)+"/records", "in", income(500000))), 201)
	other, err := w.db.Owner.Begin(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = other.Rollback(t.Context()) }()
	if _, err := other.Exec(t.Context(), `INSERT INTO quality.grant_record(id,unit_id,grant_id,item_id,day,amount,stage,party,proof,cash,recorded_by,submission_key) VALUES(uuidv7(),$1,$2,$3,'2027-02-02',60000,0,'x','x',false,$1,'other')`, w.unit, g["id"], books["id"]); err != nil {
		t.Fatal(err)
	}
	answer := make(chan *httptest.ResponseRecorder)
	call := w.reportWorld
	go func() {
		answer <- call.call(call.post(w.treasurer, w.of(g)+"/records", "mine", spending(books, 60000)))
	}()
	waitForLock(t, w.db.Owner)
	if err := other.Commit(t.Context()); err != nil {
		t.Fatal(err)
	}
	w.refused(<-answer, 409, "item-over-plan")
}

// AC-007: nothing answers while the flag is off.
func TestQualityOff(t *testing.T) {
	t.Parallel()
	w := newQualityWorld(t, "sd")
	w.exec(`UPDATE flag.feature_flags SET enabled=false WHERE key='quality.leadership'`)
	one := "/quality/grants/" + value.NewID().String()
	w.refused(w.call(w.head, "GET", "/quality/evaluations", ""), 403, "quality-off")
	w.refused(w.call(w.treasurer, "GET", one, ""), 403, "quality-off")
	w.refused(w.call(w.post(w.treasurer, one+"/records", "x", income(5))), 403, "quality-off")
}

// keepsQualityQuiet checks that a write is audited without its texts and that another unit reads nothing.
func (w *qualityWorld) keepsQualityQuiet(action string, texts ...string) {
	w.t.Helper()
	var trail string
	if err := w.db.Owner.QueryRow(w.t.Context(), `SELECT coalesce(string_agg(e::text,' '),'') FROM audit.entry e WHERE unit_id=$1 AND action LIKE 'quality.%'`, w.unit).Scan(&trail); err != nil {
		w.t.Fatal(err)
	}
	if !strings.Contains(trail, action) {
		w.t.Errorf("%s was not audited", action)
	}
	for _, text := range texts {
		if strings.Contains(trail, text) || strings.Contains(w.logs.String(), text) {
			w.t.Errorf("%q reached the audit trail or the log", text)
		}
	}
	pool := w.app()
	ctx := tenancy.With(w.t.Context(), tenancy.Scope{Subject: "test", Unit: value.NewID(), Write: true})
	if err := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		if err := db.ScopeTx(ctx, tx); err != nil {
			return err
		}
		return w.sees(ctx, tx)
	}); err != nil {
		w.t.Fatal(err)
	}
}

func (w *qualityWorld) sees(ctx context.Context, tx pgx.Tx) error {
	for _, table := range []string{"evaluation", "evaluation_item", "improvement", "grant_plan", "grant_item", "grant_record"} {
		var n int
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM quality.`+table).Scan(&n); err != nil || n != 0 {
			w.t.Errorf("another unit reads %d rows of %s: %v", n, table, err)
		}
	}
	return nil
}
