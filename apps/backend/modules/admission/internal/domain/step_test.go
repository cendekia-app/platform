package domain

import (
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

func mark(n int32) *int32 { return &n }

// AC-007, FR-015: a kindergarten and the first grade of a primary school take no test and no mark. An SMP may use both.
func TestUntestedGradesTakeNoTest(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		level string
		first bool
		want  bool
	}{{"tk", false, true}, {"ra", true, true}, {"sd", true, true}, {"mi", true, true}, {"mi", false, false}, {"smp", true, false}, {"smk", true, false}} {
		if got := Untested(c.level, c.first); got != c.want {
			t.Errorf("%s, first %t: %t", c.level, c.first, got)
		}
	}
	for name, c := range map[string]struct {
		untested bool
		order    Order
		steps    []Step
		ok       bool
	}{
		"watching":           {true, ByNumber, []Step{{Observation, 0}, {HealthCheck, 0}}, true},
		"a test":             {true, ByNumber, []Step{{WrittenTest, 0}}, false},
		"a mark":             {true, ByScore, []Step{{Observation, 10}}, false},
		"a test at an SMP":   {false, ByScore, []Step{{WrittenTest, 60}, {QuranReading, 40}}, true},
		"weight without use": {false, ByNumber, []Step{{WrittenTest, 60}}, false},
		"twice":              {false, ByScore, []Step{{WrittenTest, 60}, {WrittenTest, 40}}, false},
		"unknown":            {false, ByScore, []Step{{"dance", 0}}, false},
	} {
		if err := (Intake{Year: Year{Untested: c.untested}, Order: c.order, Steps: c.steps}).checkSteps(); (err == nil) != c.ok {
			t.Errorf("%s: %v", name, err)
		}
	}
}

// FR-019: a mean stays between the lowest and the highest mark, a waived step does not count, and an open step gives no score.
func TestSettleWeighsMarks(t *testing.T) {
	t.Parallel()
	wave := Intake{Order: ByScore, Steps: []Step{{WrittenTest, 60}, {QuranReading, 40}, {HealthCheck, 0}}}
	done := func(k StepKind, m *int32) Result { return Result{Step: k, Outcome: StepDone, Mark: m} }
	for name, c := range map[string]struct {
		results []Result
		settled int
		score   *int32
	}{
		"nothing yet":    {nil, 0, nil},
		"one of two":     {[]Result{done(WrittenTest, mark(8000))}, 1, nil},
		"absent":         {[]Result{done(WrittenTest, mark(8000)), {Step: QuranReading, Outcome: StepAbsent}}, 1, nil},
		"both":           {[]Result{done(WrittenTest, mark(8000)), done(QuranReading, mark(9000))}, 2, mark(8400)},
		"one was waived": {[]Result{done(WrittenTest, mark(8000)), {Step: QuranReading, Outcome: StepWaived}, done(HealthCheck, nil)}, 3, mark(8000)},
		"rounded":        {[]Result{done(WrittenTest, mark(3333)), done(QuranReading, mark(3334))}, 2, mark(3333)},
	} {
		a := Application{}
		if err := a.Settle(wave, c.results); err != nil {
			t.Fatal(name, err)
		}
		if len(a.Settled) != c.settled || (a.Score == nil) != (c.score == nil) || (a.Score != nil && *a.Score != *c.score) {
			t.Errorf("%s: %+v", name, a)
		}
	}
	a := Application{}
	if err := a.Settle(wave, []Result{{Step: WrittenTest, Outcome: StepWaived}, {Step: QuranReading, Outcome: StepWaived}}); err == nil {
		t.Error("a child without any mark cannot be ranked")
	}
	plain := Application{Score: mark(7000)}
	if err := plain.Settle(Intake{Order: ByScore, Steps: []Step{{HealthCheck, 0}}}, nil); err != nil || plain.Score == nil {
		t.Errorf("steps without a weight leave the score alone: %+v %v", plain, err)
	}
}

// FR-016, BR-007: families choose until the day before, never over the office and never after a result.
func TestFamiliesPickUntilTheDayBefore(t *testing.T) {
	t.Parallel()
	now := time.Date(2027, 2, 12, 3, 0, 0, 0, time.UTC)
	today := value.DayOf(now)
	open := Sitting{ID: value.NewID(), Step: WrittenTest, Day: today.AddDays(3), FamilyPicks: true}
	with := func(fn func(*Sitting)) Sitting {
		s := open
		s.ID = value.NewID()
		fn(&s)
		return s
	}
	child := Application{Status: Registered}
	for name, c := range map[string]struct {
		a    Application
		to   Sitting
		want error
	}{
		"free":               {child, open, nil},
		"tomorrow":           {child, with(func(s *Sitting) { s.Day = today.AddDays(1) }), nil},
		"today":              {child, with(func(s *Sitting) { s.Day = today }), ErrState},
		"not for families":   {child, with(func(s *Sitting) { s.FamilyPicks = false }), ErrState},
		"changes its choice": {Application{Status: Registered, Sittings: []Sitting{open}}, with(func(*Sitting) {}), nil},
		"placed by office":   {Application{Status: Registered, Sittings: []Sitting{with(func(s *Sitting) { s.FamilyPicks = false })}}, open, ErrState},
		"over":               {Application{Status: Registered, Settled: []StepKind{WrittenTest}}, open, ErrHasResult},
		"offered":            {Application{Status: Offered}, open, ErrState},
	} {
		if err := c.a.Pick(c.to, now); !errors.Is(err, c.want) {
			t.Errorf("%s: %v, want %v", name, err, c.want)
		}
	}
	if got := Once([]value.ID{open.ID, open.ID}); !slices.Equal(got, []value.ID{open.ID}) {
		t.Errorf("once: %v", got)
	}
}
