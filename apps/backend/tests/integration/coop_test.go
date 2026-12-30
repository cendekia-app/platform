//go:build integration

package integration

import (
	"bytes"
	"context"
	"fmt"
	"log/slog"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/cendekia-app/platform/apps/backend/engines/ledger"
	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/coop"
)

// coopWorld is a school with a cooperative. The teller is its officer and homeroom_a watches over it. homeroom_b and pupil a1
// are members. It sells pens for 5,000 and a shirt in two sizes. It is Friday 12 February 2027, 10:00.
type coopWorld struct {
	*studentWorld
	member           map[string]string
	pen, small, wide string
	shirt            string
}

func newCoopWorld(t *testing.T, schoolGoods bool) *coopWorld {
	t.Helper()
	w := &coopWorld{studentWorld: newStudentWorld(t), member: map[string]string{}}
	w.exec(`INSERT INTO entitlement.activation(id,agreement_id,unit_id,module,starts_on,ends_on,created_by)
 SELECT $1,agreement_id,unit_id,'coop',starts_on,ends_on,created_by FROM entitlement.activation WHERE unit_id=$2 AND module='finance'`, value.NewID(), w.unit)
	w.exec(`INSERT INTO flag.feature_flags(key,unit_id,enabled) VALUES ('coop.cooperative',$1,true),('coop.school_goods',$1,$2)`, w.unit, schoolGoods)
	w.openDoor()
	w.subjects["principal"] = w.principal("kepala")
	w.must(w.rules("principal", 0, []string{"teller"}, []string{"homeroom_a"}), 204)
	w.member["homeroom_b"] = fmt.Sprint(w.must(w.teacher("teller", "POST", "/coop/members", fmt.Sprintf(`{"staffId":"%s"}`, w.staff["homeroom_b"])), 200)["id"])
	w.member["a1"] = fmt.Sprint(w.must(w.teacher("teller", "POST", "/coop/members", fmt.Sprintf(`{"studentId":"%s","guardianAgreedOn":"2026-12-01"}`, w.students["a1"])), 200)["id"])
	w.must(w.product("teller", "Pulpen", "general", `{"label":"","price":5000}`), 200)
	if schoolGoods {
		w.shirt = fmt.Sprint(w.must(w.product("teller", "Batik", "uniform", `{"label":"S","price":80000},{"label":"L","price":90000}`), 200)["id"])
		sizes := rows(w.shelf("Batik"), "variants")
		w.small, w.wide = fmt.Sprint(sizes[0]["id"]), fmt.Sprint(sizes[1]["id"])
	}
	w.pen = fmt.Sprint(rows(w.shelf("Pulpen"), "variants")[0]["id"])
	return w
}

func (w *coopWorld) match(role, method, path, body string, version int) *httptest.ResponseRecorder {
	w.t.Helper()
	return w.as(w.subjects[role], method, path, body, tenancy.Header, w.unit.String(), "If-Match", fmt.Sprintf(`"%d"`, version))
}

func (w *coopWorld) rules(role string, version int, officers, supervisors []string) *httptest.ResponseRecorder {
	w.t.Helper()
	list := func(roles []string) string {
		ids := make([]string, len(roles))
		for i, r := range roles {
			ids[i] = `"` + w.staff[r].String() + `"`
		}
		return "[" + strings.Join(ids, ",") + "]"
	}
	return w.match(role, "PUT", "/coop/rules", fmt.Sprintf(`{"entry":10000,"regular":5000,"officerIds":%s,"supervisorIds":%s}`, list(officers), list(supervisors)), version)
}

func (w *coopWorld) product(role, name, kind, sizes string) *httptest.ResponseRecorder {
	w.t.Helper()
	return w.teacher(role, "POST", "/coop/products", fmt.Sprintf(`{"name":"%s","kind":"%s","about":"","variants":[%s]}`, name, kind, sizes))
}

func (w *coopWorld) shelf(name string) map[string]any {
	w.t.Helper()
	for _, p := range rows(w.must(w.teacher("teller", "GET", "/coop/products", ""), 200), "items") {
		if p["name"] == name {
			return p
		}
	}
	w.t.Fatalf("no product %s", name)
	return nil
}

// once posts under a key.
func (w *coopWorld) once(role, path, key, body string) *httptest.ResponseRecorder {
	w.t.Helper()
	return w.as(w.subjects[role], "POST", path, body, tenancy.Header, w.unit.String(), "Idempotency-Key", key)
}

// saves sends pairs of a member and an amount.
func (w *coopWorld) saves(role, kind, key string, entries ...any) *httptest.ResponseRecorder {
	w.t.Helper()
	list := make([]string, 0, len(entries)/2)
	for i := 0; i+1 < len(entries); i += 2 {
		list = append(list, fmt.Sprintf(`{"memberId":"%s","amount":%v}`, w.member[fmt.Sprint(entries[i])], entries[i+1]))
	}
	return w.once(role, "/coop/savings", key, fmt.Sprintf(`{"kind":"%s","via":"cash","note":"","entries":[%s]}`, kind, strings.Join(list, ",")))
}

func (w *coopWorld) pays(role, key, body string) *httptest.ResponseRecorder {
	w.t.Helper()
	return w.once(role, "/coop/money", key, body)
}

// brings puts pieces of a size on the shelf, paid in cash.
func (w *coopWorld) brings(key, size string, pieces, cost int) *httptest.ResponseRecorder {
	w.t.Helper()
	return w.once("teller", "/coop/goods", key, fmt.Sprintf(`{"via":"cash","note":"Toko Maju","items":[{"variantId":"%s","quantity":%d,"cost":%d}]}`, size, pieces, cost))
}

// buys sells pieces of one size. who is empty for a buyer nobody wrote down, or a field with an ID.
func (w *coopWorld) buys(role, key, who, size string, pieces, total int) *httptest.ResponseRecorder {
	w.t.Helper()
	return w.once(role, "/coop/sales", key, fmt.Sprintf(`{%s"via":"cash","items":[{"variantId":"%s","quantity":%d}],"total":%d}`, who, size, pieces, total))
}

