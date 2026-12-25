//go:build integration

package integration

import (
	"fmt"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// transferWorld has books in the office and in a school of one foundation. today is 12 February 2027.
type transferWorld struct {
	foundationWorld
	books map[value.ID]map[string]string
	funds map[value.ID]string
}

func newTransferWorld(t *testing.T) *transferWorld {
	t.Helper()
	w := &transferWorld{foundationWorld: newFoundationWorld(t), books: map[value.ID]map[string]string{}, funds: map[value.ID]string{}}
	w.exec(`UPDATE org.unit SET level='office' WHERE id=$1`, w.second)
	w.exec(`INSERT INTO flag.feature_flags(key,unit_id,enabled) VALUES ('consolidation.foundation',$1,true)`, w.hidden)
	for _, u := range []value.ID{w.first, w.second} {
		w.unit, w.accounts = u, map[string]string{}
		w.open()
		w.books[u], w.funds[u] = w.accounts, w.general
	}
	return w
}

func (w *transferWorld) as(unit value.ID) *transferWorld {
	w.unit, w.accounts, w.general = unit, w.books[unit], w.funds[unit]
	return w
}

func (w *transferWorld) transfer(to value.ID, day string, amount int, pays string) string {
	return fmt.Sprintf(`{"toUnitId":"%s","day":"%s","amount":%d,"memo":"Iuran Februari","proof":"TRX-9","accountId":"%s","fundId":"%s"%s}`, to, day, amount, w.accounts["1130"], w.general, pays)
}

func (w *transferWorld) receipt(day string) string {
	return fmt.Sprintf(`{"day":"%s","accountId":"%s","fundId":"%s"}`, day, w.accounts["1140"], w.general)
}

func (w *transferWorld) act(who string, tr map[string]any, step, body string, want int) map[string]any {
	w.t.Helper()
	return w.must(w.call(who, "POST", fmt.Sprintf("/accounting/transfers/%s/%s", tr["id"], step), body, "If-Match", fmt.Sprintf(`"%v"`, tr["version"])), want)
}

func (w *transferWorld) waiting() []map[string]any {
	w.t.Helper()
	return rows(w.must(w.call(w.treasurer, "GET", "/accounting/transfers?waiting=true", ""), 200), "items")
}

func (w *transferWorld) entriesOf(unit value.ID) int {
	w.t.Helper()
	var n int
	if err := w.db.Owner.QueryRow(w.t.Context(), `SELECT count(*) FROM accounting.entry WHERE unit_id=$1`, unit).Scan(&n); err != nil {
		w.t.Fatal(err)
	}
	return n
}

// AC-006 and AC-007: each side keeps its own entry, a third unit sees nothing, and an answer can be taken back.
func TestUnitTransfer(t *testing.T) {
	t.Parallel()
	w := newTransferWorld(t)
	const path = "/accounting/transfers"
	w.as(w.first)
	form := w.transfer(w.second, "2027-02-02", 250000, "")
	w.refused(w.call(w.post(w.head, path, "send", form)), 403, "forbidden")
	w.must(w.call(w.post(w.treasurer, path, "outside", w.transfer(value.NewID(), "2027-02-02", 1, ""))), 422)
	w.must(w.call(w.post(w.treasurer, path, "self", w.transfer(w.first, "2027-02-02", 1, ""))), 422)
	sent := w.must(w.call(w.post(w.treasurer, path, "send", form)), 201)
	if again := w.must(w.call(w.post(w.treasurer, path, "send", form)), 201); again["id"] != sent["id"] || w.entriesOf(w.first) != 1 {
		t.Errorf("a retry sent twice: %v", again)
	}
	w.refused(w.call(w.post(w.treasurer, path, "send", w.transfer(w.second, "2027-02-02", 1, ""))), 422, "idempotency-key-reused")
	if sent["state"] != "sent" || sent["out"] != true || len(w.waiting()) != 0 {
		t.Errorf("sent = %v", sent)
	}
	var entry string
	if err := w.db.Owner.QueryRow(t.Context(), `SELECT entry_id::text FROM accounting.unit_transfer`).Scan(&entry); err != nil {
		t.Fatal(err)
	}
	w.refused(w.call(w.post(w.treasurer, "/accounting/entries/"+entry+"/reverse", "undo", `{"reason":"Salah"}`)), 409, "entry-of-transfer")
	w.act(w.treasurer, sent, "receive", w.receipt("2027-02-03"), 409) // the sender cannot answer

	w.unit = w.hidden
	if list := w.must(w.call(w.treasurer, "GET", path, ""), 200); len(rows(list, "items")) != 0 || len(rows(list, "units")) != 2 {
		t.Errorf("a third unit sees %v", list)
	}
	w.act(w.treasurer, sent, "refuse", `{"reason":"x"}`, 404)

	w.as(w.second)
	inbox := w.waiting()
	if len(inbox) != 1 || inbox[0]["out"] != false || inbox[0]["waiting"] != true {
		t.Fatalf("the receiver sees %v", inbox)
	}
	w.act(w.treasurer, inbox[0], "receive", w.receipt("2027-02-01"), 422) // before it was sent
	got := w.act(w.treasurer, inbox[0], "receive", w.receipt("2027-02-03"), 200)
	if got["state"] != "received" || got["receivedOn"] != "2027-02-03" || w.entriesOf(w.second) != 1 {
		t.Errorf("received = %v", got)
	}
	w.act(w.treasurer, inbox[0], "refuse", `{"reason":"x"}`, 412)

	const report = "/accounting/foundation/statements?from=2027-01-01&to=2027-02-12"
	if both := w.must(w.read(w.board, report, w.foundation), 200); number(both, "unmatched") != 0 {
		t.Errorf("unmatched = %v", both["unmatched"])
	}
	w.as(w.first).act(w.treasurer, got, "take-back", `{"reason":"Salah"}`, 409) // it is received

	open := w.as(w.second).act(w.treasurer, got, "take-back", `{"reason":"Salah rekening"}`, 200)
	again := w.act(w.treasurer, open, "receive", w.receipt("2027-02-04"), 200)
	open = w.act(w.treasurer, again, "take-back", `{"reason":"Bukan untuk kami"}`, 200)
	no := w.act(w.treasurer, open, "refuse", `{"reason":"Uang tidak masuk"}`, 200)
	if w.entriesOf(w.second) != 4 {
		t.Errorf("the receiver has %d entries", w.entriesOf(w.second))
	}

	w.as(w.first)
	if back := w.waiting(); len(back) != 1 || back[0]["reason"] != "Uang tidak masuk" {
		t.Errorf("the sender sees %v", back)
	}
	if gone := w.act(w.treasurer, no, "take-back", `{"reason":"Tidak jadi"}`, 200); gone["state"] != "cancelled" || w.entriesOf(w.first) != 2 {
		t.Errorf("cancelled = %v", gone)
	}
	if both := w.must(w.read(w.board, report, w.foundation), 200); number(both, "unmatched") != 0 {
		t.Errorf("a cancelled transfer leaves %v", both["unmatched"])
	}
}

// AC-008: a school sees what is due from its own fees, the office sees what came and never the fees.
func TestContributions(t *testing.T) {
	t.Parallel()
	w := newTransferWorld(t)
	const path = "/accounting/contributions"
	ask := func(name string, amount, share int) string {
		return fmt.Sprintf(`{"schoolId":"%s","name":"%s","amount":%d,"share":%d,"firstMonth":"2027-01-01"}`, w.first, name, amount, share)
	}
	w.as(w.first).bill("2027-01-20", 300000)
	w.refused(w.call(w.post(w.head, path, "ask", ask("Iuran", 100000, 0))), 403, "forbidden")
	w.refused(w.call(w.post(w.treasurer, path, "ask", ask("Iuran", 100000, 0))), 409, "office-only")
	w.as(w.second)
	share := w.must(w.call(w.post(w.treasurer, path, "share", ask("Iuran SPP", 0, 1000))), 201)
	fixed := w.must(w.call(w.post(w.treasurer, path, "fixed", ask("Dana gedung", 75000, 0))), 201)
	w.must(w.call(w.post(w.treasurer, path, "both", ask("Dua", 1, 1))), 422)

	w.as(w.first)
	list := rows(w.must(w.call(w.treasurer, "GET", path, ""), 200), "items")
	months := rows(lineOf(list, "id", share["id"].(string)), "months")
	if len(list) != 2 || len(months) != 2 || months[1]["due"] != 15000.0 || months[0]["due"] != 0.0 {
		t.Fatalf("the school owes %v", list)
	}
	pays := func(c map[string]any, month string) string {
		return fmt.Sprintf(`,"pays":{"contributionId":"%s","month":"%s"}`, c["id"], month)
	}
	w.must(w.call(w.post(w.treasurer, "/accounting/transfers", "early", w.transfer(w.second, "2027-02-02", 15000, pays(share, "2026-12-01")))), 422)
	w.must(w.call(w.post(w.treasurer, "/accounting/transfers", "wrong", w.transfer(w.hidden, "2027-02-02", 15000, pays(share, "2027-01-01")))), 422)
	if paid := w.must(w.call(w.post(w.treasurer, "/accounting/transfers", "paid", w.transfer(w.second, "2027-02-02", 15000, pays(share, "2027-01-01")))), 201); paid["paysName"] != "Iuran SPP" {
		t.Errorf("paid = %v", paid)
	}

	w.as(w.second)
	list = rows(w.must(w.call(w.treasurer, "GET", path, ""), 200), "items")
	january := rows(lineOf(list, "id", share["id"].(string)), "months")[1]
	if january["due"] != nil || january["sent"] != 15000.0 || january["received"] != 0.0 {
		t.Errorf("the office sees %v", january)
	}
	end := func(c map[string]any, last string, want int) {
		t.Helper()
		w.must(w.call(w.treasurer, "POST", fmt.Sprintf("%s/%s/end", path, c["id"]), fmt.Sprintf(`{"lastMonth":"%s"}`, last), "If-Match", fmt.Sprintf(`"%v"`, c["version"])), want)
	}
	end(share, "2026-12-01", 422) // January is paid
	end(share, "2027-01-01", 200)
	end(fixed, "2026-12-01", 200)
	if list = rows(w.must(w.call(w.treasurer, "GET", path, ""), 200), "items"); len(list) != 1 {
		t.Errorf("a request that was taken back still shows: %v", list)
	}
	w.unit = w.hidden
	if list = rows(w.must(w.call(w.treasurer, "GET", path, ""), 200), "items"); len(list) != 0 {
		t.Errorf("a third unit sees %v", list)
	}
}

// FR-026: money that a school sent for a month keeps the request for that month, also when the office refused it or both act at once.
func TestContributionKeepsWhatIsSent(t *testing.T) {
	t.Parallel()
	w := newTransferWorld(t)
	w.as(w.second)
	asked := w.must(w.call(w.post(w.treasurer, "/accounting/contributions", "ask", fmt.Sprintf(`{"schoolId":"%s","name":"Dana gedung","amount":75000,"share":0,"firstMonth":"2027-01-01"}`, w.first))), 201)
	form := func(month string) string {
		return w.as(w.first).transfer(w.second, "2027-02-02", 75000, fmt.Sprintf(`,"pays":{"contributionId":"%s","month":"%s"}`, asked["id"], month))
	}
	end := func() *httptest.ResponseRecorder {
		w.as(w.second)
		return w.call(w.treasurer, "POST", fmt.Sprintf("/accounting/contributions/%s/end", asked["id"]), `{"lastMonth":"2026-12-01"}`, "If-Match", `"1"`)
	}
	w.must(w.call(w.post(w.treasurer, "/accounting/transfers", "later", form("2027-03-01"))), 422)
	body := form("2027-01-01")
	sent := w.must(w.call(w.post(w.treasurer, "/accounting/transfers", "send", body)), 201)
	if again := w.must(w.call(w.post(w.treasurer, "/accounting/transfers", "send", body)), 201); again["paysName"] != "Dana gedung" {
		t.Errorf("a retry answers %v", again)
	}
	w.refused(w.call(w.post(w.treasurer, "/accounting/transfers", "send", strings.Replace(body, w.accounts["1130"], w.accounts["1140"], 1))), 422, "idempotency-key-reused")
	no := w.as(w.second).act(w.treasurer, sent, "refuse", `{"reason":"Belum masuk"}`, 200)
	w.must(end(), 422)
	w.as(w.first).act(w.treasurer, no, "take-back", `{"reason":"Tidak jadi"}`, 200)

	// The school is sending when the office takes the request back.
	other, err := w.db.Owner.Begin(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = other.Rollback(t.Context()) }()
	if _, err := other.Exec(t.Context(), `SELECT pg_advisory_xact_lock(hashtextextended('accounting.contribution:'||$1,0))`, asked["id"]); err != nil {
		t.Fatal(err)
	}
	if _, err := other.Exec(t.Context(), `UPDATE accounting.unit_transfer SET state='sent',reason=''`); err != nil {
		t.Fatal(err)
	}
	ending := make(chan *httptest.ResponseRecorder)
	go func() { ending <- end() }()
	waitForLock(t, w.db.Owner)
	if err := other.Commit(t.Context()); err != nil {
		t.Fatal(err)
	}
	w.must(<-ending, 422)
}

// NFR-002: requests with one key at the same moment get one answer.
func TestBooksAnswerOneKeyOnce(t *testing.T) {
	t.Parallel()
	w := newTransferWorld(t)
	w.as(w.first)
	for path, body := range map[string]string{
		"/accounting/transfers": w.transfer(w.second, "2027-02-02", 250000, ""),
		"/accounting/entries":   w.entry("2027-02-02", "1130", "1140", w.general, 50000),
		"/accounting/accounts":  `{"code":"1195","name":"Bank lain","line":"cash","archived":false}`,
		"/accounting/funds":     `{"name":"Wakaf","restricted":true}`,
	} {
		var group sync.WaitGroup
		answers := make([]*httptest.ResponseRecorder, 4)
		for i := range answers {
			group.Go(func() { answers[i] = w.call(w.post(w.treasurer, path, strings.TrimPrefix(path, "/accounting/"), body)) })
		}
		group.Wait()
		first := w.must(answers[0], 201)
		for _, a := range answers[1:] {
			if again := w.must(a, 201); again["id"] != first["id"] || again["version"] != first["version"] {
				t.Errorf("%s answers %v and %v", path, first, again)
			}
		}
	}
}
