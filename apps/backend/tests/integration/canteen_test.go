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
	"github.com/cendekia-app/platform/apps/backend/modules/canteen"
)

// canteenWorld is a school that keeps pocket money. homeroom_b is a keeper, the teller sells bread for 5,000 and books for
// learning for 8,000, and the school lets a pupil use 20,000 a day. It is Friday 12 February 2027, 10:00.
type canteenWorld struct {
	*studentWorld
	stall, bread, book string
}

func newCanteenWorld(t *testing.T) *canteenWorld {
	t.Helper()
	w := &canteenWorld{studentWorld: newStudentWorld(t)}
	w.exec(`INSERT INTO entitlement.activation(id,agreement_id,unit_id,module,starts_on,ends_on,created_by)
 SELECT $1,agreement_id,unit_id,'canteen',starts_on,ends_on,created_by FROM entitlement.activation WHERE unit_id=$2 AND module='finance'`, value.NewID(), w.unit)
	w.exec(`INSERT INTO flag.feature_flags(key,unit_id,enabled) VALUES ('canteen.pocket_money',$1,true),('people.cards',$1,true)`, w.unit)
	w.openDoor()
	w.subjects["principal"] = w.principal("kepala")
	w.must(w.rules("principal", 0, 20_000, "homeroom_b"), 204)
	w.stall = fmt.Sprint(w.must(w.teacher("operator", "POST", "/canteen/stalls", w.stallBody("Stan Bu Ani", false, "teller")), 201)["id"])
	w.must(w.menu("teller", 1, `{"name":"Roti","price":5000,"learning":false},{"name":"Buku tulis","price":8000,"learning":true}`), 204)
	menu := rows(w.counter("teller"), "menu")
	w.bread, w.book = fmt.Sprint(menu[0]["id"]), fmt.Sprint(menu[1]["id"])
	return w
}

func (w *canteenWorld) match(role, method, path, body string, version int) *httptest.ResponseRecorder {
	w.t.Helper()
	return w.as(w.subjects[role], method, path, body, tenancy.Header, w.unit.String(), "If-Match", fmt.Sprintf(`"%d"`, version))
}

func (w *canteenWorld) rules(role string, version, limit int, keepers ...string) *httptest.ResponseRecorder {
	w.t.Helper()
	ids := make([]string, len(keepers))
	for i, k := range keepers {
		ids[i] = `"` + w.staff[k].String() + `"`
	}
	return w.match(role, "PUT", "/canteen/rules", fmt.Sprintf(`{"dailyLimit":%d,"keeperIds":[%s]}`, limit, strings.Join(ids, ",")), version)
}

func (w *canteenWorld) stallBody(name string, outside bool, cashier string) string {
	return fmt.Sprintf(`{"name":"%s","outside":%t,"cashierIds":["%s"]}`, name, outside, w.staff[cashier])
}

func (w *canteenWorld) menu(role string, version int, items string) *httptest.ResponseRecorder {
	w.t.Helper()
	stall := w.stall
	return w.match(role, "PUT", "/canteen/stalls/"+stall+"/menu", `{"items":[`+items+`]}`, version)
}

func (w *canteenWorld) counter(role string) map[string]any {
	w.t.Helper()
	return rows(w.must(w.teacher(role, "GET", "/canteen/stalls", ""), 200), "items")[0]
}

// gives sends pairs of a child and an amount.
func (w *canteenWorld) gives(role, kind, via, note, key string, entries ...any) *httptest.ResponseRecorder {
	w.t.Helper()
	list := make([]string, 0, len(entries)/2)
	for i := 0; i+1 < len(entries); i += 2 {
		list = append(list, fmt.Sprintf(`{"studentId":"%s","amount":%v}`, w.students[fmt.Sprint(entries[i])], entries[i+1]))
	}
	return w.as(w.subjects[role], "POST", "/canteen/movements", fmt.Sprintf(`{"kind":"%s","via":"%s","note":"%s","entries":[%s]}`, kind, via, note, strings.Join(list, ",")),
		tenancy.Header, w.unit.String(), "Idempotency-Key", key)
}

func (w *canteenWorld) moves(role, kind, from string, amount int) *httptest.ResponseRecorder {
	w.t.Helper()
	more := ""
	if from != "" {
		more = `,"fromStaffId":"` + w.staff[from].String() + `"`
	}
	return w.teacher(role, "POST", "/canteen/transfers", fmt.Sprintf(`{"kind":"%s","amount":%d%s}`, kind, amount, more))
}

