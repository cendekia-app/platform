package domain

import (
	"testing"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// A paper that was put in another order before it was held names the question by the place it has now.
func TestPublishNamesTheQuestionAsItIsNow(t *testing.T) {
	t.Parallel()
	pupil, essay := value.NewID(), value.NewID()
	use := RubricUse{
		Work:     Work{Kind: OnQuestion, ID: value.NewID(), Part: essay},
		Criteria: []Criterion{{Name: "Isi", Levels: []Level{{Name: "Cukup"}, {Name: "Baik", Points: 2}}}},
		Levels:   map[value.ID][]int32{pupil: {1}},
	}
	got, ok := use.Publish(pupil, Publication{Heading: Heading{Title: "Ulangan"}, Labels: map[value.ID]string{essay: "Soal 2"}})
	if !ok || got.Label != "Soal 2" || got.Title != "Ulangan" || got.Criteria[0].Points != 2 {
		t.Errorf("published %+v, %v", got, ok)
	}
	if _, ok := use.Publish(value.NewID(), Publication{}); ok {
		t.Error("published a pupil without levels")
	}
}

// Two rows with one name cannot be told apart, neither by a teacher who picks nor by a family that reads.
func TestCleanRefusesTheSameNameTwice(t *testing.T) {
	t.Parallel()
	levels := func(first, second string) []Level { return []Level{{Name: first}, {Name: second, Points: 50}} }
	for name, criteria := range map[string][]Criterion{
		"criterion": {{Name: "Isi", Levels: levels("Cukup", "Baik")}, {Name: " isi", Levels: levels("Cukup", "Baik")}},
		"level":     {{Name: "Isi", Levels: levels("Baik", "baik ")}},
	} {
		if _, err := (Rubric{Title: "Proyek", Criteria: criteria}).Clean(); err == nil {
			t.Errorf("%s: the same name twice is accepted", name)
		}
	}
	if _, err := (Rubric{Title: "Proyek", Criteria: []Criterion{{Name: "Isi", Levels: levels("Cukup", "Baik")}, {Name: "Rapi", Levels: levels("Cukup", "Baik")}}}).Clean(); err != nil {
		t.Error(err)
	}
}
