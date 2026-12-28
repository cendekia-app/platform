package domain

import (
	"errors"
	"slices"
	"testing"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

func TestMeanRoundsHalfUp(t *testing.T) {
	t.Parallel()
	for want, marks := range map[int32][]int32{
		7250:  {7249, 7250}, // 72.495
		7667:  {7600, 7700, 7700},
		7633:  {7600, 7600, 7700},
		10000: {10000, 10000},
		0:     {0},
	} {
		if got := Mean(marks); got == nil || *got != want {
			t.Errorf("mean of %v = %v, want %d", marks, got, want)
		}
	}
	if Mean(nil) != nil {
		t.Error("no marks have a mean")
	}
}

func graduate(t *testing.T, passed bool, marks ...int32) Graduate {
	t.Helper()
	g := Graduate{Pupil: Pupil{ID: value.NewID(), Name: "Siswa", NISN: "0123456789", BirthPlace: "Sleman", BornOn: day(t, "2012-03-04")}, Graduated: &passed}
	for _, m := range marks {
		g.Marks = append(g.Marks, &m)
	}
	return g
}

func TestWhatAGraduateLacks(t *testing.T) {
	t.Parallel()
	whole := graduate(t, true, 8000)
	undecided, unmarked, unnumbered, unborn, failed := whole, whole, whole, whole, graduate(t, false)
	undecided.Graduated, unmarked.Marks, unnumbered.NISN, unborn.BirthPlace = nil, []*int32{nil}, "", ""
	failed.Marks, failed.NISN = []*int32{nil}, ""
	for name, c := range map[string]struct {
		g    Graduate
		want []string
	}{
		"nothing": {whole, nil}, "decision": {undecided, []string{MissingDecision}}, "mark": {unmarked, []string{MissingMark}},
		"nisn": {unnumbered, []string{MissingNISN}}, "birth": {unborn, []string{MissingBirth}}, "no documents": {failed, nil},
	} {
		if got := c.g.Missing(); !slices.Equal(got, c.want) {
			t.Errorf("%s: lacks %v", name, got)
		}
	}
}

func TestGraduationKeepsItsNumbers(t *testing.T) {
	t.Parallel()
	year := value.NewID()
	stays, leaves := graduate(t, true, 8000), graduate(t, true, 7000)
	g := Graduation{SchoolYear: year, DecidedOn: day(t, "2027-06-07"), Subjects: []string{"Matematika"}, State: Draft, Pupils: []Graduate{stays, leaves}, Version: 1}
	if err := g.Issue(Head{Principal: "Kepala"}, day(t, "2027-06-01")); err != nil {
		t.Fatal(err)
	}
	if *g.IssuedOn != g.DecidedOn {
		t.Errorf("transcripts are dated %s, before the decision", g.IssuedOn)
	}
	g.Number, g.Pupils[0].LetterNumber, g.Pupils[1].LetterNumber = "1", "2", "3"
	if err := g.Edit(Graduation{}); !errors.Is(err, ErrState) {
		t.Errorf("an issued graduation changed: %v", err)
	}
	if err := g.Return("Nilai salah"); err != nil {
		t.Fatal(err)
	}
	var field *FieldError
	if err := g.Edit(Graduation{SchoolYear: value.NewID()}); !errors.As(err, &field) {
		t.Errorf("a numbered decision moved to another year: %v", err)
	}
	// An entry left out loses its marks and never its number.
	if err := g.Edit(Graduation{SchoolYear: year, DecidedOn: g.DecidedOn, Subjects: g.Subjects, Pupils: []Graduate{{Pupil: Pupil{ID: stays.ID}, Graduated: new(true), Marks: []*int32{new(int32(8100))}}}}); err != nil {
		t.Fatal(err)
	}
	joined := graduate(t, true).Pupil
	g.Enrol([]Pupil{joined, stays.Pupil})
	if len(g.Pupils) != 3 || g.Pupils[0].Graduated != nil || g.Pupils[1].LetterNumber != "2" || *g.Pupils[1].Marks[0] != 8100 || g.Pupils[2].LetterNumber != "3" {
		t.Errorf("after a correction: %+v", g.Pupils)
	}
	if err := g.Submit(); !errors.Is(err, ErrIncomplete) {
		t.Errorf("submitted without every decision: %v", err)
	}
}

func TestSubjectsAndMarksMatch(t *testing.T) {
	t.Parallel()
	for name, g := range map[string]Graduation{
		"twice the same": {Subjects: []string{"Matematika", "matematika "}},
		"without a name": {Subjects: []string{" "}},
		"a mark too few": {Subjects: []string{"Matematika"}, Pupils: []Graduate{{}}},
	} {
		var field *FieldError
		if err := g.Clean(); !errors.As(err, &field) {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func TestDiplomaNumbersAreForGraduates(t *testing.T) {
	t.Parallel()
	passed, failed := graduate(t, true, 8000), graduate(t, false, 4000)
	g := Graduation{State: Issued, Pupils: []Graduate{passed, failed}}
	if err := g.SetDiplomas(map[value.ID]string{passed.ID: " DN-01 "}); err != nil || g.Pupils[0].Diploma != "DN-01" {
		t.Errorf("diploma = %q, %v", g.Pupils[0].Diploma, err)
	}
	if err := g.SetDiplomas(map[value.ID]string{failed.ID: "DN-02"}); !errors.Is(err, ErrNotFound) {
		t.Errorf("a pupil who did not graduate got a diploma: %v", err)
	}
	g.State = Draft
	if err := g.SetDiplomas(map[value.ID]string{passed.ID: "DN-03"}); !errors.Is(err, ErrState) {
		t.Errorf("a draft took a diploma number: %v", err)
	}
}