// buys sends breads, books and an amount off the menu. sold is empty for a purchase of this moment.
func (w *canteenWorld) buys(role, child, key string, breads, books, other int, sold string) *httptest.ResponseRecorder {
	w.t.Helper()
	var items []string
	if breads > 0 {
		items = append(items, fmt.Sprintf(`{"itemId":"%s","quantity":%d}`, w.bread, breads))
	}
	if books > 0 {
		items = append(items, fmt.Sprintf(`{"itemId":"%s","quantity":%d}`, w.book, books))
	}
	if sold != "" {
		sold = `,"soldAt":"` + sold + `"`
	}
	return w.as(w.subjects[role], "POST", "/canteen/stalls/"+w.stall+"/sales",
		fmt.Sprintf(`{"studentId":"%s","items":[%s],"otherAmount":%d,"total":%d%s}`, w.students[child], strings.Join(items, ","), other, breads*5000+books*8000+other, sold),
		tenancy.Header, w.unit.String(), "Idempotency-Key", key)
}

func (w *canteenWorld) refund(role string, sale any) *httptest.ResponseRecorder {
	w.t.Helper()
	return w.teacher(role, "POST", fmt.Sprintf("/canteen/sales/%v/refund", sale), "")
}

func (w *canteenWorld) purse(child string) map[string]any {
	w.t.Helper()
	return w.must(w.teacher("treasurer", "GET", "/canteen/pupils/"+w.students[child].String(), ""), 200)
}

func (w *canteenWorld) wantPurse(child string, balance, spent, spendable int) {
	w.t.Helper()
	p := w.purse(child)
	if p["balance"] != float64(balance) || p["spentToday"] != float64(spent) || p["spendable"] != float64(spendable) {
		w.t.Errorf("%s has %v, spent %v, may use %v; want %d, %d, %d", child, p["balance"], p["spentToday"], p["spendable"], balance, spent, spendable)
	}
}

// lastOf is the newest movement of a kind in a pupil's list.
func (w *canteenWorld) lastOf(child, kind string) map[string]any {
	w.t.Helper()
	for _, m := range rows(w.purse(child), "movements") {
		if m["kind"] == kind {
			return m
		}
	}
	w.t.Fatalf("%s has no %s", child, kind)
	return nil
}

func (w *canteenWorld) ask(role string, movement any) *httptest.ResponseRecorder {
	w.t.Helper()
	return w.teacher(role, "POST", fmt.Sprintf("/canteen/movements/%v/corrections", movement), `{"reason":"Salah ketik jumlahnya"}`)
}

func (w *canteenWorld) decide(role string, approve bool) *httptest.ResponseRecorder {
	w.t.Helper()
	open := rows(w.must(w.teacher("principal", "GET", "/canteen/corrections", ""), 200), "items")[0]
	return w.teacher(role, "POST", fmt.Sprintf("/canteen/corrections/%v/decision", open["id"]), fmt.Sprintf(`{"approve":%t}`, approve))
}

func TestCanteenIsOffByDefault(t *testing.T) {
	t.Parallel()
	w := newCanteenWorld(t)
	w.exec(`UPDATE flag.feature_flags SET enabled=false WHERE key='canteen.pocket_money' AND unit_id=$1`, w.unit)
	w.openDoor()
	wantProblem(t, w.teacher("treasurer", "GET", "/canteen/pupils", ""), 403, "canteen-off")
	wantProblem(t, w.teacher("teller", "GET", "/canteen/stalls", ""), 403, "canteen-off")
	wantProblem(t, w.buys("teller", "a1", "k", 1, 0, 0, ""), 403, "canteen-off")
	wantProblem(t, w.about("ibu", "a1", "/canteen/family/pocket"), 403, "canteen-off")
}