func (w *coopWorld) returns(key string, sale any, size string, pieces int, exchange string, total int) *httptest.ResponseRecorder {
	w.t.Helper()
	return w.once("teller", fmt.Sprintf("/coop/sales/%v/return", sale), key, fmt.Sprintf(`{"via":"cash","items":[{"variantId":"%s","quantity":%d}],"exchange":[%s],"exchangeTotal":%d}`, size, pieces, exchange, total))
}

func (w *coopWorld) sales() []map[string]any {
	w.t.Helper()
	return rows(w.must(w.teacher("teller", "GET", "/coop/sales", ""), 200), "items")
}

func (w *coopWorld) account(who string) map[string]any {
	w.t.Helper()
	return w.must(w.teacher("teller", "GET", "/coop/members/"+w.member[who], ""), 200)
}

func (w *coopWorld) wantSaved(who string, entry, regular, voluntary int) {
	w.t.Helper()
	s, _ := w.account(who)["savings"].(map[string]any)
	if s["entry"] != float64(entry) || s["regular"] != float64(regular) || s["voluntary"] != float64(voluntary) {
		w.t.Errorf("%s saved %v; want %d, %d and %d", who, s, entry, regular, voluntary)
	}
}

func (w *coopWorld) wantCash(cash, stock, result int) map[string]any {
	w.t.Helper()
	got := w.must(w.teacher("teller", "GET", "/coop/cash", ""), 200)
	var held float64
	for _, p := range rows(got, "pots") {
		held += p["amount"].(float64)
	}
	if held != float64(cash) || got["stock"] != float64(stock) || got["result"] != float64(result) {
		w.t.Errorf("cash %v, shelf %v, result %v; want %d, %d and %d", held, got["stock"], got["result"], cash, stock, result)
	}
	return got
}

func (w *coopWorld) wantShelf(name string, size, pieces, worth int) {
	w.t.Helper()
	if v := rows(w.shelf(name), "variants")[size]; v["quantity"] != float64(pieces) || v["worth"] != float64(worth) {
		w.t.Errorf("%s %d on the shelf: %v for %v; want %d for %d", name, size, v["quantity"], v["worth"], pieces, worth)
	}
}

func TestCoopIsOffByDefault(t *testing.T) {
	t.Parallel()
	w := newCoopWorld(t, false)
	w.exec(`UPDATE flag.feature_flags SET enabled=false WHERE key='coop.cooperative' AND unit_id=$1`, w.unit)
	w.openDoor()
	for _, path := range []string{"/coop/members", "/coop/products", "/coop/me"} {
		wantProblem(t, w.teacher("teller", "GET", path, ""), 403, "coop-off")
	}
	wantProblem(t, w.about("ibu", "a1", "/coop/family"), 403, "coop-off")
}

// AC-003 and AC-004.
func TestCoopMembersAndSavings(t *testing.T) {
	t.Parallel()
	w := newCoopWorld(t, false)
	if rec := w.rules("principal", 1, []string{"teller"}, []string{"teller"}); rec.Code != 422 || !strings.Contains(rec.Body.String(), "supervisorIds") {
		t.Errorf("one person with both tasks: %d %s", rec.Code, rec.Body)
	}
	join := func(body string) *httptest.ResponseRecorder {
		return w.teacher("teller", "POST", "/coop/members", body)
	}
	wantProblem(t, join(fmt.Sprintf(`{"staffId":"%s"}`, w.staff["homeroom_b"])), 409, "already-member")
	for _, body := range []string{fmt.Sprintf(`{"studentId":"%s"}`, w.students["a2"]), fmt.Sprintf(`{"studentId":"%s","guardianAgreedOn":"2027-02-13"}`, w.students["a2"]), `{}`} {
		if rec := join(body); rec.Code != 422 {
			t.Errorf("joining with %s: %d %s", body, rec.Code, rec.Body)
		}
	}
	wantProblem(t, join(fmt.Sprintf(`{"studentId":"%s","guardianAgreedOn":"2026-12-01"}`, value.NewID())), 404, "not-found")

	w.must(w.saves("teller", "entry", "e", "homeroom_b", 10_000, "a1", 10_000), 201)
	again := w.saves("teller", "entry", "e", "homeroom_b", 10_000, "a1", 10_000)
	if w.must(again, 201); again.Header().Get("Idempotent-Replayed") != "true" {
		t.Error("a repeated saving is not marked")
	}
	wantProblem(t, w.saves("teller", "entry", "e", "homeroom_b", 20_000, "a1", 10_000), 422, "idempotency-key-reused")
	w.member["stranger"] = value.NewID().String()
	if rec := w.saves("teller", "regular", "r", "homeroom_b", 5000, "stranger", 5000); rec.Code != 404 || !strings.Contains(rec.Body.String(), "body.entries[1]") {
		t.Errorf("a stranger in a list: %d %s", rec.Code, rec.Body)
	}
	w.must(w.saves("teller", "regular", "r", "homeroom_b", 5000), 201)
	w.must(w.saves("teller", "voluntary", "v", "homeroom_b", 30_000, "a1", 2000), 201)
	wantProblem(t, w.saves("teller", "withdrawal", "w1", "homeroom_b", 30_001), 422, "savings-short")
	w.must(w.saves("teller", "withdrawal", "w2", "homeroom_b", 12_000), 201)
	w.wantSaved("homeroom_b", 10_000, 5000, 18_000)
	w.wantSaved("a1", 10_000, 0, 2000)
	list := rows(w.must(w.teacher("teller", "GET", "/coop/members", ""), 200), "items")
	if len(list) != 2 || list[0]["number"] != 1.0 || list[0]["paidRegular"] != true || list[1]["paidRegular"] != false || list[1]["pupil"] != true || list[1]["className"] == "" {
		t.Errorf("the members %v", list)
	}

	wantProblem(t, w.rules("principal", 1, nil, []string{"homeroom_a"}), 409, "officer-holds-money")
	leave := func(who, key string) *httptest.ResponseRecorder {
		return w.once("teller", "/coop/members/"+w.member[who]+"/leaving", key, `{"via":"cash"}`)
	}
	w.must(leave("homeroom_b", "bye"), 201)
	w.must(leave("homeroom_b", "bye"), 201)
	wantProblem(t, leave("homeroom_b", "bye-again"), 404, "not-found")
	wantProblem(t, w.saves("teller", "voluntary", "late", "homeroom_b", 1000), 404, "not-found")
	w.wantSaved("homeroom_b", 0, 0, 0)
	w.wantCash(12_000, 0, 0)
	if back := w.must(join(fmt.Sprintf(`{"staffId":"%s"}`, w.staff["homeroom_b"])), 200); back["number"] != 3.0 {
		t.Errorf("joins again as %v", back)
	}
	if n := w.count(`SELECT count(*) FROM coop.member WHERE left_on IS NULL`); n != 2 {
		t.Errorf("%d members", n)
	}
}

