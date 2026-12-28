//go:build integration

package integration

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

func timelineSchool(t *testing.T) reportWorld {
	t.Helper()
	w := newReportWorld(t, "affairs", "boarding", "administration")
	for _, key := range []string{"search.timeline", "boarding.residence", "boarding.health_post", "affairs.student_life", "affairs.counselling", "attendance.daily_register", "finance.fees", "administration.office"} {
		w.exec(`INSERT INTO flag.feature_flags(key,unit_id,enabled) VALUES($1,$2,true)`, key, w.unit)
	}
	w.exec(`UPDATE roster.homeroom_assignment SET effective_from='2027-01-04' WHERE unit_id=$1`, w.unit)
	return w
}

func timelineRecords(w reportWorld) {
	w.t.Helper()
	kid, staff := w.students["a1"], w.staff["homeroom_a"]
	w.exec(`INSERT INTO grading.report_card(id,unit_id,student_id,semester_id,class_group_id,revision,issued_on,issued_by,issued_at,content)
 VALUES ($1,$2,$3,$4,$5,1,'2027-02-09',$1,now(),'{"note":"private","subjects":[{"name":"IPA","score":83,"description":"private"}]}')`, value.NewID(), w.unit, kid, w.semester, w.classA)
	w.exec(`INSERT INTO administration.letter(id,unit_id,student_id,kind,subject,body,state,number,issued_on,head,created_by)
 VALUES ($1,$2,$3,'letter','private','private','issued','SK-1','2027-02-01','{}',$1)`, value.NewID(), w.unit, kid)
	award := value.NewID()
	w.exec(`INSERT INTO affairs.achievement(id,unit_id,title,level,field,achieved_on,recorded_by,submission_key,request_hash,created_at)
 VALUES ($1,$2,'Paduan suara','school','art','2027-02-02',$1,'a','',now())`, award, w.unit)
	w.exec(`INSERT INTO affairs.achievement_pupil(unit_id,achievement_id,student_id,class_name) VALUES ($1,$2,$3,'7A')`, w.unit, award, kid)
	for _, outcome := range []string{"confirmed", "unfounded"} {
		w.exec(`INSERT INTO affairs.incident(id,unit_id,student_id,class_group_id,class_name,school_year_id,happened_on,rule_id,rule_title,points,note,recorded_by,submission_key,request_hash,created_at,outcome,guidance,concluded_by,concluded_at)
 VALUES ($1,$2,$3,$4,'7A',$5,'2027-02-03',$1,'Terlambat',1,'private',$1,'a','',now(),$6,'private',$1,now())`, value.NewID(), w.unit, kid, w.classA, w.year, outcome)
	}
	w.exec(`INSERT INTO boarding.health_keeper(id,unit_id,staff_id,since,since_by) VALUES ($1,$2,$3,now(),$1)`, value.NewID(), w.unit, staff)
	w.exec(`INSERT INTO boarding.health_visit(id,unit_id,student_id,staff_id,visited_at,complaint,care,outcome,submission_key,recorded_by,recorded_at)
 VALUES ($1,$2,$3,$4,'2027-02-08 18:00:00+00','private','private','well','a',$4,now())`, value.NewID(), w.unit, kid, staff)
}

func TestStudentTimeline(t *testing.T) {
	t.Parallel()
	w := timelineSchool(t)
	a := attendanceWorld{w.savingsWorld}
	a.policy("calendar_confirmed", `{"boolean":true}`, "2027-01-04")
	registerAbsence(t, a, "2027-02-11")
	timelineRecords(w)
	counsellor := w.member("bk", "teacher")
	w.exec(`UPDATE people.staff_assignment SET position='counselor' WHERE staff_id=$1`, w.staff["bk"])
	w.must(w.call(w.post(counsellor, "/affairs/counselling/notes", "meeting", fmt.Sprintf(`{"studentId":"%s","heldOn":"2027-02-08","field":"personal","note":"private","followUp":""}`, w.students["a1"]))), 201)
	const path = "/search/timeline"
	pupil := path + "/students/" + w.students["a1"].String()
	class := path + "/classes/" + w.classA
	if len(rows(w.must(w.call(w.home, "GET", path, ""), 200), "items")) != 1 || len(rows(w.must(w.call(w.home, "GET", class, ""), 200), "items")) != 3 {
		t.Fatal("class roster")
	}
	w.refused(w.call(w.maths, "GET", pupil, ""), 403, "history-denied")
	for _, url := range []string{class, pupil} {
		w.refused(w.call(w.subjects["homeroom_b"], "GET", url, ""), 404, "history-missing")
	}
	w.refused(w.call(w.home, "GET", path+"/students/"+value.NewID().String(), ""), 404, "history-missing")
	check := func(who string, want ...string) {
		t.Helper()
		response := w.call(who, "GET", pupil, "")
		if strings.Contains(response.Body.String(), "private") || response.Header().Get("Cache-Control") != "private, no-store" {
			t.Fatal("private narrative or cached history")
		}
		items := rows(w.must(response, 200), "items")
		got := make([]string, 0, len(items))
		for _, item := range items {
			kind := item["kind"].(string)
			if kind == "visit" && item["day"] != "2027-02-09" {
				t.Fatal("visit day outside unit time zone")
			}
			if kind == "score" && item["detail"] != "IPA · 83" {
				t.Fatal("score detail")
			}
			got = append(got, kind)
		}
		if !slices.Equal(got, want) {
			t.Fatalf("got %v, want %v", got, want)
		}
	}
	check(w.home, "alpa", "score", "visit", "incident", "award")
	check(w.head, "alpa", "score", "incident", "award", "letter")
	check(counsellor, "incident", "award")
	w.exec(`UPDATE boarding.health_keeper SET until=now(),until_by=since_by WHERE unit_id=$1`, w.unit)
	w.exec(`UPDATE roster.homeroom_assignment SET effective_from='2027-02-12' WHERE unit_id=$1`, w.unit)
	check(w.home, "score", "incident", "award")
	if n := w.count(`SELECT count(*) FROM audit.read_entry WHERE operation='getStudentTimeline' AND $1=ANY(target_ids)`, w.students["a1"]); n != 4 {
		t.Fatalf("audited opens %d, want 4", n)
	}
}

