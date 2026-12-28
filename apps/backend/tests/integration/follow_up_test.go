//go:build integration

package integration

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"go.uber.org/fx"

	"github.com/cendekia-app/platform/apps/backend/kernel/event"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules"
)

func followUpSchool(t *testing.T) attendanceWorld {
	t.Helper()
	w := newAttendanceWorld(t)
	w.subjects["principal"] = w.principal("Pimpinan")
	w.policy("calendar_confirmed", `{"boolean":true}`, "2027-01-04")
	w.exec(`INSERT INTO flag.feature_flags(key,unit_id,enabled) VALUES ('search.timeline',$1,true),('search.automation',$1,true)`, w.unit)
	return w
}

func followUpBus(t *testing.T, w attendanceWorld) event.Bus {
	t.Helper()
	var bus event.Bus
	opts := append(make([]fx.Option, 0, 3+len(servingModules)), modules.BindRelations, fx.Populate(&bus), fx.Replace(fx.Annotate(w.clock, fx.As(new(value.Clock)))))
	for _, m := range servingModules {
		opts = append(opts, m)
	}
	signedInHandler(t, w.db.AppURL, opts...)
	return bus
}

func registerAbsence(t *testing.T, w attendanceWorld, day string) event.Event {
	t.Helper()
	p := w.preview("homeroom_a", "homeroom_a", day)
	body := w.body("homeroom_a", day, p["basis"], "", w.mark("a1", "alpa", false), w.mark("a2", "hadir", true), w.mark("desk", "izin", false))
	w.must(w.call(w.subjects["homeroom_a"], "POST", "/attendance/registers", body, "Idempotency-Key", day), 201)
	var e event.Event
	if err := w.db.Owner.QueryRow(t.Context(), `SELECT id,name,unit_id,occurred_at,payload FROM attendance.outbox WHERE unit_id=$1 AND payload->>'day'=$2`, w.unit, day).Scan(&e.ID, &e.Name, &e.UnitID, &e.OccurredAt, &e.Payload); err != nil {
		t.Fatal(err)
	}
	return e
}

func TestWeeklyFollowUp(t *testing.T) {
	t.Parallel()
	w := followUpSchool(t)
	principal, teacher, other := w.subjects["principal"], w.subjects["homeroom_a"], w.subjects["homeroom_b"]
	const rule = "/search/rules/alpa"
	const work = "/search/follow-ups"
	const enable = `{"days":2,"enabled":true,"version":0}`
	if got := w.call(teacher, "PUT", rule, enable).Code; got != 403 {
		t.Fatalf("teacher changed policy: %d", got)
	}
	w.must(w.call(principal, "PUT", rule, enable), 200)
	w.refused(w.call(principal, "PUT", rule, enable), 409, "rule-changed")
	first := registerAbsence(t, w, "2027-02-11")
	second := registerAbsence(t, w, "2027-02-12")
	if got := w.must(w.call(principal, "GET", rule+"/preview?days=2", ""), 200)["count"]; got != float64(1) {
		t.Fatalf("preview %v", got)
	}
	list := func(user string) []any { return w.must(w.call(user, "GET", work, ""), 200)["items"].([]any) }
	if len(list(teacher)) != 0 {
		t.Fatal("preview created work")
	}
	bus := followUpBus(t, w)
	ctx := tenancy.With(t.Context(), tenancy.Scope{Unit: w.unit, Subject: event.RelaySubject, Write: true})
	results := make(chan error, 3)
	for _, e := range []event.Event{first, second, second} {
		go func() { results <- bus.Dispatch(ctx, e) }()
	}
	for range 3 {
		if err := <-results; err != nil {
			t.Fatal(err)
		}
	}
	tasks := list(teacher)
	if len(tasks) != 1 || len(list(other)) != 0 {
		t.Fatalf("expected one task in original class, got %d", len(tasks))
	}
	task := tasks[0].(map[string]any)
	if name, ok := task["className"].(string); !ok || name == "" {
		t.Fatal("missing class on task")
	}
	if task["observed"] != float64(2) || task["studentId"] != w.students["a1"].String() {
		t.Fatal("wrong reason or pupil")
	}
	path := fmt.Sprintf("%s/%s", work, task["id"])
	w.refused(w.call(other, "PUT", path, ""), 404, "history-missing")
	for range 2 {
		w.must(w.call(teacher, "PUT", path, ""), 200)
	}
	if len(list(teacher)) != 0 {
		t.Fatal("completed task remains")
	}
	log := w.must(w.call(principal, "GET", "/search/rules", ""), 200)["log"].([]any)
	if len(log) != 1 || log[0].(map[string]any)["done"] != true {
		t.Fatal("missing task history")
	}
	w.must(w.call(principal, "PUT", rule, `{"days":2,"enabled":false,"version":1}`), 200)
	keptApart(t, w.db, w.unit, pgx.Identifier{"search", "automation_rule"}, pgx.Identifier{"search", "follow_up"}, pgx.Identifier{"search", "inbox"})
	w.exec(`UPDATE entitlement.activation SET ends_on='2027-02-11' WHERE unit_id=$1 AND module='attendance'`, w.unit)
	w.clock.now = w.clock.now.Add(time.Minute) // Refresh the module activation calendar.
	w.refused(w.call(principal, "PUT", rule, `{"days":2,"enabled":true,"version":2}`), 403, "history-denied")
}