// AC-002, AC-004 and the ceilings.
func TestPocketMoneyLimits(t *testing.T) {
	t.Parallel()
	w := newCanteenWorld(t)
	other := `{"kind":"deposit","via":"cash","note":"","entries":[{"studentId":"` + w.students["a1"].String() + `","amount":1000},{"studentId":"` + value.NewID().String() + `","amount":1000}]}`
	if rec := w.teacher("homeroom_b", "POST", "/canteen/movements", other); rec.Code != 404 || !strings.Contains(rec.Body.String(), "body.entries[1]") {
		t.Errorf("a pupil of another unit: %d %s", rec.Code, rec.Body)
	}
	wantProblem(t, w.gives("homeroom_b", "deposit", "cash", "", "twice", "a1", 1000, "a1", 1000), 404, "not-found")
	w.must(w.gives("homeroom_b", "deposit", "cash", "", "d1", "a1", 100_000, "a2", 30_000), 201)
	again := w.gives("homeroom_b", "deposit", "cash", "", "d1", "a1", 100_000, "a2", 30_000)
	if w.must(again, 201); again.Header().Get("Idempotent-Replayed") != "true" {
		t.Error("a repeated deposit is not marked")
	}
	wantProblem(t, w.gives("homeroom_b", "deposit", "cash", "", "d1", "a1", 100_000), 422, "idempotency-key-reused")
	wantProblem(t, w.gives("homeroom_b", "deposit", "cash", "", "high", "a2", 1000, "a1", 9_900_001), 422, "balance-too-high")
	w.wantPurse("a2", 30_000, 0, 20_000)

	w.must(w.buys("teller", "a1", "s1", 2, 1, 0, ""), 201) // 10,000 counts, the book does not
	w.wantPurse("a1", 82_000, 10_000, 10_000)
	w.must(w.gives("homeroom_b", "allowance", "cash", "", "a", "a1", 4000), 201)
	w.must(w.gives("homeroom_b", "need", "cash", "Iuran kegiatan", "n", "a1", 30_000), 201)
	w.wantPurse("a1", 48_000, 14_000, 6000)
	wantProblem(t, w.gives("homeroom_b", "allowance", "cash", "", "a2", "a1", 6001), 422, "limit-reached")
	wantProblem(t, w.buys("teller", "a1", "s2", 1, 0, 1001, ""), 422, "limit-reached")
	w.must(w.buys("teller", "a1", "s3", 0, 2, 0, ""), 201) // only for learning
	if rec := w.gives("homeroom_b", "need", "cash", " ", "empty", "a1", 1000); rec.Code != 422 {
		t.Errorf("a need without a word: %d", rec.Code)
	}

	limit := func(role, body string) *httptest.ResponseRecorder {
		return w.teacher(role, "PUT", "/canteen/pupils/"+w.students["a1"].String()+"/limit", body)
	}
	w.must(limit("homeroom_b", `{"dailyLimit":15000}`), 204)
	w.wantPurse("a1", 32_000, 14_000, 1000)
	w.must(limit("homeroom_b", `{"dailyLimit":50000}`), 204) // the school's limit is lower
	w.wantPurse("a1", 32_000, 14_000, 6000)
	w.clock.now = w.clock.now.Add(24 * time.Hour)
	w.wantPurse("a1", 32_000, 0, 20_000)
	w.must(limit("homeroom_b", `{"dailyLimit":0}`), 204)
	wantProblem(t, w.buys("teller", "a1", "s4", 1, 0, 0, ""), 422, "limit-reached")
	w.must(limit("homeroom_b", `{}`), 204)
	w.must(w.buys("teller", "a1", "s4", 1, 0, 0, ""), 201)
	wantProblem(t, w.buys("teller", "a2", "s5", 0, 4, 0, ""), 422, "balance-short")

	w.exec(`UPDATE people.student SET status='withdrawn' WHERE id=$1`, w.students["a1"])
	wantProblem(t, w.buys("teller", "a1", "s6", 1, 0, 0, ""), 404, "not-found")
	wantProblem(t, w.gives("homeroom_b", "deposit", "cash", "", "gone", "a1", 1000), 404, "not-found")
	w.must(w.gives("homeroom_b", "returned", "cash", "Diserahkan ke ibu", "bye", "a1", 27_000), 201)
	for _, p := range rows(w.must(w.teacher("treasurer", "GET", "/canteen/pupils", ""), 200), "pupils") {
		if p["studentId"] == w.students["a1"].String() {
			t.Errorf("somebody who left without money is listed: %v", p)
		}
	}
}

