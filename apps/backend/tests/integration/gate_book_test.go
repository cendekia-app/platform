//go:build integration

package integration

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"testing"
	"time"

	"go.uber.org/fx"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/security"
)

const (
	visits      = "/security/visits"
	duties      = "/security/duties"
	leaves      = "/security/leaves"
	gateConfirm = `{"confirmed":true}`
	gateGuard   = "homeroom_a"
)

type gateSchool struct{ *supplyWorld }

func newGateSchool(t *testing.T) *gateSchool {
	t.Helper()
	w := &gateSchool{&supplyWorld{newStudentWorld(t)}}
	w.exec(`INSERT INTO entitlement.activation(id,agreement_id,unit_id,module,starts_on,ends_on,created_by)
 SELECT $1,agreement_id,unit_id,'security',starts_on,ends_on,created_by FROM entitlement.activation WHERE unit_id=$2 AND module='finance'`, value.NewID(), w.unit)
	w.exec(`INSERT INTO flag.feature_flags(key,unit_id,enabled) VALUES ('security.gate',$1,true)`, w.unit)
	w.purpose = value.NewID()
	w.exec(`INSERT INTO privacy.consent_purpose(id,foundation_id,code,title,description,submission_key) VALUES ($1,$2,'early_leave','Pulang awal','Izin pulang','gate')`, w.purpose, w.foundation)
	w.consent("a1", w.guardians["a1"], w.unit, "given")
	w.openDoor()
	return w
}
func (w *gateSchool) book(role string) map[string]any {
	w.t.Helper()
	return w.must(w.teacher(role, "GET", "/security/book", ""), 200)
}
func (w *gateSchool) duty(role string) string {
	return fmt.Sprintf(`{"officerId":"%s","day":"%s","start":0,"end":1440}`, w.staff[role], value.Today(w.clock))
}
func (w *gateSchool) visit() string {
	return fmt.Sprintf(`{"name":"Indra","hostId":"%s","purpose":"service","expected":true}`, w.staff["operator"])
}
func (w *gateSchool) add(role, path, body string) string {
	w.t.Helper()
	return path + "/" + w.id(w.must(w.post(role, path, value.NewID().String(), 0, body), 201)).String()
}
func TestGateBook(t *testing.T) {
	t.Parallel()
	w := newGateSchool(t)
	wantProblem(t, w.post(gateGuard, visits, "off", 0, w.visit()), 403, "gate-duty")
	shift := w.add("operator", duties, w.duty(gateGuard))
	wantProblem(t, w.post("operator", duties, "duplicate", 0, w.duty(gateGuard)), 409, "gate-busy")
	wantProblem(t, w.post("operator", duties, "ineligible", 0, w.duty("treasurer")), 422, "gate-fields")
	w.must(w.post(gateGuard, visits, "in", 0, w.visit()), 201)
	retry := w.post(gateGuard, visits, "in", 0, w.visit())
	id := w.id(w.must(retry, 201))
	if retry.Header().Get("Idempotent-Replayed") != "true" {
		t.Fatal("lost retry")
	}
	wantProblem(t, w.post(gateGuard, visits, "in", 0, strings.Replace(w.visit(), "Indra", "Dita", 1)), 422, "idempotency-conflict")
	if n := len(rows(w.book("homeroom_b"), "rows")); n != 0 {
		t.Fatal("unassigned duty")
	}
	if got := rows(w.book(gateGuard), "rows"); len(got) != 2 || got[0]["name"] == nil {
		t.Fatal("missing guest")
	}
	w.race(gateGuard, visits+"/"+id.String()+"/finish", gateConfirm, 1)
	if w.count(`SELECT count(*) FROM security.gate_record WHERE visitor_name IS NOT NULL OR snapshot::text LIKE '%Indra%'`) != 0 {
		t.Fatal("name retained")
	}
	incident := w.add(gateGuard, "/security/incidents", `{"category":"hazard","place":"Tangga","action":"Tutup akses"}`)
	w.must(w.post("operator", shift+"/cancel", "cancel", 1, gateConfirm), 201)
	wantProblem(t, w.post(gateGuard, visits, "after", 0, w.visit()), 403, "gate-duty")
	w.race("operator", incident+"/resolve", `{"followUp":"Selesai"}`, 1)
	if rows(w.book("operator"), "rows")[0]["record"].(map[string]any)["followUp"] == nil {
		t.Fatal("missing response")
	}
}
func TestGateAudit(t *testing.T) {
	t.Parallel()
	w := newGateSchool(t)
	w.add("operator", duties, w.duty(gateGuard))
	w.add(gateGuard, visits, w.visit())
	w.book(gateGuard)
	if w.count(`SELECT count(*) FROM audit.read_entry WHERE target_type='security.gate_record' AND target_count=2`) != 1 || w.count(`SELECT count(*) FROM audit.entry WHERE target_type='security.gate_record' AND changes::text NOT LIKE '%Indra%'`) != 2 {
		t.Fatal("missing or over-detailed gate audit")
	}
}

