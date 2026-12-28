//go:build integration

package integration

import (
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// Report only the problem type. The response and request can contain a card or pupil.
func gateResult(t *testing.T, r *httptest.ResponseRecorder, status int) map[string]any {
	t.Helper()
	var body map[string]any
	_ = json.Unmarshal(r.Body.Bytes(), &body)
	if r.Code != status {
		t.Fatalf("gate status %d (%v), want %d", r.Code, body["type"], status)
	}
	return body
}

func enableGate(w *savingsWorld) {
	w.exec(`INSERT INTO flag.feature_flags(key,unit_id,enabled) VALUES ('attendance.devices',$1,true),('people.cards',$1,true)`, w.unit)
}
func issueGateCard(w *savingsWorld, child string) (id, code string) {
	w.t.Helper()
	r := w.call(w.subjects["operator"], "POST", cardsPath, issueBody("student", w.students[child]))
	c := rows(gateResult(w.t, r, 200), "items")[0]
	return fmt.Sprint(c["card"].(map[string]any)["id"]), fmt.Sprint(c["code"])
}

func TestSchoolGateOff(t *testing.T) {
	t.Parallel()
	w := newAttendanceWorld(t)
	r := w.call(w.subjects["operator"], "GET", "/attendance/gate", "")
	if problem := gateResult(t, r, 403); problem["type"] != "https://cendekia.app/problems/gate-off" {
		t.Fatal("operator should reach the disabled gate")
	}
}

func TestSchoolGate(t *testing.T) {
	t.Parallel()
	w := newAttendanceWorld(t)
	op, teacher := w.subjects["operator"], w.subjects["homeroom_a"]
	const desk = "/attendance/gate"
	const devices = "/attendance/devices"
	const chips = "/attendance/chips"
	const pair = "/attendance/kiosk/pair"
	enableGate(w.savingsWorld)
	w.clock.now = w.clock.now.Add(time.Minute) // 10.01 local time
	w.policy("calendar_confirmed", `{"boolean":true}`, "2027-01-04")
	gateResult(t, w.call(teacher, "GET", desk, ""), 403)
	gateResult(t, w.call(op, "GET", desk, ""), 200)
	body := `{"lateAfter":"06:55","shareWithFamily":false}`
	gateResult(t, w.call(op, "PATCH", desk, body, "If-Match", `"0"`), 200)
	gateResult(t, w.call(op, "PATCH", desk, body, "If-Match", `"0"`), 412)
	code := strings.Repeat("a", 16)
	token := strings.Repeat("b", 64)
	register := fmt.Sprintf(`{"label":"Gerbang","kind":"kiosk","secret":%q}`, code)
	device := gateResult(t, w.call(op, "POST", devices, register, "Idempotency-Key", "reg"), 201)
	if device["state"] != "waiting" || device["secret"] != nil {
		t.Fatal("unexpected kiosk state or credentials")
	}
	gateResult(t, w.call(op, "POST", devices, strings.Replace(register, "Gerbang", "Barat", 1), "Idempotency-Key", "reg"), 422)
	pairing := fmt.Sprintf(`{"token":%q}`, token)
	outcomes := make(chan int, 2)
	for range 2 {
		go func() { outcomes <- w.call("", "POST", pair, pairing, "X-Gate-Credential", code).Code }()
	}
	a, b := <-outcomes, <-outcomes
	if min(a, b) != 200 || max(a, b) != 401 {
		t.Fatalf("concurrent pair statuses %d and %d", a, b)
	}
	gateResult(t, w.call("", "POST", pair, pairing), 422)
	gateResult(t, w.call("", "POST", pair, pairing, "X-Gate-Credential", code), 401)
	if again := gateResult(t, w.call(op, "POST", devices, register, "Idempotency-Key", "reg"), 201); again["state"] != "active" || again["id"] != device["id"] {
		t.Fatal("device replay changed the pairing")
	}
	card, qr := issueGateCard(w.savingsWorld, "a1")
	_, other := issueGateCard(w.savingsWorld, "a2")
	staff := rows(gateResult(t, w.call(op, "POST", cardsPath, issueBody("staff", w.staff["teller"])), 200), "items")[0]
	staffID := fmt.Sprint(staff["card"].(map[string]any)["id"])
	gateResult(t, w.call(op, "POST", chips, fmt.Sprintf(`{"cardId":%q,"chip":"0000012345"}`, staffID)), 409)
	if len(gateResult(t, w.call(op, "GET", desk, ""), 200)["devices"].([]any)) != 1 {
		t.Fatal("missing active kiosk")
	}
	chip := "0000012345"
	link := fmt.Sprintf(`{"cardId":%q,"chip":%q}`, card, chip)
	for range 2 {
		gateResult(t, w.call(op, "POST", chips, link, "Idempotency-Key", "bind"), 200)
	}
	gateResult(t, w.call(op, "POST", chips, strings.Replace(link, chip, "1234567890", 1), "Idempotency-Key", "bind"), 422)
	gateResult(t, w.call(op, "POST", chips, link), 409)
	gateResult(t, w.call(teacher, "POST", chips, link), 403)
	tap := func(scan, key string, age int) *httptest.ResponseRecorder {
		return w.call("", "POST", "/attendance/kiosk/taps", fmt.Sprintf(`{"code":%q,"ageSeconds":%d}`, scan, age), "Idempotency-Key", key, "X-Gate-Credential", token)
	}
	if got := gateResult(t, tap("0000000000", "unknown", 0), 200); len(got) != 0 {
		t.Fatalf("unknown card response included %d fields", len(got))
	}
	gateResult(t, tap(chip, "old", 86401), 422)
	for _, age := range []int{60, 18000} {
		result := gateResult(t, tap(chip, "same", age), 200)
		ar, _ := result["arrival"].(map[string]any)
		if ar["localTime"] != "10.00 WIB" || ar["late"] != true || result["className"] != "7A" || len(result) != 3 {
			t.Fatal("missing, excessive or inconsistent kiosk feedback")
		}
	}
	gateResult(t, tap(other, "same", 60), 422)
	gateResult(t, tap(qr, "early", 11160), 200)
	group := rows(gateResult(t, w.call(teacher, "GET", "/attendance/classes", ""), 200), "items")
	if len(group) != 1 || group[0]["arrived"] != float64(1) {
		t.Fatal("unexpected class count")
	}
	day := "2027-02-12"
	preview := w.preview("homeroom_a", "homeroom_a", day)
	found := false
	for _, row := range rows(preview, "pupils") {
		if row["arrival"] != nil {
			arrival := row["arrival"].(map[string]any)
			if found || row["id"] != w.students["a1"].String() || arrival["localTime"] != "06.55 WIB" || arrival["late"] != false {
				t.Fatal("wrong earliest arrival")
			}
			found = true
		}
	}
	if !found || preview["accepted"] != nil {
		t.Fatal("missing suggestion or unintended submission")
	}
	gateResult(t, w.call(w.subjects["homeroom_b"], "GET", "/attendance/class-groups/"+w.classes["homeroom_a"].String()+"/register-preview?day="+day, ""), 404)
	submission := w.body("homeroom_a", day, preview["basis"], "", w.mark("a1", "izin", false), w.mark("a2", "alpa", false), w.mark("desk", "hadir", false))
	accepted := gateResult(t, w.call(teacher, "POST", "/attendance/registers", submission), 201)
	gateResult(t, tap(other, "after-submission", 0), 200)
	latest, _ := w.preview("homeroom_a", "homeroom_a", day)["accepted"].(map[string]any)
	if latest["id"] != accepted["id"] || latest["version"] != accepted["version"] || fmt.Sprint(latest["marks"]) != fmt.Sprint(accepted["marks"]) {
		t.Fatal("a tap changed the accepted register")
	}
	gateResult(t, w.call(op, "POST", cardsPath+"/"+card+"/block", `{"reason":"lost"}`, "If-Match", `"1"`), 200)
	if len(gateResult(t, tap(chip, "blocked", 0), 200)) != 0 {
		t.Fatal("blocked chip identified")
	}
	gateResult(t, w.call(op, "POST", chips, link), 409)
	revoke := devices + "/" + fmt.Sprint(device["id"]) + "/revoke"
	gateResult(t, w.call(op, "POST", revoke, "", "If-Match", `"1"`), 412)
	gateResult(t, w.call(op, "POST", revoke, "", "If-Match", `"2"`), 200)
	gateResult(t, tap(other, "revoked", 0), 401)
	gateResult(t, w.call(op, "POST", devices, strings.Replace(register, code, strings.Repeat("c", 16), 1)), 201)
	w.clock.now = w.clock.now.Add(10 * time.Minute)
	gateResult(t, w.call("", "POST", pair, pairing, "X-Gate-Credential", strings.Repeat("c", 16)), 401)
	if strings.Contains(w.logs.String(), token) || strings.Contains(w.logs.String(), chip) || strings.Contains(w.logs.String(), qr) {
		t.Fatal("sensitive gate data logged")
	}
}

func TestGateFamily(t *testing.T) {
	t.Parallel()
	w := portalWorld(t)
	enableGate(w.savingsWorld)
	op := w.subjects["operator"]
	code, token := strings.Repeat("a", 16), strings.Repeat("f", 64)
	card, _ := issueGateCard(w.savingsWorld, "a1")
	gateResult(t, w.call(op, "POST", "/attendance/chips", fmt.Sprintf(`{"cardId":%q,"chip":"0000098765"}`, card)), 200)
	gateResult(t, w.call(op, "POST", "/attendance/devices", fmt.Sprintf(`{"label":"Timur","kind":"machine","secret":%q}`, code)), 422)
	gateResult(t, w.call(op, "POST", "/attendance/devices", fmt.Sprintf(`{"label":"Timur","kind":"kiosk","secret":%q}`, code)), 201)
	gateResult(t, w.call("", "POST", "/attendance/kiosk/pair", fmt.Sprintf(`{"token":%q}`, token), "X-Gate-Credential", code), 200)
	age := int(w.clock.now.Sub(time.Date(2027, 2, 11, 23, 47, 0, 0, time.UTC)) / time.Second)
	tap := func(credential, key string, status int) {
		t.Helper()
		body := fmt.Sprintf(`{"code":"0000098765","ageSeconds":%d}`, age)
		gateResult(t, w.call("", "POST", "/attendance/kiosk/taps", body, "Idempotency-Key", key, "X-Gate-Credential", credential), status)
	}
	checkCount := func(want int) {
		t.Helper()
		var n int
		if err := w.db.Owner.QueryRow(t.Context(), "SELECT count(*) FROM attendance.gate_tap WHERE unit_id=$1", w.unit).Scan(&n); err != nil || n != want {
			t.Fatalf("saw %d arrivals, want %d, query error %v", n, want, err)
		}
	}
	tap(strings.Repeat("d", 64), "wrong", 401)
	checkCount(0)
	for range 2 {
		tap(token, "first", 200)
	}
	checkCount(1)
	const path = "/attendance/family/attendance"
	if gateResult(t, w.about("ibu", "a1", path), 200)["arrival"] != nil {
		t.Fatal("shared by default")
	}
	gateResult(t, w.call(op, "PATCH", "/attendance/gate", `{"lateAfter":"","shareWithFamily":true}`, "If-Match", `"0"`), 200)
	a, _ := gateResult(t, w.about("ibu", "a1", path), 200)["arrival"].(map[string]any)
	if a["localTime"] != "06.47 WIB" || a["day"] != "2027-02-12" {
		t.Fatal("guardian cannot see arrival")
	}
	gateResult(t, w.about("lain", "a1", path), 404)
	if gateResult(t, w.about("lain", "b1", path), 200)["arrival"] != nil {
		t.Fatal("another family read an arrival")
	}
	for _, table := range []string{"attendance.gate_device", "attendance.gate_policy", "attendance.gate_tap", "people.card_chip"} {
		if _, err := w.familyCount("a1", w.guardians["a1"], "SELECT count(*) FROM "+table); err == nil || !strings.Contains(err.Error(), "42501") {
			t.Errorf("family table access to %s was not denied", table)
		}
	}
	keptApart(t, w.db, w.unit, pgx.Identifier{"attendance", "gate_device"}, pgx.Identifier{"attendance", "gate_policy"}, pgx.Identifier{"attendance", "gate_tap"}, pgx.Identifier{"people", "card_chip"})
	w.exec(`UPDATE entitlement.activation SET ends_on='2027-02-11' WHERE unit_id=$1 AND module='attendance'`, w.unit)
	w.clock.now = w.clock.now.Add(time.Minute) // refresh the activation calendar
	tap(token, "lapsed", 401)
	checkCount(1)
	if strings.Contains(w.logs.String(), token) || strings.Contains(w.logs.String(), "0000098765") {
		t.Fatal("card or credential logged")
	}
	gateResult(t, w.call(op, "POST", "/attendance/devices/"+value.NewID().String()+"/revoke", "", "If-Match", `"1"`), 403)
}
