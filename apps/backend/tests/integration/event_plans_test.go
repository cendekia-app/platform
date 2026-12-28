//go:build integration

package integration

import (
	"fmt"
	"strings"
	"testing"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

const (
	eventPath   = "/events/plans"
	eventMember = "homeroom_a"
	eventOK     = `{"confirmed":true}`
	eventGuest  = `{"ticket":"A-07","signed":false}`
	eventReport = `{"spent":75000,"evidence":"LPJ-1","results":"Pentas selesai","obstacles":"Hujan","next":"Siapkan tenda"}`
)

type programmeSchool struct{ *supplyWorld }

func newProgrammeSchool(t *testing.T) *programmeSchool {
	t.Helper()
	w := &programmeSchool{&supplyWorld{newStudentWorld(t)}}
	w.exec(`INSERT INTO entitlement.activation(id,agreement_id,unit_id,module,starts_on,ends_on,created_by)
 SELECT $1,agreement_id,unit_id,'events',starts_on,ends_on,created_by FROM entitlement.activation WHERE unit_id=$2 AND module='finance'`, value.NewID(), w.unit)
	w.exec(`INSERT INTO flag.feature_flags(key,unit_id,enabled) VALUES ('events.programme',$1,true)`, w.unit)
	w.purpose = value.NewID()
	w.exec(`INSERT INTO privacy.consent_purpose(id,foundation_id,code,title,description,submission_key) VALUES ($1,$2,'school_event','Acara','Izin acara','event')`, w.purpose, w.foundation)
	w.consent("a1", w.guardians["a1"], w.unit, "given")
	w.openDoor()
	w.subjects["principal"] = w.principal("kepala")
	return w
}

func (w *programmeSchool) draft() string {
	day := value.Today(w.clock)
	slot := w.id(w.must(w.post("operator", "/roster/school-events", value.NewID().String(), 0, fmt.Sprintf(`{"title":"Pentas","kind":"activity","startsOn":"%s","endsOn":"%s","note":""}`, day, day)), 201))
	return fmt.Sprintf(`{"calendarId":"%s","calendarVersion":1,"venue":"Aula","proposal":"P-1","capacity":1,"funding":"Sekolah","budget":90000,"tasks":[{"staffId":"%s","work":"Pintu","due":"%s"}]}`, slot, w.staff[eventMember], day)
}
func (w *programmeSchool) openEvent() string {
	path := eventPath + "/" + w.id(w.must(w.post("operator", eventPath, "new", 0, w.draft()), 201)).String()
	w.must(w.post("principal", path+"/open", "open", 1, eventOK), 201)
	return path
}
func (w *programmeSchool) desk(path, role string) map[string]any {
	return w.must(w.teacher(role, "GET", path, ""), 200)
}
func TestEventDuplicateSchedule(t *testing.T) {
	t.Parallel()
	w := newProgrammeSchool(t)
	draft := w.draft()
	w.must(w.post("operator", eventPath, "first", 0, draft), 201)
	wantProblem(t, w.post("operator", eventPath, "again", 0, draft), 409, "events-linked")
}

func TestEventPlan(t *testing.T) {
	t.Parallel()
	w := newProgrammeSchool(t)
	draft := w.draft()
	path := eventPath + "/" + w.id(w.must(w.post("operator", eventPath, "create", 0, draft), 201)).String()
	retry := w.post("operator", eventPath, "create", 0, draft)
	w.must(retry, 201)
	if retry.Header().Get("Idempotent-Replayed") != "true" {
		t.Fatal("lost retry")
	}
	edit := strings.Replace(draft, "Aula", "Lapangan", 1)
	wantProblem(t, w.post("operator", eventPath, "create", 0, edit), 422, "idempotency-conflict")
	w.must(w.post("operator", path+"/change", "change", 1, edit), 201)
	if w.post("operator", path+"/open", "self", 2, eventOK).Code != 403 {
		t.Fatal("self approval")
	}
	w.must(w.post("principal", path+"/open", "open", 2, eventOK), 201)
	if len(w.list(eventMember, eventPath)) != 1 || len(w.list("homeroom_b", eventPath)) != 0 {
		t.Fatal("committee filter")
	}
	wantProblem(t, w.teacher("homeroom_b", "GET", path, ""), 404, "not-found")
	wantProblem(t, w.post("homeroom_b", path+"/roll", "other", 3, fmt.Sprintf(`{"seatId":"%s","present":true}`, value.NewID())), 404, "not-found")
	w.race("operator", path+"/book", eventGuest, 3)
	wantProblem(t, w.post("operator", path+"/book", "duplicate", 4, eventGuest), 409, "events-repeat")
	wantProblem(t, w.post("operator", path+"/book", "full", 4, strings.Replace(eventGuest, "07", "08", 1)), 409, "events-full")
	seat := rows(w.desk(path, eventMember), "seats")[0]["id"]
	w.must(w.post("operator", path+"/withdraw", "free", 4, fmt.Sprintf(`{"seatId":"%s"}`, seat)), 201)
	w.must(w.post("operator", path+"/book", "again", 5, eventGuest), 201)
	wantProblem(t, w.post("operator", path+"/report", "premature", 6, eventReport), 422, "events-incomplete")
	w.must(w.post(eventMember, path+"/tasks", "done", 6, `{"index":0,"done":true}`), 201)
	wantProblem(t, w.post("operator", path+"/report", "roll", 7, eventReport), 422, "events-incomplete")
	seat = rows(w.desk(path, eventMember), "seats")[0]["id"]
	for i, present := range []bool{false, true} {
		w.must(w.post(eventMember, path+"/roll", value.NewID().String(), 7+i, fmt.Sprintf(`{"seatId":"%s","present":%t}`, seat, present)), 201)
	}
	w.must(w.post("operator", path+"/report", "report", 9, eventReport), 201)
	if w.desk(path, "principal")["report"] == nil || w.count(`SELECT count(*) FROM events.programme WHERE budget=90000 AND spent=75000`) != 1 {
		t.Fatal("missing report")
	}
	wantProblem(t, w.post("operator", path+"/report", "second", 10, eventReport), 409, "events-stage")
	if w.count(`SELECT count(*) FROM audit.read_entry WHERE target_type='events.programme'`) == 0 || w.count(`SELECT count(*) FROM audit.entry WHERE target_type='events.programme' AND changes::text NOT LIKE '%A-07%'`) != 10 {
		t.Fatal("audit coverage")
	}
}
func TestEventPermission(t *testing.T) {
	t.Parallel()
	w := newProgrammeSchool(t)
	path := w.openEvent()
	seat := func(child string) string {
		return fmt.Sprintf(`{"studentId":"%s","guardianId":"%s","slip":"SP-101","signed":true}`, w.students[child], w.guardians["a1"])
	}
	wantProblem(t, w.post("operator", path+"/book", "wrong", 2, seat("b1")), 422, "events-consent")
	wantProblem(t, w.post("operator", path+"/book", "unsign", 2, strings.Replace(seat("a1"), "true", "false", 1)), 422, "events-fields")
	w.must(w.post("operator", path+"/book", "pupil", 2, seat("a1")), 201)
	row := rows(w.desk(path, eventMember), "seats")[0]
	if row["slip"] != nil || row["pupil"] == nil {
		t.Fatal("wrong door details")
	}
	w.consent("a1", w.guardians["a1"], w.unit, "withdrawn")
	wantProblem(t, w.post(eventMember, path+"/roll", "withdrawn", 3, fmt.Sprintf(`{"seatId":"%s","present":true}`, row["id"])), 422, "events-consent")
	w.exec(`UPDATE roster.school_event SET version=version+1 WHERE unit_id=$1`, w.unit)
	if w.desk(path, "operator")["changed"] != true {
		t.Fatal("stale event not flagged")
	}
	wantProblem(t, w.post("operator", path+"/book", "moved", 3, eventGuest), 409, "events-calendar")
	w.must(w.post("operator", path+"/cancel", "cancel", 3, `{"reason":"Pindah hari"}`), 201)
	if w.list("operator", eventPath)[0]["stage"] != "cancelled" {
		t.Fatal("not cancelled")
	}
}
func TestEventAccess(t *testing.T) {
	t.Parallel()
	w := newProgrammeSchool(t)
	for _, table := range []string{"programme", "submission"} {
		if _, err := w.familyCount("a1", w.guardians["a1"], "SELECT count(*) FROM events."+table); err == nil || !strings.Contains(err.Error(), "42501") {
			t.Fatal("family table access")
		}
	}
	if w.teacher("treasurer", "GET", eventPath, "").Code != 403 {
		t.Fatal("treasurer sees plans")
	}
	w.exec(`UPDATE flag.feature_flags SET enabled=false WHERE key='events.programme' AND unit_id=$1`, w.unit)
	w.openDoor()
	wantProblem(t, w.teacher("operator", "GET", eventPath, ""), 403, "events-off")
	w.exec(`UPDATE flag.feature_flags SET enabled=true WHERE key='events.programme' AND unit_id=$1`, w.unit)
	w.exec(`UPDATE entitlement.activation SET ends_on='2027-02-11' WHERE module='events' AND unit_id=$1`, w.unit)
	w.openDoor()
	w.list("operator", eventPath)
	wantProblem(t, w.post("operator", eventPath, "lapsed", 0, w.draft()), 403, "module-read-only")
}