// AC-005: money of the cooperative and corrections.
func TestCoopMoneyAndCorrections(t *testing.T) {
	t.Parallel()
	w := newCoopWorld(t, false)
	w.must(w.rules("principal", 1, []string{"teller", "treasurer"}, []string{"homeroom_a"}), 204)
	w.must(w.saves("teller", "voluntary", "v", "a1", 100_000), 201)
	wantProblem(t, w.pays("teller", "x", `{"kind":"expense","via":"cash","amount":100001,"note":"Listrik"}`), 422, "cash-short")
	for _, body := range []string{`{"kind":"expense","via":"cash","amount":1,"note":" "}`, `{"kind":"expense","amount":1,"note":"Listrik"}`, `{"kind":"handover","amount":1,"note":""}`, `{"kind":"fund_use","via":"cash","amount":1,"note":"Rapat"}`} {
		if rec := w.pays("teller", "bad", body); rec.Code != 422 {
			t.Errorf("%s: %d %s", body, rec.Code, rec.Body)
		}
	}
	w.must(w.pays("teller", "e", `{"kind":"expense","via":"cash","amount":20000,"note":"Listrik"}`), 201)
	w.must(w.pays("teller", "i", `{"kind":"income","via":"cash","amount":5000,"note":"Sewa etalase"}`), 201)
	w.must(w.pays("treasurer", "h", `{"kind":"handover","amount":30000,"note":"","fromStaffId":"`+w.staff["teller"].String()+`"}`), 201)
	w.must(w.pays("treasurer", "b", `{"kind":"to_bank","amount":30000,"note":""}`), 201)
	till := w.wantCash(55_000, 0, -15_000)
	if till["bank"] != 30_000.0 || len(rows(till, "movements")) != 4 {
		t.Errorf("the cooperative has %v", till)
	}
	expense := func() map[string]any {
		for _, m := range rows(w.must(w.teacher("homeroom_a", "GET", "/coop/cash", ""), 200), "movements") {
			if m["kind"] == "expense" {
				return m
			}
		}
		return nil
	}
	ask := func(role string, movement any) *httptest.ResponseRecorder {
		return w.teacher(role, "POST", fmt.Sprintf("/coop/movements/%v/corrections", movement), `{"reason":"Salah ketik jumlahnya"}`)
	}
	decide := func(role string, approve bool) *httptest.ResponseRecorder {
		open := rows(w.must(w.teacher("principal", "GET", "/coop/corrections", ""), 200), "items")[0]
		return w.teacher(role, "POST", fmt.Sprintf("/coop/corrections/%v/decision", open["id"]), fmt.Sprintf(`{"approve":%t}`, approve))
	}
	wantProblem(t, ask("homeroom_a", expense()["id"]), 403, "officer-only")
	w.must(ask("teller", expense()["id"]), 204)
	wantProblem(t, ask("treasurer", expense()["id"]), 409, "correction-open")
	wantProblem(t, decide("teller", true), 403, "coop-task-only")
	if asked := rows(w.must(w.teacher("homeroom_a", "GET", "/coop/corrections", ""), 200), "items")[0]; asked["decidable"] != true || asked["mine"] != false {
		t.Errorf("the supervisor reads %v", asked)
	}
	w.must(decide("homeroom_a", true), 204)
	wantProblem(t, decide("homeroom_a", true), 409, "correction-decided")
	w.wantCash(75_000, 0, 5000)

	// Goods are corrected until one of them moved again. A saving that was taken out is not.
	w.must(w.brings("g1", w.pen, 10, 30_000), 201)
	goods := rows(w.must(w.teacher("teller", "GET", "/coop/cash", ""), 200), "movements")[0]
	w.must(ask("teller", goods["id"]), 204)
	w.must(w.buys("teller", "s1", "", w.pen, 1, 5000), 201)
	wantProblem(t, decide("homeroom_a", true), 409, "correction-not-possible")
	w.must(decide("homeroom_a", false), 204)
	w.must(w.saves("teller", "withdrawal", "out", "a1", 40_000), 201)
	saving := rows(w.account("a1"), "movements")[1]
	w.must(ask("teller", saving["id"]), 204)
	wantProblem(t, decide("homeroom_a", true), 422, "savings-short")
}