// AC-005 and AC-009: whose hands the money is in.
func TestPocketMoneyPots(t *testing.T) {
	t.Parallel()
	w := newCanteenWorld(t)
	wantProblem(t, w.gives("homeroom_a", "deposit", "cash", "", "x", "a1", 1000), 403, "keeper-only")
	wantProblem(t, w.gives("homeroom_b", "deposit", "bank", "", "x", "a1", 1000), 403, "bank-treasurer-only")
	w.must(w.gives("homeroom_b", "deposit", "cash", "", "d1", "a1", 50_000), 201)
	w.must(w.gives("treasurer", "deposit", "bank", "", "d2", "a2", 80_000), 201)
	for _, role := range []string{"operator", "treasurer", "principal"} {
		if raw := w.teacher(role, "GET", "/canteen/staff", "").Body.String(); !strings.Contains(raw, w.staff["homeroom_b"].String()) {
			t.Errorf("%s reads the staff %s", role, raw)
		}
	}
	wantProblem(t, w.teacher("teller", "GET", "/canteen/staff", ""), 403, "forbidden")
	wantProblem(t, w.rules("principal", 1, 20_000), 409, "keeper-holds-money")
	wantProblem(t, w.rules("principal", 0, 20_000, "homeroom_b"), 412, "version-conflict")

	pots := func(role string) map[string]any {
		out := map[string]any{}
		for _, p := range rows(w.must(w.teacher(role, "GET", "/canteen/pupils", ""), 200), "pots") {
			out[fmt.Sprint(p["staffId"])] = p["amount"]
		}
		return out
	}
	keeper, treasurer := w.staff["homeroom_b"].String(), w.staff["treasurer"].String()
	wantProblem(t, w.moves("treasurer", "handover", "", 1000), 422, "validation-failed")
	wantProblem(t, w.moves("treasurer", "handover", "treasurer", 1000), 422, "validation-failed")
	wantProblem(t, w.moves("treasurer", "handover", "homeroom_b", 50_001), 422, "cash-short")
	wantProblem(t, w.moves("homeroom_b", "to_bank", "", 1000), 403, "bank-treasurer-only")
	w.must(w.moves("treasurer", "handover", "homeroom_b", 30_000), 201)
	w.must(w.moves("treasurer", "to_bank", "", 10_000), 201)
	w.must(w.moves("treasurer", "from_bank", "", 25_000), 201)
	if got := pots("treasurer"); got[keeper] != 20_000.0 || got[treasurer] != 45_000.0 {
		t.Errorf("pots %v", got)
	}
	if got := pots("homeroom_b"); got[keeper] != 20_000.0 || got[treasurer] != nil {
		t.Errorf("a keeper reads the pots %v", got)
	}
	if got := w.must(w.teacher("principal", "GET", "/canteen/pupils", ""), 200); got["bank"] != 65_000.0 || got["canUseBank"] != false || len(rows(got, "transfers")) != 3 {
		t.Errorf("the principal reads %v", got)
	}
	if got := w.must(w.teacher("homeroom_b", "GET", "/canteen/pupils", ""), 200); got["bank"] != nil || got["owed"] != nil || len(rows(got, "transfers")) != 1 {
		t.Errorf("a keeper reads %v", got)
	}
	w.must(w.moves("treasurer", "handover", "homeroom_b", 20_000), 201)
	w.must(w.rules("treasurer", 1, 20_000), 204)
	wantProblem(t, w.teacher("homeroom_b", "GET", "/canteen/pupils", ""), 403, "keeper-only")

	pay := func(role, via string, amount int) *httptest.ResponseRecorder {
		return w.teacher(role, "POST", "/canteen/stalls/"+w.stall+"/payments", fmt.Sprintf(`{"via":"%s","amount":%d}`, via, amount))
	}
	w.must(w.buys("teller", "a1", "s1", 3, 1, 0, ""), 201)
	w.must(w.buys("teller", "a2", "s2", 1, 0, 0, ""), 201)
	wantProblem(t, pay("treasurer", "cash", 28_001), 422, "cash-short")
	w.must(pay("treasurer", "cash", 20_000), 201)
	if owed := w.counter("teller")["owed"]; owed != 8000.0 {
		t.Errorf("the stall is owed %v", owed)
	}
	archive := `{"name":"Stan Bu Ani","outside":false,"cashierIds":[],"archived":true}`
	wantProblem(t, w.match("operator", "PUT", "/canteen/stalls/"+w.stall, archive, 2), 409, "stall-owed-money")
	w.must(pay("treasurer", "bank", 8000), 201)

	wantProblem(t, w.teacher("operator", "POST", "/canteen/stalls", w.stallBody("stan bu ani", false, "teller")), 409, "stall-name-taken")
	wantProblem(t, w.teacher("operator", "POST", "/canteen/stalls", w.stallBody("Stan Luar", true, "teller")), 422, "stall-outside")
	wantProblem(t, w.match("operator", "PUT", "/canteen/stalls/"+w.stall, w.stallBody("Stan Bu Ani", true, "teller")[:len(w.stallBody("Stan Bu Ani", true, "teller"))-1]+`,"archived":false}`, 2), 422, "stall-outside")
	w.must(w.match("operator", "PUT", "/canteen/stalls/"+w.stall, archive, 2), 204)
	wantProblem(t, w.buys("teller", "a1", "s3", 1, 0, 0, ""), 404, "not-found")

	month := w.must(w.teacher("principal", "GET", "/canteen/months/2027-02", ""), 200)
	kinds := map[any]any{}
	for _, k := range rows(month, "kinds") {
		kinds[k["kind"]] = k["amount"]
	}
	stall := rows(month, "stalls")[0]
	if month["opening"] != 0.0 || month["closing"] != 102_000.0 || kinds["deposit"] != 130_000.0 || kinds["sale"] != -28_000.0 || month["cash"] != 45_000.0 || month["bank"] != 57_000.0 ||
		stall["sold"] != 28_000.0 || stall["paid"] != 28_000.0 || stall["closing"] != 0.0 {
		t.Errorf("the month %v", month)
	}
	if next := w.must(w.teacher("principal", "GET", "/canteen/months/2027-03", ""), 200); next["opening"] != 102_000.0 || len(rows(next, "kinds")) != 0 {
		t.Errorf("the month after %v", next)
	}
	if before := w.must(w.teacher("principal", "GET", "/canteen/months/2027-01", ""), 200); before["closing"] != 0.0 || before["cash"] != 0.0 {
		t.Errorf("the month before %v", before)
	}
}

