//go:build integration

package integration

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// principal adds a signed-in principal to the world.
func (w *savingsWorld) principal(name string) string {
	w.t.Helper()
	staff := w.id(w.must(w.call(w.subjects["operator"], "POST", "/people/staff", fmt.Sprintf(`{"fullName":"Staf %s","gender":"female","assignment":{"position":"principal","startsOn":"2026-07-13"}}`, name)), 201))
	account := value.NewID()
	var foundation string
	if err := w.db.Owner.QueryRow(w.t.Context(), `SELECT foundation_id::text FROM auth.account WHERE id = $1`, w.subjects["treasurer"]).Scan(&foundation); err != nil {
		w.t.Fatal(err)
	}
	w.exec(`INSERT INTO auth.account(id,clerk_user_id,kind,staff_id,foundation_id) VALUES ($1,$2,'staff',$3,$4)`, account, account.String(), staff, foundation)
	w.exec(`INSERT INTO access.membership(unit_id,account_id,foundation_id,read_only) VALUES ($1,$2,$3,false)`, w.unit, account, foundation)
	w.exec(`INSERT INTO access.membership_role(unit_id,account_id,role) VALUES ($1,$2,'principal')`, w.unit, account)
	return account.String()
}

func (w *savingsWorld) count(sql string, args ...any) int {
	w.t.Helper()
	var n int
	if err := w.db.Owner.QueryRow(w.t.Context(), sql, args...).Scan(&n); err != nil {
		w.t.Fatal(err)
	}
	return n
}

