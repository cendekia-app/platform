//go:build integration

package integration

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
)

func TestLessonCover(t *testing.T) {
	t.Parallel()
	w := newReportWorld(t)
	w.exec(`INSERT INTO flag.feature_flags(key,unit_id,enabled) VALUES ('academic.timetable',$1,true)`, w.unit)
	other := w.member("cover", "teacher")
	maths, art := w.subject("MTK", "Matematika", "score", 1), w.subject("SBD", "Seni Budaya", "score", 2)
	inA := w.teach(0, [2]string{maths, "maths"}, [2]string{art, "cover"})
	classB := w.classes["homeroom_b"].String()
	out := w.must(w.call(w.operator, "PUT", "/academic/classes/"+classB+"/teaching", fmt.Sprintf(`{"schoolYearId":"%s","items":[{"subjectId":"%s","staffId":"%s"}]}`, w.year, maths, w.staff["homeroom_a"]), "If-Match", `"0"`), 200)
	inB := rows(out, "items")[0]["id"].(string)
	year := "/academic/timetables/" + w.year
	w.must(w.call(w.operator, "PUT", year+"/hours", fmt.Sprintf(`{"days":[{"weekday":5,"hours":%s}]}`, schoolDay), "If-Match", `"0"`), 200)
	place := func(class string, lessons ...string) (string, string, string, string, string, string) {
		who, method, path, body, match := w.place(w.operator, class, 0, lessons...)
		return who, method, path, body, "If-Match", match
	}
	room := func(hour int, teaching, name string) string {
		return strings.TrimSuffix(lessonAt(5, hour, teaching), "}") + `,"room":"` + name + `"}`
	}
	w.must(w.call(place(w.classA, room(1, inA[0], "Lab"), room(2, inA[0], "Lab"), lessonAt(5, 3, inA[1]))), 200)
	w.refused(w.call(place(classB, room(2, inB, " LAB "))), 422, "validation-failed")
	w.must(w.call(place(classB, room(2, inB, "Aula"))), 200)
	const today = "2027-02-12"
	path := year + "/cover/"
	if r := w.call(w.maths, "GET", path+today, ""); r.Code != 403 {
		t.Fatalf("teacher read office board: %d", r.Code)
	}
	get := func(day, id string) map[string]any {
		for _, item := range rows(w.must(w.call(w.operator, "GET", path+day, ""), 200), "items") {
			if item["slot"].(map[string]any)["teachingId"] == id {
				return item
			}
		}
		t.Fatal("block missing")
		return nil
	}
	block := get(today, inA[0])
	if strings.Contains(fmt.Sprint(block["free"]), w.staff["homeroom_a"].String()) || !strings.Contains(fmt.Sprint(block["free"]), w.staff["cover"].String()) {
		t.Fatal("wrong availability")
	}
	form := func(slot any, tail string) string {
		data, err := json.Marshal(slot)
		if err != nil {
			t.Fatal(err)
		}
		return `{"slot":` + string(data) + `,"task":"Latihan pecahan",` + tail + `}`
	}
	assign := func(staff string) string {
		return form(block["slot"], fmt.Sprintf(`"status":"substitute","replacement":"%s"`, w.staff[staff]))
	}
	w.refused(w.call(w.operator, "PUT", path+today, assign("homeroom_a"), "If-Match", `"0"`), 422, "validation-failed")
	w.must(w.call(w.operator, "PUT", path+today, form(block["slot"], `"status":"vacant"`), "If-Match", `"0"`), 200)
	w.must(w.call(w.operator, "PUT", path+today, assign("cover"), "If-Match", `"1"`), 200)
	week := "/academic/journal?schoolYearId=" + w.year + "&from=" + today + "&to=" + today
	mine := rows(w.must(w.call(other, "GET", week, ""), 200), "items")
	if len(mine) != 2 || mine[0]["task"] != "Latihan pecahan" || len(rows(w.must(w.call(w.maths, "GET", week, ""), 200), "items")) != 0 {
		t.Fatal("wrong journal scope")
	}
	entry := "/academic/journal/" + inA[0] + "/" + today + "/1"
	body := `{"lastHour":2,"outcome":"taught","topic":"Pecahan","note":""}`
	w.refused(w.call(w.maths, "PUT", entry, body, "If-Match", `"0"`), 404, "not-found")
	w.refused(w.call(other, "PUT", entry, strings.Replace(body, "2", "1", 1), "If-Match", `"0"`), 404, "not-found")
	w.must(w.call(other, "PUT", entry, body, "If-Match", `"0"`), 200)
	before := fmt.Sprint(w.must(w.call(w.head, "GET", year+"/load?on="+today, ""), 200))
	first, second := "2027-02-19", "2027-02-26"
	partner, err := json.Marshal(get(second, inA[1])["slot"])
	if err != nil {
		t.Fatal(err)
	}
	swap := form(get(first, inA[0])["slot"], `"status":"swap","partner":`+string(partner))
	w.must(w.call(w.head, "PUT", path+first, swap, "If-Match", `"0"`), 200)
	if get(first, inA[0])["replacement"] != w.staff["cover"].String() || get(second, inA[1])["replacement"] != w.staff["maths"].String() || get("2027-03-05", inA[0])["status"] != "regular" {
		t.Fatal("swap dates")
	}
	for _, check := range []struct{ day, who, teaching string }{{first, other, inA[0]}, {second, w.maths, inA[1]}, {"2027-03-05", w.maths, inA[0]}} {
		journals := rows(w.must(w.call(check.who, "GET", strings.ReplaceAll(week, today, check.day), ""), 200), "items")
		found := false
		for _, l := range journals {
			if l["teachingId"] == check.teaching {
				found = true
			}
		}
		if !found {
			t.Errorf("missing dated journal on %s", check.day)
		}
	}
	if fmt.Sprint(w.must(w.call(w.head, "GET", year+"/load?on="+today, ""), 200)) != before {
		t.Fatal("load changed")
	}
	if n := w.count(`SELECT count(*) FROM audit.entry WHERE action='academic.lesson_cover.update' AND changes::text NOT LIKE '%Latihan pecahan%'`); n != 4 {
		t.Fatalf("audit count %d", n)
	}
	keptApart(t, w.db, w.unit, pgx.Identifier{"academic", "lesson_cover"})

	// Undo from the later day, including the other teacher and both audit entries.
	reset := func(day, id string) string { return form(get(day, id)["slot"], `"status":"regular"`) }
	undo := reset(second, inA[1])
	w.must(w.call(w.operator, "PUT", path+second, undo, "If-Match", `"1"`), 200)
	for _, item := range []map[string]any{get(first, inA[0]), get(second, inA[1])} {
		if item["status"] != "regular" || item["replacement"] != nil || item["task"] != "" || item["version"] != float64(2) {
			t.Fatal("incomplete swap undo")
		}
	}
	if n := w.count(`SELECT count(*) FROM audit.entry WHERE action='academic.lesson_cover.update'`); n != 6 {
		t.Fatalf("undo audit count %d", n)
	}
	w.must(w.call(w.operator, "PUT", path+first, strings.ReplaceAll(assign("cover"), today, first), "If-Match", `"2"`), 200)
	w.must(w.call(w.head, "PUT", path+first, reset(first, inA[0]), "If-Match", `"3"`), 200)
	w.must(w.call(w.head, "PUT", path+first, swap, "If-Match", `"4"`), 200)
	w.refused(w.call(w.operator, "PUT", path+second, undo, "If-Match", `"1"`), 412, "version-conflict")
	w.clock.now = w.clock.now.AddDate(0, 0, 7)
	w.must(w.call(other, "PUT", strings.Replace(entry, today, first, 1), body, "If-Match", `"0"`), 200)
	w.refused(w.call(w.operator, "PUT", path+second, undo, "If-Match", `"3"`), 422, "validation-failed")
	w.refused(w.call(w.head, "PUT", path+first, reset(first, inA[0]), "If-Match", `"5"`), 422, "validation-failed")
	if get(first, inA[0])["status"] != "swap" || get(second, inA[1])["status"] != "swap" {
		t.Fatal("journal refusal split the swap")
	}
	// A separate exchange with no journal is also final once its first date passes.
	later, last := "2027-03-05", "2027-03-12"
	nextSwap := strings.ReplaceAll(strings.ReplaceAll(swap, first, later), second, last)
	w.must(w.call(w.head, "PUT", path+later, nextSwap, "If-Match", `"0"`), 200)
	w.clock.now = w.clock.now.AddDate(0, 0, 15)
	w.refused(w.call(w.head, "PUT", path+last, reset(last, inA[1]), "If-Match", `"1"`), 422, "validation-failed")
	if get(later, inA[0])["status"] != "swap" || get(last, inA[1])["status"] != "swap" {
		t.Fatal("past date refusal split the swap")
	}

}
