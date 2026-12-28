//go:build integration

package integration

import (
	"bytes"
	"fmt"
	"strings"
	"testing"
)

func TestSavingsCardsByRole(t *testing.T) {
	t.Parallel()
	w := newSavingsWorld(t)
	treasurer, teller, teacher := w.subjects["treasurer"], w.subjects["teller"], w.subjects["homeroom_a"]
	issue := func(student, key string) map[string]any {
		return w.must(w.call(treasurer, "POST", "/finance/savings/accounts/"+w.accounts[student].String()+"/cards", "", "Idempotency-Key", key), 201)
	}
	w.must(w.call(teacher, "POST", "/finance/savings/accounts/"+w.accounts["desk"].String()+"/cards", ""), 403)
	first := issue("desk", "original")
	second := issue("desk", "replacement")
	if w.id(first) == w.id(second) || w.id(issue("desk", "replacement")) != w.id(second) {
		t.Fatal("replacement or replay failed")
	}
	code, ok := first["code"].(string)
	if !ok || len(code) != 26 {
		t.Fatal("missing card code")
	}
	scan := w.call(teller, "POST", "/finance/savings/cards/lookup", `{"cardCode":"`+code+`"}`)
	if scan.Code != 200 || !strings.Contains(scan.Body.String(), `"status":"blocked"`) {
		t.Fatal("blocked scan status", scan.Code)
	}
	other := issue("b1", "other")
	for _, missing := range []any{other["code"], "ZZZZZZZZZZZZZZZZZZZZZZZZZZ"} {
		w.must(w.call(teacher, "POST", "/finance/savings/cards/lookup", fmt.Sprintf(`{"cardCode":"%s"}`, missing)), 404)
	}
	path := "/finance/savings/cards/sheet?classGroupId=" + w.classes["homeroom_a"].String()
	w.must(w.call(teacher, "GET", path, ""), 403)
	sheet := w.call(treasurer, "GET", path, "", "Accept", "application/pdf")
	if sheet.Code != 200 || sheet.Header().Get("Content-Type") != "application/pdf" || !bytes.Contains(sheet.Body.Bytes(), []byte("Siswa desk")) || strings.Contains(sheet.Body.String(), "Siswa b1") {
		t.Fatal("class sheet", sheet.Code, sheet.Header().Get("Content-Type"))
	}
	w.must(w.call(treasurer, "POST", "/finance/savings/cards/"+w.id(second).String()+"/block", `{"reason":"lost"}`, "If-Match", `"1"`), 200)
	w.enableTeller()
	w.exec(`INSERT INTO flag.feature_flags(key,unit_id,enabled) VALUES ('finance.teller_deposit',$1,true)`, w.unit)
	const deposit = "/finance/savings/deposits/teller"
	blocked := w.call(teller, "POST", deposit, fmt.Sprintf(`{"cardId":"%s","accountId":"%s","amount":7000}`, w.id(second), w.accounts["desk"]))
	if blocked.Code != 409 || !strings.Contains(blocked.Body.String(), "card-blocked") {
		t.Fatal("blocked deposit", blocked.Code)
	}
	posted := w.must(w.call(teller, "POST", deposit, fmt.Sprintf(`{"accountId":"%s","amount":7000}`, w.accounts["desk"])), 201)
	w.must(w.call(treasurer, "POST", deposit, fmt.Sprintf(`{"accountId":"%s","amount":5000}`, w.accounts["a1"])), 201)
	all := w.must(w.call(teller, "GET", "/finance/savings/receipts", ""), 200)
	if rows, ok := all["items"].([]any); !ok || len(rows) != 2 {
		t.Fatal("expected unit-wide receipts without mine")
	}
	for _, subject := range []string{treasurer, teller} {
		r := w.must(w.call(subject, "GET", "/finance/savings/receipts?mine=true", ""), 200)
		rows, ok := r["items"].([]any)
		if !ok || len(rows) != 1 || (subject == treasurer && strings.Contains(fmt.Sprint(rows), w.id(posted).String())) || (subject == teller && (len(rows) != 1 || !strings.Contains(fmt.Sprint(rows), w.id(posted).String()))) {
			t.Fatal("unexpected teller receipt scope")
		}
	}
}