func TestGatePickup(t *testing.T) {
	t.Parallel()
	w := newGateSchool(t)
	w.add("operator", duties, w.duty(gateGuard))
	w.add("operator", duties, w.duty("operator"))
	leave := func(child string) string {
		return fmt.Sprintf(`{"studentId":"%s","guardianId":"%s","name":"Santi","authorised":true}`, w.students[child], w.guardians["a1"])
	}
	wantProblem(t, w.post("operator", leaves, "wrong-child", 0, leave("b1")), 422, "gate-consent")
	path := w.add("operator", leaves, leave("a1"))
	wantProblem(t, w.post("operator", leaves, "duplicate", 0, leave("a1")), 409, "gate-busy")
	const check = `{"checked":true,"name":"Santi"}`
	wantProblem(t, w.post("operator", path+"/finish", "self", 1, check), 422, "gate-check")
	wantProblem(t, w.post(gateGuard, path+"/finish", "wrong", 1, `{"checked":true,"name":"Rini"}`), 422, "gate-check")
	w.must(w.post("operator", path+"/cancel", "cancel", 1, gateConfirm), 201)
	wantProblem(t, w.post(gateGuard, path+"/finish", "cancelled", 2, check), 409, "gate-closed")
	path = w.add("operator", leaves, leave("a1"))
	w.race(gateGuard, path+"/finish", check, 1)
	wantProblem(t, w.post("operator", leaves, "twice", 0, leave("a1")), 409, "gate-busy")
	w.clock.now = w.clock.now.Add(24 * time.Hour)
	w.add("operator", duties, w.duty(gateGuard))
	old := w.add("operator", leaves, leave("a1"))
	w.clock.now = w.clock.now.Add(24 * time.Hour)
	w.add("operator", duties, w.duty(gateGuard))
	wantProblem(t, w.post(gateGuard, old+"/finish", "expired", 1, check), 409, "gate-closed")
	path = w.add("operator", leaves, leave("a1"))
	w.consent("a1", w.guardians["a1"], w.unit, "withdrawn")
	wantProblem(t, w.post(gateGuard, path+"/finish", "withdrawn", 1, check), 422, "gate-consent")
	w.exec(`INSERT INTO flag.feature_flags(key,unit_id,enabled) VALUES ('preschool.daily_care',$1,true)`, w.unit)
	w.openDoor()
	wantProblem(t, w.post(gateGuard, path+"/finish", "daily", 1, check), 409, "gate-leave")
	if w.book("operator")["preschool"] != true {
		t.Fatal("pickup link missing")
	}
}
func TestGateAccess(t *testing.T) {
	t.Parallel()
	w := newGateSchool(t)
	if _, err := w.familyCount("a1", w.guardians["a1"], "SELECT count(*) FROM security.gate_record"); err == nil || !strings.Contains(err.Error(), "42501") {
		t.Fatal("family table access")
	}
	if w.teacher("treasurer", "GET", "/security/book", "").Code != 403 {
		t.Fatal("treasurer sees gate")
	}
	w.exec(`UPDATE flag.feature_flags SET enabled=false WHERE key='security.gate' AND unit_id=$1`, w.unit)
	w.openDoor()
	wantProblem(t, w.teacher("operator", "GET", "/security/book", ""), 403, "gate-off")
	w.exec(`UPDATE flag.feature_flags SET enabled=true WHERE key='security.gate' AND unit_id=$1`, w.unit)
	w.exec(`UPDATE entitlement.activation SET ends_on='2027-02-11' WHERE module='security' AND unit_id=$1`, w.unit)
	w.openDoor()
	w.book("operator")
	wantProblem(t, w.post("operator", duties, "lapsed", 0, w.duty(gateGuard)), 403, "module-read-only")
}
func TestGateRetryRetention(t *testing.T) {
	t.Parallel()
	w := newGateSchool(t)
	w.add("operator", duties, w.duty(gateGuard))
	w.must(w.post(gateGuard, visits, "guest-key", 0, w.visit()), 201)
	if w.count(`SELECT count(*) FROM security.gate_record WHERE request_key::text='guest-key'`) != 0 {
		t.Fatal("plain retry key stored beside name digest")
	}
	w.exec(`UPDATE security.gate_record SET retry_until=now()-interval '1 hour' WHERE action='security.visit.create'`)
	w.startGateWorker()
	w.untilGateCleared(`SELECT count(*) FROM security.gate_record WHERE action='security.visit.create' AND (request_key IS NOT NULL OR digest IS NOT NULL)`)
	if w.count(`SELECT count(*) FROM security.gate_record WHERE action='security.duty.create' AND digest IS NOT NULL`) != 1 {
		t.Fatal("removed live retry key")
	}
}