// AC-006 and NFR-001. A retry after a lost response must leave later stock movements intact.
func TestCoopShopRetries(t *testing.T) {
	t.Parallel()
	w := newCoopWorld(t, true)
	w.must(w.saves("teller", "voluntary", "v", "homeroom_b", 500_000), 201)
	w.must(w.brings("pens", w.pen, 3, 12_000), 201)
	w.must(w.brings("shirts", w.small, 1, 50_000), 201)
	count := func(key string, pieces int) *httptest.ResponseRecorder {
		return w.once("teller", "/coop/counts", key, fmt.Sprintf(`{"reason":"Hitung ulang","items":[{"variantId":"%s","quantity":%d}]}`, w.pen, pieces))
	}
	w.must(count("same", 3), 201)
	member := fmt.Sprintf(`"memberId":"%s",`, w.member["homeroom_b"])
	w.must(w.buys("teller", "sale", member, w.pen, 1, 5000), 201)
	sale := w.sales()[0]["id"]
	t.Run("buyer", func(t *testing.T) {
		wantProblem(t, w.buys("teller", "sale", "", w.pen, 1, 5000), 422, "idempotency-key-reused")
		wantProblem(t, w.buys("teller", "sale", fmt.Sprintf(`"memberId":"%s",`, w.member["a1"]), w.pen, 1, 5000), 422, "idempotency-key-reused")
	})
	t.Run("unchanged count before a sale", func(t *testing.T) {
		again := count("same", 3)
		if again.Code != 201 || again.Header().Get("Idempotent-Replayed") != "true" {
			t.Errorf("retry after a sale got %d without replay", again.Code)
		}
		w.wantShelf("Pulpen", 0, 2, 8000)
	})
	shirt := fmt.Sprintf(`{"variantId":"%s","quantity":1}`, w.small)
	wantProblem(t, w.returns("swap", sale, w.pen, 1, "", 80_000), 409, "price-changed")
	w.must(w.returns("swap", sale, w.pen, 1, shirt, 80_000), 201)
	t.Run("exchange", func(t *testing.T) {
		wantProblem(t, w.returns("swap", sale, w.pen, 1, shirt, 79_000), 422, "idempotency-key-reused")
		other := fmt.Sprintf(`{"variantId":"%s","quantity":1}`, w.wide)
		wantProblem(t, w.returns("swap", sale, w.pen, 1, other, 80_000), 422, "idempotency-key-reused")
		wantProblem(t, w.buys("teller", "swap", member, w.small, 1, 80_000), 422, "idempotency-key-reused")
	})
	t.Run("changed count", func(t *testing.T) {
		w.must(count("recount", 1), 201)
		wantProblem(t, count("recount", 2), 422, "idempotency-key-reused")
		w.wantShelf("Pulpen", 0, 1, 4000)
	})
}

// AC-006 and AC-010.
func TestCoopShop(t *testing.T) {
	t.Parallel()
	w := newCoopWorld(t, true)
	w.must(w.saves("teller", "voluntary", "v", "homeroom_b", 500_000), 201)
	w.must(w.brings("g1", w.pen, 3, 10_000), 201)
	w.must(w.brings("g2", w.small, 2, 100_000), 201)
	w.must(w.brings("g3", w.wide, 1, 60_000), 201)
	wantProblem(t, w.product("teller", "pulpen", "general", `{"label":"","price":1}`), 409, "product-name-taken")
	if rec := w.product("teller", "Topi", "uniform", `{"label":"S","price":1},{"label":"s","price":1}`); rec.Code != 422 {
		t.Errorf("a size twice: %d", rec.Code)
	}

	// The last piece is sold once, and takes what is left of the cost.
	codes := make([]int, 5)
	var wait sync.WaitGroup
	for i := range codes {
		wait.Go(func() { codes[i] = w.buys("teller", fmt.Sprint("race", i), "", w.pen, 2, 10_000).Code })
	}
	wait.Wait()
	if ok := strings.Count(fmt.Sprint(codes), "201"); ok != 1 {
		t.Errorf("sales at once: %v", codes)
	}
	w.wantShelf("Pulpen", 0, 1, 3334)
	wantProblem(t, w.buys("teller", "p", "", w.pen, 1, 4000), 409, "price-changed")
	member := fmt.Sprintf(`"memberId":"%s",`, w.member["homeroom_b"])
	w.must(w.buys("teller", "p1", member, w.pen, 1, 5000), 201)
	again := w.buys("teller", "p1", member, w.pen, 1, 5000)
	if w.must(again, 201); again.Header().Get("Idempotent-Replayed") != "true" {
		t.Error("a repeated sale is not marked")
	}
	wantProblem(t, w.buys("teller", "p1", member, w.small, 1, 80_000), 422, "idempotency-key-reused")
	w.wantShelf("Pulpen", 0, 0, 0)
	wantProblem(t, w.buys("teller", "p2", "", w.pen, 1, 5000), 422, "stock-short")
	if a := w.account("homeroom_b"); a["bought"] != 5000.0 {
		t.Errorf("the member bought %v", a["bought"])
	}

	// A return gives the cost back, once. An exchange moves only the difference.
	pupil := fmt.Sprintf(`"studentId":"%s",`, w.students["a1"])
	w.must(w.buys("teller", "b1", pupil, w.small, 2, 160_000), 201)
	sale := w.sales()[0]
	if sale["buyerName"] == "" || rows(sale, "lines")[0]["left"] != 2.0 || w.account("a1")["bought"] != 160_000.0 {
		t.Errorf("a pupil who is a member bought %v", sale)
	}
	before := w.wantCash(500_000-170_000+15_000+160_000, 60_000, 15_000-10_000+60_000)
	_ = before
	wide := fmt.Sprintf(`{"variantId":"%s","quantity":1}`, w.wide)
	wantProblem(t, w.returns("r0", sale["id"], w.small, 1, wide, 80_000), 409, "price-changed")
	w.must(w.returns("r1", sale["id"], w.small, 1, wide, 90_000), 201)
	w.must(w.returns("r1", sale["id"], w.small, 1, wide, 90_000), 201)
	w.wantCash(505_000+10_000, 50_000, 65_000-30_000+30_000)
	w.wantShelf("Batik", 0, 1, 50_000)
	wantProblem(t, w.returns("r2", sale["id"], w.small, 2, "", 0), 409, "already-returned")
	w.must(w.returns("r3", sale["id"], w.small, 1, "", 0), 201)
	wantProblem(t, w.returns("r4", sale["id"], w.small, 1, "", 0), 409, "already-returned")
	w.wantShelf("Batik", 0, 2, 100_000)
	if got := w.account("a1")["bought"]; got != 90_000.0 {
		t.Errorf("after the returns the member bought %v", got)
	}

	// Counting books the difference at cost. A size with pieces stays.
	count := func(key string, pieces int) *httptest.ResponseRecorder {
		return w.once("teller", "/coop/counts", key, fmt.Sprintf(`{"reason":"Hitung akhir bulan","items":[{"variantId":"%s","quantity":%d}]}`, w.small, pieces))
	}
	w.must(count("c1", 1), 201)
	w.wantShelf("Batik", 0, 1, 50_000)
	w.must(count("c2", 4), 201)
	w.wantShelf("Batik", 0, 4, 200_000)
	w.must(count("c3", 4), 201)
	only := fmt.Sprintf(`{"name":"Batik","kind":"uniform","about":"","archived":false,"variants":[{"id":"%s","label":"L","price":95000}]}`, w.wide)
	wantProblem(t, w.match("teller", "PUT", "/coop/products/"+w.shirt, only, 1), 409, "stock-left")
	w.must(count("c4", 0), 201)
	w.must(w.match("teller", "PUT", "/coop/products/"+w.shirt, only, 1), 204)
	if rec := w.match("teller", "PUT", "/coop/products/"+w.shirt, only, 1); rec.Code != 412 {
		t.Errorf("an old version: %d", rec.Code)
	}
	wantProblem(t, w.buys("teller", "gone", "", w.small, 1, 80_000), 404, "not-found")

	w.exec(`UPDATE flag.feature_flags SET enabled=false WHERE key='coop.school_goods' AND unit_id=$1`, w.unit)
	w.openDoor()
	wantProblem(t, w.product("teller", "Topi", "uniform", `{"label":"","price":1}`), 422, "school-goods-off")
	wantProblem(t, w.product("teller", "Buku Matematika", "textbook", `{"label":"","price":1}`), 422, "school-goods-off")
	wantProblem(t, w.buys("teller", "closed", "", w.wide, 1, 95_000), 422, "school-goods-off")
	if raw := w.about("ibu", "a1", "/coop/family").Body.String(); strings.Contains(raw, `"kind":"uniform"`) || !strings.Contains(raw, "Pulpen") {
		t.Errorf("a guardian is offered %s", raw)
	}
}