func TestWeeklyFollowUpOff(t *testing.T) {
	t.Parallel()
	w := newAttendanceWorld(t)
	w.refused(w.call(w.subjects["principal"], "GET", "/search/rules", ""), 409, "history-staff")
	w.refused(w.call(w.principal("Kepala"), "GET", "/search/rules", ""), 403, "history-denied")
	w.refused(w.call(w.subjects["homeroom_a"], "GET", "/search/follow-ups", ""), 403, "history-denied")
}

func TestHistoryFamilyGrants(t *testing.T) {
	t.Parallel()
	w := portalWorld(t)
	for _, table := range []string{"attendance.outbox", "search.inbox", "search.automation_rule", "search.follow_up"} {
		if _, err := w.familyCount("a1", w.guardians["a1"], "SELECT count(*) FROM "+table); err == nil || !strings.Contains(err.Error(), "42501") {
			t.Errorf("family read %s", table)
		}
	}
}

func TestWeeklyFollowUpDelivery(t *testing.T) {
	t.Parallel()
	w := followUpSchool(t)
	head := w.subjects["principal"]
	bus := followUpBus(t, w)
	ctx := tenancy.With(t.Context(), tenancy.Scope{Unit: w.unit, Subject: event.RelaySubject, Write: true})
	dispatch := func(e event.Event) {
		t.Helper()
		if err := bus.Dispatch(ctx, e); err != nil {
			t.Fatal(err)
		}
	}
	count := func() int { return w.count(`SELECT count(*) FROM search.follow_up WHERE unit_id=$1`, w.unit) }
	// A delayed delivery must not turn on a rule retrospectively.
	delayed := registerAbsence(t, w, "2027-02-10")
	w.clock.now = w.clock.now.Add(time.Minute)
	const enable = `{"days":1,"enabled":true,"version":0}`
	w.must(w.call(head, "PUT", "/search/rules/alpa", enable), 200)
	w.must(w.call(head, "PUT", "/search/rules/late", enable), 200)
	dispatch(delayed)
	if count() != 0 {
		t.Fatal("backfilled a task before activation")
	}
	w.must(w.call(head, "PUT", "/search/rules/alpa", `{"days":1,"enabled":false,"version":1}`), 200)
	recent := registerAbsence(t, w, "2027-02-11")
	invalid := recent
	invalid.Payload = []byte(`{"v":2}`)
	if err := bus.Dispatch(ctx, invalid); !event.IsPoison(err) {
		t.Fatalf("unexpected version: %v", err)
	}
	wrong := recent
	wrong.UnitID = value.NewID()
	if err := bus.Dispatch(ctx, wrong); !event.IsPoison(err) {
		t.Fatalf("wrong tenant: %v", err)
	}
	dispatch(recent)
	if count() != 1 || w.count(`SELECT count(*) FROM search.follow_up WHERE unit_id=$1 AND kind='late' AND student_id=$2`, w.unit, w.students["a2"]) != 1 {
		t.Fatal("only the late rule should create work")
	}
	w.must(w.call(head, "PUT", "/search/rules/alpa", `{"days":1,"enabled":true,"version":2}`), 200)
	dispatch(recent)
	if count() != 1 {
		t.Fatal("replay created another task")
	}
	dispatch(registerAbsence(t, w, "2027-02-12"))
	if count() != 2 {
		t.Fatal("expected one weekly task per kind")
	}
}
