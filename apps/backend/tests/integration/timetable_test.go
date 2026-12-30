//go:build integration

package integration

import (
	"fmt"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
)

const schoolDay = `[{"startsAt":"07:00","endsAt":"07:40"},{"startsAt":"07:40","endsAt":"08:20"},{"label":"Istirahat","startsAt":"08:20","endsAt":"08:35"},{"startsAt":"08:35","endsAt":"09:15"}]`

func lessonAt(weekday, hour int, teaching string) string {
	return fmt.Sprintf(`{"weekday":%d,"hour":%d,"teachingId":"%s"}`, weekday, hour, teaching)
}

func (w reportWorld) place(who, class string, version int, lessons ...string) (string, string, string, string, string) {
	return who, "PUT", "/academic/classes/" + class + "/timetable", fmt.Sprintf(`{"schoolYearId":"%s","lessons":[%s]}`, w.year, strings.Join(lessons, ",")), fmt.Sprintf(`"%d"`, version)
}

// A week with hours, two classes and one teacher, from the first bell to a written journal.
func TestTimetableAndJournal(t *testing.T) {
	t.Parallel()
	w := newReportWorld(t)
	w.exec(`INSERT INTO flag.feature_flags(key,unit_id,enabled) VALUES ('academic.timetable',$1,true)`, w.unit)
	classB := w.classes["homeroom_b"].String()
	maths, art := w.subject("MTK", "Matematika", "score", 1), w.subject("SBD", "Seni Budaya", "score", 2)
	inA := w.teach(0, [2]string{maths, "maths"}, [2]string{art, "homeroom_a"})
	out := w.must(w.call(w.operator, "PUT", "/academic/classes/"+classB+"/teaching", fmt.Sprintf(`{"schoolYearId":"%s","items":[{"subjectId":"%s","staffId":"%s"}]}`, w.year, maths, w.staff["maths"]), "If-Match", `"0"`), 200)
	inB := rows(out, "items")[0]["id"].(string)
	year := "/academic/timetables/" + w.year
	hours := fmt.Sprintf(`{"days":[{"weekday":4,"hours":%s},{"weekday":5,"hours":%s}]}`, schoolDay, schoolDay)
	put := func(who, class string, version int, lessons ...string) (string, string, string, string, string, string) {
		who, method, path, body, match := w.place(who, class, version, lessons...)
		return who, method, path, body, "If-Match", match
	}

	// Hours come first, and only the office and the principal set them.
	w.refused(w.call(put(w.operator, w.classA, 0, lessonAt(5, 1, inA[0]))), 422, "lesson-hour-missing")
	if rec := w.call(w.maths, "PUT", year+"/hours", hours, "If-Match", `"0"`); rec.Code != 403 {
		t.Errorf("a teacher set the hours: %d", rec.Code)
	}
	saved := w.must(w.call(w.operator, "PUT", year+"/hours", hours, "If-Match", `"0"`), 200)
	first := rows(rows(saved, "days")[0], "hours")
	if first[3]["number"] != float64(3) || first[2]["label"] != "Istirahat" || first[2]["number"] != nil {
		t.Errorf("hours = %v", first)
	}

	// The same teacher cannot stand in both classes at once.
	w.must(w.call(put(w.operator, w.classA, 0, lessonAt(4, 1, inA[0]), lessonAt(4, 2, inA[0]), lessonAt(5, 1, inA[0]), lessonAt(5, 2, inA[1]))), 200)
	w.refused(w.call(put(w.head, classB, 0, lessonAt(5, 1, inB))), 409, "teacher-clash")
	w.refused(w.call(put(w.head, classB, 0, lessonAt(5, 2, inA[0]))), 422, "teaching-invalid")
	w.must(w.call(put(w.head, classB, 0, lessonAt(5, 2, inB))), 200)
	w.refused(w.call(put(w.operator, w.classA, 0, lessonAt(5, 3, inA[0]))), 412, "version-conflict")
	// Nor by handing them a subject whose hour they already teach elsewhere.
	w.refused(w.call(w.operator, "PUT", "/academic/classes/"+w.classA+"/teaching", fmt.Sprintf(`{"schoolYearId":"%s","items":[{"subjectId":"%s","staffId":"%s"},{"subjectId":"%s","staffId":"%s"}]}`, w.year, maths, w.staff["maths"], art, w.staff["maths"]), "If-Match", `"1"`), 409, "teacher-clash")
	// Hours in use stay.
	w.refused(w.call(w.operator, "PUT", year+"/hours", `{"days":[{"weekday":5,"hours":[{"startsAt":"07:00","endsAt":"07:40"}]}]}`, "If-Match", `"1"`), 409, "lesson-hours-in-use")

	read := w.must(w.call(w.maths, "GET", year, ""), 200)
	if read["staffId"] != w.staff["maths"].String() || len(rows(read, "classes")) < 2 || len(rows(read, "teaching")) != 3 {
		t.Errorf("timetable = %v", read)
	}

	// Friday 12 February: the timetable began today, so Thursday asks for nothing.
	week := "/academic/journal?schoolYearId=" + w.year + "&from=2027-02-08&to=2027-02-14"
	own := w.must(w.call(w.maths, "GET", week, ""), 200)
	if own["scope"] != "own" || len(rows(own, "items")) != 2 {
		t.Errorf("own lessons = %v", own)
	}
	entry := "/academic/journal/" + inA[0] + "/2027-02-12/1"
	text := `{"lastHour":1,"outcome":"taught","topic":"Pecahan senilai","note":""}`
	w.must(w.call(w.maths, "PUT", entry, text, "If-Match", `"0"`), 200)
	w.must(w.call(w.maths, "PUT", entry, text, "If-Match", `"0"`), 200)
	w.refused(w.call(w.maths, "PUT", entry, strings.Replace(text, "senilai", "campuran", 1), "If-Match", `"0"`), 412, "version-conflict")
	if v := w.must(w.call(w.maths, "PUT", entry, strings.Replace(text, "senilai", "campuran", 1), "If-Match", `"1"`), 200)["version"]; v != float64(2) {
		t.Errorf("version = %v", v)
	}
	w.refused(w.call(w.maths, "PUT", strings.Replace(entry, "02-12", "02-13", 1), text, "If-Match", `"0"`), 422, "journal-closed")
	w.refused(w.call(w.home, "PUT", entry, text, "If-Match", `"2"`), 404, "not-found")
	if rec := w.call(w.head, "PUT", entry, text, "If-Match", `"2"`); rec.Code != 403 {
		t.Errorf("a principal wrote a teacher's journal: %d", rec.Code)
	}

	keptApart(t, w.db, w.unit, pgx.Identifier{"academic", "school_week"}, pgx.Identifier{"academic", "lesson_hour"},
		pgx.Identifier{"academic", "timetable"}, pgx.Identifier{"academic", "lesson"}, pgx.Identifier{"academic", "journal_entry"})

	// The principal reads everybody's, a colleague only their own, the office none.
	all := w.must(w.call(w.head, "GET", week, ""), 200)
	if all["scope"] != "all" || len(rows(all, "items")) != 3 {
		t.Errorf("the principal reads %v", all)
	}
	if mine := rows(w.must(w.call(w.home, "GET", week, ""), 200), "items"); len(mine) != 1 || mine[0]["subjectName"] != "Seni Budaya" {
		t.Errorf("a colleague reads %v", mine)
	}
	if rec := w.call(w.operator, "GET", week, ""); rec.Code != 403 {
		t.Errorf("the office reads journals: %d", rec.Code)
	}

	// Moving the timetable keeps the author's right to correct the original span.
	w.must(w.call(put(w.operator, w.classA, 1, lessonAt(5, 2, inA[1]))), 200)
	history := rows(w.must(w.call(w.maths, "GET", week, ""), 200), "items")
	if len(history) != 2 || history[0]["planned"] != false {
		t.Fatal("expected a journal outside the current timetable")
	}
	w.must(w.call(w.maths, "PUT", entry, text, "If-Match", `"2"`), 200)
	w.refused(w.call(w.maths, "PUT", entry, strings.Replace(text, "lastHour\":1", "lastHour\":2", 1), "If-Match", `"3"`), 404, "not-found")
	w.refused(w.call(w.home, "PUT", entry, text, "If-Match", `"3"`), 404, "not-found")

	// A subject that leaves the class takes its lessons along; the journal stays with who wrote it.
	w.must(w.call(w.operator, "PUT", "/academic/classes/"+w.classA+"/teaching", fmt.Sprintf(`{"schoolYearId":"%s","items":[{"subjectId":"%s","staffId":"%s"}]}`, w.year, art, w.staff["homeroom_a"]), "If-Match", `"1"`), 200)
	if n := w.count(`SELECT count(*) FROM academic.lesson WHERE teaching_id=$1`, inA[0]); n != 0 {
		t.Errorf("%d lessons of a removed subject are left", n)
	}
	items := rows(w.must(w.call(w.maths, "GET", week, ""), 200), "items")
	if len(items) != 2 || items[0]["planned"] != false || items[0]["entry"] == nil {
		t.Errorf("after the subject left = %v", items)
	}
	if n := w.count(`SELECT count(*) FROM audit.entry WHERE action LIKE 'academic.journal.%' AND changes::text LIKE '%Pecahan%'`); n != 0 {
		t.Errorf("the audit log keeps %d journal texts", n)
	}
}

func TestTimetableStaysOff(t *testing.T) {
	t.Parallel()
	w := newReportWorld(t)
	w.refused(w.call(w.operator, "GET", "/academic/timetables/"+w.year, ""), 403, "timetable-off")
}