// AC-007 and AC-009.
func TestCoopOrdersAndFamilies(t *testing.T) {
	t.Parallel()
	w := newCoopWorld(t, true)
	w.must(w.saves("teller", "voluntary", "v", "a1", 200_000), 201)
	w.must(w.brings("g", w.small, 1, 50_000), 201)
	order := func(user, child, items string) *httptest.ResponseRecorder {
		return w.as(user, "POST", "/coop/family/orders", `{"items":[`+items+`]}`, tenancy.ChildHeader, w.students[child].String())
	}
	two := fmt.Sprintf(`{"variantId":"%s","quantity":2}`, w.small)
	placed := w.must(order("ibu", "a1", two), 200)
	wantProblem(t, order("ibu", "a1", two+","+two), 404, "not-found")
	wantProblem(t, order("ibu", "a1", fmt.Sprintf(`{"variantId":"%s","quantity":1}`, value.NewID())), 404, "not-found")
	wantProblem(t, order("ibu", "b1", two), 404, "child-not-found")
	again := func(items string) *httptest.ResponseRecorder {
		return w.as("ibu", "POST", "/coop/family/orders", `{"items":[`+items+`]}`, tenancy.ChildHeader, w.students["a1"].String(), "Idempotency-Key", "satu")
	}
	first := w.must(again(two), 200)
	if rec := again(two); w.must(rec, 200)["id"] != first["id"] || rec.Header().Get("Idempotent-Replayed") != "true" {
		t.Errorf("an order sent again: %v %s", rec.Header(), rec.Body)
	}
	wantProblem(t, again(fmt.Sprintf(`{"variantId":"%s","quantity":1}`, w.small)), 422, "idempotency-key-reused")
	w.must(w.as("ibu", "DELETE", fmt.Sprintf("/coop/family/orders/%v", first["id"]), "", tenancy.ChildHeader, w.students["a1"].String()), 204)
	list := w.must(w.teacher("teller", "GET", "/coop/orders", ""), 200)
	if o, need := rows(list, "items")[0], rows(list, "needs")[0]; o["state"] != "placed" || o["studentName"] == "" || need["ordered"] != 2.0 || need["onShelf"] != 1.0 || need["name"] != "Batik S" {
		t.Errorf("the shop reads %v", list)
	}
	change := func(id any, state, reason string) *httptest.ResponseRecorder {
		return w.teacher("teller", "POST", fmt.Sprintf("/coop/orders/%v/status", id), fmt.Sprintf(`{"state":"%s","reason":"%s"}`, state, reason))
	}
	cancel := func(user string, id any) *httptest.ResponseRecorder {
		return w.as(user, "DELETE", fmt.Sprintf("/coop/family/orders/%v", id), "", tenancy.ChildHeader, w.students["a1"].String())
	}

	// The price of the order holds after the shop raised it, and one sale ends the order.
	w.must(w.match("teller", "PUT", "/coop/products/"+w.shirt, fmt.Sprintf(`{"name":"Batik","kind":"uniform","about":"","archived":false,"variants":[{"id":"%s","label":"S","price":99000},{"id":"%s","label":"L","price":99000}]}`, w.small, w.wide), 1), 204)
	w.must(change(placed["id"], "ready", ""), 204)
	wantProblem(t, change(placed["id"], "ready", ""), 409, "order-changed")
	wantProblem(t, cancel("ibu", placed["id"]), 409, "order-changed")
	w.must(w.brings("g2", w.small, 1, 50_000), 201)
	collect := func(key, child string, total int) *httptest.ResponseRecorder {
		return w.buys("teller", key, fmt.Sprintf(`"studentId":"%s","orderId":"%v",`, w.students[child], placed["id"]), w.small, 2, total)
	}
	wantProblem(t, collect("c1", "a2", 160_000), 404, "not-found")
	wantProblem(t, collect("c1", "a1", 198_000), 409, "price-changed")
	w.must(collect("c1", "a1", 160_000), 201)
	wantProblem(t, collect("c2", "a1", 160_000), 409, "order-changed")

	second := w.must(order("ibu", "a1", two), 200)
	wantProblem(t, cancel("lain", second["id"]), 404, "child-not-found")
	w.must(cancel("ibu", second["id"]), 204)
	third := w.must(order("ibu", "a1", two), 200)
	if rec := change(third["id"], "cancelled", ""); rec.Code != 422 {
		t.Errorf("a shop cancels without a reason: %d", rec.Code)
	}
	w.must(change(third["id"], "cancelled", "Pabriknya tutup"), 204)
	for range 5 {
		w.must(order("ibu", "a1", two), 200)
	}
	wantProblem(t, order("ibu", "a1", two), 409, "too-many-orders")
	w.must(again(two), 200)

	got := w.must(w.about("ibu", "a1", "/coop/family"), 200)
	member, _ := got["member"].(map[string]any)
	moves, orders := rows(got, "movements"), rows(got, "orders")
	byID := map[any]map[string]any{} // the clock stands still here, so the list has no order of its own
	for _, o := range orders {
		byID[o["id"]] = o
	}
	if member["number"] != 2.0 || len(moves) != 2 || moves[0]["kind"] != "sale" || rows(moves[0], "lines")[0]["name"] != "Batik S" || len(orders) != 9 || byID[third["id"]]["reason"] != "Pabriknya tutup" || byID[placed["id"]]["state"] != "collected" || len(rows(got, "products")) != 2 {
		t.Errorf("the mother reads %v", got)
	}
	wantProblem(t, w.about("lain", "a1", "/coop/family"), 404, "child-not-found")
	w.enrol("murid", "a1")
	for _, rec := range []*httptest.ResponseRecorder{w.about("murid", "a1", "/coop/family"), order("murid", "a1", two)} {
		if rec.Code != 403 {
			t.Errorf("a pupil's own account: %d %s", rec.Code, rec.Body)
		}
	}

	// Who has no task finds only themself.
	for _, path := range []string{"/coop/members", "/coop/cash", "/coop/products", "/coop/sales", "/coop/orders", "/coop/corrections", "/coop/years/2026", "/coop/people"} {
		for _, role := range []string{"homeroom_b", "operator", "treasurer"} {
			if rec := w.teacher(role, "GET", path, ""); rec.Code != 403 {
				t.Errorf("%s reads %s: %d", role, path, rec.Code)
			}
		}
	}
	wantProblem(t, w.teacher("homeroom_a", "GET", "/coop/people", ""), 403, "officer-only")
	wantProblem(t, w.saves("homeroom_a", "voluntary", "no", "a1", 1000), 403, "officer-only")
	wantProblem(t, w.saves("principal", "voluntary", "no", "a1", 1000), 403, "coop-task-only")
	mine := w.must(w.teacher("homeroom_b", "GET", "/coop/me", ""), 200)
	if own, _ := mine["account"].(map[string]any); mine["task"] != nil || own["id"] != w.member["homeroom_b"] {
		t.Errorf("a member reads %v", mine)
	}
	for role, task := range map[string]any{"teller": "officer", "homeroom_a": "supervisor", "principal": "reader", "operator": nil} {
		if got := w.must(w.teacher(role, "GET", "/coop/me", ""), 200); got["task"] != task || got["account"] != nil {
			t.Errorf("%s reads %v", role, got)
		}
	}

	// As cendekia_family the database keeps the same lines.
	mother := w.guardians["a1"]
	for sql, want := range map[string]int{
		`SELECT voluntary::int FROM coop.family_member()`: 200_000, `SELECT count(*) FROM coop.family_movements('2026-01-01')`: 2, `SELECT count(*) FROM coop.family_orders()`: 9,
		`SELECT count(*) FROM coop.family_products(false)`: 1,
	} {
		if n, err := w.familyCount("a1", mother, sql); err != nil || n != want {
			t.Errorf("%s: %d %v", sql, n, err)
		}
	}
	tables := []string{"movement", "movement_line", "ledger_account", "ledger_journal", "ledger_posting", "member", "rules", "task", "product", "variant", "customer_order", "order_line", "fund", "correction", "profit", "profit_part", "profit_share"}
	for _, table := range tables {
		if n, err := w.familyCount("a1", mother, `SELECT count(*) FROM coop.`+table); err == nil || !strings.Contains(err.Error(), "42501") {
			t.Errorf("a guardian's request reads %s: %d %v", table, n, err)
		}
	}
	for name, scope := range map[string]tenancy.Scope{
		"another unit": {Subject: "x", Unit: value.NewID(), Write: true},
		"the board":    {Subject: "x", Foundation: w.foundation, Units: []value.ID{w.unit}},
	} {
		for _, table := range tables {
			if n, err := w.scopedCount(scope, `SELECT count(*) FROM coop.`+table); err != nil || n != 0 {
				t.Errorf("%s reads %d of %s: %v", name, n, table, err)
			}
		}
	}
}