// AC-006.
func TestPocketCorrections(t *testing.T) {
	t.Parallel()
	w := newCanteenWorld(t)
	w.must(w.gives("homeroom_b", "deposit", "cash", "", "d1", "a1", 50_000), 201)
	deposit := w.lastOf("a1", "deposit")
	w.must(w.ask("homeroom_b", deposit["id"]), 204)
	wantProblem(t, w.ask("treasurer", deposit["id"]), 409, "correction-open")
	if rec := w.decide("homeroom_b", true); rec.Code != 403 {
		t.Errorf("a keeper decides: %d", rec.Code)
	}
	w.must(w.decide("treasurer", false), 204)
	w.must(w.ask("treasurer", deposit["id"]), 204)
	wantProblem(t, w.decide("treasurer", true), 403, "correction-own")

	w.must(w.buys("teller", "a1", "s1", 1, 0, 0, ""), 201)
	wantProblem(t, w.decide("principal", true), 422, "balance-short")
	sale := w.lastOf("a1", "sale")
	wantProblem(t, w.ask("homeroom_b", sale["id"]), 409, "correction-not-possible")
	w.must(w.refund("teller", sale["id"]), 204)
	var wait sync.WaitGroup
	for range 3 {
		wait.Go(func() { w.decide("principal", true) })
	}
	wait.Wait()
	w.wantPurse("a1", 0, 0, 0)
	if n := w.count(`SELECT count(*) FROM canteen.ledger_journal WHERE reversal_of IS NOT NULL`); n != 1 {
		t.Errorf("%d reversals", n)
	}
	wantProblem(t, w.ask("homeroom_b", deposit["id"]), 409, "correction-open")
	if m := w.lastOf("a1", "deposit"); m["correction"] != "approved" || m["correctable"] != false {
		t.Errorf("the corrected deposit %v", m)
	}
	mine := rows(w.must(w.teacher("homeroom_b", "GET", "/canteen/corrections", ""), 200), "items")
	if all := rows(w.must(w.teacher("treasurer", "GET", "/canteen/corrections", ""), 200), "items"); len(mine) != 1 || len(all) != 2 {
		t.Errorf("a keeper reads %d requests, the treasurer %d", len(mine), len(all))
	}

	// A corrected allowance gives the limit back.
	w.must(w.gives("homeroom_b", "deposit", "cash", "", "d2", "a1", 50_000), 201)
	w.must(w.gives("homeroom_b", "allowance", "cash", "", "a1", "a1", 20_000), 201)
	w.wantPurse("a1", 30_000, 20_000, 0)
	w.must(w.ask("homeroom_b", w.lastOf("a1", "allowance")["id"]), 204)
	w.must(w.decide("principal", true), 204)
	w.wantPurse("a1", 50_000, 0, 20_000)
}

