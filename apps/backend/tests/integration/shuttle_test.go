//go:build integration

package integration

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

const shuttlePath = "/transport/routes"
const departForSchool = `{"direction":"school"}`

type busSchool struct {
	*supplyWorld
	purposeID value.ID
}

func newBusSchool(t *testing.T) *busSchool {
	t.Helper()
	w := &busSchool{&supplyWorld{newStudentWorld(t)}, value.NewID()}
	w.exec(`INSERT INTO entitlement.activation(id,agreement_id,unit_id,module,starts_on,ends_on,created_by)
 SELECT $1,agreement_id,unit_id,'transport',starts_on,ends_on,created_by FROM entitlement.activation WHERE unit_id=$2 AND module='finance'`, value.NewID(), w.unit)
	w.exec(`INSERT INTO privacy.consent_purpose(id,foundation_id,code,title,description,submission_key) VALUES ($1,$2,'school_transport','Antar jemput','Layanan antar jemput murid','bus')`, w.purposeID, w.foundation)
	w.exec(`INSERT INTO flag.feature_flags(key,unit_id,enabled) VALUES ('transport.shuttle',$1,true)`, w.unit)
	w.authoriseRide("a1", "given")
	w.openDoor()
	return w
}

func (w *busSchool) authoriseRide(child, decision string) {
	before := w.purpose
	w.purpose = w.purposeID
	w.consent(child, w.guardians[child], w.unit, decision)
	w.purpose = before
}
func (w *busSchool) plan(student value.ID, helper string) string {
	return fmt.Sprintf(`{"provider":"school","plate":"L 11 CD","seats":1,"label":"Utara","driverId":"%s","attendantId":"%s","registration":"2028-03-01","inspection":"2028-03-02","licence":"2028-03-03","archived":false,"riders":[{"studentId":"%s","stop":"Balai desa"}]}`, w.staff["operator"], w.staff[helper], student)
}

func (w *busSchool) route(body string) string {
	w.t.Helper()
	return shuttlePath + "/" + w.id(w.must(w.post("operator", shuttlePath, value.NewID().String(), 0, body), 201)).String()
}

func TestShuttleEmpty(t *testing.T) {
	t.Parallel()
	w := newBusSchool(t)
	treasury := w.must(w.teacher("treasurer", "GET", "/transport/riders", ""), 200)
	crew := w.must(w.teacher("homeroom_a", "GET", shuttlePath, ""), 200)
	family := w.must(w.about("ibu", "a1", "/transport/child"), 200)
	for label, value := range map[string]any{
		"riders": treasury["items"], "routes": crew["items"], "staff": crew["staff"],
		"pupils": crew["pupils"], "journeys": family["items"],
	} {
		if list, ok := value.([]any); !ok || len(list) != 0 {
			t.Errorf("%s should return an empty array, got %T", label, value)
		}
	}
}

