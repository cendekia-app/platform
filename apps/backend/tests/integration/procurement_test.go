//go:build integration

package integration

import (
	"fmt"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

type supplyWorld struct{ *studentWorld }

const (
	schoolRequests   = "/procurement/requests"
	goodsPath        = "/procurement/goods"
	policyForm       = `{"reference":"SK-1","foundationAbove":1000,"compareAbove":1000}`
	equipmentRequest = `{"budget":"B-1","reason":"Kelas","lines":[{"item":"Proyektor","quantity":2,"unitAmount":1000},{"item":"Kabel","quantity":1,"unitAmount":100}]}`
)

func newSupplyWorld(t *testing.T, buy, goods bool) *supplyWorld {
	t.Helper()
	w := &supplyWorld{newStudentWorld(t)}
	w.exec(`INSERT INTO entitlement.activation(id,agreement_id,unit_id,module,starts_on,ends_on,created_by)
 SELECT $1,agreement_id,unit_id,'procurement',starts_on,ends_on,created_by FROM entitlement.activation WHERE unit_id=$2 AND module='finance'`, value.NewID(), w.unit)
	w.exec(`INSERT INTO flag.feature_flags(key,unit_id,enabled) VALUES ('procurement.purchasing',$1,$2),('procurement.inventory',$1,$3)`, w.unit, buy, goods)
	w.openDoor()
	w.subjects["principal"] = w.principal("kepala")
	return w
}

func (w *supplyWorld) post(role, path, key string, version int, body string) *httptest.ResponseRecorder {
	method := "POST"
	if path == "/procurement/rules" {
		method = "PUT"
	}
	return w.as(w.subjects[role], method, path, body, tenancy.Header, w.unit.String(), "Idempotency-Key", key, "If-Match", fmt.Sprintf(`"%d"`, version))
}

func (w *supplyWorld) list(role, path string) []map[string]any {
	w.t.Helper()
	return rows(w.must(w.teacher(role, "GET", path, ""), 200), "items")
}

func (w *supplyWorld) race(role, path, body string, v int) {
	w.t.Helper()
	done := make(chan int, 2)
	for range 2 {
		go func() { done <- w.post(role, path, value.NewID().String(), v, body).Code }()
	}
	codes := []int{<-done, <-done}
	slices.Sort(codes)
	if !slices.Equal(codes, []int{201, 412}) {
		w.t.Fatalf("concurrent actions returned %v", codes)
	}
}

func TestProcurementPurchase(t *testing.T) {
	t.Parallel()
	w := newSupplyWorld(t, true, true)
	submit := func() *httptest.ResponseRecorder {
		return w.post("homeroom_a", schoolRequests, "req", 0, equipmentRequest)
	}
	wantProblem(t, submit(), 409, "purchase-policy")
	w.must(w.post("principal", "/procurement/rules", "settings", 0, policyForm), 201)
	id := w.id(w.must(submit(), 201))
	path := schoolRequests + "/" + id.String()
	w.must(w.post("principal", "/procurement/rules", "settings2", 1, `{"reference":"SK-2"}`), 201)
	if len(w.list("homeroom_b", schoolRequests)) != 0 || len(w.list("homeroom_a", schoolRequests)) != 1 {
		t.Fatal("wrong requester scope")
	}
	if w.teacher("homeroom_a", "GET", goodsPath, "").Code != 403 {
		t.Fatal("teacher reads goods")
	}
	if w.post("operator", path+"/decide", "no", 1, `{"approve":true}`).Code != 403 {
		t.Fatal("operator approves")
	}
	w.race("principal", path+"/decide", `{"approve":true}`, 1)
	if w.list("principal", schoolRequests)[0]["state"] != "foundation" {
		t.Fatal("policy changed retroactively")
	}
	replay := submit()
	if w.id(w.must(replay, 201)) != id || replay.Header().Get("Idempotent-Replayed") != "true" {
		t.Fatal("retry not recognized")
	}
	wantProblem(t, w.post("homeroom_a", schoolRequests, "req", 0, strings.Replace(equipmentRequest, "Kelas", "Lab", 1)), 422, "idempotency-conflict")
	w.must(w.post("operator", path+"/foundation", "foundation", 2, `{"approve":true,"reference":"Y-1"}`), 201)
	order := `{"reference":"PO-1","siplah":"S-1","arkas":"A-1","reason":"Garansi","quotes":[{"supplier":"A","amount":2000},{"supplier":"B","amount":2100}]}`
	w.must(w.post("operator", path+"/order", "order", 3, order), 201)
	receipt := `{"line":1,"accepted":1,"damaged":1,"missing":0,"reference":"BA-1"}`
	for range 2 {
		w.must(w.post("operator", path+"/receive", "partial", 4, receipt), 201)
	}
	bill := `{"reference":"I-1","amount":2000}`
	wantProblem(t, w.post("operator", path+"/invoice", "early", 5, bill), 409, "operations-state")
	w.must(w.post("operator", path+"/receive", "replacement", 5, `{"line":1,"accepted":1,"damaged":0,"missing":0,"reference":"BA-2"}`), 201)
	w.must(w.post("operator", path+"/receive", "cable", 6, `{"line":2,"accepted":1,"damaged":0,"missing":0,"reference":"BA-2"}`), 201)
	w.must(w.post("operator", path+"/invoice", "bill", 7, bill), 201)
	payment := `{"reference":"R-1","paidOn":"2027-02-12"}`
	w.must(w.post("treasurer", path+"/pay", "pay", 8, payment), 201)
	w.must(w.post("treasurer", path+"/correct", "correct", 9, `{"reason":"Nomor salah"}`), 201)
	w.must(w.post("principal", path+"/review", "review", 10, `{"approve":true}`), 201)
	wantProblem(t, w.post("treasurer", path+"/pay", "again", 11, payment), 409, "evidence-used")
	w.must(w.post("treasurer", path+"/pay", "new", 11, strings.Replace(payment, "R-1", "R-2", 1)), 201)
	p := w.list("treasurer", schoolRequests)[0]
	if p["state"] != "paid" || len(rows(p, "deliveries")) != 3 || len(rows(p, "corrections")) != 1 {
		t.Fatal("incomplete evidence")
	}
	for i := range 3 {
		form := fmt.Sprintf(`{"code":"P%d","item":"Proyektor","room":"Lab","custodianId":"%s","source":"BOSP","year":2027,"condition":"good","consumable":false,"quantity":1,"minimum":0,"purchaseId":"%s","line":1}`, i, w.staff["operator"], id)
		rec := w.post("operator", goodsPath, fmt.Sprintf("item%d", i), 0, form)
		if i == 2 {
			wantProblem(t, rec, 422, "goods-source")
		} else {
			w.must(rec, 201)
		}
	}
	if n := w.count(`SELECT count(*) FROM procurement.goods_revision WHERE target_id=$1`, id); n != 12 {
		t.Fatalf("got %d revisions", n)
	}
}

func TestProcurementInventory(t *testing.T) {
	t.Parallel()
	w := newSupplyWorld(t, false, true)
	wantProblem(t, w.teacher("operator", "GET", schoolRequests, ""), 403, "operations-off")
	form := fmt.Sprintf(`{"code":"PRO-1","item":"Proyektor","room":"Lab","custodianId":"%s","source":"Hibah","year":2026,"condition":"good","consumable":false,"quantity":1,"minimum":0}`, w.staff["operator"])
	id := w.id(w.must(w.post("operator", goodsPath, "gift", 0, form), 201))
	if w.id(w.must(w.post("operator", goodsPath, "gift", 0, form), 201)) != id {
		t.Fatal("duplicate registration")
	}
	wantProblem(t, w.post("operator", goodsPath, "gift", 0, strings.Replace(form, "PRO-1", "PRO-2", 1)), 422, "idempotency-conflict")
	wantProblem(t, w.post("operator", goodsPath, "gift2", 0, form), 409, "goods-code")
	path := goodsPath + "/" + id.String()
	move := func(c value.ID) *httptest.ResponseRecorder {
		return w.post("operator", path+"/move", "move", 1, fmt.Sprintf(`{"room":"Aula","custodianId":"%s"}`, c))
	}
	wantProblem(t, move(value.NewID()), 422, "goods-staff")
	w.must(move(w.staff["homeroom_b"]), 201)
	loan := fmt.Sprintf(`{"borrowerId":"%s","dueOn":"2027-03-01"}`, w.staff["homeroom_a"])
	w.race("operator", path+"/lend", loan, 2)
	retire := `{"reference":"BA-H1","reason":"Rusak berat"}`
	wantProblem(t, w.post("principal", path+"/retire", "early", 3, retire), 409, "operations-state")
	w.must(w.post("operator", path+"/return", "return", 3, `{"condition":"broken"}`), 201)
	w.must(w.post("operator", path+"/count", "absent", 4, `{"condition":"broken","quantity":0,"reason":"Belum ditemukan"}`), 201)
	w.must(w.post("operator", path+"/count", "found", 5, `{"condition":"broken","quantity":1,"reason":"Ditemukan"}`), 201)
	if w.post("operator", path+"/retire", "bad", 6, retire).Code != 403 {
		t.Fatal("operator retired item")
	}
	w.must(w.post("principal", path+"/retire", "retire", 6, retire), 201)
	wantProblem(t, w.post("operator", path+"/lend", "late", 7, loan), 409, "operations-state")
	if w.list("treasurer", goodsPath)[0]["retirement"] == nil {
		t.Fatal("missing retirement")
	}
	supply := strings.NewReplacer("PRO-1", "ATK", "Proyektor", "Kertas", "false", "true").Replace(form)
	stock := w.id(w.must(w.post("operator", goodsPath, "stock", 0, supply), 201))
	issue := goodsPath + "/" + stock.String() + "/adjust"
	w.must(w.post("operator", issue, "use", 1, `{"incoming":false,"quantity":1,"reason":"Ujian"}`), 201)
	wantProblem(t, w.post("operator", issue, "excess", 2, `{"incoming":false,"quantity":1,"reason":"Ujian"}`), 422, "goods-quantity")
}

func TestProcurementAccess(t *testing.T) {
	t.Parallel()
	w := newSupplyWorld(t, false, false)
	for _, path := range []string{schoolRequests, goodsPath} {
		wantProblem(t, w.teacher("operator", "GET", path, ""), 403, "operations-off")
		if w.about("ibu", "a1", path).Code == 200 {
			t.Fatal("guardian reads office register")
		}
	}
	if _, err := w.familyCount("a1", w.guardians["a1"], "SELECT count(*) FROM procurement.goods_revision"); err == nil || !strings.Contains(err.Error(), "42501") {
		t.Fatal("family can read revisions")
	}
	w.exec(`UPDATE flag.feature_flags SET enabled=true WHERE key IN ('procurement.purchasing','procurement.inventory') AND unit_id=$1`, w.unit)
	w.openDoor()
	w.must(w.post("principal", "/procurement/rules", "policy", 0, policyForm), 201)
	id := w.id(w.must(w.post("operator", schoolRequests, "self", 0, equipmentRequest), 201))
	path := schoolRequests + "/" + id.String()
	w.must(w.post("principal", path+"/decide", "yes", 1, `{"approve":true}`), 201)
	wantProblem(t, w.post("operator", path+"/foundation", "own", 2, `{"approve":true,"reference":"Y-1"}`), 403, "own-request")
	w.exec(`UPDATE entitlement.activation SET ends_on='2027-02-11' WHERE module='procurement' AND unit_id=$1`, w.unit)
	w.openDoor()
	for _, path := range []string{schoolRequests, goodsPath} {
		w.must(w.teacher("operator", "GET", path, ""), 200)
	}
	wantProblem(t, w.post("operator", schoolRequests, "lapsed", 0, equipmentRequest), 403, "module-read-only")
	wantProblem(t, w.post("operator", goodsPath, "lapsed2", 0, fmt.Sprintf(`{"code":"AB","item":"Kertas","room":"Aula","custodianId":"%s","source":"Hibah","year":2026,"condition":"good","consumable":true,"quantity":1,"minimum":0}`, w.staff["operator"])), 403, "module-read-only")
}

func TestProcurementReviewActualDay(t *testing.T) {
	t.Parallel()
	w := newSupplyWorld(t, true, false)
	w.must(w.post("principal", "/procurement/rules", "settings", 0, `{"reference":"SK"}`), 201)
	invoice := func() string {
		t.Helper()
		req := `{"budget":"B","reason":"Kelas","lines":[{"item":"Buku","quantity":1,"unitAmount":2000}]}`
		id := w.id(w.must(w.post("homeroom_a", schoolRequests, value.NewID().String(), 0, req), 201))
		path := schoolRequests + "/" + id.String()
		w.must(w.post("principal", path+"/decide", value.NewID().String(), 1, `{"approve":true}`), 201)
		w.must(w.post("operator", path+"/order", value.NewID().String(), 2, `{"reference":"PO","reason":"Harga","quotes":[{"supplier":"A","amount":2000}]}`), 201)
		w.must(w.post("operator", path+"/receive", value.NewID().String(), 3, `{"line":1,"accepted":1,"damaged":0,"missing":0,"reference":"BA"}`), 201)
		w.must(w.post("operator", path+"/invoice", value.NewID().String(), 4, `{"reference":"I","amount":2000}`), 201)
		return path
	}
	path := invoice()
	const original = `{"reference":"R-1","paidOn":"2027-02-12"}`
	const corrected = `{"reference":"R-1","paidOn":"2027-02-13"}`
	w.must(w.post("treasurer", path+"/pay", "original", 5, original), 201)
	w.clock.now = w.clock.now.Add(24 * time.Hour)
	w.must(w.post("treasurer", path+"/correct", "request", 6, `{"reason":"Tanggal salah"}`), 201)
	wantProblem(t, w.post("treasurer", path+"/pay", "early", 7, corrected), 409, "operations-state")
	w.must(w.post("principal", path+"/review", "review", 7, `{"approve":true}`), 201)
	wantProblem(t, w.post("treasurer", path+"/pay", "duplicate", 8, original), 409, "evidence-used")
	w.must(w.post("treasurer", path+"/pay", "actual", 8, corrected), 201)
	if w.post("treasurer", path+"/pay", "actual", 8, corrected).Header().Get("Idempotent-Replayed") != "true" {
		t.Fatal("correction retry")
	}
	p := w.list("treasurer", schoolRequests)[0]
	if p["state"] != "paid" || p["payment"].(map[string]any)["paidOn"] != "2027-02-13" || rows(p, "corrections")[0]["payment"].(map[string]any)["paidOn"] != "2027-02-12" {
		t.Fatal("missing reversal or corrected evidence")
	}
	if w.count(`SELECT count(*) FROM procurement.goods_revision WHERE request_key='original' AND version=6 AND evidence='R-1' AND snapshot#>>'{Purchase,payment,paidOn}'='2027-02-12'`) != 1 ||
		w.count(`SELECT count(*) FROM procurement.goods_revision WHERE request_key='actual' AND version=9 AND evidence IS NULL AND snapshot#>>'{Purchase,payment,reference}'='R-1' AND snapshot#>>'{Purchase,payment,paidOn}'='2027-02-13'`) != 1 {
		t.Fatal("both versions must survive")
	}
	wantProblem(t, w.post("treasurer", path+"/pay", "second", 9, corrected), 409, "operations-state")
	other := invoice()
	wantProblem(t, w.post("treasurer", other+"/pay", "other", 5, strings.Replace(corrected, "R-1", " r-1 ", 1)), 409, "evidence-used")
}