// AC-003, AC-007 and AC-008.
func TestSelling(t *testing.T) {
	t.Parallel()
	w := newCanteenWorld(t)
	w.must(w.gives("homeroom_b", "deposit", "cash", "", "d1", "a1", 60_000, "a2", 5000), 201)
	issued := rows(w.must(w.teacher("operator", "POST", "/people/cards", issueBody("student", w.students["a1"])), 200), "items")[0]
	card, _ := issued["card"].(map[string]any)
	scan := func(role string, code any) *httptest.ResponseRecorder {
		return w.teacher(role, "POST", "/canteen/stalls/"+w.stall+"/buyers/lookup", fmt.Sprintf(`{"card":"CDK1:%v"}`, code))
	}
	if w.counter("teller")["mine"] != true || w.counter("treasurer")["mine"] != false {
		t.Error("the list of stalls does not say who sells there")
	}
	found := w.must(scan("teller", issued["code"]), 200)
	if found["studentId"] != w.students["a1"].String() || found["spendable"] != 20_000.0 || found["balance"] != nil {
		t.Errorf("a card shows %v", found)
	}
	wantProblem(t, scan("teller", "AAAAAAAAAAAAAAAAAAAAAAAAAA"), 404, "card-unknown")
	w.must(w.match("operator", "POST", fmt.Sprintf("/people/cards/%v/block", card["id"]), `{"reason":"lost"}`, 1), 200)
	wantProblem(t, scan("teller", issued["code"]), 422, "card-blocked")
	if raw := w.teacher("teller", "GET", "/canteen/stalls/"+w.stall+"/buyers", "").Body.String(); !strings.Contains(raw, `"spendable":20000`) || strings.Contains(raw, "balance") || strings.Contains(raw, "60000") {
		t.Errorf("a cashier reads %s", raw)
	}
	for _, role := range []string{"homeroom_a", "homeroom_b", "treasurer", "operator"} {
		wantProblem(t, w.buys(role, "a1", "no", 1, 0, 0, ""), 404, "not-found")
		wantProblem(t, scan(role, issued["code"]), 404, "not-found")
	}

	at := func(ago time.Duration) string { return w.clock.now.Add(-ago).Format(time.RFC3339) }
	first := w.must(w.buys("teller", "a1", "one", 1, 0, 0, ""), 201)
	again := w.buys("teller", "a1", "one", 1, 0, 0, "")
	if out := w.must(again, 201); out["id"] != first["id"] || again.Header().Get("Idempotent-Replayed") != "true" {
		t.Errorf("a repeated purchase %v", out)
	}
	// The answer got lost, so the device sends the purchase again as one that waited.
	if out := w.must(w.buys("teller", "a1", "one", 1, 0, 0, at(time.Minute)), 201); out["id"] != first["id"] || out["late"] != false {
		t.Errorf("a purchase sent again after a lost answer %v", out)
	}
	wantProblem(t, w.buys("teller", "a1", "one", 2, 0, 0, ""), 422, "idempotency-key-reused")
	wantProblem(t, w.buys("teller", "a2", "one", 1, 0, 0, ""), 422, "idempotency-key-reused")
	stale := fmt.Sprintf(`{"studentId":"%s","items":[{"itemId":"%s","quantity":1}],"otherAmount":0,"total":4000}`, w.students["a1"], w.bread)
	wantProblem(t, w.teacher("teller", "POST", "/canteen/stalls/"+w.stall+"/sales", stale), 409, "menu-changed")

	var wait sync.WaitGroup
	codes := make([]int, 4)
	for i := range codes { // 15,000 are left for today, so one of 10,000 fits
		wait.Go(func() { codes[i] = w.buys("teller", "a1", fmt.Sprint("race", i), 2, 0, 0, "").Code })
	}
	wait.Wait()
	if ok := strings.Count(fmt.Sprint(codes), "201"); ok != 1 {
		t.Errorf("purchases at once: %v", codes)
	}
	w.wantPurse("a1", 45_000, 15_000, 5000)

	wantProblem(t, w.refund("homeroom_a", first["id"]), 404, "not-found")
	for i := range codes {
		wait.Go(func() { codes[i] = w.refund("teller", first["id"]).Code })
	}
	wait.Wait()
	if ok := strings.Count(fmt.Sprint(codes), "204"); ok != 1 {
		t.Errorf("returns at once: %v", codes)
	}
	wantProblem(t, w.refund("teller", first["id"]), 409, "sale-returned")
	w.wantPurse("a1", 50_000, 10_000, 10_000)

	late := w.must(w.buys("teller", "a1", "late", 3, 0, 0, at(time.Hour)), 201) // 15,000 with 10,000 left
	if late["late"] != true || w.lastOf("a1", "sale")["late"] != true {
		t.Errorf("a late purchase %v", late)
	}
	w.wantPurse("a1", 35_000, 25_000, 0)
	w.must(w.buys("teller", "a1", "yesterday", 1, 0, 0, at(24*time.Hour)), 201)
	w.wantPurse("a1", 30_000, 25_000, 0)
	wantProblem(t, w.buys("teller", "a2", "late2", 2, 0, 0, at(time.Hour)), 422, "balance-short")
	wantProblem(t, w.buys("teller", "a1", "old", 1, 0, 0, at(73*time.Hour)), 422, "sale-too-old")
	wantProblem(t, w.buys("teller", "a1", "future", 1, 0, 0, at(-time.Hour)), 422, "validation-failed")
	sold := rows(w.must(w.teacher("teller", "GET", "/canteen/stalls/"+w.stall+"/sales", ""), 200), "items")
	if len(sold) != 5 || sold[0]["refundable"] != true || sold[len(sold)-1]["returned"] != true || sold[len(sold)-1]["refundable"] != false {
		t.Errorf("the stall sold %v", sold)
	}
	w.clock.now = w.clock.now.Add(24 * time.Hour)
	wantProblem(t, w.refund("teller", late["id"]), 409, "sale-not-today")
}