func TestShuttleJourney(t *testing.T) {
	t.Parallel()
	w := newBusSchool(t)
	id := w.students["a1"]
	body := w.plan(id, "homeroom_a")
	path := w.route(body)
	if len(w.list("homeroom_b", shuttlePath)) != 0 || len(w.list("homeroom_a", shuttlePath)) != 1 {
		t.Fatal("incorrect attendant scope")
	}
	if got := w.list("treasurer", "/transport/riders"); len(got) != 1 || got[0]["plan"] != nil || len(rows(got[0], "pupils")) != 1 {
		t.Fatal("treasury does not have a minimal roster")
	}
	start := path + "/departures"
	wantProblem(t, w.post("operator", start, "driver", 1, departForSchool), 403, "transport-crew")
	wantProblem(t, w.post("homeroom_b", start, "other", 1, departForSchool), 403, "transport-crew")
	w.race("homeroom_a", start, departForSchool, 1)
	wantProblem(t, w.post("operator", path, "edit", 2, body), 409, "transport-active")
	other := w.route(body)
	wantProblem(t, w.post("homeroom_a", other+"/departures", "busy", 1, departForSchool), 409, "transport-busy")
	mark := func(event string) string {
		return fmt.Sprintf(`{"studentId":"%s","event":"%s","observed":"%s"}`, id, event, w.clock.Now().Format(time.RFC3339Nano))
	}
	const attendant = "homeroom_a"
	check := path + "/checks"
	marks := path + "/marks"
	const swept = `{"swept":true}`
	wantProblem(t, w.post(attendant, check, "empty", 2, swept), 422, "transport-count")
	board := mark("board")
	w.must(w.post(attendant, marks, "ride", 2, board), 201)
	if w.post(attendant, marks, "ride", 2, board).Header().Get("Idempotent-Replayed") != "true" {
		t.Fatal("lost retry")
	}
	wantProblem(t, w.post(attendant, marks, "ride", 2, mark("absent")), 422, "idempotency-conflict")
	wantProblem(t, w.post(attendant, check, "onboard", 3, swept), 422, "transport-count")
	const family = "/transport/child"
	reads := func(user, child string) []map[string]any {
		return rows(w.must(w.about(user, child, family), 200), "items")
	}
	rides := reads("ibu", "a1")
	if len(rides) != 1 || rides[0]["aboard"] == nil || rides[0]["alighted"] != nil || rides[0]["studentId"] != nil || rides[0]["stop"] != nil {
		t.Fatal("incorrect boarding disclosure")
	}
	if len(reads("lain", "b1")) != 0 {
		t.Fatal("another family's trip")
	}
	wantProblem(t, w.about("lain", "a1", family), 404, "child-not-found")
	w.must(w.post(attendant, marks, "fix", 3, mark("reset")), 201)
	if reads("ibu", "a1")[0]["aboard"] != nil {
		t.Fatal("guardian still sees corrected mark")
	}
	w.must(w.post(attendant, marks, "board", 4, board), 201)
	w.must(w.post(attendant, marks, "home", 5, mark("alight")), 201)
	wantProblem(t, w.post(attendant, check, "no-sweep", 6, `{"swept":false}`), 422, "transport-count")
	w.must(w.post(attendant, check, "sweep", 6, swept), 201)
	if reads("ibu", "a1")[0]["alighted"] == nil {
		t.Fatal("no alighting evidence")
	}
	wantProblem(t, w.post(attendant, marks, "late", 7, board), 409, "transport-closed")
	w.must(w.post("operator", path, "assign", 7, w.plan(id, "homeroom_b")), 201)
	if len(w.list(attendant, shuttlePath)) != 1 || len(w.list("homeroom_b", shuttlePath)) != 1 {
		t.Fatal("former assignment visible")
	}
}