// AC-008: the profit of 2026 is divided in 2027.
func TestCoopProfit(t *testing.T) {
	t.Parallel()
	w := newCoopWorld(t, false)
	w.exec(`UPDATE entitlement.agreement SET starts_on='2026-01-01',ends_on='2100-01-01'`)
	w.exec(`UPDATE entitlement.activation SET starts_on='2026-01-01',ends_on='2100-01-01'`)
	w.clock.now = time.Date(2026, 12, 14, 3, 0, 0, 0, time.UTC)
	w.openDoor()
	w.must(w.saves("teller", "voluntary", "v", "homeroom_b", 300_000, "a1", 100_000), 201)
	w.must(w.brings("g", w.pen, 100, 300_000), 201)
	w.must(w.buys("teller", "s1", fmt.Sprintf(`"studentId":"%s",`, w.students["a1"]), w.pen, 30, 150_000), 201)
	w.must(w.buys("teller", "s2", fmt.Sprintf(`"memberId":"%s",`, w.member["homeroom_b"]), w.pen, 10, 50_000), 201)
	w.must(w.buys("teller", "s3", "", w.pen, 10, 50_000), 201)
	w.must(w.pays("teller", "e", `{"kind":"expense","via":"cash","amount":10001,"note":"Plastik"}`), 201)
	divide := func(role string, parts string) *httptest.ResponseRecorder {
		return w.teacher(role, "PUT", "/coop/years/2026/profit", `{"parts":[`+parts+`]}`)
	}
	parts := `{"kind":"fund","name":"Dana cadangan","permille":250},{"kind":"savings","name":"Jasa simpanan","permille":300},{"kind":"purchases","name":"Jasa belanja","permille":400},{"kind":"fund","name":"Dana sosial","permille":50}`
	wantProblem(t, divide("teller", parts), 409, "year-open")
	version := 1
	approve := func(role, meeting string, amount int) *httptest.ResponseRecorder {
		return w.teacher(role, "POST", "/coop/years/2026/profit/approval", fmt.Sprintf(`{"version":%d,"meetingOn":"%s","amount":%d}`, version, meeting, amount))
	}

	w.clock.now = time.Date(2027, 2, 12, 3, 0, 0, 0, time.UTC)
	w.openDoor()
	// What happens in the new year does not change the old one.
	w.must(w.saves("teller", "voluntary", "new", "a1", 500_000), 201)
	w.must(w.buys("teller", "s4", "", w.pen, 1, 5000), 201)
	year := w.must(w.teacher("homeroom_a", "GET", "/coop/years/2026", ""), 200)
	if year["sales"] != 250_000.0 || year["cost"] != 150_000.0 || year["expenses"] != 10_001.0 || year["result"] != 89_999.0 || year["divisible"] != true || year["profit"] != nil || year["stock"] != 150_000.0 {
		t.Errorf("the year %v", year)
	}
	wantProblem(t, approve("homeroom_a", "2027-01-15", 89_999), 404, "not-found")
	if rec := divide("teller", `{"kind":"fund","name":"Dana cadangan","permille":999}`); rec.Code != 422 {
		t.Errorf("parts below 100 percent: %d", rec.Code)
	}
	wantProblem(t, divide("homeroom_a", parts), 403, "officer-only")
	w.must(divide("teller", parts), 204)
	profit, _ := w.must(w.teacher("homeroom_a", "GET", "/coop/years/2026", ""), 200)["profit"].(map[string]any)
	shares, given := rows(profit, "shares"), 0.0
	for _, p := range rows(profit, "parts") {
		given += p["amount"].(float64)
	}
	if given != 89_999 || profit["approvable"] != true || len(shares) != 2 || shares[0]["fromSavings"] != 20_250.0 || shares[1]["fromSavings"] != 6750.0 || shares[0]["fromPurchases"] != 9000.0 || shares[1]["fromPurchases"] != 26_999.0 {
		t.Errorf("the division %v", profit)
	}
	wantProblem(t, approve("teller", "2027-01-15", 89_999), 403, "coop-task-only")
	if rec := approve("homeroom_a", "2026-12-31", 89_999); rec.Code != 422 {
		t.Errorf("a meeting before the end of the year: %d", rec.Code)
	}
	wantProblem(t, approve("homeroom_a", "2027-01-15", 90_000), 409, "profit-changed")

	// The total stays the same while the officer changes the split.
	if profit["version"] != 1.0 {
		t.Fatal("missing division version")
	}
	w.must(divide("teller", strings.NewReplacer("300", "400", "400", "300").Replace(parts)), 204)
	wantProblem(t, approve("homeroom_a", "2027-01-15", 89_999), 409, "profit-changed")
	version = 2
	// A member who leaves before the approval changes who gets what.
	w.must(w.once("teller", "/coop/members/"+w.member["homeroom_b"]+"/leaving", "bye", `{"via":"cash"}`), 201)
	wantProblem(t, approve("homeroom_a", "2027-01-15", 89_999), 409, "profit-changed")
	w.must(divide("teller", parts), 204)
	version = 3
	codes := make([]int, 4)
	var wait sync.WaitGroup
	for i := range codes {
		wait.Go(func() { codes[i] = approve("homeroom_a", "2027-01-15", 89_999).Code })
	}
	wait.Wait()
	if ok := strings.Count(fmt.Sprint(codes), "204"); ok != 1 {
		t.Errorf("approvals at once: %v", codes)
	}
	wantProblem(t, divide("teller", parts), 409, "profit-divided")
	w.wantSaved("a1", 0, 0, 600_000+27_000+35_999)
	till := w.must(w.teacher("teller", "GET", "/coop/cash", ""), 200)
	funds := rows(till, "funds")
	if len(funds) != 2 || funds[0]["name"] != "Dana cadangan" || funds[0]["amount"] != 22_500.0 || till["result"] != 2000.0 {
		t.Errorf("after the division %v", till)
	}
	w.must(w.pays("teller", "f", fmt.Sprintf(`{"kind":"fund_use","via":"cash","amount":4000,"note":"Menjenguk","fundId":"%v"}`, funds[1]["id"])), 201)
	wantProblem(t, w.pays("teller", "f2", fmt.Sprintf(`{"kind":"fund_use","via":"cash","amount":4000,"note":"Menjenguk","fundId":"%v"}`, funds[1]["id"])), 422, "cash-short")
	if shares := rows(w.account("a1"), "shares"); len(shares) != 1 || shares[0]["year"] != 2026.0 {
		t.Errorf("the member's shares %v", shares)
	}
	if raw := w.about("ibu", "a1", "/coop/family").Body.String(); !strings.Contains(raw, `"kind":"profit"`) || !strings.Contains(raw, `"note":"2026"`) {
		t.Errorf("the mother reads %s", raw)
	}
	for _, sql := range []string{`UPDATE coop.profit SET amount=1`, `DELETE FROM coop.profit_share`, `INSERT INTO coop.profit_part(unit_id,year,place,kind,name,permille,amount) VALUES('` + w.unit.String() + `',2026,9,'fund','x',1,1)`} {
		if _, err := w.db.Owner.Exec(t.Context(), sql); err == nil {
			t.Errorf("an approved division can still change: %s", sql)
		}
	}

	// A loss is not divided.
	w.must(w.pays("teller", "loss", `{"kind":"expense","via":"cash","amount":50000,"note":"Atap bocor"}`), 201)
	w.clock.now = time.Date(2028, 1, 20, 3, 0, 0, 0, time.UTC)
	w.openDoor()
	wantProblem(t, w.teacher("teller", "PUT", "/coop/years/2027/profit", `{"parts":[`+parts+`]}`), 409, "nothing-to-divide")
}