func TestFreezeCloseDepositRace(t *testing.T) {
	t.Parallel()
	w := newSavingsWorld(t)
	w.enableTeller()
	w.exec(`INSERT INTO flag.feature_flags(key,unit_id,enabled) VALUES ('finance.teller_deposit',$1,true)`, w.unit)
	path := "/finance/savings/accounts/" + w.accounts["desk"].String()
	start := make(chan struct{})
	type outcome struct {
		name string
		code int
		body string
	}
	results := make(chan outcome, 3)
	for _, name := range []string{"freeze", "close", "deposit"} {
		go func() {
			// Each caller has its own request diagnostics. All exercise the same server.
			client := *w
			<-start
			if name == "deposit" {
				r := client.call(w.subjects["teller"], "POST", "/finance/savings/deposits/teller", fmt.Sprintf(`{"accountId":"%s","amount":7000}`, w.accounts["desk"]))
				results <- outcome{name, r.Code, r.Body.String()}
				return
			}
			body := ""
			if name == "freeze" {
				body = `{"reason":"Synthetic freeze"}`
			}
			r := client.call(w.subjects["treasurer"], "POST", path+"/"+name, body, "If-Match", `"1"`)
			results <- outcome{name, r.Code, r.Body.String()}
		}()
	}
	close(start)
	codes := map[string]int{}
	var closeBody string
	for range 3 {
		result := <-results
		codes[result.name] = result.code
		if result.name == "close" {
			closeBody = result.body
		}
	}
	state := w.must(w.call(w.subjects["treasurer"], "GET", path, ""), 200)
	switch codes["close"] {
	case 200:
		if codes["freeze"] != 412 || codes["deposit"] != 409 || state["status"] != "closed" || state["pendingAmount"] != float64(0) {
			t.Fatalf("close won: %v", codes)
		}
	case 409, 412:
		expected := map[int]string{409: "/deposit-pending", 412: "/version-conflict"}
		if !strings.Contains(closeBody, expected[codes["close"]]) {
			t.Fatalf("unexpected close refusal: %v", codes)
		}
		if codes["freeze"] != 200 || codes["deposit"] != 201 || state["status"] != "frozen" || state["pendingAmount"] != float64(7000) {
			t.Fatalf("close lost: %v", codes)
		}
	default:
		t.Fatalf("unexpected outcome: %v", codes)
	}
}

func TestCardLookupIsolationAndLimits(t *testing.T) {
	t.Parallel()
	a := newSavingsWorld(t)
	b := savingsWorldOn(t, a.db)
	issued := b.must(b.call(b.subjects["treasurer"], "POST", "/finance/savings/accounts/"+b.accounts["desk"].String()+"/cards", ""), 201)
	const path = "/finance/savings/cards/lookup"
	lookup := func(w *savingsWorld, role, code string, status int) map[string]any {
		return w.must(w.call(w.subjects[role], "POST", path, fmt.Sprintf(`{"cardCode":"%s"}`, code)), status)
	}
	code := fmt.Sprint(issued["code"])
	lookup(b, "teller", code, 200)
	foreign := lookup(a, "teller", code, 404)
	const unknown = "ZZZZZZZZZZZZZZZZZZZZZZZZZZ"
	missing := lookup(a, "teller", unknown, 404)
	if foreign["type"] != missing["type"] || foreign["title"] != missing["title"] || foreign["detail"] != missing["detail"] {
		t.Fatal("foreign card distinguishable")
	}
	const malformed = "BAD_CARD_SENTINEL"
	lookup(a, "teller", malformed, 422)
	if strings.Contains(a.logs.String(), malformed) || !strings.Contains(a.logs.String(), "422") {
		t.Fatal("malformed card logging")
	}
	var count int
	err := a.db.Owner.QueryRow(t.Context(), `SELECT count(*) FROM audit.read_entry r WHERE unit_id=$1 AND operation='lookupSavingsCard' AND target_count=0 AND strpos(to_jsonb(r)::text,$2)=0 AND strpos(to_jsonb(r)::text,$3)=0`, a.unit, code, unknown).Scan(&count)
	if err != nil || count != 2 {
		t.Fatalf("anonymous misses: %d, %v", count, err)
	}
	for range 58 {
		lookup(a, "teller", unknown, 404)
	}
	lookup(a, "teller", unknown, 429)
	lookup(a, "treasurer", unknown, 404)
}
