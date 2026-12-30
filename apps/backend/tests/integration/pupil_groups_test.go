//go:build integration

package integration

import (
	"fmt"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// Spec 0035 AC-007 to AC-011 and AC-013: a class that splits for religion, from the groups to each family's week.
func TestPupilGroups(t *testing.T) {
	t.Parallel()
	f := &studentWorld{familyWorld: newFamilyWorld(t, "attendance", "grading", "academic", "communication"), accountPurpose: value.NewID()}
	f.exec(`INSERT INTO flag.feature_flags(key,unit_id,enabled) VALUES ('grading.report_cards',$1,true),('academic.timetable',$1,true),('access.student_accounts',$1,true)`, f.unit)
	f.exec(`INSERT INTO privacy.consent_purpose(id,foundation_id,code,title,description,submission_key) VALUES($1,$2,'student_account','Akun siswa','Siswa masuk dengan akun sendiri','sa')`, f.accountPurpose, f.foundation)
	f.openDoor()
	f.join("ibu", "a1")
	f.join("lain", "a2")
	f.enrol("murid", "desk")

	w := reportWorld{savingsWorld: f.savingsWorld}
	w.operator, w.head, w.home, w.classA = w.subjects["operator"], w.principal("kepala"), w.subjects["homeroom_a"], w.classes["homeroom_a"].String()
	w.maths = w.member("maths", "teacher")
	agama := w.member("agama", "teacher")
	if err := w.db.Owner.QueryRow(t.Context(), `SELECT s.id::text,s.school_year_id::text FROM roster.semester s WHERE unit_id=$1 AND number=2`, w.unit).Scan(&w.semester, &w.year); err != nil {
		t.Fatal(err)
	}
	classB := w.classes["homeroom_b"].String()
	pai, maths := w.subject("PAI", "Pendidikan Agama", "score", 1), w.subject("MTK", "Matematika", "score", 2)
	inA := w.teach(0, [2]string{pai, "homeroom_a"}, [2]string{maths, "maths"})
	out := w.must(w.call(w.operator, "PUT", "/academic/classes/"+classB+"/teaching", fmt.Sprintf(`{"schoolYearId":"%s","items":[{"subjectId":"%s","staffId":"%s"}]}`, w.year, maths, w.staff["agama"]), "If-Match", `"0"`), 200)
	inB := rows(out, "items")[0]["id"].(string)
	year := "/academic/timetables/" + w.year
	w.must(w.call(w.operator, "PUT", year+"/hours", fmt.Sprintf(`{"days":[{"weekday":5,"hours":%s}]}`, schoolDay), "If-Match", `"0"`), 200)

	groups := "/academic/classes/" + w.classA + "/groups"
	read := groups + "?schoolYearId=" + w.year
	group := func(id, name, staff string, pupils ...string) string {
		ids := make([]string, len(pupils))
		for i, p := range pupils {
			ids[i] = `"` + w.students[p].String() + `"`
		}
		if id != "" {
			id = `"id":"` + id + `",`
		}
		return fmt.Sprintf(`{%s"name":"%s","teachingId":"%s","staffId":"%s","studentIds":[%s]}`, id, name, inA[0], w.staff[staff], strings.Join(ids, ","))
	}
	save := func(who string, version int, division string, list ...string) (string, string, string, string, string, string) {
		if division != "" {
			division = `"id":"` + division + `",`
		}
		return who, "PUT", groups, fmt.Sprintf(`{"schoolYearId":"%s","divisions":[{%s"name":"Agama","groups":[%s]}]}`, w.year, division, strings.Join(list, ",")), "If-Match", fmt.Sprintf(`"%d"`, version)
	}

	if got := w.must(w.call(w.operator, "GET", read, ""), 200); got["version"] != float64(0) || len(rows(got, "pupils")) != 3 || len(rows(got, "divisions")) != 0 {
		t.Errorf("an undivided class = %v", got)
	}
	// Only the office and the principal see or change who is in which group.
	if rec := w.call(w.maths, "GET", read, ""); rec.Code != 403 {
		t.Errorf("a teacher read the groups: %d", rec.Code)
	}
	if rec := w.call(save(w.home, 0, "", group("", "Islam", "homeroom_a"), group("", "Kristen", "agama"))); rec.Code != 403 {
		t.Errorf("a teacher divided a class: %d", rec.Code)
	}
	w.refused(w.call(save(w.operator, 0, "", group("", "Islam", "homeroom_a", "a1"), group("", "Kristen", "agama", "a1"))), 422, "validation-failed")
	w.refused(w.call(save(w.operator, 0, "", group("", "Islam", "homeroom_a", "b1"), group("", "Kristen", "agama"))), 422, "pupil-group-invalid")

	saved := w.must(w.call(save(w.operator, 0, "", group("", "Islam", "homeroom_a", "a1", "desk"), group("", "Kristen", "agama"))), 200)
	division := rows(saved, "divisions")[0]
	without, _ := division["withoutStudentIds"].([]any)
	if len(without) != 1 || without[0] != w.students["a2"].String() {
		t.Errorf("pupils without a group = %v", without)
	}
	divisionID := division["id"].(string)
	islam, christian := rows(division, "groups")[0]["id"].(string), rows(division, "groups")[1]["id"].(string)
	w.refused(w.call(save(w.operator, 0, divisionID, group(islam, "Islam", "homeroom_a"), group(christian, "Kristen", "agama"))), 412, "version-conflict")
	w.must(w.call(save(w.head, 1, divisionID, group(islam, "Islam", "homeroom_a", "a1", "desk"), group(christian, "Kristen", "agama", "a2"))), 200)

	// One hour holds the class or groups of one division, and a teacher is in one place.
	part := func(hour int, group string) string {
		return fmt.Sprintf(`{"weekday":5,"hour":%d,"teachingId":"%s","groupId":"%s"}`, hour, inA[0], group)
	}
	place := func(class string, version int, lessons ...string) (string, string, string, string, string, string) {
		who, method, path, body, match := w.place(w.operator, class, version, lessons...)
		return who, method, path, body, "If-Match", match
	}
	w.refused(w.call(place(w.classA, 0, part(1, islam), lessonAt(5, 1, inA[1]))), 422, "lesson-group-mixed")
	w.refused(w.call(place(w.classA, 0, part(1, islam), part(1, islam))), 422, "lesson-hour-missing")
	sameRoom := func(id string) string { return strings.TrimSuffix(part(1, id), "}") + `,"room":"Lab"}` }
	w.refused(w.call(place(w.classA, 0, sameRoom(islam), sameRoom(christian))), 422, "validation-failed")
	w.must(w.call(place(w.classA, 0, part(1, islam), part(1, christian), lessonAt(5, 2, inA[1]))), 200)
	w.refused(w.call(save(w.operator, 2, divisionID, group(islam, "Islam", "homeroom_a"), group(christian, "Kristen", "homeroom_a"))), 409, "teacher-clash")
	w.refused(w.call(place(classB, 0, lessonAt(5, 1, inB))), 409, "teacher-clash")
	w.must(w.call(place(classB, 0, lessonAt(5, 3, inB))), 200)

	table := w.must(w.call(w.maths, "GET", year, ""), 200)
	if len(rows(table, "groups")) != 2 || strings.Contains(fmt.Sprint(table), w.students["a1"].String()) {
		t.Errorf("the timetable's groups = %v", table["groups"])
	}

	// Each group's teacher writes their own journal of the same hour.
	week := "/academic/journal?schoolYearId=" + w.year + "&from=2027-02-08&to=2027-02-14"
	entry := func(group string) string { return "/academic/journal/" + inA[0] + "/2027-02-12/1?groupId=" + group }
	text := `{"lastHour":1,"outcome":"taught","topic":"Akhlak mulia","note":""}`
	w.refused(w.call(w.home, "PUT", entry(christian), text, "If-Match", `"0"`), 404, "not-found")
	w.refused(w.call(agama, "PUT", entry(islam), text, "If-Match", `"0"`), 404, "not-found")
	w.must(w.call(w.home, "PUT", entry(islam), text, "If-Match", `"0"`), 200)
	w.must(w.call(agama, "PUT", entry(christian), text, "If-Match", `"0"`), 200)
	w.must(w.call(agama, "PUT", entry(christian), text, "If-Match", `"0"`), 200)
	mine := rows(w.must(w.call(agama, "GET", week, ""), 200), "items")
	if len(mine) != 2 || mine[0]["groupName"] != "Kristen" || mine[0]["entry"] == nil || mine[1]["classGroupId"] != classB {
		t.Errorf("a group teacher reads %v", mine)
	}

	// The load equals the timetable: one lesson of 40 minutes for each group teacher and for maths, one in 7B.
	load := func(on string) map[string]any { return w.must(w.call(w.head, "GET", year+"/load?on="+on, ""), 200) }
	perStaff := func(got map[string]any) map[string]float64 {
		out := map[string]float64{}
		for _, r := range rows(got, "items") {
			out[r["staffId"].(string)] = r["lessons"].(float64)*1000 + r["minutes"].(float64)
		}
		return out
	}
	want := map[string]float64{w.staff["homeroom_a"].String(): 1040, w.staff["agama"].String(): 2080, w.staff["maths"].String(): 1040}
	if got := load("2027-02-12"); fmt.Sprint(perStaff(got)) != fmt.Sprint(want) || got["known"] != true {
		t.Errorf("load = %v, want %v", got, want)
	}
	if got := load("2027-02-11"); got["known"] != false || len(rows(got, "items")) != 0 {
		t.Errorf("before the first timetable = %v", got)
	}
	if rec := w.call(w.maths, "GET", year+"/load", ""); rec.Code != 403 {
		t.Errorf("a teacher read the load: %d", rec.Code)
	}

	// A family sees only its own child's group.
	child := func(user, name string) []map[string]any {
		days := rows(w.must(f.about(user, name, "/academic/family/timetable"), 200), "days")
		if len(days) != 1 {
			t.Fatalf("%s: %v", name, days)
		}
		return rows(days[0], "lessons")
	}
	for user, x := range map[string][2]string{"ibu": {"a1", "Islam"}, "lain": {"a2", "Kristen"}, "murid": {"desk", "Islam"}} {
		got := child(user, x[0])
		if len(got) != 2 || got[0]["groupName"] != x[1] || got[0]["subjectName"] != "Pendidikan Agama" || got[1]["groupName"] != nil {
			t.Errorf("%s sees %v", x[0], got)
		}
	}
	wantProblem(t, f.about("ibu", "a2", "/academic/family/timetable"), 404, "child-not-found")
	wantProblem(t, f.about(w.maths, "a1", "/academic/family/timetable"), 404, "child-not-found")
	if rec := f.as("ibu", "GET", "/academic/classes/"+w.classA+"/groups?schoolYearId="+w.year, "", tenancy.ChildHeader, w.students["a1"].String()); rec.Code == 200 {
		t.Errorf("a guardian read the groups: %s", rec.Body)
	}
	if n := w.count(`SELECT count(*) FROM audit.read_entry WHERE unit_id=$1 AND operation='getChildTimetable'`, w.unit); n != 3 {
		t.Errorf("%d child reads logged, want 3", n)
	}

	keptApart(t, w.db, w.unit, pgx.Identifier{"academic", "class_grouping"}, pgx.Identifier{"academic", "pupil_group"},
		pgx.Identifier{"academic", "group_member"}, pgx.Identifier{"academic", "load_snapshot"})

	// A week later a group is replaced: its lessons leave, its journal stays, and last week's load is unchanged.
	f.clock.now = f.clock.now.AddDate(0, 0, 7)
	w.must(w.call(save(w.operator, 2, divisionID, group(islam, "Islam", "homeroom_a", "a1", "desk"), group("", "Katolik", "maths", "a2"))), 200)
	if n := w.count(`SELECT count(*) FROM academic.lesson WHERE group_id=$1`, christian); n != 0 {
		t.Errorf("%d lessons of a removed group are left", n)
	}
	mine = rows(w.must(w.call(agama, "GET", week, ""), 200), "items")
	if len(mine) != 2 || mine[0]["planned"] != false || mine[0]["groupName"] != "Kristen" || mine[0]["entry"] == nil {
		t.Errorf("the journal of a removed group = %v", mine)
	}
	if got := load("2027-02-12"); fmt.Sprint(perStaff(got)) != fmt.Sprint(want) {
		t.Errorf("last week's load changed: %v", got)
	}
	want[w.staff["agama"].String()] = 1040
	if got := load("2027-02-19"); fmt.Sprint(perStaff(got)) != fmt.Sprint(want) {
		t.Errorf("this week's load = %v, want %v", got, want)
	}
	for _, id := range []value.ID{w.students["a1"], w.students["a2"]} {
		if n := w.count(`SELECT count(*) FROM audit.entry WHERE action='academic.pupil_group.update' AND changes::text LIKE '%'||$1||'%'`, id.String()); n != 0 {
			t.Errorf("the audit log names a pupil %d times", n)
		}
	}
	if n := w.count(`SELECT count(*) FROM audit.entry WHERE action='academic.pupil_group.update'`); n != 3 {
		t.Errorf("%d audit entries of groups, want 3", n)
	}

	// The next Friday's substitute takes only the surviving group, never its whole class.
	replacement := w.member("pengganti", "teacher")
	cover := fmt.Sprintf(`{"slot":{"teachingId":"%s","groupId":"%s","staffId":"%s","day":"2027-02-19","firstHour":1,"lastHour":1},"status":"substitute","replacement":"%s","task":"Latihan mandiri"}`, inA[0], islam, w.staff["homeroom_a"], w.staff["pengganti"])
	w.must(w.call(w.operator, "PUT", year+"/cover/2027-02-19", cover, "If-Match", `"0"`), 200)
	for user, name := range map[string]string{"ibu": "a1", "murid": "desk"} {
		got := child(user, name)
		if got[0]["change"] != "substitute" || strings.Contains(fmt.Sprint(got), "Latihan mandiri") || got[1]["change"] != nil {
			t.Fatal("family saw the wrong cover details")
		}
	}
	target := strings.Replace(entry(islam), "02-12", "02-19", 1)
	w.refused(w.call(w.home, "PUT", target, text, "If-Match", `"0"`), 404, "not-found")
	w.refused(w.call(replacement, "PUT", strings.Split(target, "?")[0], text, "If-Match", `"0"`), 404, "not-found")
	w.must(w.call(replacement, "PUT", target, text, "If-Match", `"0"`), 200)
}