// AC-001 and AC-011: a busy day leaves books that balance, nothing can be changed afterwards, and the nightly job would see it.
func TestCoopBooksHold(t *testing.T) {
	t.Parallel()
	w := newCoopWorld(t, false)
	w.must(w.saves("teller", "voluntary", "v", "homeroom_b", 200_000, "a1", 200_000), 201)
	w.must(w.brings("g", w.pen, 40, 100_003), 201)
	var wait sync.WaitGroup
	for i := range 45 {
		key := fmt.Sprint("k", i)
		wait.Go(func() {
			switch i % 9 {
			case 0:
				w.saves("teller", "regular", key, "homeroom_b", 7000, "a1", 3000)
			case 1:
				w.saves("teller", "withdrawal", key, "a1", 60_000)
			case 2:
				w.pays("teller", key, `{"kind":"expense","via":"cash","amount":7777,"note":"Plastik"}`)
			case 3:
				w.brings(key, w.pen, 7, 19_999)
			case 4:
				w.once("teller", "/coop/counts", key, fmt.Sprintf(`{"reason":"Hitung","items":[{"variantId":"%s","quantity":%d}]}`, w.pen, i))
			case 5:
				w.pays("teller", key, `{"kind":"to_bank","amount":5000,"note":""}`)
			default:
				w.buys("teller", key, "", w.pen, 3, 15_000)
			}
		})
	}
	wait.Wait()
	sales := w.sales()
	if len(sales) == 0 {
		t.Fatal("nothing was sold")
	}
	for i, s := range sales[:min(3, len(sales))] {
		w.returns(fmt.Sprint("back", i), s["id"], w.pen, 2, "", 0)
	}
	if diff := w.count(`SELECT (coalesce(sum(balance) FILTER (WHERE normal_side='debit'),0)-coalesce(sum(balance) FILTER (WHERE normal_side='credit'),0))::int FROM coop.ledger_account`); diff != 0 {
		t.Errorf("the books are off by %d", diff)
	}
	if diff := w.count(`SELECT ((SELECT balance FROM coop.ledger_account WHERE kind='coop_stock')-(SELECT sum(cost) FROM coop.movement_line))::int`); diff != 0 {
		t.Errorf("the shelf is off by %d", diff)
	}
	if n := w.count(`SELECT count(*) FROM (SELECT variant_id FROM coop.movement_line GROUP BY variant_id HAVING sum(quantity)<0 OR sum(cost)<0) x`); n != 0 {
		t.Error("a shelf is below zero")
	}
	for _, table := range []string{"movement", "movement_line"} {
		for _, sql := range []string{`WITH x AS (UPDATE coop.` + table + ` SET unit_id=unit_id RETURNING 1) SELECT count(*) FROM x`, `WITH x AS (DELETE FROM coop.` + table + ` RETURNING 1) SELECT count(*) FROM x`} {
			if _, err := w.scopedCount(tenancy.Scope{Subject: "x", Unit: w.unit, Write: true}, sql); err == nil || !strings.Contains(err.Error(), "42501") {
				t.Errorf("the app may run %s: %v", sql, err)
			}
		}
		if _, err := w.db.Owner.Exec(t.Context(), `DELETE FROM coop.`+table); err == nil {
			t.Errorf("the owner can delete from %s", table)
		}
	}

	job, err := db.OpenPool(context.Background(), w.db.ReconcileURL, coop.Name, 2)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(job.Close)
	log := &bytes.Buffer{}
	nightly := ledger.Nightly{Pool: job, Clock: w.clock, Log: slog.New(slog.NewTextHandler(log, nil)), Schema: coop.Name}
	if _, err := nightly.Run(t.Context()); err != nil {
		t.Fatal(err)
	}
	if n := w.count(`SELECT count(*) FROM coop.ledger_reconciliation WHERE status='ok'`); n != 1 {
		t.Errorf("%d nights without a difference: %s", n, log)
	}
	w.exec(`ALTER TABLE coop.ledger_account DISABLE TRIGGER USER`)
	w.exec(`UPDATE coop.ledger_account SET balance=balance+1 WHERE kind='coop_stock'`)
	if _, err := nightly.Run(t.Context()); err != nil {
		t.Logf("the nightly job says %v", err)
	}
	if n := w.count(`SELECT count(*) FROM coop.ledger_reconciliation WHERE status='difference'`); n != 1 {
		t.Errorf("%d nights with a difference: %s", n, log)
	}
}
