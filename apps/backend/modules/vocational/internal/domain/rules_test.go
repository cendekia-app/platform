package domain

import (
	"errors"
	"testing"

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
	if err := (Partner{Kind: OwnUnit}).Takes(first); err != nil {
		t.Errorf("a unit of the school itself: %v", err)
	}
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

// FR-009: the goals of the mark sheet, each once, and no more days away than the internship had.
func TestAssess(t *testing.T) {
	for name, c := range map[string]struct {
		change func(*Assessment)
		field  string
	}{
		"whole":                      {func(*Assessment) {}, ""},
		"away every day":             {func(a *Assessment) { a.Absent = 31 }, ""},
		"away longer than it lasted": {func(a *Assessment) { a.Absent = 32 }, "body.absent"},
		"a goal of spaces":           {func(a *Assessment) { a.Goals[1].Text = " " }, "body.goals[1].text"},
		"a goal twice":               {func(a *Assessment) { a.Goals[1].Text = " Rem  dan ban" }, "body.goals[1].text"},
		"a mentor of spaces":         {func(a *Assessment) { a.Mentor = " " }, "body.mentor"},
		"tomorrow":                   {func(a *Assessment) { a.On = a.On.AddDays(1) }, "body.on"},
	} {
		p := placement()
		a := Assessment{Goals: []Goal{{Text: "Rem dan ban", Score: 90}, {Text: "Oli", Score: 70}}, Mentor: "Pak Joko", On: p.Ends}
		c.change(&a)
		if _, err := p.Assess(a, p.Ends); field(err) != c.field || (err != nil) != (c.field != "") {
			t.Errorf("%s: %v, want field %q", name, err, c.field)
		}
	}
	if _, err := placement().Assess(Assessment{}, first); !errors.Is(err, ErrRunning) {
		t.Errorf("on the first day: %v", err)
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