// Spec 0010 AC-001, AC-004, AC-005, AC-007 to AC-011 through the served operations.
func TestPolicyChangesUnderMakerChecker(t *testing.T) {
	t.Parallel()
	w := newSavingsWorld(t)
	operator, treasurer := w.subjects["operator"], w.subjects["treasurer"]
	principal, second := w.principal("kepala"), w.principal("wakil")

	list := w.must(w.call(treasurer, "GET", "/setting/policies", ""), 200)["items"].([]any)
	if len(list) != 22 {
		t.Fatalf("listed %d keys, want finance's twelve, attendance's four, communication's four, people's one and roster's one: %v", len(list), list)
	}
	policy := func(key string) map[string]any {
		t.Helper()
		items := w.must(w.call(treasurer, "GET", "/setting/policies?key="+key, ""), 200)["items"].([]any)
		if len(items) != 1 {
			t.Fatalf("%s: %v", key, items)
		}
		return items[0].(map[string]any)
	}
	shown := func(v any) string { raw, _ := json.Marshal(v); return string(raw) }
	replays := 0
	propose := func(subject, key, val, from string, headers ...string) (int, map[string]any) {
		t.Helper()
		rec := w.call(subject, "POST", "/setting/policy-changes",
			fmt.Sprintf(`{"key":%q,"value":%s,"effectiveFrom":%q,"reason":"Keputusan rapat"}`, key, val, from), headers...)
		if rec.Code == 201 && rec.Header().Get("Idempotent-Replayed") == "true" {
			replays++
		}
		var out map[string]any
		_ = json.Unmarshal(rec.Body.Bytes(), &out)
		return rec.Code, out
	}
	if p := policy("finance.collection_channels"); shown(p["value"]) != `{"choices":["collective"]}` {
		t.Errorf("default channel %v", p["value"])
	}
	const limit = "finance.withdrawal_max_amount"

	// A treasurer may not propose; a date before today is refused; an unknown key is named.
	if code, out := propose(treasurer, limit, `{"amount":300000}`, "2027-02-13"); code != http.StatusForbidden {
		t.Fatalf("treasurer: %d %v", code, out)
	}
	if code, out := propose(operator, limit, `{"amount":300000}`, "2027-02-11"); code != 422 || !strings.HasSuffix(fmt.Sprint(out["type"]), "effective-date-passed") {
		t.Fatalf("backdated: %d %v", code, out)
	}
	if code, out := propose(operator, "finance.nope", `{"amount":1}`, "2027-02-13"); code != 422 || !strings.HasSuffix(fmt.Sprint(out["type"]), "unknown-policy") {
		t.Fatalf("unknown: %d %v", code, out)
	}

	code, change := propose(operator, limit, `{"amount":300000}`, "2027-02-12", "Idempotency-Key", "satu")
	if code != 201 || change["status"] != "proposed" || shown(change["previousValue"]) != `{"noLimit":true}` {
		t.Fatalf("propose: %d %v", code, change)
	}
	id := fmt.Sprint(change["id"])
	if code, again := propose(operator, limit, `{"amount":300000}`, "2027-02-12", "Idempotency-Key", "satu"); code != 201 || again["id"] != id {
		t.Fatalf("replay: %d %v", code, again)
	}
	if code, out := propose(operator, limit, `{"amount":999}`, "2027-02-12", "Idempotency-Key", "satu"); code != 422 {
		t.Fatalf("reused key: %d %v", code, out)
	}
	if code, out := propose(operator, limit, `{"amount":400000}`, "2027-02-12"); code != 409 || !strings.HasSuffix(fmt.Sprint(out["type"]), "change-pending") {
		t.Fatalf("second proposal: %d %v", code, out)
	}
	if p := policy(limit); p["pendingChangeId"] != id || p["isDefault"] != true {
		t.Fatalf("pending: %v", p)
	}

	if replays != 1 {
		t.Errorf("replay headers %d, want one", replays)
	}
	// The operator cannot approve; the principal can, once.
	w.must(w.call(operator, "POST", "/setting/policy-changes/"+id+"/approve", `{}`), 403)
	approved := w.must(w.call(principal, "POST", "/setting/policy-changes/"+id+"/approve", `{}`), 200)
	if approved["status"] != "approved" || approved["decidedBy"] != principal {
		t.Fatalf("approve: %v", approved)
	}
	w.must(w.call(principal, "POST", "/setting/policy-changes/"+id+"/approve", `{}`), 409)
	if p := policy(limit); shown(p["value"]) != `{"amount":300000}` || p["effectiveFrom"] != "2027-02-12" {
		t.Fatalf("in force: %v", p)
	}

	// A principal's own proposal needs another principal; approval supersedes the same date.
	code, own := propose(principal, limit, `{"amount":250000}`, "2027-02-12")
	if code != 201 {
		t.Fatalf("principal proposes: %d %v", code, own)
	}
	ownID := fmt.Sprint(own["id"])
	if got := w.must(w.call(principal, "POST", "/setting/policy-changes/"+ownID+"/approve", `{}`), 403); !strings.HasSuffix(fmt.Sprint(got["type"]), "same-person") {
		t.Fatalf("own approval: %v", got)
	}
	w.must(w.call(second, "POST", "/setting/policy-changes/"+ownID+"/approve", `{}`), 200)
	if got := w.must(w.call(principal, "GET", "/setting/policy-changes/"+id, ""), 200); got["status"] != "superseded" {
		t.Fatalf("earlier change: %v", got)
	}

	// Reject needs a note, withdraw is the proposer's, and neither changes the value.
	_, next := propose(operator, limit, `{"amount":100000}`, "2027-03-01")
	nextID := fmt.Sprint(next["id"])
	w.must(w.call(principal, "POST", "/setting/policy-changes/"+nextID+"/reject", `{}`), 422)
	w.must(w.call(principal, "POST", "/setting/policy-changes/"+nextID+"/withdraw", ""), 403)
	w.must(w.call(principal, "POST", "/setting/policy-changes/"+nextID+"/reject", `{"note":"Belum dibahas"}`), 200)
	_, last := propose(operator, limit, `{"amount":100000}`, "2027-03-01")
	if got := w.must(w.call(operator, "POST", "/setting/policy-changes/"+fmt.Sprint(last["id"])+"/withdraw", ""), 200); got["status"] != "withdrawn" {
		t.Fatalf("withdraw: %v", got)
	}
	if p := policy(limit); shown(p["value"]) != `{"amount":250000}` || p["pendingChangeId"] != nil {
		t.Fatalf("after reject and withdraw: %v", p)
	}

	// A key without money applies at once, and a later date shows as upcoming.
	code, channels := propose(operator, "finance.receipt_channels", `{"choices":["print","email"]}`, "2027-02-12")
	if code != 201 || channels["status"] != "approved" || channels["decidedBy"] != operator {
		t.Fatalf("non-money: %d %v", code, channels)
	}
	propose(operator, "finance.receipt_channels", `{"choices":["print"]}`, "2027-03-01")
	p := policy("finance.receipt_channels")
	if shown(p["value"]) != `{"choices":["print","email"]}` || p["upcoming"] == nil {
		t.Fatalf("upcoming: %v", p)
	}
	page := w.must(w.call(treasurer, "GET", "/setting/policy-changes?limit=2", ""), 200)
	rest := w.must(w.call(treasurer, "GET", "/setting/policy-changes?limit=50&cursor="+fmt.Sprint(page["nextCursor"]), ""), 200)
	if n := len(page["items"].([]any)) + len(rest["items"].([]any)); n != 6 {
		t.Fatalf("paged %d changes, want 6", n)
	}

	// One audit entry per act, and the events of spec 0010: money proposals and every approval.
	for action, want := range map[string]int{"setting.policy.propose": 6, "setting.policy.approve": 2, "setting.policy.reject": 1, "setting.policy.withdraw": 1} {
		if got := w.count(`SELECT count(*) FROM audit.entry WHERE unit_id = $1 AND action = $2`, w.unit, action); got != want {
			t.Errorf("%s: %d audit entries, want %d", action, got, want)
		}
	}
	for name, want := range map[string]int{"setting.policy_change_proposed": 4, "setting.policy_changed": 4} {
		if got := w.count(`SELECT count(*) FROM setting.outbox WHERE unit_id = $1 AND name = $2`, w.unit, name); got != want {
			t.Errorf("%s: %d events, want %d", name, got, want)
		}
	}

	if n := w.count(`SELECT count(*) FROM audit.entry WHERE unit_id=$1 AND target_id=$2 AND changes @> '[{"field":"effectiveFrom","new":"2027-02-12"},{"field":"value.noLimit","old":true},{"field":"value.amount","new":300000}]'`, w.unit, id); n != 2 {
		t.Errorf("proposal and approval with values and date: %d", n)
	}
	// Another unit's header is refused.
	w.must(w.call(operator, "GET", "/setting/policies", "", tenancy.Header, value.NewID().String()), 403)
}