// AC-010: guardians, and everybody else.
func TestPocketMoneyForFamilies(t *testing.T) {
	t.Parallel()
	w := newCanteenWorld(t)
	w.must(w.gives("homeroom_b", "deposit", "cash", "Titipan ibu", "d1", "a1", 60_000, "b1", 5000), 201)
	w.must(w.buys("teller", "a1", "s1", 1, 1, 500, ""), 201)
	got := w.must(w.about("ibu", "a1", "/canteen/family/pocket"), 200)
	list := rows(got, "movements")
	if got["balance"] != 46_500.0 || got["spentToday"] != 5500.0 || got["schoolLimit"] != 20_000.0 || got["ownLimit"] != nil || len(list) != 2 || len(rows(list[0], "lines")) != 3 || list[1]["note"] != "Titipan ibu" {
		t.Errorf("the mother reads %v", got)
	}
	set := func(user, child, body string) *httptest.ResponseRecorder {
		return w.as(user, "PUT", "/canteen/family/limit", body, tenancy.ChildHeader, w.students[child].String())
	}
	w.must(set("ibu", "a1", `{"dailyLimit":6000}`), 204)
	wantProblem(t, w.buys("teller", "a1", "s2", 1, 0, 0, ""), 422, "limit-reached")
	if p := w.purse("a1"); p["ownLimitBy"] != "guardian" || p["ownLimit"] != 6000.0 {
		t.Errorf("the school reads the limit %v", p)
	}
	w.must(set("ibu", "a1", `{}`), 204)
	w.must(w.buys("teller", "a1", "s2", 1, 0, 0, ""), 201)
	wantProblem(t, set("ibu", "b1", `{"dailyLimit":0}`), 404, "child-not-found")
	wantProblem(t, w.about("lain", "a1", "/canteen/family/pocket"), 404, "child-not-found")
	w.enrol("murid", "a1")
	for _, rec := range []*httptest.ResponseRecorder{w.about("murid", "a1", "/canteen/family/pocket"), set("murid", "a1", `{"dailyLimit":9000000}`)} {
		if rec.Code != 403 {
			t.Errorf("a pupil's own account: %d %s", rec.Code, rec.Body)
		}
	}

	for path, roles := range map[string][]string{
		"/canteen/pupils": {"teller", "homeroom_a", "operator"}, "/canteen/corrections": {"teller", "homeroom_a", "operator"},
		"/canteen/rules": {"teller", "homeroom_a", "homeroom_b", "operator"}, "/canteen/months/2027-02": {"teller", "homeroom_a", "homeroom_b", "operator"},
	} {
		for _, role := range roles {
			if rec := w.teacher(role, "GET", path, ""); rec.Code != 403 {
				t.Errorf("%s reads %s: %d", role, path, rec.Code)
			}
		}
	}
	if stalls := rows(w.must(w.teacher("homeroom_a", "GET", "/canteen/stalls", ""), 200), "items"); len(stalls) != 0 {
		t.Errorf("a teacher without a task sees %v", stalls)
	}

	// As cendekia_family the database keeps the same lines.
	mother := w.guardians["a1"]
	for sql, want := range map[string]int{
		`SELECT balance::int FROM canteen.family_purse('2027-02-12')`:                                       41_500,
		`SELECT count(*) FROM canteen.family_movements('2027-01-01')`:                                       3,
		`SELECT count(*) FROM canteen.family_lines('2027-01-01')`:                                           4,
		`SELECT count(*) FROM canteen.spending_limit`:                                                       1,
		`SELECT count(*) FROM canteen.spending_limit WHERE student_id<>'` + w.students["a1"].String() + `'`: 0,
	} {
		if n, err := w.familyCount("a1", mother, sql); err != nil || n != want {
			t.Errorf("%s: %d %v", sql, n, err)
		}
	}
	unit, a1, b1 := w.unit.String(), w.students["a1"].String(), w.students["b1"].String()
	limit := `WITH x AS (INSERT INTO canteen.spending_limit(unit_id,student_id,daily_limit,set_by,account_id,set_at) VALUES('` + unit + `','%s',1,'%s','` + unit + `',now()) ON CONFLICT (unit_id,student_id) DO UPDATE SET set_by=excluded.set_by RETURNING 1) SELECT count(*) FROM x`
	for _, sql := range []string{
		`SELECT count(*) FROM canteen.movement`, `SELECT count(*) FROM canteen.sale_line`, `SELECT count(*) FROM canteen.ledger_account`, `SELECT count(*) FROM canteen.rules`,
		`SELECT count(*) FROM canteen.stall`, `SELECT count(*) FROM canteen.correction`, `SELECT count(*) FROM canteen.keeper`, `WITH x AS (DELETE FROM canteen.spending_limit RETURNING 1) SELECT count(*) FROM x`,
		fmt.Sprintf(limit, b1, "guardian"), fmt.Sprintf(limit, a1, "school"),
	} {
		if n, err := w.familyCount("a1", mother, sql); err == nil || !strings.Contains(err.Error(), "42501") {
			t.Errorf("a guardian's request may run %s: %d %v", sql, n, err)
		}
	}
	for name, scope := range map[string]tenancy.Scope{
		"another unit": {Subject: "x", Unit: value.NewID(), Write: true},
		"the board":    {Subject: "x", Foundation: w.foundation, Units: []value.ID{w.unit}},
	} {
		for _, table := range []string{"movement", "sale_line", "ledger_account", "ledger_journal", "ledger_posting", "spending_limit", "stall", "rules", "keeper", "correction", "menu_item", "stall_cashier"} {
			if n, err := w.scopedCount(scope, `SELECT count(*) FROM canteen.`+table); err != nil || n != 0 {
				t.Errorf("%s reads %d of %s: %v", name, n, table, err)
			}
		}
	}
}

