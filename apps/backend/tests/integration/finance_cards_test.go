//go:build integration

package integration

import (
	"bytes"
	"fmt"
	"strings"
	"testing"
)

func TestSavingsCardsByRole(t *testing.T) {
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
	scan := w.call(teller, "GET", "/finance/savings/accounts?cardCode="+code, "")
	if scan.Code != 200 || !strings.Contains(scan.Body.String(), `"status":"blocked"`) {
		t.Fatal("blocked scan status", scan.Code)
	}
	issue("b1", "other")
	path := "/finance/savings/cards/sheet?classGroupId=" + w.classes["homeroom_a"].String()
	w.must(w.call(teacher, "GET", path, ""), 403)
	sheet := w.call(treasurer, "GET", path, "", "Accept", "application/pdf")
	if sheet.Code != 200 || sheet.Header().Get("Content-Type") != "application/pdf" || !bytes.Contains(sheet.Body.Bytes(), []byte("Siswa desk")) || strings.Contains(sheet.Body.String(), "Siswa b1") {
		t.Fatal("class sheet", sheet.Code, sheet.Header().Get("Content-Type"))
	}
	w.must(w.call(treasurer, "POST", "/finance/savings/cards/"+w.id(second).String()+"/block", `{"reason":"lost"}`, "If-Match", `"1"`), 200)
	w.exec(`INSERT INTO flag.feature_flags(key,unit_id,enabled) VALUES ('finance.teller_deposit',$1,true)`, w.unit)
	const deposit = "/finance/savings/deposits/teller"
	blocked := w.call(teller, "POST", deposit, fmt.Sprintf(`{"cardId":"%s","accountId":"%s","amount":7000}`, w.id(second), w.accounts["desk"]))
	if blocked.Code != 409 || !strings.Contains(blocked.Body.String(), "card-blocked") {
		t.Fatal("blocked deposit", blocked.Code)
	}
	w.must(w.call(teller, "POST", deposit, fmt.Sprintf(`{"accountId":"%s","amount":7000}`, w.accounts["desk"])), 201)
}
