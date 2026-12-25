package domain

import (
	"errors"
	"testing"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

func field(err error) string {
	var f *FieldError
	if errors.As(err, &f) {
		return f.Field
	}
	return ""
}

func TestPlanClean(t *testing.T) {
	plan := func(m ...Material) Plan { return Plan{Grade: "7", Title: " Pecahan ", Materials: m} }
	for name, c := range map[string]struct {
		in   Plan
		want string
	}{
		"title only":       {plan(), ""},
		"no title":         {Plan{Grade: "7", Title: "  "}, "body.title"},
		"text material":    {plan(Material{Title: "Ringkasan", Text: "Isi"}), ""},
		"link material":    {plan(Material{Title: "Video", Link: "https://contoh.sch.id/a"}), ""},
		"unnamed material": {plan(Material{Text: "Isi"}), "body.materials[0].title"},
		"empty material":   {plan(Material{Title: "a", Text: "b"}, Material{Title: "Kosong"}), "body.materials[1].text"},
		"script link":      {plan(Material{Title: "x", Link: "javascript:alert(1)"}), "body.materials[0].link"},
		"plain http":       {plan(Material{Title: "x", Link: "http://contoh.sch.id"}), "body.materials[0].link"},
		"link with login":  {plan(Material{Title: "x", Link: "https://a:b@contoh.sch.id"}), "body.materials[0].link"},
	} {
		got, err := c.in.Clean()
		if field(err) != c.want || (err != nil) != (c.want != "") {
			t.Errorf("%s: %v, want a problem with %q", name, err, c.want)
		}
		if c.want == "" && got.Title != "Pecahan" {
			t.Errorf("%s: title %q is not trimmed", name, got.Title)
		}
	}
	full := Plan{Goals: "a", Steps: "b", Assessment: "c"}
	if part := (Plan{Goals: "a", Steps: "b"}); !full.Complete() || part.Complete() {
		t.Error("a plan is complete with goals, steps and assessment, not before")
	}
}

func TestAssignmentClean(t *testing.T) {
	day := func(d int) value.Date { return value.DateFromUTC(time.Date(2027, 2, d, 0, 0, 0, 0, time.UTC)) }
	for name, c := range map[string]struct {
		given, due int
		want       string
	}{
		"same day":        {10, 10, ""},
		"due before":      {10, 9, "body.dueOn"},
		"before semester": {1, 10, "body.givenOn"},
		"after semester":  {10, 21, "body.dueOn"},
	} {
		_, err := Assignment{Title: "PR", Topic: "pecahan", GivenOn: day(c.given), DueOn: day(c.due)}.Clean(day(2), day(20))
		if field(err) != c.want {
			t.Errorf("%s: %v, want a problem with %q", name, err, c.want)
		}
	}
}

func TestWork(t *testing.T) {
	score := func(n int32) *int32 { return &n }
	for name, c := range map[string]struct {
		scored bool
		work   Work
		ok     bool
		done   bool
	}{
		"nothing yet":             {true, Work{}, true, false},
		"came in without a score": {true, Work{State: HandedIn}, true, false},
		"scored":                  {true, Work{State: HandedIn, Score: score(80)}, true, true},
		"late and scored":         {true, Work{State: Late, Score: score(0)}, true, true},
		"never came in":           {true, Work{State: Missing}, true, true},
		"never came in, zero":     {true, Work{State: Missing, Score: score(0)}, true, true},
		"excused":                 {true, Work{State: Excused}, true, true},
		"excused with a score":    {true, Work{State: Excused, Score: score(70)}, false, true},
		"score without a state":   {true, Work{Score: score(70)}, false, false},
		"over 100":                {true, Work{State: HandedIn, Score: score(101)}, false, true},
		"only collected":          {false, Work{State: HandedIn}, true, true},
		"score on collected":      {false, Work{State: HandedIn, Score: score(70)}, false, true},
	} {
		a := Assignment{Scored: c.scored}
		if err := a.Accept(c.work); (err == nil) != c.ok {
			t.Errorf("%s: accept says %v", name, err)
		}
		if a.Done(c.work) != c.done {
			t.Errorf("%s: done is %v", name, !c.done)
		}
	}
}

// Work from the screen counts as handed in, or late after the due day in Jakarta, until the teacher decides (AC-002).
func TestStanding(t *testing.T) {
	t.Parallel()
	a := Assignment{DueOn: value.DayOf(time.Date(2027, 2, 12, 0, 0, 0, 0, time.UTC))}
	at := func(clock string) *Answer {
		when, err := time.Parse(time.RFC3339, clock)
		if err != nil {
			t.Fatal(err)
		}
		return &Answer{Text: "x", At: when}
	}
	for name, tc := range map[string]struct {
		recorded string
		sent     *Answer
		want     string
	}{
		"nothing":             {"", nil, ""},
		"last minute":         {"", at("2027-02-12T16:59:59Z"), HandedIn},
		"midnight in Jakarta": {"", at("2027-02-12T17:00:00Z"), Late},
		"the teacher decided": {Excused, at("2027-02-13T17:00:00Z"), Excused},
		"recorded on paper":   {Late, nil, Late},
	} {
		if got := a.Standing(Work{State: tc.recorded}, tc.sent).State; got != tc.want {
			t.Errorf("%s: %q, want %q", name, got, tc.want)
		}
	}
}