// AC-001 and AC-011: a busy day leaves books that balance, nothing can be changed afterwards, and the nightly job would see it.
func TestPocketMoneyBooksHold(t *testing.T) {
	t.Parallel()
	w := newCanteenWorld(t)
	w.must(w.gives("treasurer", "deposit", "bank", "", "d1", "a1", 40_000, "a2", 40_000, "b1", 40_000), 201)
	children := []string{"a1", "a2", "b1"}
	var wait sync.WaitGroup
	for i := range 45 {
		child, key := children[i%3], fmt.Sprint("k", i)
		wait.Go(func() {
			switch i % 9 {
			case 0:
				w.gives("homeroom_b", "deposit", "cash", "", key, child, 7000, children[(i+1)%3], 3000)
			case 1:
				w.gives("homeroom_b", "allowance", "cash", "", key, child, 6000)
			case 2:
				w.moves("treasurer", "handover", "homeroom_b", 5000)
			case 3:
				w.teacher("treasurer", "POST", "/canteen/stalls/"+w.stall+"/payments", `{"via":"bank","amount":4000}`)
			case 4:
				if rec := w.buys("teller", child, key, 1, 0, 0, ""); rec.Code == 201 {
					w.refund("teller", w.must(rec, 201)["id"])
				}
			case 5:
				w.buys("teller", child, key, 0, 3, 0, w.clock.now.Add(-time.Hour).Format(time.RFC3339))
			default:
				w.buys("teller", child, key, 1, 1, 700, "")
			}
		})
	}
	wait.Wait()
	if n := w.count(`SELECT count(*) FROM canteen.movement`); n < 15 {
		t.Fatalf("only %d movements went through", n)
	}
	if diff := w.count(`SELECT (coalesce(sum(balance) FILTER (WHERE normal_side='debit'),0)-coalesce(sum(balance) FILTER (WHERE normal_side='credit'),0))::int FROM canteen.ledger_account`); diff != 0 {
		t.Errorf("the books are off by %d", diff)
	}
	if over := w.count(`SELECT count(*) FROM (SELECT 1 FROM canteen.movement WHERE NOT late GROUP BY student_id,day HAVING sum(CASE kind WHEN 'refund' THEN -counted ELSE counted END)>20000) x`); over != 0 {
		t.Errorf("%d pupils went over the limit", over)
	}

	for _, sql := range []string{
		`WITH x AS (UPDATE canteen.movement SET amount=1 RETURNING 1) SELECT count(*) FROM x`, `WITH x AS (DELETE FROM canteen.movement RETURNING 1) SELECT count(*) FROM x`,
		`WITH x AS (UPDATE canteen.sale_line SET price=1 RETURNING 1) SELECT count(*) FROM x`, `WITH x AS (DELETE FROM canteen.sale_line RETURNING 1) SELECT count(*) FROM x`,
		`WITH x AS (UPDATE canteen.ledger_posting SET amount=1 RETURNING 1) SELECT count(*) FROM x`, `WITH x AS (DELETE FROM canteen.ledger_journal RETURNING 1) SELECT count(*) FROM x`,
	} {
		if _, err := w.scopedCount(tenancy.Scope{Subject: "x", Unit: w.unit, Write: true}, sql); err == nil || !strings.Contains(err.Error(), "42501") {
			t.Errorf("the app may run %s: %v", sql, err)
		}
	}
	if _, err := w.db.Owner.Exec(t.Context(), `DELETE FROM canteen.movement`); err == nil {
		t.Error("the owner can delete movements")
	}

	job, err := db.OpenPool(context.Background(), w.db.ReconcileURL, canteen.Name, 2)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(job.Close)
	log := &bytes.Buffer{}
	night := ledger.Nightly{Pool: job, Clock: w.clock, Log: slog.New(slog.NewJSONHandler(log, nil)), Schema: canteen.Name}
	if run, err := night.Run(t.Context()); err != nil || run.OK != 1 || run.Units != 1 {
		t.Fatalf("the first night %+v %v\n%s", run, err, log)
	}
	if n := w.count(`SELECT count(*) FROM canteen.ledger_reconciliation WHERE journals_checked>=15 AND accounts_checked>=5 AND postings_checked>=30`); n != 1 {
		t.Error("the job did not read the ledger")
	}
	w.exec(`ALTER TABLE canteen.ledger_account DISABLE TRIGGER ALL`)
	w.exec(`UPDATE canteen.ledger_account SET balance=balance+1000 WHERE kind='pocket_money' AND holder_id=$1`, w.students["a1"])
	if run, err := night.Run(t.Context()); err != nil || run.Difference != 1 {
		t.Errorf("a damaged ledger went by: %+v %v", run, err)
	}
}
