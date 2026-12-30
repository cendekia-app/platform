package domain

import (
	"errors"
	"testing"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

func TestWeekNumbersLessonsAndSkipsBreaks(t *testing.T) {
	week, err := Week{{Weekday: 2, Hours: []Hour{{From: 420, To: 460}}}, {Weekday: 1, Hours: []Hour{{From: 420, To: 460}, {Label: " Istirahat ", From: 460, To: 475}, {From: 475, To: 515, Number: 9}}}, {Weekday: 3}}.Clean()
	if err != nil {
		t.Fatal(err)
	}
	if len(week) != 2 || week[0].Weekday != 1 || week[0].Hours[2].Number != 2 || week[0].Hours[1].Label != "Istirahat" || week[0].Hours[1].Number != 0 {
		t.Errorf("week = %+v", week)
	}
	if !week.Has(Slot{1, 2}) || week.Has(Slot{2, 2}) || week.Has(Slot{1, 3}) {
		t.Error("Has does not follow the lesson numbers")
	}
	if err := CheckLessons(week, []Lesson{{Slot: Slot{1, 0}}}, nil); !errors.Is(err, ErrNoHour) {
		t.Errorf("a break taken as a lesson: %v", err)
	}
	if err := CheckLessons(week, []Lesson{{Slot: Slot{1, 1}}, {Slot: Slot{1, 1}}}, nil); !errors.Is(err, ErrNoHour) {
		t.Errorf("an hour taken twice: %v", err)
	}
}

func TestWeekRefuses(t *testing.T) {
	for name, week := range map[string]Week{
		"overlap":      {{Weekday: 1, Hours: []Hour{{From: 420, To: 460}, {From: 450, To: 490}}}},
		"ends early":   {{Weekday: 1, Hours: []Hour{{From: 460, To: 460}}}},
		"day twice":    {{Weekday: 1}, {Weekday: 1}},
		"unknown day":  {{Weekday: 8}},
		"short label":  {{Weekday: 1, Hours: []Hour{{Label: "I", From: 420, To: 460}}}},
		"invalid time": {{Weekday: 1, Hours: []Hour{{From: -1, To: 460}}}},
	} {
		var field *FieldError
		if _, err := week.Clean(); !errors.As(err, &field) {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func TestBlocksJoinConsecutiveHours(t *testing.T) {
	a, b, maths, art := value.NewID(), value.NewID(), value.NewID(), value.NewID()
	got := Blocks([]Lesson{{Slot: Slot{1, 2}, Class: a, Teaching: maths}, {Slot: Slot{1, 1}, Class: a, Teaching: maths}, {Slot: Slot{1, 3}, Class: a, Teaching: art}, {Slot: Slot{1, 4}, Class: a, Teaching: maths}, {Slot: Slot{1, 5}, Class: b, Teaching: maths}, {Slot: Slot{2, 5}, Class: b, Teaching: maths}})
	if len(got) != 5 || got[0].First != 1 || got[0].Last != 2 || got[2].First != 4 || got[2].Last != 4 {
		t.Errorf("blocks = %+v", got)
	}
}

func TestJournalLaysEntriesOverTheTimetable(t *testing.T) {
	class, maths, gone := value.NewID(), value.NewID(), value.NewID()
	monday, _ := value.ParseDate("2027-02-08")
	blocks := []Block{{Weekday: 1, First: 1, Last: 2, Class: class, Teaching: maths}, {Weekday: 3, First: 1, Last: 1, Class: class, Teaching: maths}}
	entries := []Entry{{Teaching: maths, On: monday, First: 1, Last: 2, Topic: "Pecahan"}, {Teaching: gone, On: monday, First: 5, Last: 5, Topic: "Peta"}}
	got := Journal(monday, monday.AddDays(6), blocks, nil, entries, map[value.ID]value.ID{gone: class})
	if len(got) != 3 || got[0].Entry == nil || !got[0].Planned || got[1].Planned || got[1].Class != class || got[2].Entry != nil {
		t.Errorf("journal = %+v", got)
	}
	// Shortening the lesson after it was taught keeps the hours in its journal.
	short := []Block{{Weekday: 1, First: 1, Last: 1, Class: class, Teaching: maths}}
	if got = Journal(monday, monday, short, nil, entries[:1], nil); len(got) != 1 || !got[0].Planned || got[0].Last != 2 {
		t.Errorf("a journal of two hours after a change = %+v", got)
	}
	// A timetable that began on Tuesday says nothing about Monday, but what was written stays.
	got = Journal(monday, monday.AddDays(6), blocks, map[value.ID]value.Date{class: monday.AddDays(1)}, entries[:1], map[value.ID]value.ID{maths: class})
	if len(got) != 2 || got[0].Planned || got[0].Entry == nil || !got[1].Planned {
		t.Errorf("after a change = %+v", got)
	}
}

func TestEntryIsWrittenWithinFourteenDays(t *testing.T) {
	today, _ := value.ParseDate("2027-02-12")
	good := Entry{On: today, First: 1, Last: 2, Outcome: "taught", Topic: " Pecahan "}
	if e, err := good.Clean(today); err != nil || e.Topic != "Pecahan" {
		t.Errorf("clean = %+v, %v", e, err)
	}
	for name, days := range map[string]int{"tomorrow": 1, "too late": -15} {
		e := good
		e.On = today.AddDays(days)
		if _, err := e.Clean(today); !errors.Is(err, ErrJournalShut) {
			t.Errorf("%s: %v", name, err)
		}
	}
	e := good
	e.On = today.AddDays(-14)
	if _, err := e.Clean(today); err != nil {
		t.Errorf("the last day: %v", err)
	}
	e.Outcome = "forgotten"
	var field *FieldError
	if _, err := e.Clean(today); !errors.As(err, &field) {
		t.Errorf("unknown outcome: %v", err)
	}
}