// The treasurer counts and locks the cash day against the served finance.cash_denominations (spec 0012).
func TestTreasurerClosesTheDayWithServedDenominations(t *testing.T) {
	t.Parallel()
	w := newSavingsWorld(t)
	treasurer := w.subjects["treasurer"]
	w.exec(`INSERT INTO flag.feature_flags (key,unit_id,enabled) VALUES ('finance.cash_custody',$1,true),('finance.day_close',$1,true)`, w.unit)

	items := w.must(w.call(treasurer, "GET", "/setting/policies?key=finance.cash_denominations", ""), 200)["items"].([]any)
	served := items[0].(map[string]any)["value"].(map[string]any)["denominations"].([]any)
	if len(served) != 11 {
		t.Fatalf("served %d denominations", len(served))
	}
	counts := make([]string, len(served))
	for i, d := range served {
		m := d.(map[string]any)
		quantity := 0
		if m["value"] == float64(10000) {
			quantity = 1
		}
		counts[i] = fmt.Sprintf(`{"value":%d,"form":%q,"quantity":%d}`, int(m["value"].(float64)), m["form"], quantity)
	}
	w.must(w.call(treasurer, "POST", "/finance/savings/day-closes",
		`{"businessDate":"2027-02-12","denominations":[{"value":2500,"form":"note","quantity":4}]}`), 422)
	counted := w.must(w.call(treasurer, "POST", "/finance/savings/day-closes",
		`{"businessDate":"2027-02-12","denominations":[`+strings.Join(counts, ",")+`]}`), 201)
	if counted["status"] != "counted" {
		t.Fatalf("count: %v", counted)
	}
	locked := w.must(w.call(treasurer, "POST", "/finance/savings/day-closes/"+fmt.Sprint(counted["id"])+"/lock",
		`{"note":"Uang lebih di laci"}`, "If-Match", fmt.Sprintf(`"%v"`, counted["version"])), 200)
	if locked["status"] != "locked" {
		t.Fatalf("lock: %v", locked)
	}
}

func (w *savingsWorld) enableTeller() {
	w.t.Helper()
	principal := w.principal("kepala")
	id := w.id(w.must(w.call(w.subjects["operator"], "POST", "/setting/policy-changes", `{"key":"finance.collection_channels","value":{"choices":["collective","teller"]},"effectiveFrom":"2027-02-12","reason":"Setoran langsung di loket"}`), 201))
	w.must(w.call(principal, "POST", "/setting/policy-changes/"+id.String()+"/approve", "{}"), 200)
}
