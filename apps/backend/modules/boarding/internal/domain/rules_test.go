package domain

import (
	"errors"
	"testing"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

var now = time.Date(2027, 2, 12, 3, 0, 0, 0, time.UTC) // Friday 10:00

func field(err error) string {
	var f *FieldError
	if errors.As(err, &f) {
		return f.Field
	}
	return ""
}

func TestLeaveClean(t *testing.T) {
	t.Parallel()
	today := value.DayOf(now)
	for name, c := range map[string]struct {
		change func(*Leave)
		want   string
	}{
		"as it should be":       {func(*Leave) {}, ""},
		"no reason":             {func(l *Leave) { l.Reason = "  " }, "body.reason"},
		"yesterday":             {func(l *Leave) { l.Begins = today.AddDays(-1) }, "body.begins"},
		"61 days ahead":         {func(l *Leave) { l.Begins, l.Due = today.AddDays(61), now.AddDate(0, 0, 62) }, "body.begins"},
		"back before leaving":   {func(l *Leave) { l.Begins = today.AddDays(3) }, "body.due"},
		"back in the past":      {func(l *Leave) { l.Due = now }, "body.due"},
		"30 days":               {func(l *Leave) { l.Due = now.AddDate(0, 0, 30) }, ""},
		"31 days":               {func(l *Leave) { l.Due = now.AddDate(0, 0, 31) }, "body.due"},
		"nobody named":          {func(l *Leave) { l.Company = WithNamed }, "body.companionName"},
		"named, not related":    {func(l *Leave) { l.Company, l.Companion.Name = WithNamed, "Paman" }, "body.companionRelationship"},
		"staff for a trip home": {func(l *Leave) { l.Company = WithStaff }, "body.company"},
		"staff to a clinic":     {func(l *Leave) { l.Company, l.Kind = WithStaff, Medical }, ""},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			l := Leave{Kind: "home", Reason: "Acara keluarga", Begins: today, Due: now.AddDate(0, 0, 2), Company: WithGuardian}
			c.change(&l)
			if _, err := l.Clean(now, today); field(err) != c.want {
				t.Errorf("got %v, want %q", err, c.want)
			}
		})
	}
}

func TestLeaveStanding(t *testing.T) {
	t.Parallel()
	back := now.Add(time.Hour)
	for name, c := range map[string]struct {
		leave      Leave
		standing   string
		open, late bool
	}{
		"approved":             {Leave{State: Approved, Due: now.Add(time.Minute)}, Approved, true, false},
		"approved, never used": {Leave{State: Approved, Due: now}, Expired, false, false},
		"outside":              {Leave{State: Outside, Due: now}, Outside, true, false},
		"outside, late":        {Leave{State: Outside, Due: now.Add(-time.Second)}, Outside, true, true},
		"back in time":         {Leave{State: Returned, Due: back, BackAt: &back}, Returned, false, false},
		"back late":            {Leave{State: Returned, Due: now, BackAt: &back}, Returned, false, true},
	} {
		if s, o, l := c.leave.Standing(now), c.leave.Open(now), c.leave.Late(now); s != c.standing || o != c.open || l != c.late {
			t.Errorf("%s: %s open %t late %t", name, s, o, l)
		}
	}
}

