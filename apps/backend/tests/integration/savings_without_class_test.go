//go:build integration

package integration

import (
	"bytes"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

func enableFinanceFlags(w *savingsWorld, keys ...string) {
	w.t.Helper()
	for _, key := range keys {
		w.exec(`INSERT INTO flag.feature_flags (key, unit_id, enabled) VALUES ($1, $2, true)`, key, w.unit)
	}
}

func guardianWithPIN(w *savingsWorld, child string, phone int) value.ID {
	w.t.Helper()
	g := w.must(w.call(w.subjects["operator"], "POST", "/people/guardians",
		fmt.Sprintf(`{"fullName":"Wali %s","phone":"+62812%08d","link":{"studentId":"%s","relationship":"mother","isPrimary":true}}`, child, phone, w.students[child])), 201)
	id := w.id(g)
	link := g["links"].([]any)[0].(map[string]any)
	w.must(w.call(w.subjects["operator"], "PATCH", "/people/guardian-links/"+fmt.Sprint(link["id"]),
		`{"authority":{"basis":"parental_authority","document":"birth_certificate","seenOn":"2027-01-05","validFrom":"2026-07-13"}}`,
		"If-Match", fmt.Sprintf(`"%v"`, link["version"])), 200)
	w.must(w.call(w.subjects["operator"], "POST", "/people/guardians/"+id.String()+"/pin",
		fmt.Sprintf(`{"pin":"%s","pinConfirmation":"%s"}`, familyPIN, familyPIN)), 200)
	return id
}

func endPlacement(w *savingsWorld, child value.ID, on string) {
	w.t.Helper()
	w.exec(`UPDATE roster.enrolment SET status='ended', ended_on=$3::date, end_reason='transferred_out'
 WHERE unit_id=$1 AND student_id=$2`, w.unit, child, on)
}

func seedSafeCash(w *savingsWorld, amount int) value.ID {
	w.t.Helper()
	w.must(w.call(w.subjects["homeroom_a"], "POST", "/finance/savings/deposits/collective",
		fmt.Sprintf(`{"classGroupId":"%s","lines":[{"accountId":"%s","amount":%d}]}`, w.classes["homeroom_a"], w.accounts["a1"], amount)), 201)
	var cash value.ID
	if err := w.db.Owner.QueryRow(w.t.Context(), `SELECT id FROM finance.ledger_account
 WHERE unit_id=$1 AND kind='custody_cash' AND holder_kind='staff' AND holder_id=$2`, w.unit, w.staff["homeroom_a"]).Scan(&cash); err != nil {
		w.t.Fatal(err)
	}
	h := w.must(w.call(w.subjects["homeroom_a"], "POST", "/finance/savings/handovers",
		fmt.Sprintf(`{"custodyAccountId":"%s"}`, cash), "Idempotency-Key", "seed-handover"), 201)
	w.must(w.call(w.subjects["treasurer"], "POST", "/finance/savings/handovers/"+w.id(h).String()+"/count",
		fmt.Sprintf(`{"countedAmount":%d}`, amount), "Idempotency-Key", "seed-count", "If-Match", fmt.Sprintf(`"%v"`, h["version"])), 200)
	var safe value.ID
	if err := w.db.Owner.QueryRow(w.t.Context(), `SELECT id FROM finance.ledger_account
 WHERE unit_id=$1 AND kind='custody_cash' AND holder_kind='safe'`, w.unit).Scan(&safe); err != nil {
		w.t.Fatal(err)
	}
	return safe
}

// CDK-20: an active pupil with no posting-day class can request a withdrawal; the request stores no class, keeps
// expiry, maker exclusion and guardian PIN checks, and a second officer's approval posts one balanced journal.
func TestWithdrawalWithoutPostingClass(t *testing.T) {
	t.Parallel()
	w := newSavingsWorld(t)
	enableFinanceFlags(w, "finance.withdrawal", "finance.cash_custody")
	treasurer, teller, homeroom := w.subjects["treasurer"], w.subjects["teller"], w.subjects["homeroom_a"]
	safe := seedSafeCash(w, 50000)
	endPlacement(w, w.students["a1"], "2027-02-12")
	guardian := guardianWithPIN(w, "a1", 1)

	body := fmt.Sprintf(`{"accountId":"%s","amount":10000,"paidFromAccountId":"%s"}`, w.accounts["a1"], safe)
	rec := w.call(treasurer, "POST", "/finance/savings/withdrawals", body, "Idempotency-Key", "withdraw-classless")
	created := w.must(rec, http.StatusCreated)
	id := w.id(created)
	if created["status"] != "pending_approval" {
		t.Fatalf("created: %v", created)
	}
	expires, err := time.Parse(time.RFC3339, fmt.Sprint(created["expiresAt"]))
	if err != nil || !expires.Equal(time.Date(2027, 2, 12, 17, 0, 0, 0, time.UTC)) {
		t.Fatalf("expiresAt %v (%v), want midnight 13 Feb Jakarta", created["expiresAt"], err)
	}
	var classless, noJournal, noPosting bool
	if err := w.db.Owner.QueryRow(t.Context(), `SELECT class_group_id IS NULL, journal_id IS NULL, posting_date IS NULL
 FROM finance.debit_request WHERE id=$1`, id).Scan(&classless, &noJournal, &noPosting); err != nil || !classless || !noJournal || !noPosting {
		t.Fatalf("stored request classless=%v noJournal=%v noPosting=%v (%v)", classless, noJournal, noPosting, err)
	}
	replay := w.call(treasurer, "POST", "/finance/savings/withdrawals", body, "Idempotency-Key", "withdraw-classless")
	if replay.Code != http.StatusCreated || replay.Header().Get("Idempotent-Replayed") != "true" || w.id(w.must(replay, http.StatusCreated)) != id {
		t.Fatalf("replay: %d %s", replay.Code, replay.Body)
	}
	if n := w.count(`SELECT count(*) FROM finance.debit_request WHERE account_id=$1`, w.accounts["a1"]); n != 1 {
		t.Fatalf("replay stored %d requests", n)
	}

	// Permissions, cash ownership and pupil status still refuse before anything is stored.
	w.must(w.call(homeroom, "POST", "/finance/savings/withdrawals", body, "Idempotency-Key", "homeroom-withdraw"), 403)
	wrongDrawer := w.must(w.call(teller, "POST", "/finance/savings/withdrawals", body, "Idempotency-Key", "wrong-drawer"), 403)
	if !strings.HasSuffix(fmt.Sprint(wrongDrawer["type"]), "custody-account-not-yours") {
		t.Fatalf("wrong drawer: %v", wrongDrawer)
	}
	w.exec(`UPDATE people.student SET status='withdrawn', status_since='2027-02-12' WHERE id=$1`, w.students["b1"])
	inactive := w.call(treasurer, "POST", "/finance/savings/withdrawals",
		fmt.Sprintf(`{"accountId":"%s","amount":1000,"paidFromAccountId":"%s"}`, w.accounts["b1"], safe), "Idempotency-Key", "inactive-withdraw")
	if p := w.must(inactive, 422); !strings.HasSuffix(fmt.Sprint(p["type"]), "student-not-registered") {
		t.Fatalf("inactive pupil: %v", p)
	}
	other := savingsWorldOn(t, w.db)
	foreign := w.call(treasurer, "POST", "/finance/savings/withdrawals",
		fmt.Sprintf(`{"accountId":"%s","amount":1000,"paidFromAccountId":"%s"}`, other.accounts["a1"], safe), "Idempotency-Key", "foreign-withdraw")
	wantProblem(t, foreign, 409, "account-not-active")

	approveBody := fmt.Sprintf(`{"channel":"teller_pin","guardianId":"%s","pin":"%s"}`, guardian, familyPIN)
	wantProblem(t, w.call(treasurer, "POST", "/finance/savings/withdrawals/"+id.String()+"/approve", approveBody,
		"Idempotency-Key", "treasurer-own", "If-Match", `"1"`), 422, "same-person-refused")
	wantProblem(t, w.call(teller, "POST", "/finance/savings/withdrawals/"+id.String()+"/approve",
		fmt.Sprintf(`{"channel":"teller_pin","guardianId":"%s","pin":"%s"}`, value.NewID(), familyPIN),
		"Idempotency-Key", "stranger-pin", "If-Match", `"1"`), 422, "guardian-not-linked")
	wantProblem(t, w.call(teller, "POST", "/finance/savings/withdrawals/"+id.String()+"/approve",
		fmt.Sprintf(`{"channel":"teller_pin","guardianId":"%s","pin":"000000"}`, guardian),
		"Idempotency-Key", "wrong-pin", "If-Match", `"1"`), 422, "pin-incorrect")
	if got := w.statusOf(id); got != "pending_approval" {
		t.Fatalf("refused approvals changed status to %s", got)
	}

	approve := w.call(teller, "POST", "/finance/savings/withdrawals/"+id.String()+"/approve", approveBody,
		"Idempotency-Key", "approve-classless", "If-Match", `"1"`)
	approved := w.must(approve, 200)
	if approved["status"] != "approved" || approved["postingDate"] != "2027-02-12" || fmt.Sprint(approved["receiptNumber"]) == "" {
		t.Fatalf("approved: %v", approved)
	}
	approval := approved["approval"].(map[string]any)
	if approval["channel"] != "teller_pin" || approval["deskStaffId"] != w.staff["teller"].String() {
		t.Fatalf("approval: %v", approval)
	}
	again := w.call(teller, "POST", "/finance/savings/withdrawals/"+id.String()+"/approve", approveBody,
		"Idempotency-Key", "approve-classless", "If-Match", `"1"`)
	if again.Code != 200 || again.Header().Get("Idempotent-Replayed") != "true" {
		t.Fatalf("approval replay: %d %s", again.Code, again.Body)
	}
	if n := w.count(`SELECT count(*) FROM finance.ledger_journal WHERE unit_id=$1 AND source='finance.withdrawal' AND source_ref=$2`, w.unit, id); n != 1 {
		t.Fatalf("withdrawal journals: %d", n)
	}
	var postings, sum int64
	if err := w.db.Owner.QueryRow(t.Context(), `SELECT count(*), coalesce(sum(p.amount),0)
 FROM finance.ledger_posting p JOIN finance.ledger_journal j ON (j.unit_id,j.id)=(p.unit_id,p.journal_id)
 WHERE j.unit_id=$1 AND j.source='finance.withdrawal' AND j.source_ref=$2`, w.unit, id).Scan(&postings, &sum); err != nil || postings != 2 || sum != 0 {
		t.Fatalf("journal postings=%d sum=%d (%v)", postings, sum, err)
	}
	if n := w.count(`SELECT count(*) FROM audit.entry WHERE unit_id=$1 AND target_id=$2 AND action='finance.withdrawal.approve'`, w.unit, id); n != 1 {
		t.Fatalf("approval audit entries: %d", n)
	}
	if n := w.count(`SELECT count(*) FROM finance.outbox WHERE unit_id=$1 AND name='finance.withdrawal_paid'`, w.unit); n != 1 {
		t.Fatalf("paid events: %d", n)
	}
	if got := w.must(w.call(treasurer, "GET", "/finance/savings/accounts/"+w.accounts["a1"].String(), ""), 200)["balance"]; got != float64(40000) {
		t.Fatalf("balance after withdrawal: %v", got)
	}

	// A homeroom teacher's own-class relation never sees a classless request, detail or receipt.
	list := w.must(w.call(homeroom, "GET", "/finance/savings/withdrawals", ""), 200)
	if items := list["items"].([]any); len(items) != 0 {
		t.Fatalf("homeroom saw classless withdrawals: %v", items)
	}
	w.must(w.call(homeroom, "GET", "/finance/savings/withdrawals/"+id.String(), ""), 404)
	w.must(w.call(homeroom, "GET", "/finance/savings/withdrawals/"+id.String(), "", "Accept", "application/pdf"), 404)

	// The unit report groups the classless movement under "Tanpa kelas" once; 7A does not inherit it.
	report := w.must(w.call(treasurer, "GET", "/finance/savings/reports/unit?from=2027-02-12&to=2027-02-12", ""), 200)
	rows := report["items"].([]any)
	var found bool
	for _, raw := range rows {
		row := raw.(map[string]any)
		totals := row["totals"].(map[string]any)
		if row["classGroupName"] == "Tanpa kelas" {
			found = true
			if totals["depositAmount"] != float64(50000) || totals["withdrawalAmount"] != float64(10000) || totals["closingBalance"] != float64(40000) || row["accountCount"] != float64(1) {
				t.Fatalf("Tanpa kelas row: %v", row)
			}
		} else if totals["depositAmount"] != float64(0) || totals["withdrawalAmount"] != float64(0) {
			t.Fatalf("class row inherited classless money: %v", row)
		}
	}
	if !found {
		t.Fatalf("report missing Tanpa kelas: %v", rows)
	}
	totals := report["totals"].(map[string]any)
	if totals["depositAmount"] != float64(50000) || totals["withdrawalAmount"] != float64(10000) || totals["closingBalance"] != float64(40000) {
		t.Fatalf("unit totals: %v", totals)
	}

	// Statement access is checked against today's class, not a class from the request.
	statement := "/finance/savings/reports/accounts/" + w.accounts["a1"].String() + "?from=2027-02-12&to=2027-02-12"
	w.must(w.call(homeroom, "GET", statement, ""), 404)
	got := w.must(w.call(treasurer, "GET", statement, ""), 200)
	if _, ok := got["classGroupId"]; ok || got["totals"].(map[string]any)["closingBalance"] != float64(40000) {
		t.Fatalf("statement: %v", got)
	}
}

func (w *savingsWorld) statusOf(id value.ID) string {
	w.t.Helper()
	var status string
	if err := w.db.Owner.QueryRow(w.t.Context(), `SELECT status FROM finance.debit_request WHERE id=$1`, id).Scan(&status); err != nil {
		w.t.Fatal(err)
	}
	return status
}

// Fariz's approved teller rule: an active pupil with no posting-day class can deposit at the desk without a new class;
// the receipt says "Belum ada rombel", the report says "Tanpa kelas", and class deposits/deductions still need a class.
func TestTellerDepositWithoutPostingClass(t *testing.T) {
	t.Parallel()
	w := newSavingsWorld(t)
	enableFinanceFlags(w, "finance.teller_deposit", "finance.cash_custody", "finance.deduction")
	w.enableTeller()
	teller, treasurer, homeroom := w.subjects["teller"], w.subjects["treasurer"], w.subjects["homeroom_a"]
	endPlacement(w, w.students["desk"], "2027-02-12")

	rec := w.call(teller, "POST", "/finance/savings/deposits/teller",
		fmt.Sprintf(`{"accountId":"%s","amount":7000}`, w.accounts["desk"]), "Idempotency-Key", "teller-classless")
	created := w.must(rec, http.StatusCreated)
	if _, ok := created["classGroupId"]; ok || created["channel"] != "teller" || created["postedOn"] != "2027-02-12" {
		t.Fatalf("classless teller response: %v", created)
	}
	depositID := w.id(created)
	line := created["lines"].([]any)[0].(map[string]any)
	receiptID := fmt.Sprint(line["receiptId"])
	if receiptID == "" || fmt.Sprint(line["receiptNumber"]) == "" {
		t.Fatalf("missing receipt: %v", line)
	}
	var noClass, noName bool
	if err := w.db.Owner.QueryRow(t.Context(), `SELECT d.class_group_id IS NULL, l.class_name IS NULL
 FROM finance.deposit d JOIN finance.deposit_line l ON l.deposit_id=d.id WHERE d.id=$1`, depositID).Scan(&noClass, &noName); err != nil || !noClass || !noName {
		t.Fatalf("stored classless=%v noName=%v (%v)", noClass, noName, err)
	}
	var journals int
	if err := w.db.Owner.QueryRow(t.Context(), `SELECT count(*) FROM finance.ledger_journal
 WHERE unit_id=$1 AND source='finance.teller_deposit' AND source_ref=(SELECT id FROM finance.deposit_line WHERE deposit_id=$2) AND posted_on='2027-02-12'`, w.unit, depositID).Scan(&journals); err != nil || journals != 1 {
		t.Fatalf("teller journal: %d (%v)", journals, err)
	}

	receipt := w.must(w.call(teller, "GET", "/finance/savings/receipts/"+receiptID, ""), 200)
	if _, ok := receipt["className"]; ok || receipt["channel"] != "teller" || receipt["studentName"] != "Siswa desk" {
		t.Fatalf("receipt: %v", receipt)
	}
	pdf := w.call(teller, "GET", "/finance/savings/deposits/"+depositID.String()+"/receipts", "", "Accept", "application/pdf")
	if pdf.Code != 200 || !bytes.Contains(pdf.Body.Bytes(), []byte("Belum ada rombel")) || !bytes.Contains(pdf.Body.Bytes(), []byte("Siswa desk")) || bytes.Contains(pdf.Body.Bytes(), []byte("(7A)")) {
		t.Fatalf("classless slip: %d %s", pdf.Code, pdf.Body.String())
	}

	var tellerCash value.ID
	if err := w.db.Owner.QueryRow(t.Context(), `SELECT id FROM finance.ledger_account
 WHERE unit_id=$1 AND kind='custody_cash' AND holder_kind='staff' AND holder_id=$2`, w.unit, w.staff["teller"]).Scan(&tellerCash); err != nil {
		t.Fatal(err)
	}
	h := w.must(w.call(teller, "POST", "/finance/savings/handovers",
		fmt.Sprintf(`{"custodyAccountId":"%s"}`, tellerCash), "Idempotency-Key", "teller-handover"), 201)
	w.must(w.call(treasurer, "POST", "/finance/savings/handovers/"+w.id(h).String()+"/count",
		`{"countedAmount":7000}`, "Idempotency-Key", "teller-count", "If-Match", fmt.Sprintf(`"%v"`, h["version"])), 200)

	report := w.must(w.call(treasurer, "GET", "/finance/savings/reports/unit?from=2027-02-12&to=2027-02-12", ""), 200)
	var found bool
	for _, raw := range report["items"].([]any) {
		row := raw.(map[string]any)
		totals := row["totals"].(map[string]any)
		if row["classGroupName"] == "Tanpa kelas" {
			found = true
			if totals["depositAmount"] != float64(7000) || totals["closingBalance"] != float64(7000) || row["accountCount"] != float64(1) {
				t.Fatalf("Tanpa kelas row: %v", row)
			}
		} else if totals["depositAmount"] != float64(0) {
			t.Fatalf("class row inherited classless deposit: %v", row)
		}
	}
	if !found {
		t.Fatalf("report missing Tanpa kelas: %v", report["items"])
	}

	// Existing placement flow keeps its class on the deposit, receipt and slip.
	placed := w.must(w.call(teller, "POST", "/finance/savings/deposits/teller",
		fmt.Sprintf(`{"accountId":"%s","amount":3000}`, w.accounts["a1"]), "Idempotency-Key", "teller-placed"), http.StatusCreated)
	if placed["classGroupId"] != w.classes["homeroom_a"].String() {
		t.Fatalf("placed teller deposit: %v", placed)
	}
	placedLine := placed["lines"].([]any)[0].(map[string]any)
	placedReceipt := w.must(w.call(teller, "GET", "/finance/savings/receipts/"+fmt.Sprint(placedLine["receiptId"]), ""), 200)
	if placedReceipt["className"] != "7A" {
		t.Fatalf("placed receipt: %v", placedReceipt)
	}
	placedPDF := w.call(teller, "GET", "/finance/savings/deposits/"+w.id(placed).String()+"/receipts", "", "Accept", "application/pdf")
	if placedPDF.Code != 200 || !bytes.Contains(placedPDF.Body.Bytes(), []byte("(7A)")) || bytes.Contains(placedPDF.Body.Bytes(), []byte("Belum ada rombel")) {
		t.Fatalf("placed slip: %d %s", placedPDF.Code, placedPDF.Body.String())
	}

	// A pupil whose active status cannot be confirmed gets the exact refusal and no new deposit.
	w.exec(`UPDATE people.student SET status='withdrawn', status_since='2027-02-12' WHERE id=$1`, w.students["b1"])
	const exact = "Setoran belum dicatat. Minta operator memeriksa rombel pada tanggal buku."
	refusals := []string{
		fmt.Sprintf(`{"accountId":"%s","amount":7000}`, w.accounts["b1"]),
		fmt.Sprintf(`{"accountId":"%s","amount":7000}`, value.NewID()),
	}
	for i, refusal := range refusals {
		p := w.must(w.call(teller, "POST", "/finance/savings/deposits/teller", refusal, "Idempotency-Key", fmt.Sprintf("refused-%d", i)), 422)
		if !strings.HasSuffix(fmt.Sprint(p["type"]), "student-not-registered") || p["title"] != exact {
			t.Fatalf("refusal %d: %v", i, p)
		}
	}
	other := savingsWorldOn(t, w.db)
	p := w.must(w.call(teller, "POST", "/finance/savings/deposits/teller",
		fmt.Sprintf(`{"accountId":"%s","amount":7000}`, other.accounts["a1"]), "Idempotency-Key", "refused-foreign"), 422)
	if !strings.HasSuffix(fmt.Sprint(p["type"]), "student-not-registered") || p["title"] != exact {
		t.Fatalf("cross-unit refusal: %v", p)
	}
	if n := w.count(`SELECT count(*) FROM finance.deposit_line WHERE account_id=$1`, w.accounts["b1"]); n != 0 {
		t.Fatalf("inactive pupil got %d deposit lines", n)
	}

	// A class deposit for an unplaced pupil is still refused and records nothing new.
	before := w.count(`SELECT count(*) FROM finance.deposit_line WHERE account_id=$1`, w.accounts["desk"])
	classDeposit := w.call(homeroom, "POST", "/finance/savings/deposits/collective",
		fmt.Sprintf(`{"classGroupId":"%s","lines":[{"accountId":"%s","amount":5000}]}`, w.classes["homeroom_a"], w.accounts["desk"]), "Idempotency-Key", "class-unplaced")
	if classDeposit.Code != 404 {
		t.Fatalf("class deposit for unplaced pupil: %d %s", classDeposit.Code, classDeposit.Body)
	}
	if after := w.count(`SELECT count(*) FROM finance.deposit_line WHERE account_id=$1`, w.accounts["desk"]); after != before {
		t.Fatalf("refused class deposit stored %d new lines", after-before)
	}

	// A deduction for an unplaced pupil is still refused.
	principal := w.principal("kepala-uji")
	purpose := w.must(w.call(w.subjects["operator"], "POST", "/finance/savings/purposes", `{"name":"Buku","maxAmount":50000}`), 201)
	purposeID := w.id(purpose)
	w.must(w.call(principal, "POST", "/finance/savings/purposes/"+purposeID.String()+"/approve", `{}`,
		"If-Match", fmt.Sprintf(`"%v"`, purpose["version"])), 200)
	deduction := w.call(treasurer, "POST", "/finance/savings/deductions",
		fmt.Sprintf(`{"purposeId":"%s","amount":1000,"accountIds":["%s"]}`, purposeID, w.accounts["desk"]), "Idempotency-Key", "deduction-unplaced")
	if q := w.must(deduction, 422); !strings.HasSuffix(fmt.Sprint(q["type"]), "student-not-registered") {
		t.Fatalf("deduction for unplaced pupil: %v", q)
	}
	if n := w.count(`SELECT count(*) FROM finance.debit_request WHERE account_id=$1`, w.accounts["desk"]); n != 0 {
		t.Fatalf("refused deduction stored %d requests", n)
	}
}

func TestSavingsAcrossYearEndWithoutPlacement(t *testing.T) {
	w := newSavingsWorld(t)
	enableFinanceFlags(w, "finance.teller_deposit", "finance.cash_custody", "finance.withdrawal", "finance.day_close")
	guardian := guardianWithPIN(w, "desk", 1)
	principal := w.principal("kepala")
	teller, treasurer := w.subjects["teller"], w.subjects["treasurer"]
	account := w.accounts["desk"]
	w.clock.now = time.Date(2026, 12, 31, 8, 0, 0, 0, time.UTC)
	w.exec(`UPDATE people.student SET status_since='2026-12-15' WHERE id=$1`, w.students["desk"])
	w.exec(`UPDATE finance.savings_account SET opened_on='2026-12-15' WHERE id=$1`, account)
	change := w.must(w.call(w.subjects["operator"], "POST", "/setting/policy-changes", `{"key":"finance.collection_channels","value":{"choices":["collective","teller"]},"effectiveFrom":"2026-12-31","reason":"Setoran langsung di loket"}`), 201)
	w.must(w.call(principal, "POST", "/setting/policy-changes/"+w.id(change).String()+"/approve", "{}"), 200)
	const base = "/finance/savings/"
	closeDay := w.must(w.call(treasurer, "POST", base+"day-closes", `{"businessDate":"2026-12-31","denominations":[{"value":10000,"form":"note","quantity":0}]}`), 201)
	w.must(w.call(treasurer, "POST", base+"day-closes/"+w.id(closeDay).String()+"/lock", `{"note":"Kas akhir tahun sudah dihitung"}`, "If-Match", `"1"`), 200)
	deposit := func(key string) map[string]any {
		t.Helper()
		return w.must(w.call(teller, "POST", base+"deposits/teller", fmt.Sprintf(`{"accountId":"%s","amount":10000}`, account), "Idempotency-Key", key), 201)
	}
	d := deposit("new-year")
	if d["postedOn"] != "2027-01-01" || d["classGroupId"] != nil || deposit("new-year")["id"] != d["id"] {
		t.Fatalf("posting or replay: %v", d)
	}
	var cash, safe value.ID
	if err := w.db.Owner.QueryRow(t.Context(), `SELECT id,(SELECT id FROM finance.ledger_account WHERE unit_id=$1 AND holder_kind='safe' AND kind='custody_cash') FROM finance.ledger_account WHERE unit_id=$1 AND holder_id=$2 AND kind='custody_cash'`, w.unit, w.staff["teller"]).Scan(&cash, &safe); err != nil {
		t.Fatal(err)
	}
	h := w.must(w.call(teller, "POST", base+"handovers", fmt.Sprintf(`{"custodyAccountId":"%s"}`, cash)), 201)
	w.must(w.call(treasurer, "POST", base+"handovers/"+w.id(h).String()+"/count", `{"countedAmount":10000}`, "If-Match", `"1"`), 200)
	body := fmt.Sprintf(`{"accountId":"%s","amount":3000,"paidFromAccountId":"%s"}`, account, safe)
	request := func(key string) map[string]any {
		t.Helper()
		return w.must(w.call(treasurer, "POST", base+"withdrawals", body, "Idempotency-Key", key), 201)
	}
	pending := request("three")
	id := w.id(pending)
	if request("three")["id"] != pending["id"] || pending["status"] != "pending_approval" || w.count(`SELECT count(*) FROM finance.debit_request WHERE id=$1 AND class_group_id IS NULL AND journal_id IS NULL AND expires_at='2027-01-02 00:00:00+07'`, id) != 1 || w.count(`SELECT count(*) FROM finance.ledger_journal WHERE source='finance.withdrawal'`) != 0 {
		t.Fatalf("pending: %v", pending)
	}
	decision := fmt.Sprintf(`{"channel":"teller_pin","guardianId":"%s","pin":"%s"}`, guardian, familyPIN)
	path := base + "withdrawals/" + id.String()
	wantProblem(t, w.call(teller, "POST", path+"/approve", decision, "If-Match", `"2"`), 412, "version-conflict")
	for i := range 2 {
		rec := w.call(teller, "POST", path+"/approve", decision, "If-Match", `"1"`, "Idempotency-Key", "pay-three")
		paid := w.must(rec, 200)
		if paid["postingDate"] != "2027-01-01" || paid["status"] != "approved" || paid["receiptNumber"] == nil || (i == 1 && rec.Header().Get("Idempotent-Replayed") != "true") {
			t.Fatalf("approval %v", paid)
		}
	}
	if w.count(`SELECT count(*) FROM finance.ledger_journal WHERE posted_on<>'2027-01-01'`) != 0 || w.count(`SELECT count(*) FROM (SELECT j.id FROM finance.ledger_journal j JOIN finance.ledger_posting p ON p.journal_id=j.id WHERE j.source IN ('finance.teller_deposit','finance.withdrawal') GROUP BY j.id HAVING count(*)=2 AND sum(p.amount)=0) balanced`) != 2 || w.count(`SELECT count(*) FROM audit.entry WHERE target_id=$1 AND action='finance.withdrawal.approve'`, id) != 1 {
		t.Fatal("unexpected posting date, journals or audit")
	}
	pdf := w.call(teller, "GET", path, "", "Accept", "application/pdf")
	if pdf.Code != 200 || !strings.Contains(pdf.Body.String(), "Penarikan") || !strings.Contains(pdf.Body.String(), "2027-01-01") {
		t.Fatal("missing withdrawal receipt")
	}
	expired := w.id(request("expire"))
	w.clock.now = time.Date(2027, 1, 1, 17, 0, 0, 0, time.UTC)
	wantProblem(t, w.call(teller, "POST", base+"withdrawals/"+expired.String()+"/approve", decision, "If-Match", `"1"`), 409, "request-expired")
	const period = "?from=2027-01-01&to=2027-01-01"
	report := w.must(w.call(treasurer, "GET", base+"reports/unit"+period, ""), 200)
	statement := base + "reports/accounts/" + account.String()
	summary := w.must(w.call(treasurer, "GET", statement+period, ""), 200)
	items := report["items"].([]any)
	if len(items) != 1 || items[0].(map[string]any)["classGroupName"] != "Tanpa kelas" {
		t.Fatalf("report: %v", items)
	}
	for _, r := range []map[string]any{report, items[0].(map[string]any), summary} {
		totals := r["totals"].(map[string]any)
		if totals["depositAmount"] != float64(10000) || totals["withdrawalAmount"] != float64(3000) || totals["closingBalance"] != float64(7000) {
			t.Fatalf("totals: %v", totals)
		}
	}
	if lines := w.must(w.call(treasurer, "GET", statement+"/lines"+period, ""), 200)["items"].([]any); len(lines) != 2 {
		t.Fatalf("statement: %v", lines)
	}
	w.clock.now = time.Date(2027, 2, 12, 3, 0, 0, 0, time.UTC)
	teacher := w.subjects["homeroom_a"]
	w.must(w.call(teacher, "GET", statement+period, ""), 200)
	w.must(w.call(teacher, "GET", path, ""), 404)
	w.must(w.call(teacher, "GET", base+"deposits/"+w.id(d).String()+"/receipts", "", "Accept", "application/pdf"), 404)
}
