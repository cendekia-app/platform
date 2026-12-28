//go:build integration

package integration

import (
	"fmt"
	"strings"
	"testing"

	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

const (
	mealPath = "/meals/servings"
	receipt  = `{"time":"11:30","reference":"BA-01","packaging":"Utuh","arrived":{"regular":20,"special":3},"rejected":{"regular":0,"special":1},"check":"pass","notes":"Satu porsi kurang lengkap"}`
	returns  = `{"returns":"Wadah kembali","followUp":"Sisa dikembalikan"}`
)

type portionSchool struct{ *supplyWorld }

func newPortionSchool(t *testing.T) *portionSchool {
	t.Helper()
	w := &portionSchool{&supplyWorld{newStudentWorld(t)}}
	w.exec(`INSERT INTO entitlement.activation(id,agreement_id,unit_id,module,starts_on,ends_on,created_by)
 SELECT $1,agreement_id,unit_id,'meals',starts_on,ends_on,created_by FROM entitlement.activation WHERE unit_id=$2 AND module='finance'`, value.NewID(), w.unit)
	w.exec(`INSERT INTO flag.feature_flags(key,unit_id,enabled) VALUES ('meals.kitchen',$1,true),('people.biodata',$1,true)`, w.unit)
	w.purpose = value.NewID()
	w.exec(`INSERT INTO privacy.consent_purpose(id,foundation_id,code,title,description,submission_key) VALUES ($1,$2,'school_meals','Makan','Izin makan','meals')`, w.purpose, w.foundation)
	w.consent("a1", w.guardians["a1"], w.unit, "given")
	w.openDoor()
	w.subjects["principal"] = w.principal("kepala")
	return w
}

func (w *portionSchool) menu() string {
	return fmt.Sprintf(`{"day":"%s","slot":"lunch","source":"mbg","supplier":"SPPG","menu":"Nasi","alternative":"Sup","classes":[{"group":"%s","count":{"regular":12,"special":2}},{"group":"%s","count":{"regular":12,"special":2}}]}`, value.Today(w.clock), w.classes["homeroom_a"], w.classes["homeroom_b"])
}
func (w *portionSchool) plan() string {
	return mealPath + "/" + w.id(w.must(w.post("operator", mealPath, "plan", 0, w.menu()), 201)).String()
}

func (w *portionSchool) serve(class string, regular, special int) string {
	return fmt.Sprintf(`{"group":"%s","served":{"regular":%d,"special":%d},"checked":true}`, w.classes["homeroom_"+class], regular, special)
}

func TestMealWeek(t *testing.T) {
	t.Parallel()
	w := newPortionSchool(t)
	p := w.plan()
	draft := w.menu()
	r := w.post("operator", mealPath, "plan", 0, draft)
	w.must(r, 201)
	if r.Header().Get("Idempotent-Replayed") != "true" {
		t.Fatal("missing replay")
	}
	wantProblem(t, w.post("operator", mealPath, "repeat", 0, draft), 409, "meals-repeat")
	dinner := strings.Replace(draft, "lunch", "dinner", 1)
	wantProblem(t, w.post("operator", mealPath, "plan", 0, dinner), 422, "idempotency-conflict")
	w.must(w.post("operator", p+"/revise", "edit", 1, dinner), 201)
	w.must(w.post("operator", mealPath, "lunch", 0, draft), 201)
	kitchen := strings.NewReplacer("mbg", "kitchen", "SPPG", "").Replace(draft)
	w.must(w.post("operator", mealPath, "kitchen", 0, kitchen), 201)
	w.must(w.post("operator", p+"/cancel", "cancel", 2, `{"reason":"Libur"}`), 201)
	wantProblem(t, w.post("operator", p+"/receive", "late", 3, receipt), 409, "meals-stage")
	if len(w.list("principal", mealPath)) != 3 || len(w.list("operator", mealPath+"?day="+value.Today(w.clock).AddDays(7).String())) != 0 {
		t.Fatal("school week")
	}
	wantProblem(t, w.post("operator", mealPath, "other", 0, strings.Replace(dinner, w.classes["homeroom_a"].String(), value.NewID().String(), 1)), 422, "meals-fields")
}

func TestMealDelivery(t *testing.T) {
	t.Parallel()
	w := newPortionSchool(t)
	p := w.plan()
	serve := p + "/distribute"
	wantProblem(t, w.post("operator", serve, "early", 1, w.serve("a", 1, 1)), 409, "meals-stage")
	w.must(w.post("operator", p+"/receive", "receipt", 1, receipt), 201)
	w.race("operator", serve, w.serve("a", 11, 1), 2)
	wantProblem(t, w.post("operator", serve, "special", 3, w.serve("b", 4, 2)), 422, "meals-balance")
	wantProblem(t, w.post("operator", serve, "regular", 3, w.serve("b", 10, 1)), 422, "meals-balance")
	wantProblem(t, w.post("operator", p+"/finish", "pending", 3, returns), 422, "meals-incomplete")
	w.must(w.post("operator", serve, "correction", 3, w.serve("a", 0, 0)), 201)
	w.must(w.post("operator", serve, "served", 4, w.serve("b", 10, 2)), 201)
	w.must(w.post("operator", p+"/finish", "close", 5, returns), 201)
	wantProblem(t, w.post("operator", serve, "late", 6, w.serve("a", 1, 0)), 409, "meals-stage")
	summary := w.list("principal", mealPath)[0]
	if summary["closing"] == nil || strings.Contains(fmt.Sprint(summary), "allergy") {
		t.Fatal("unexpected summary")
	}
	if w.count(`SELECT count(*) FROM audit.entry WHERE target_type='meals.serving' AND changes::text NOT LIKE '%SPPG%'`) != 6 {
		t.Fatal("meal audit")
	}
}
func TestMealAllergies(t *testing.T) {
	t.Parallel()
	w := newPortionSchool(t)
	student := w.students["a1"]
	health := biodataPath(student, "/sensitive-biodata/health")
	saved := w.as(w.subjects["operator"], "PUT", health, answers("allergy", "Kacang", "medicine", "Rahasia"), tenancy.Header, w.unit.String(), "If-Match", `"1"`)
	if saved.Code != 200 {
		t.Fatalf("save health %d", saved.Code)
	}
	p := w.plan()
	path := p + "/classes/" + w.classes["homeroom_a"].String() + "/allergies"
	read := func() []map[string]any {
		r := w.teacher("operator", "GET", path, "")
		if r.Code != 200 || strings.Contains(r.Body.String(), "Rahasia") || !strings.Contains(r.Header().Get("Cache-Control"), "no-store") {
			t.Fatalf("health disclosure status or cache %d", r.Code)
		}
		return rows(w.must(r, 200), "pupils")
	}
	for range 2 {
		answers := read()
		if len(answers) != 1 || answers[0]["allergy"] != "Kacang" || len(answers[0]) != 2 {
			t.Fatal("wrong allergy projection")
		}
	}
	if w.count(`SELECT count(*) FROM audit.read_entry WHERE target_type='people.student_biodata' AND operation='readMealAllergies'`) != 2 {
		t.Fatal("missing health audit")
	}
	for _, role := range []string{"homeroom_a", "principal"} {
		if w.teacher(role, "GET", path, "").Code != 403 {
			t.Fatal("unauthorised health access")
		}
	}
	wantProblem(t, w.teacher("operator", "GET", p+"/classes/"+value.NewID().String()+"/allergies", ""), 403, "meals-duty")
	w.exec(`UPDATE flag.feature_flags SET enabled=false WHERE key='people.biodata' AND unit_id=$1`, w.unit)
	w.openDoor()
	wantProblem(t, w.teacher("operator", "GET", path, ""), 403, "meals-duty")
	w.exec(`UPDATE flag.feature_flags SET enabled=true WHERE key='people.biodata' AND unit_id=$1`, w.unit)
	w.openDoor()
	w.consent("a1", w.guardians["a1"], w.unit, "withdrawn")
	if len(read()) != 0 {
		t.Fatal("withdrawn permission")
	}
	w.consent("a1", w.guardians["a1"], w.unit, "given")
	w.exec(`UPDATE people.student SET status='withdrawn' WHERE id=$1`, student)
	if len(read()) != 0 {
		t.Fatal("inactive pupil")
	}
	w.must(w.post("operator", p+"/receive", "receipt", 1, receipt), 201)
	w.must(w.post("operator", p+"/distribute", "handed", 2, w.serve("a", 1, 0)), 201)
	wantProblem(t, w.teacher("operator", "GET", path, ""), 403, "meals-duty")
}
func TestMealAccess(t *testing.T) {
	t.Parallel()
	w := newPortionSchool(t)
	for _, table := range []string{"serving", "meal_request"} {
		if _, err := w.familyCount("a1", w.guardians["a1"], "SELECT count(*) FROM meals."+table); err == nil || !strings.Contains(err.Error(), "42501") {
			t.Fatal("family table access")
		}
	}
	if w.teacher("treasurer", "GET", mealPath, "").Code != 403 {
		t.Fatal("treasurer sees plans")
	}
	w.exec(`UPDATE flag.feature_flags SET enabled=false WHERE key='meals.kitchen' AND unit_id=$1`, w.unit)
	w.openDoor()
	wantProblem(t, w.teacher("operator", "GET", mealPath, ""), 403, "meals-off")
	w.exec(`UPDATE flag.feature_flags SET enabled=true WHERE key='meals.kitchen' AND unit_id=$1`, w.unit)
	w.exec(`UPDATE entitlement.activation SET ends_on='2027-02-11' WHERE module='meals' AND unit_id=$1`, w.unit)
	w.openDoor()
	w.list("operator", mealPath)
	wantProblem(t, w.post("operator", mealPath, "lapsed", 0, w.menu()), 403, "module-read-only")
}