func TestGateRetention(t *testing.T) {
	t.Parallel()
	w := newGateSchool(t)
	w.add("operator", duties, w.duty(gateGuard))
	w.add(gateGuard, visits, w.visit())
	w.clock.now = w.clock.now.Add(24 * time.Hour)
	book := rows(w.book("operator"), "rows")
	if len(book) != 1 || book[0]["name"] != nil {
		t.Fatal("expired name visible or unmatched visit gone")
	}
	w.exec(`UPDATE security.gate_record SET expires_at=now()-interval '1 day' WHERE visitor_name IS NOT NULL`)
	const names = `SELECT count(*) FROM security.gate_record WHERE visitor_name IS NOT NULL`
	if w.count(names) != 1 {
		t.Fatal("no overdue visit")
	}
	w.startGateWorker()
	w.untilGateCleared(names)
}

func (w *gateSchool) startGateWorker() {
	t := w.t
	t.Helper()
	worker := fx.New(fx.NopLogger, app.Kernel(t.Context(), testConfig(w.db.WorkerURL), slog.New(slog.DiscardHandler)), security.Module, security.Worker)
	if err := worker.Start(t.Context()); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _, worker = worker.Stop(context.WithoutCancel(t.Context())), nil })
}
func (w *gateSchool) untilGateCleared(names string) {
	t := w.t
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for w.count(names) > 0 {
		if time.Now().After(deadline) {
			t.Fatal("expired gate data not erased")
		}
		time.Sleep(20 * time.Millisecond)
	}
}

func TestReviewGateIncidentOvernight(t *testing.T) {
	t.Parallel()
	w := newGateSchool(t)
	w.clock.now = time.Date(2027, 2, 12, 16, 59, 0, 0, time.UTC) // 23:59 WIB
	day := value.Today(w.clock)
	w.add("operator", duties, w.duty(gateGuard))
	path := w.add(gateGuard, "/security/incidents", `{"category":"hazard","place":"Tangga","action":"Tutup akses"}`)
	w.clock.now = w.clock.now.Add(time.Minute)
	incidents := func(role string) []map[string]any {
		t.Helper()
		var found []map[string]any
		for _, row := range rows(w.book(role), "rows") {
			record := row["record"].(map[string]any)
			if record["incident"] != nil {
				found = append(found, record)
			}
		}
		return found
	}
	w.add("operator", duties, w.duty(gateGuard))
	if len(incidents("operator")) != 1 || len(incidents(gateGuard)) != 1 {
		t.Fatal("unresolved hazard not carried forward")
	}
	w.must(w.post("operator", path+"/resolve", "resolve", 1, `{"followUp":"Selesai"}`), 201)
	if got := incidents("operator"); len(got) != 1 || got[0]["followUp"] != "Selesai" {
		t.Errorf("office lost the response on resolution day, got %d incidents", len(got))
	}
	if len(incidents(gateGuard)) != 0 {
		t.Error("duty shift sees closed incidents")
	}
	if w.count(`SELECT count(*) FROM security.gate_record WHERE entry_day=$1 AND action IN ('security.incident.create','security.incident.resolve')`, day) != 2 {
		t.Error("report day changed")
	}
	w.clock.now = w.clock.now.Add(12 * time.Hour)
	if len(incidents("operator")) != 1 {
		t.Error("response fell out at UTC midnight")
	}
	w.clock.now = w.clock.now.Add(12 * time.Hour)
	if len(incidents("operator")) != 0 {
		t.Error("resolved incident carried into next day")
	}
}