func TestStudentTimelineOff(t *testing.T) {
	t.Parallel()
	w := newReportWorld(t)
	w.refused(w.call(w.home, "GET", "/search/timeline", ""), 403, "history-denied")
}

func TestTimelineOutstandingFee(t *testing.T) {
	t.Parallel()
	w := newYearWorld(t, "smp", 9)
	w.exec(`INSERT INTO flag.feature_flags(key,unit_id,enabled) VALUES('search.timeline',$1,true)`, w.unit)
	student := w.students["b1"].String()
	g := w.must(w.call(w.operator, "POST", "/people/guardians", fmt.Sprintf(`{"fullName":"Wali Murid","phone":"+6281200001111","link":{"studentId":"%s","relationship":"mother","isPrimary":true}}`, student)), 201)
	link := rows(g, "links")[0]
	verified := w.must(w.call(w.operator, "PATCH", fmt.Sprintf("/people/guardian-links/%v", link["id"]), `{"authority":{"basis":"parental_authority","document":"birth_certificate","seenOn":"2027-02-12","validFrom":"2027-02-12"}}`, "If-Match", match(link)), 200)
	w.consent(student, w.id(g).String(), fmt.Sprint(verified["authorityId"]))
	year, head := w.year2026(), w.head
	class := w.classes["homeroom_b"].String()
	w.exec(`INSERT INTO org.fee_authority(id,unit_id,revision,ownership,education_stream,allowed_fee_kinds,accept_voluntary,relief_approved,custody_approved,opening_approved,valid_from,valid_through,issuer,decree_number,decreed_on,jurisdiction,status,proposed_by,proposed_at,decided_by,decided_at,decision_note)
 VALUES ($1,$2,1,'private','sekolah','{spp}',true,true,true,false,'2026-07-01','2027-06-30','Pengurus yayasan','012/SK/2027','2026-07-01','Dinas Contoh','approved',$3,now(),$4,now(),'Sesuai SK')`, value.NewID(), w.unit, value.NewID(), value.NewID())
	treasurer := w.subjects["treasurer"]
	fee := w.must(w.call(treasurer, "POST", "/finance/fee-plans", fmt.Sprintf(`{"schoolYearId":"%s","feeCode":"spp","kind":"spp","title":"SPP bulanan","amount":350000,"schedule":{"opensOn":"2026-07-01","closesOn":"2027-06-30","eligibilityDay":10,"dueDay":28}}`, year)), 201)
	w.must(w.call(head, "POST", fmt.Sprintf("/finance/fee-plans/%v/publish", fee["id"]), "", "If-Match", match(fee)), 200)
	preview := w.must(w.call(treasurer, "POST", "/finance/fee-bill-runs/preview", fmt.Sprintf(`{"feePlanId":"%v","occurrence":"2027-02","scopeMode":"class_groups","classGroupIds":["%s"]}`, fee["id"], class)), 200)
	if preview["ready"] != true || preview["totalEligibleCount"] != float64(1) {
		t.Fatalf("expected one billable pupil, refused %v, ineligible %v", preview["processingRefusedCount"], preview["notEligibleCount"])
	}
	w.must(w.call(treasurer, "POST", "/finance/fee-bill-runs", fmt.Sprintf(`{"feePlanId":"%v","occurrence":"2027-02","previewId":"%v","previewDigest":"%v"}`, fee["id"], preview["previewId"], preview["previewDigest"])), 201)

	path := "/search/timeline/students/" + w.students["b1"].String()
	if items := rows(w.must(w.call(head, "GET", path, ""), 200), "items"); len(items) != 1 || items[0]["kind"] != "due" || items[0]["balance"] != float64(350000) {
		t.Fatalf("expected a principal to see one balance, got %d records", len(items))
	}
	if len(rows(w.must(w.call(w.subjects["homeroom_b"], "GET", path, ""), 200), "items")) != 0 {
		t.Fatal("homeroom teacher saw a fee")
	}
}
