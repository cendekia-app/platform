package domain

import (
	"errors"
	"testing"

	"pgregory.net/rapid"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

var first = func() value.Date {
	d, err := value.ParseDate("2027-01-04")
	if err != nil {
		panic(err)
	}
	return d
}()

func placement() Placement {
	return Placement{ID: value.NewID(), Student: value.NewID(), Mentor: "Pak Joko", Starts: first, Ends: first.AddDays(30), Mode: Onsite}
}

func field(err error) string {
	var f *FieldError
	if errors.As(err, &f) {
		return f.Field
	}
	return ""
}

func TestPlacementClean(t *testing.T) {
	for name, c := range map[string]struct {
		change func(*Placement)
		field  string
	}{
		"whole":                  {func(*Placement) {}, ""},
		"one day":                {func(p *Placement) { p.Ends = p.Starts }, ""},
		"ends before it starts":  {func(p *Placement) { p.Ends = p.Starts.AddDays(-1) }, "body.ends"},
		"a wrong year":           {func(p *Placement) { p.Ends = p.Starts.AddDays(MaxDays + 1) }, "body.ends"},
		"a mentor of spaces":     {func(p *Placement) { p.Mentor = "  " }, "body.mentor"},
		"online without consent": {func(p *Placement) { p.Mode = Both }, "body.consent"},
		"online with consent":    {func(p *Placement) { p.Mode, p.Consent = Online, true }, ""},
	} {
		t.Run(name, func(t *testing.T) {
			p := placement()
			c.change(&p)
			if _, err := p.Clean(); field(err) != c.field || (err != nil) != (c.field != "") {
				t.Errorf("got %v, want field %q", err, c.field)
			}
		})
	}
}

func TestPartnerTakes(t *testing.T) {
	last := first
	p := Partner{Agreement: "1", AgreementUntil: &last}
	if err := p.Takes(first); err != nil {
		t.Errorf("the last day of the agreement: %v", err)
	}
	if err := p.Takes(first.AddDays(1)); !errors.Is(err, ErrNoAgreement) {
		t.Errorf("a day later: %v", err)
	}
	if err := (Partner{}).Takes(first); !errors.Is(err, ErrNoAgreement) {
		t.Errorf("no agreement: %v", err)
	}
}

// AC-002: two placements clash exactly when they share a day.
func TestClashesMeansASharedDay(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		draw := func(name string) Placement {
			p := placement()
			p.Starts = first.AddDays(rapid.IntRange(0, 20).Draw(t, name+" starts"))
			p.Ends = p.Starts.AddDays(rapid.IntRange(0, 10).Draw(t, name+" lasts"))
			return p
		}
		a, b := draw("a"), draw("b")
		b.Student = a.Student
		b.Cancelled = rapid.Bool().Draw(t, "cancelled")
		shared := false
		for i := range 31 {
			on := first.AddDays(i)
			shared = shared || a.covers(on) && b.covers(on)
		}
		if got, want := a.Clashes([]Placement{b}), shared && !b.Cancelled; got != want {
			t.Fatalf("%v–%v and %v–%v clash: %v", a.Starts, a.Ends, b.Starts, b.Ends, got)
		}
		if a.Clashes([]Placement{a}) {
			t.Fatal("a placement clashes with itself")
		}
	})
}

// AC-003: what Writable offers is exactly what Write accepts.
func TestWritableDaysAreTheOnesWriteTakes(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		p := placement()
		p.Cancelled, p.Assessed = rapid.Bool().Draw(t, "cancelled"), rapid.Bool().Draw(t, "assessed")
		today := first.AddDays(rapid.IntRange(-5, 45).Draw(t, "today"))
		read := Entry{Day: first.AddDays(rapid.IntRange(0, 30).Draw(t, "read")), Version: 1, Read: true}
		offered := map[value.Date]bool{}
		for _, day := range p.Writable([]Entry{read}, today) {
			offered[day] = true
		}
		for i := -10; i < 50; i++ {
			day := first.AddDays(i)
			before := Entry{}
			if day == read.Day {
				before = read
			}
			_, err := p.Write(before, Entry{Day: day, Status: "present", Text: "Merakit", Version: before.Version}, today)
			if (err == nil) != offered[day] {
				t.Fatalf("%v on %v: offered %v, got %v", day, today, offered[day], err)
			}
			if err == nil && (day.After(today) || day.Before(today.AddDays(-JournalDays))) {
				t.Fatalf("%v written on %v", day, today)
			}
		}
	})
}

func TestNeeds(t *testing.T) {
	p := placement()
	for name, c := range map[string]struct {
		today value.Date
		done  Follow
		want  Needs
	}{
		"before it starts": {first.AddDays(-1), Follow{}, Needs{}},
		"on the first day": {first, Follow{}, Needs{Visit: true}},
		"followed":         {first.AddDays(9), Follow{Entries: 3, Visits: 1}, Needs{}},
		"unread":           {first.AddDays(9), Follow{Entries: 3, Unread: 1, Visits: 1}, Needs{Reading: true}},
		"on the last day":  {p.Ends, Follow{Visits: 1}, Needs{Assessment: true}},
	} {
		if got := p.Needs(c.done, c.today); got != c.want {
			t.Errorf("%s: %+v, want %+v", name, got, c.want)
		}
	}
	p.Assessed = true
	if got := p.Needs(Follow{}, p.Ends); got != (Needs{}) {
		t.Errorf("an assessed placement needs %+v", got)
	}
}

// AC-006: the score agrees with the outcome.
func TestJudge(t *testing.T) {
	pupil := value.NewID()
	test, sitting := Test{On: first}, []Result{{Student: pupil}}
	score := func(n int32) *int32 { return &n }
	for name, c := range map[string]struct {
		results []Result
		field   string
	}{
		"competent without a score":     {[]Result{{Student: pupil, Outcome: Competent, Certificate: "K-1"}}, ""},
		"competent with 80":             {[]Result{{Student: pupil, Outcome: Competent, Score: score(80)}}, ""},
		"competent with 79":             {[]Result{{Student: pupil, Outcome: Competent, Score: score(79)}}, "body.items[0]"},
		"not yet with 79":               {[]Result{{Student: pupil, Outcome: NotYet, Score: score(79)}}, ""},
		"not yet with 80":               {[]Result{{Student: pupil, Outcome: NotYet, Score: score(80)}}, "body.items[0]"},
		"absent with a score":           {[]Result{{Student: pupil, Outcome: Absent, Score: score(0)}}, "body.items[0]"},
		"a certificate for not yet":     {[]Result{{Student: pupil, Outcome: NotYet, Certificate: "K-1"}}, "body.items[0]"},
		"somebody else":                 {[]Result{{Student: value.NewID(), Outcome: Absent}}, "body.items[0]"},
		"the same pupil twice":          {[]Result{{Student: pupil, Outcome: Absent}, {Student: pupil, Outcome: Absent}}, "body.items[1]"},
		"nobody, while somebody sat it": {nil, "body.items"},
	} {
		if _, err := test.Judge(sitting, c.results, first); field(err) != c.field || (err != nil) != (c.field != "") {
			t.Errorf("%s: %v, want field %q", name, err, c.field)
		}
	}
	if _, err := test.Judge(sitting, nil, first.AddDays(-1)); !errors.Is(err, ErrTestNotBegun) {
		t.Errorf("the day before: %v", err)
	}
}
