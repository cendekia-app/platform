package domain

import (
	"errors"
	"testing"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

func TestAnHourHoldsTheClassOrGroupsOfOneDivision(t *testing.T) {
	week := Week{{Weekday: 1, Hours: []Hour{{Number: 1, From: 420, To: 460}}}}
	islam, christian, choir := value.NewID(), value.NewID(), value.NewID()
	faith := value.NewID()
	division := map[value.ID]value.ID{islam: faith, christian: faith, choir: value.NewID()}
	at := func(groups ...value.ID) []Lesson {
		out := make([]Lesson, len(groups))
		for i, g := range groups {
			out[i] = Lesson{Slot: Slot{1, 1}, Group: g}
		}
		return out
	}
	if err := CheckLessons(week, at(islam, christian), division); err != nil {
		t.Errorf("two groups of one division: %v", err)
	}
	for name, lessons := range map[string][]Lesson{"class then group": at(value.ID{}, islam), "group then class": at(islam, value.ID{}), "two divisions": at(islam, choir)} {
		if err := CheckLessons(week, lessons, division); !errors.Is(err, ErrMixedHour) {
			t.Errorf("%s: %v", name, err)
		}
	}
	if err := CheckLessons(week, at(islam, islam), division); !errors.Is(err, ErrNoHour) {
		t.Errorf("one group twice: %v", err)
	}
}

func TestDivisionsKeepAPupilInOneGroup(t *testing.T) {
	ana, budi, stranger := value.NewID(), value.NewID(), value.NewID()
	pupils := []value.ID{ana, budi}
	division := func(a, b []value.ID) []Division {
		return []Division{{Name: " Agama ", Groups: []Group{{Name: "Islam", Pupils: a}, {Name: "Kristen", Pupils: b}}}}
	}
	out, err := CleanDivisions(division([]value.ID{ana}, nil), pupils)
	if err != nil || out[0].Name != "Agama" {
		t.Fatalf("clean = %+v, %v", out, err)
	}
	if without := out[0].Without(pupils); len(without) != 1 || without[0] != budi {
		t.Errorf("without = %v", without)
	}
	var field *FieldError
	if _, err := CleanDivisions(division([]value.ID{ana}, []value.ID{ana}), pupils); !errors.As(err, &field) {
		t.Errorf("a pupil in two groups: %v", err)
	}
	if _, err := CleanDivisions(division([]value.ID{stranger}, nil), pupils); !errors.Is(err, ErrGroup) {
		t.Errorf("a pupil of another class: %v", err)
	}
	if _, err := CleanDivisions([]Division{{Name: "Agama", Groups: []Group{{Name: "Islam"}}}}, pupils); !errors.As(err, &field) {
		t.Errorf("one group: %v", err)
	}
}

func TestLoadsAddUpPerTeacher(t *testing.T) {
	ani, budi := value.NewID(), value.NewID()
	got := Loads([]Part{{Staff: ani, Lessons: 1, Minutes: 40}, {Staff: budi, Lessons: 4, Minutes: 160}, {Staff: ani, Lessons: 2, Minutes: 90}})
	if len(got) != 2 || got[0].Staff != budi || got[1].Lessons != 3 || got[1].Minutes != 130 || len(got[1].Parts) != 2 {
		t.Errorf("loads = %+v", got)
	}
}
