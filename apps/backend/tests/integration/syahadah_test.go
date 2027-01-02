//go:build integration

package integration

import (
	"fmt"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"

	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

func (w *studentWorld) examPath(passed bool) string {
	w.t.Helper()
	body := fmt.Sprintf(`{"studentId":"%s","heldOn":"2027-02-12","juz":{"first":29,"last":30},"mark":88,"passed":%t,"note":"Uji privat"}`, w.students["a1"], passed)
	exam := w.must(w.teacher("homeroom_b", "POST", "/tahfizh/exams", body), 201)
	return fmt.Sprintf("/tahfizh/exams/%v", exam["id"])
}

func (w *studentWorld) signatory() {
	w.exec(`INSERT INTO org.official_appointment(id,unit_id,position,name,identifier_kind,identifier,effective_from) VALUES($1,$2,'principal','Kepala Contoh','niy','123','2026-07-13')`, value.NewID(), w.unit)
}

func (w *studentWorld) sign(path, review, key string) *httptest.ResponseRecorder {
	return w.as(w.subjects["principal"], "POST", path, `{"review":"`+review+`"}`, tenancy.Header, w.unit.String(), "Idempotency-Key", key)
}

func (w *studentWorld) review(path string) string {
	w.t.Helper()
	return fmt.Sprint(w.must(w.teacher("principal", "GET", path, ""), 200)["review"])
}

func TestSyahadah(t *testing.T) {
	t.Parallel()
	w, _ := tahfizhWorld(t)
	exam := w.examPath(true)
	path := exam + "/syahadah"
	wantProblem(t, w.teacher("principal", "GET", path, ""), 409, "syahadah-signer")
	w.signatory()
	failed := w.examPath(false) + "/syahadah"
	wantProblem(t, w.teacher("principal", "GET", failed, ""), 409, "syahadah-ineligible")
	review := w.review(path)
	wantProblem(t, w.sign(failed, review, "failed"), 409, "syahadah-ineligible")
	for _, role := range []string{"homeroom_b", "operator"} {
		if w.teacher(role, "GET", path, "").Code != 403 || w.teacher(role, "POST", path, `{"review":"`+review+`"}`).Code != 403 {
			t.Fatal("staff reached principal action")
		}
	}
	w.exec(`ALTER TABLE tahfizh.syahadah ADD CONSTRAINT test_rollback CHECK (false)`)
	if w.sign(path, review, "retry").Code < 500 {
		t.Fatal("insert did not fail")
	}
	w.exec(`ALTER TABLE tahfizh.syahadah DROP CONSTRAINT test_rollback`)
	var group sync.WaitGroup
	var results [2]*httptest.ResponseRecorder
	for i := range results {
		group.Go(func() { results[i] = w.sign(path, review, "retry") })
	}
	group.Wait()
	first := w.must(results[0], 201)
	second := w.must(results[1], 201)
	if first["id"] != second["id"] || first["number"] != "SYH-000001" || results[0].Header().Get("Idempotent-Replayed") == results[1].Header().Get("Idempotent-Replayed") {
		t.Fatal("duplicate issue or numbering gap")
	}
	wantProblem(t, w.sign(path, review, "other"), 409, "syahadah-changed")
	wantProblem(t, w.sign(failed, review, "retry"), 422, "idempotency-key-reused")
	const reason = `{"reason":"Salah pilih ujian"}`
	void := func() *httptest.ResponseRecorder { return w.teacher("homeroom_b", "POST", exam+"/void", reason) }
	wantProblem(t, void(), 409, "syahadah-active")
	child := strings.Replace(path, "/tahfizh/", "/tahfizh/family/", 1)
	w.enrol("murid", "a1")
	for _, who := range []string{"ibu", "murid"} {
		rec := w.about(who, "a1", child)
		paper := w.must(rec, 200)
		if paper["number"] != first["number"] || paper["subject"] != "Juz 29–30" || paper["mark"] != 88.0 || paper["id"] != nil || paper["reason"] != nil || paper["review"] != nil || strings.Contains(rec.Body.String(), "Uji privat") || !strings.Contains(rec.Header().Get("Cache-Control"), "no-store") {
			t.Fatal("child paper incomplete or overbroad")
		}
	}
	wantProblem(t, w.about("lain", "a1", child), 404, "child-not-found")
	if n, err := w.familyCount("b1", w.guardians["b1"], `SELECT count(*) FROM tahfizh.family_syahadah()`); err != nil || n != 0 {
		t.Fatal("other child saw a certificate or query failed")
	}
	if _, err := w.familyCount("a1", w.guardians["a1"], `SELECT count(*) FROM tahfizh.syahadah`); err == nil || !strings.Contains(err.Error(), "42501") {
		t.Fatal("family can read archive")
	}
	scope := tenancy.Scope{Subject: "x", Unit: value.NewID(), Foundation: w.foundation, Write: true}
	if n, err := w.scopedCount(scope, `SELECT count(*) FROM tahfizh.syahadah`); err != nil || n != 0 {
		t.Fatal("certificate isolation failed")
	}
	w.exec(`UPDATE org.official_appointment SET name='Pengganti' WHERE unit_id=$1`, w.unit)
	lookup := "/tahfizh/syahadah?number=SYH-000001"
	original := w.must(w.teacher("principal", "GET", lookup, ""), 200)
	if original["principal"] != first["principal"] || original["pupil"] != first["pupil"] {
		t.Fatal("reprint changed")
	}
	wantProblem(t, w.teacher("principal", "GET", lookup+"0", ""), 404, "not-found")
	cancel := fmt.Sprintf("/tahfizh/syahadah/%v/cancel", first["id"])
	if w.teacher("homeroom_b", "POST", cancel, reason).Code != 403 || w.teacher("homeroom_b", "GET", lookup, "").Code != 403 {
		t.Fatal("teacher reached archive")
	}
	if w.teacher("principal", "POST", cancel, `{"reason":" "}`).Code != 422 {
		t.Fatal("accepted blank reason")
	}
	w.must(w.teacher("principal", "POST", cancel, reason), 204)
	wantProblem(t, w.about("ibu", "a1", child), 404, "not-found")
	wantProblem(t, w.about("murid", "a1", child), 404, "not-found")
	if w.must(w.sign(path, review, "retry"), 201)["cancelled"] != true {
		t.Fatal("retry resurrected cancelled paper")
	}
	wantProblem(t, w.sign(path, review, "stale"), 409, "syahadah-changed")
	replacement := w.must(w.sign(path, w.review(path), "replacement"), 201)
	if replacement["number"] != "SYH-000002" || replacement["principal"] == original["principal"] {
		t.Fatal("replacement did not renew facts and number")
	}
	if w.must(w.teacher("principal", "GET", lookup, ""), 200)["reason"] != "Salah pilih ujian" {
		t.Fatal("archive lost cancellation")
	}
	w.must(w.teacher("principal", "POST", fmt.Sprintf("/tahfizh/syahadah/%v/cancel", replacement["id"]), reason), 204)
	w.must(void(), 204)
	wantProblem(t, w.sign(path, review, "voided"), 409, "syahadah-ineligible")
}

func TestSyahadahEditionAndAudit(t *testing.T) {
	t.Parallel()
	w, _ := tahfizhWorld(t)
	w.signatory()
	path := w.examPath(true) + "/syahadah"
	review := w.review(path)
	first := w.must(w.sign(path, review, "first"), 201)
	cancel := fmt.Sprintf("/tahfizh/syahadah/%v/cancel", first["id"])
	w.must(w.teacher("principal", "POST", cancel, `{"reason":"Salah pilih ujian"}`), 204)
	wantProblem(t, w.sign(path, review, "stale"), 409, "syahadah-changed")
	fresh := w.review(path)
	if fresh == review {
		t.Fatal("unchanged facts reused a cancelled edition")
	}
	replacement := w.must(w.sign(path, fresh, "next"), 201)
	if replacement["number"] != "SYH-000002" {
		t.Fatal("expected a new number after cancellation")
	}
	for action, fields := range map[string][]string{
		"issue":  {"number", "pupil", "principal", "staffNumber", "school", "subject", "mark", "heldOn", "issuedOn", "examId", "studentId", "edition", "issuedBy", "issuedAt"},
		"cancel": {"cancelledAt", "cancelledBy", "reason"},
	} {
		if w.count(`SELECT count(*) FROM audit.entry WHERE action=$1 AND target_id=$2 AND
			(SELECT array_agg(item->>'field' ORDER BY item->>'field') FROM jsonb_array_elements(changes) item
			 WHERE item=jsonb_build_object('field',item->>'field','secret',true))=ARRAY(SELECT unnest($3::text[]) ORDER BY 1)
			 AND jsonb_array_length(changes)=cardinality($3::text[])`, "tahfizh.syahadah."+action, first["id"], fields) != 1 {
			t.Errorf("%s: expected only field markers, without values", action)
		}
	}
}

func TestSyahadahPeriodAndVoidRace(t *testing.T) {
	t.Parallel()
	w, _ := tahfizhWorld(t)
	w.signatory()
	path := w.examPath(true) + "/syahadah"
	review := w.review(path)
	var group sync.WaitGroup
	var results [2]*httptest.ResponseRecorder
	for i := range results {
		group.Go(func() { results[i] = w.sign(path, review, fmt.Sprintf("race-%d", i)) })
	}
	group.Wait()
	if results[0].Code+results[1].Code != 201+409 || w.count(`SELECT count(*) FROM tahfizh.syahadah`) != 1 {
		t.Fatal("concurrent writers did not serialize")
	}
	w.exec(`UPDATE setting.number_series SET format='SYH/{YYYY}/{MM}/{SEQ:6}',reset_period='monthly',start_at=1000000 WHERE code='tahfizh.syahadah'`)
	next := w.examPath(true) + "/syahadah"
	paper := w.must(w.sign(next, w.review(next), "period"), 201)
	if paper["number"] != "SYH/2027/02/1000000" {
		t.Fatal("missing period or truncated counter")
	}
	for _, number := range []string{"SYH-000001", "SYH/2027/02/1000000"} {
		if w.must(w.teacher("principal", "GET", "/tahfizh/syahadah?number="+url.QueryEscape(number), ""), 200)["number"] != number {
			t.Fatal("exact lookup failed")
		}
	}
	exam := w.examPath(true)
	path = exam + "/syahadah"
	review = w.review(path)
	group.Go(func() { results[0] = w.sign(path, review, "void-race") })
	group.Go(func() { results[1] = w.teacher("homeroom_b", "POST", exam+"/void", `{"reason":"Salah ujian"}`) })
	group.Wait()
	issued := results[0].Code == 201 && results[1].Code == 409
	voided := results[0].Code == 409 && results[1].Code == 204
	if !issued && !voided {
		t.Fatal("invalid issue and void outcome")
	}
	if w.count(`SELECT count(*) FROM tahfizh.syahadah s JOIN tahfizh.exam e ON e.id=s.exam_id WHERE e.voided_at IS NOT NULL AND s.cancelled_at IS NULL`) != 0 {
		t.Fatal("valid certificate on void exam")
	}
}

func TestSyahadahRechecksReaders(t *testing.T) {
	t.Parallel()
	w, _ := tahfizhWorld(t)
	w.signatory()
	path := w.examPath(true) + "/syahadah"
	review := w.review(path)
	w.exec(`UPDATE org.official_appointment SET name='Pejabat Baru' WHERE unit_id=$1`, w.unit)
	wantProblem(t, w.sign(path, review, "stale"), 409, "syahadah-changed")
	paper := w.must(w.sign(path, w.review(path), "fresh"), 201)
	if paper["number"] != "SYH-000001" {
		t.Fatal("stale review consumed a number")
	}
	child := strings.Replace(path, "/tahfizh/", "/tahfizh/family/", 1)
	guardian := w.enrol("murid", "a1")
	w.must(w.about("murid", "a1", child), 200)
	w.must(w.about("ibu", "a1", child), 200)
	w.agree("a1", guardian, "withdrawn")
	wantProblem(t, w.about("murid", "a1", child), 404, "child-not-found")
	w.consent("a1", guardian, w.unit, "withdrawn")
	wantProblem(t, w.about("ibu", "a1", child), 404, "child-not-found")
	assignment := `UPDATE people.staff_assignment SET ends_on=$3 WHERE unit_id=$1 AND staff_id=(SELECT staff_id FROM auth.account WHERE id=$2) AND position='principal'`
	w.exec(assignment, w.unit, w.subjects["principal"], "2027-02-11")
	wantProblem(t, w.teacher("principal", "GET", path, ""), 403, "syahadah-principal")
	w.exec(assignment, w.unit, w.subjects["principal"], nil)
	w.exec(`UPDATE access.membership_role SET role='homeroom_teacher' WHERE unit_id=$1 AND account_id=$2 AND role='principal'`, w.unit, w.subjects["principal"])
	for _, resource := range []string{path, "/tahfizh/syahadah?number=SYH-000001"} {
		if w.teacher("principal", "GET", resource, "").Code != 403 {
			t.Fatal("former principal could read a certificate")
		}
	}
	if w.sign(path, review, "fresh").Code != 403 {
		t.Fatal("former principal could replay issuance")
	}
}