func TestShuttleChecks(t *testing.T) {
	t.Parallel()
	w := newBusSchool(t)
	one := w.plan(w.students["a1"], "homeroom_a")
	denied := func(body, problem string) {
		t.Helper()
		wantProblem(t, w.post("operator", shuttlePath, value.NewID().String(), 0, body), 422, problem)
	}
	denied(w.plan(w.students["b1"], "homeroom_a"), "transport-consent")
	denied(w.plan(value.NewID(), "homeroom_a"), "transport-fields")
	denied(w.plan(w.students["a1"], "operator"), "transport-fields")
	first, second, _ := strings.Cut(one, `"riders":[`)
	pair := first + `"riders":[` + strings.TrimSuffix(second, "]}") + "," + second
	denied(pair, "transport-fields")
	denied(strings.Replace(pair, `"seats":1`, `"seats":2`, 1), "transport-fields")
	path := w.route(strings.Replace(one, "2028-03-01", "2026-06-01", 1))
	wantProblem(t, w.post("homeroom_a", path+"/departures", "expired", 1, departForSchool), 422, "transport-papers")
	w.must(w.post("operator", path, "renew", 1, one), 201)
	w.authoriseRide("a1", "withdrawn")
	wantProblem(t, w.post("homeroom_a", path+"/departures", "revoked", 2, departForSchool), 422, "transport-consent")
	if _, err := w.familyCount("a1", w.guardians["a1"], "SELECT count(*) FROM transport.shuttle_revision"); err == nil || !strings.Contains(err.Error(), "42501") {
		t.Fatal("family table access")
	}
	if w.teacher("treasurer", "GET", shuttlePath, "").Code != 403 {
		t.Fatal("treasurer sees stops")
	}
	w.exec(`UPDATE flag.feature_flags SET enabled=false WHERE key='transport.shuttle' AND unit_id=$1`, w.unit)
	w.openDoor()
	wantProblem(t, w.teacher("operator", "GET", shuttlePath, ""), 403, "transport-off")
	w.exec(`UPDATE flag.feature_flags SET enabled=true WHERE key='transport.shuttle' AND unit_id=$1`, w.unit)
	w.exec(`UPDATE entitlement.activation SET ends_on='2027-02-11' WHERE module='transport' AND unit_id=$1`, w.unit)
	w.openDoor()
	w.must(w.teacher("operator", "GET", shuttlePath, ""), 200)
	wantProblem(t, w.post("operator", shuttlePath, "lapsed", 0, one), 403, "module-read-only")
}

func TestReviewShuttleFrozenNames(t *testing.T) {
	t.Parallel()
	w := newBusSchool(t)
	w.authoriseRide("b1", "given")
	const crew = "homeroom_a"
	a, b := w.students["a1"], w.students["b1"]
	body := strings.Replace(w.plan(a, crew), `"seats":1`, `"seats":2`, 1)
	body = strings.TrimSuffix(body, "]}") + fmt.Sprintf(`,{"studentId":"%s","stop":"Balai desa"}]}`, b)
	path := w.route(body)
	names := func(role string) map[string]string {
		t.Helper()
		result := map[string]string{}
		for _, person := range rows(w.must(w.teacher(role, "GET", shuttlePath, ""), 200), "pupils") {
			result[person["id"].(string)] = person["name"].(string)
		}
		return result
	}
	before := names(crew)
	if before[a.String()] == "" || before[b.String()] == "" || before[a.String()] == before[b.String()] {
		t.Fatal("need two distinct riders")
	}
	w.must(w.post(crew, path+"/departures", "go", 1, departForSchool), 201)
	w.exec(`UPDATE people.student SET status='withdrawn' WHERE id IN ($1,$2)`, a, b)
	if after := names(crew); len(after) != 2 || after[a.String()] != before[a.String()] || after[b.String()] != before[b.String()] {
		t.Errorf("assigned attendant lost names on the open roll, got %d", len(after))
	}
	if len(names("operator")) != 2 {
		t.Error("assigned driver lost names")
	}
	if len(names("homeroom_b")) != 0 || len(rows(w.list("treasurer", "/transport/riders")[0], "pupils")) != 0 {
		t.Fatal("withdrawn names outside crew or active billing")
	}
	wantProblem(t, w.post("operator", shuttlePath, "register", 0, body), 422, "transport-fields")
	for i, id := range []value.ID{a, b} {
		mark := fmt.Sprintf(`{"studentId":"%s","event":"absent","observed":"%s"}`, id, w.clock.Now().Format(time.RFC3339Nano))
		w.must(w.post(crew, path+"/marks", fmt.Sprintf("absent-%d", i), 2+i, mark), 201)
	}
	w.must(w.post(crew, path+"/checks", "sweep", 4, `{"swept":true}`), 201)
	if len(names(crew)) != 0 {
		t.Error("names retained beyond sweep")
	}
	wantProblem(t, w.post(crew, path+"/departures", "again", 5, departForSchool), 422, "transport-fields")
}
