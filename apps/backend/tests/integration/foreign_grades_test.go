//go:build integration

package integration

import (
	"fmt"
	"strings"
	"testing"
)

const physics = `"name":"Fisika","nameEnglish":"Physics","category":"general","reporting":"score","position":1`

// graded is a school that marks physics on the A* to G scale, with every score filled in and handed in.
func graded(t *testing.T) (w reportWorld, subject, teaching string) {
	t.Helper()
	w = newReportWorld(t)
	subject = w.id(w.must(w.call(w.operator, "POST", "/academic/subjects", `{"code":"FIS",`+physics+`,"scale":"igcse","gradeLimits":[90,80,70,60,50,40,30,20]}`), 201)).String()
	teaching = w.teach(0, [2]string{subject, "maths"})[0]
	w.scored(w.maths, teaching)
	return w, subject, teaching
}

func (w reportWorld) cards() []map[string]any {
	return rows(w.must(w.call(w.home, "GET", w.report()+"/cards", ""), 200), "items")
}

func firstSubject(card map[string]any) map[string]any {
	return rows(card["content"].(map[string]any), "subjects")[0]
}

func (w reportWorld) publish() {
	w.t.Helper()
	w.must(w.write(w.home, "PATCH", w.report(), "", w.entries("Rajin")), 200)
	w.must(w.write(w.home, "POST", w.report(), "/submit", ""), 200)
	w.must(w.write(w.head, "POST", w.report(), "/publish", ""), 200)
}

// AC-001 and AC-003 of spec 0067.
func TestSubjectKeepsItsScale(t *testing.T) {
	t.Parallel()
	w, subject, teaching := graded(t)
	path := "/academic/subjects/" + subject
	change := func(rest string) string { return `{` + physics + `,"archived":false` + rest + `}` }
	for _, bad := range []string{
		`,"scale":"igcse","gradeLimits":[90,80,80,60,50,40,30,20]`,
		`,"scale":"igcse","gradeLimits":[90,80,70]`,
		`,"scale":"igcse"`,
		`,"gradeLimits":[90]`,
	} {
		w.refused(w.call(w.operator, "PATCH", path, change(bad), "If-Match", `"1"`), 422, "validation-failed")
	}
	words := strings.Replace(change(`,"scale":"ib_dp","gradeLimits":[80,70,55,40,25,10]`), `"score"`, `"narrative"`, 1)
	w.refused(w.call(w.operator, "PATCH", path, words, "If-Match", `"1"`), 422, "validation-failed")

	list := rows(w.must(w.call(w.operator, "GET", "/academic/subjects", ""), 200), "items")
	if list[0]["scale"] != "igcse" || list[0]["nameEnglish"] != "Physics" || fmt.Sprint(list[0]["gradeLimits"]) != "[90 80 70 60 50 40 30 20]" {
		t.Errorf("subject: %v", list[0])
	}
	grades := rows(w.must(w.call(w.maths, "GET", w.book(teaching), ""), 200), "grades")
	if len(grades) != 9 || grades[0]["grade"] != "A*" || grades[0]["from"] != float64(90) || grades[8]["grade"] != "U" || grades[8]["from"] != float64(0) {
		t.Errorf("grades in the teacher's book: %v", grades)
	}
	if out := w.must(w.call(w.operator, "PATCH", path, change(""), "If-Match", `"1"`), 200); out["scale"] != nil || out["gradeLimits"] != nil {
		t.Errorf("the scale stayed: %v", out)
	}
	if out := w.must(w.call(w.maths, "GET", w.book(teaching), ""), 200); out["grades"] != nil {
		t.Errorf("grades without a scale: %v", out["grades"])
	}
}

// AC-004 and AC-005: the card holds the grade as issued, and the description in both languages unless a teacher wrote it.
func TestIssuedGradeStays(t *testing.T) {
	t.Parallel()
	w, subject, teaching := graded(t)
	own := `{"scores":[],"descriptions":[{"studentId":"` + w.students["a2"].String() + `","description":"Steady work all semester."}]}`
	w.must(w.write(w.maths, "PATCH", w.book(teaching), "/scores", own), 200)
	w.must(w.write(w.maths, "POST", w.book(teaching), "/submit", ""), 200)
	w.publish()
	for _, card := range w.cards() {
		s := firstSubject(card)
		if s["scale"] != "igcse" || s["nameEnglish"] != "Physics" {
			t.Errorf("subject on the card: %v", s)
		}
		// 90 and 70 average 80, an A; every later pupil has a point less.
		want, english := "B", "Shows very good mastery of menghitung luas segitiga. Needs more practice in menyusun persamaan."
		if card["studentId"] == w.students["a1"].String() {
			want = "A"
		}
		if s["grade"] != want {
			t.Errorf("grade of %v = %v, want %s", s["score"], s["grade"], want)
		}
		if card["studentId"] == w.students["a2"].String() {
			if s["description"] != "Steady work all semester." || s["descriptionEnglish"] != nil {
				t.Errorf("the teacher's own words: %v", s)
			}
		} else if s["descriptionEnglish"] != english {
			t.Errorf("in English: %v", s["descriptionEnglish"])
		}
	}
	w.must(w.call(w.operator, "PATCH", "/academic/subjects/"+subject, `{`+physics+`,"archived":false,"scale":"igcse","gradeLimits":[99,98,97,96,95,94,93,92]}`, "If-Match", `"1"`), 200)
	for _, card := range w.cards() {
		if g := firstSubject(card)["grade"]; g != "A" && g != "B" {
			t.Errorf("an issued card changed to %v", g)
		}
	}
}

// AC-004, BR-005: a school without a scale or English names stores its cards exactly as before.
func TestNationalCardHoldsNothingForeign(t *testing.T) {
	t.Parallel()
	w := newReportWorld(t)
	teaching := w.teach(0, [2]string{w.subject("MTK", "Matematika", "score", 1), "maths"})[0]
	w.scored(w.maths, teaching)
	w.must(w.write(w.maths, "POST", w.book(teaching), "/submit", ""), 200)
	w.publish()
	if n := w.count(`SELECT count(*) FROM grading.report_card WHERE unit_id=$1 AND content::text ~ '"(grade|scale|nameEnglish|descriptionEnglish)"'`, w.unit); n != 0 {
		t.Errorf("%d cards hold a foreign member", n)
	}
}
