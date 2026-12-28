//go:build integration

package integration

import (
	"strings"
	"testing"
)

// AC-003: the database takes the three levels, and the preset fills in the subjects of the guide in Arabic too.
func TestDiniyahSubjects(t *testing.T) {
	t.Parallel()
	w := newReportWorld(t)
	for _, level := range []string{"mdt_wustha", "mdt_ulya", "mdt_ula"} {
		w.exec(`UPDATE org.unit SET level=$2 WHERE id=$1`, w.unit, level)
	}
	list := rows(w.must(w.call(w.operator, "POST", "/academic/subjects/preset", ""), 200), "items")
	if len(list) != 9 || list[0]["name"] != "Al-Qur'an" || list[0]["nameArabic"] != "القرآن" || list[7]["nameArabic"] != nil {
		t.Fatalf("subjects of an MDT: %v", list)
	}
	path := "/academic/subjects/" + list[7]["id"].(string)
	pegon := func(arabic string) string {
		return `{"name":"Arab Pegon","nameArabic":"` + arabic + `","category":"local","reporting":"score","position":8,"archived":false}`
	}
	w.refused(w.call(w.operator, "PATCH", path, pegon("Pegon"), "If-Match", `"1"`), 422, "validation-failed")
	if out := w.must(w.call(w.operator, "PATCH", path, pegon("الفيغون"), "If-Match", `"1"`), 200); out["nameArabic"] != "الفيغون" {
		t.Errorf("saved name: %v", out)
	}
}

// AC-006: an MDT class needs the three words, and its card holds the letter, the words and the Arabic name. Three pupils
// are too few for a class average.
func TestDiniyahReportBook(t *testing.T) {
	t.Parallel()
	w := newReportWorld(t)
	manners := func(sheet string) string {
		return strings.ReplaceAll(sheet, `"sick":1`, `"sick":1,"conduct":"A","diligence":"B","cleanliness":"K"`)
	}
	fiqh := w.id(w.must(w.call(w.operator, "POST", "/academic/subjects", `{"code":"FIK","name":"Fikih","nameArabic":"الفقه","category":"religion","reporting":"score","position":1}`), 201)).String()
	teaching := w.teach(0, [2]string{fiqh, "maths"})[0]
	w.scored(w.maths, teaching)
	w.must(w.write(w.maths, "POST", w.book(teaching), "/submit", ""), 200)
	card := func() (map[string]any, map[string]any) {
		content := rows(w.must(w.call(w.home, "GET", w.report()+"/cards", ""), 200), "items")[0]["content"].(map[string]any)
		return content, rows(content, "subjects")[0]
	}

	// The same scores in another kind of school leave all of it out, also when the words were sent.
	w.must(w.write(w.home, "PATCH", w.report(), "", manners(w.entries("Rajin"))), 200)
	if content, subject := card(); content["diniyah"] != nil || content["conduct"] != nil || subject["letter"] != nil || subject["nameArabic"] != "الفقه" {
		t.Errorf("card of another level: %v", content)
	}

	w.exec(`UPDATE org.unit SET level='mdt_ula' WHERE id=$1`, w.unit)
	w.must(w.write(w.home, "PATCH", w.report(), "", w.entries("Rajin")), 200)
	w.refused(w.write(w.home, "POST", w.report(), "/submit", ""), 422, "report-incomplete")
	if out := w.must(w.write(w.home, "PATCH", w.report(), "", manners(w.entries("Rajin"))), 200); out["diniyah"] != true || rows(out, "items")[0]["cleanliness"] != "K" {
		t.Errorf("class report: %v", out)
	}
	w.must(w.write(w.home, "POST", w.report(), "/submit", ""), 200)
	w.must(w.write(w.head, "POST", w.report(), "/publish", ""), 200)
	content, subject := card()
	if content["diniyah"] != true || content["conduct"] != "A" || content["diligence"] != "B" || content["cleanliness"] != "K" || content["phase"] != "" {
		t.Errorf("issued card: %v", content)
	}
	// 90 and 70 average 80, which is a C when 75 counts as reached.
	if subject["score"] != float64(80) || subject["letter"] != "C" || subject["nameArabic"] != "الفقه" || subject["classAverage"] != nil {
		t.Errorf("subject: %v", subject)
	}
}