func TestHolidayClean(t *testing.T) {
	t.Parallel()
	house := value.NewID()
	for name, c := range map[string]struct {
		change func(*Holiday)
		want   string
	}{
		"as it should be":       {func(*Holiday) {}, ""},
		"no name":               {func(h *Holiday) { h.Name = " " }, "body.name"},
		"401 days ahead":        {func(h *Holiday) { h.From, h.Due = now.AddDate(0, 0, 401), now.AddDate(0, 0, 402) }, "body.from"},
		"back before going":     {func(h *Holiday) { h.Due = h.From }, "body.dueAt"},
		"over already":          {func(h *Holiday) { h.From, h.Due = now.AddDate(0, 0, -9), now }, "body.dueAt"},
		"running, moved on":     {func(h *Holiday) { h.From, h.Due = now.AddDate(0, 0, -9), now.AddDate(0, 0, 1) }, ""},
		"121 days":              {func(h *Holiday) { h.Due = h.From.AddDate(0, 0, 121) }, "body.dueAt"},
		"called off afterwards": {func(h *Holiday) { h.From, h.Due, h.Cancelled = now.AddDate(0, 0, -9), now, true }, ""},
	} {
		h := Holiday{Name: "Libur  Ramadan", Dormitories: []value.ID{house, house}, From: now, Due: now.AddDate(0, 0, 16)}
		c.change(&h)
		got, err := h.Clean(now)
		if field(err) != c.want {
			t.Errorf("%s: got %v, want %q", name, err, c.want)
		}
		if len(got.Dormitories) != 1 {
			t.Errorf("%s: a dormitory is there twice", name)
		}
	}
	h := Holiday{Dormitories: []value.ID{house}}
	if !h.Covers(house) || h.Covers(value.NewID()) || (Holiday{Dormitories: h.Dormitories, Cancelled: true}).Covers(house) {
		t.Error("a holiday reaches its own dormitories, until it is called off")
	}
}

func TestVisitClean(t *testing.T) {
	t.Parallel()
	today := value.DayOf(now)
	for name, c := range map[string]struct {
		change func(*Visit)
		want   string
	}{
		"back to activities":  {func(*Visit) {}, ""},
		"no complaint":        {func(v *Visit) { v.Complaint = " " }, "body.complaint"},
		"no care":             {func(v *Visit) { v.Care = "" }, "body.care"},
		"tomorrow":            {func(v *Visit) { v.At = now.Add(time.Minute) }, "body.visitedAt"},
		"7 days ago":          {func(v *Visit) { v.At = now.AddDate(0, 0, -7) }, ""},
		"8 days ago":          {func(v *Visit) { v.At = now.AddDate(0, 0, -8) }, "body.visitedAt"},
		"rest without a day":  {func(v *Visit) { v.Outcome = Rests }, "body.restUntil"},
		"rest until before":   {func(v *Visit) { v.Outcome, v.RestUntil = Rests, new(today.AddDays(-1)) }, "body.restUntil"},
		"referred to nowhere": {func(v *Visit) { v.Outcome = Referred }, "body.facility"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			v := Visit{At: now, Complaint: "Pusing", Care: "Istirahat", Outcome: Recovered}
			c.change(&v)
			if _, err := v.Clean(now); field(err) != c.want {
				t.Errorf("got %v, want %q", err, c.want)
			}
		})
	}
	v, err := Visit{At: now, Complaint: "Pusing", Care: "Istirahat", Outcome: Recovered, RestUntil: &today, Facility: "Puskesmas"}.Clean(now)
	if err != nil || v.RestUntil != nil || v.Facility != "" {
		t.Errorf("a recovered pupil keeps %+v: %v", v, err)
	}
}

func TestDormitoryClean(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		dormitory Dormitory
		want      string
	}{
		"no name":        {Dormitory{Name: " ", Rooms: []Room{{Name: "1"}}}, "body.name"},
		"no room":        {Dormitory{Name: "A"}, "body.rooms"},
		"a nameless one": {Dormitory{Name: "A", Rooms: []Room{{Name: "1"}, {Name: " "}}}, "body.rooms[1].name"},
		"the same twice": {Dormitory{Name: "A", Rooms: []Room{{Name: "Kamar 1"}, {Name: "kamar  1"}}}, "body.rooms[1].name"},
	} {
		if _, err := c.dormitory.Clean(); field(err) != c.want {
			t.Errorf("%s: %v", name, err)
		}
	}
	id := value.NewID()
	got, err := Dormitory{Name: " Asrama  A ", Rooms: []Room{{ID: id, Name: "1", Beds: 2}, {Name: "2", Beds: 1}}}.Clean()
	if err != nil || got.Name != "Asrama A" || got.Rooms[0].ID != id || got.Rooms[0].New || !got.Rooms[1].New {
		t.Errorf("%+v %v", got, err)
	}
}
