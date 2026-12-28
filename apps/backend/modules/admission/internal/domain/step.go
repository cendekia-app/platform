package domain

import (
	"slices"
	"time"
	"unicode/utf8"

	"github.com/cendekia-app/platform/apps/backend/engines/form"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// StepKind is one stage of the selection (0059/FR-014).
type StepKind string

const (
	Observation     StepKind = "observation"
	WrittenTest     StepKind = "written_test"
	ChildInterview  StepKind = "child_interview"
	ParentInterview StepKind = "parent_interview"
	QuranReading    StepKind = "quran"
	HealthCheck     StepKind = "health"
	Placement       StepKind = "placement"
)

var stepKinds = []StepKind{Observation, WrittenTest, ChildInterview, ParentInterview, QuranReading, HealthCheck, Placement}

const (
	maxWeight = 100
	maxNote   = 1000
	maxPlace  = 120
	maxRoom   = 1000
)

// Step is one stage of a wave. A weight above 0 counts its mark towards the score.
type Step struct {
	Kind   StepKind
	Weight int32
}

func (i Intake) step(kind StepKind) (Step, bool) {
	n := slices.IndexFunc(i.Steps, func(s Step) bool { return s.Kind == kind })
	if n < 0 {
		return Step{}, false
	}
	return i.Steps[n], true
}

// ScoredBySteps reports whether marks make the score, so that nobody writes one down by hand.
func (i Intake) ScoredBySteps() bool {
	return slices.ContainsFunc(i.Steps, func(s Step) bool { return s.Weight > 0 })
}

// Marks reports whether a result of the step needs a mark.
func (i Intake) Marks(kind StepKind) bool {
	s, ok := i.step(kind)
	return ok && s.Weight > 0
}

func (i Intake) checkSteps() error {
	seen := map[StepKind]bool{}
	for _, s := range i.Steps {
		switch {
		case !slices.Contains(stepKinds, s.Kind) || seen[s.Kind]:
			return &FieldError{"body.steps", "Pilih setiap tahap satu kali dari daftar"}
		case s.Weight < 0 || s.Weight > maxWeight:
			return &FieldError{"body.steps", "Bobot antara 0 dan 100"}
		case i.Year.Untested && (s.Kind == WrittenTest || s.Weight > 0):
			return ErrStepForbidden
		case s.Weight > 0 && i.Order != ByScore:
			return &FieldError{"body.steps", "Bobot hanya untuk gelombang yang diurutkan menurut nilai"}
		}
		seen[s.Kind] = true
	}
	return nil
}

// Untested reports whether the law or the age keeps tests and marks away from a grade level: a kindergarten, and the first grade of a
// primary school (0059/FR-015).
func Untested(level string, first bool) bool {
	switch level {
	case "tk", "ra":
		return true
	case "sd", "mi":
		return first
	}
	return false
}

// StepOutcome is what became of a step for one child.
type StepOutcome string

const (
	StepDone   StepOutcome = "done"
	StepAbsent StepOutcome = "absent"
	StepWaived StepOutcome = "waived"
)

var verdicts = []string{"fits", "talk", "unfit"}

// Result is what somebody recorded about one child in one step. Staff read it, families do not (BR-005).
type Result struct {
	ID, Application value.ID
	Step            StepKind
	Outcome         StepOutcome
	Mark            *int32 // hundredths, only where the step counts
	Verdict         string // fits, talk or unfit
	Note            string // the reason when the step was waived
	By              Person
}

// Settles reports whether the step needs nothing more. A child who did not come gets another day.
func (r Result) Settles() bool { return r.Outcome != StepAbsent }

// CheckResult tidies a result and refuses what does not fit the wave (0059/FR-018).
func (i Intake) CheckResult(r *Result) error {
	if _, ok := i.step(r.Step); !ok {
		return ErrNotFound
	}
	note, ok := form.CleanText(r.Note, true)
	if !ok || utf8.RuneCountInString(note) > maxNote {
		return &FieldError{"body.note", "Tulis paling banyak 1.000 huruf"}
	}
	r.Note = note
	if r.Outcome != StepDone {
		r.Mark, r.Verdict = nil, ""
		if r.Outcome == StepWaived && note == "" {
			return &FieldError{"body.reason", "Tulis alasannya"}
		}
		return nil
	}
	return r.checkDone(i.Marks(r.Step))
}

func (r Result) checkDone(counts bool) error {
	switch {
	case counts && r.Mark == nil:
		return &FieldError{"body.mark", "Isi nilai tahap ini"}
	case !counts && r.Mark != nil:
		return &FieldError{"body.mark", "Tahap ini tidak memakai nilai"}
	case counts && (*r.Mark < 0 || *r.Mark > MaxScore):
		return &FieldError{"body.mark", "Nilai antara 0 dan 100"}
	case !counts && r.Verdict == "", r.Verdict != "" && !slices.Contains(verdicts, r.Verdict):
		return &FieldError{"body.verdict", "Pilih hasilnya"}
	}
	return nil
}

// Settle works out what the live results mean for the application: which steps are over and, where marks count, the weighted mean
// (0059/FR-019).
func (a *Application) Settle(i Intake, results []Result) error {
	a.Settled = []StepKind{}
	var sum, weights int64
	open, counted := false, false
	for _, s := range i.Steps {
		n := slices.IndexFunc(results, func(r Result) bool { return r.Step == s.Kind && r.Settles() })
		counted = counted || s.Weight > 0
		if n < 0 {
			open = open || s.Weight > 0
			continue
		}
		a.Settled = append(a.Settled, s.Kind)
		if m := results[n].Mark; m != nil {
			sum += int64(*m) * int64(s.Weight)
			weights += int64(s.Weight)
		}
	}
	if !counted {
		return nil
	}
	a.Score = nil
	switch {
	case open:
		return nil
	case weights == 0:
		return &FieldError{"body.reason", "Paling sedikit satu tahap bernilai harus diikuti"}
	}
	score := int32((2*sum + weights) / (2 * weights)) //nolint:gosec // a mean of marks up to MaxScore
	a.Score = &score
	return nil
}

// Sitting is one session of a step: a day, a time and a place for a number of children (0059/FR-016).
type Sitting struct {
	ID, Intake   value.ID
	Step         StepKind
	Day          value.Date
	Starts, Ends string // HH:MM, so they compare as text
	Place        string
	Room, Taken  int32
	FamilyPicks  bool      // families choose this session themselves
	Examiner     *value.ID // the staff member who holds it and records the results
	Version      int32
}

// Check tidies a session and refuses one that cannot be held.
func (s *Sitting) Check(i Intake) error {
	if _, ok := i.step(s.Step); !ok {
		return &FieldError{"body.step", "Gelombang ini tidak memakai tahap itu"}
	}
	place, err := line(s.Place, "body.place", "Isi tempatnya", maxPlace)
	if err != nil {
		return err
	}
	s.Place = place
	switch {
	case i.Status == IntakeDraft:
		return ErrIntakeState
	case s.Day.Before(i.OpensOn):
		return &FieldError{"body.day", "Jadwal tidak boleh sebelum gelombang dibuka"}
	case s.Ends <= s.Starts:
		return &FieldError{"body.endsAt", "Jam selesai harus setelah jam mulai"}
	case s.Room < 1 || s.Room > maxRoom:
		return &FieldError{"body.room", "Isi 1 sampai 1.000 anak"}
	case s.Room < s.Taken:
		return ErrSessionFull
	}
	return nil
}

// Free reports whether a step may still get a session. Results stay until somebody voids them (BR-007).
func (a Application) Free(step StepKind) error {
	switch {
	case a.Status != Registered:
		return ErrState
	case a.IsSettled(step):
		return ErrHasResult
	}
	return nil
}

// Pick checks the choice of a family. The day before the session is the last day to choose or change.
func (a Application) Pick(to Sitting, now time.Time) error {
	if err := a.Free(to.Step); err != nil {
		return err
	}
	today := value.DayOf(now)
	if s := a.Sitting(to.Step); s != nil && (!s.FamilyPicks || !s.Day.After(today)) {
		return ErrState // the office placed the child, or the day has come
	}
	if !to.FamilyPicks || !to.Day.After(today) {
		return ErrState
	}
	return nil
}

// Result is the live result of a step, nil when there is none.
func (a Application) Result(step StepKind) *Result {
	n := slices.IndexFunc(a.Results, func(r Result) bool { return r.Step == step })
	if n < 0 {
		return nil
	}
	return &a.Results[n]
}

// Sitting is the session of a step the child sits in, nil when there is none.
func (a Application) Sitting(step StepKind) *Sitting {
	n := slices.IndexFunc(a.Sittings, func(s Sitting) bool { return s.Step == step })
	if n < 0 {
		return nil
	}
	return &a.Sittings[n]
}

// IsSettled reports whether a step is done or was waived.
func (a Application) IsSettled(step StepKind) bool { return slices.Contains(a.Settled, step) }

// Once names each record once, in the order given.
func Once(ids []value.ID) []value.ID {
	seen := make(map[value.ID]bool, len(ids))
	return slices.DeleteFunc(slices.Clone(ids), func(id value.ID) bool {
		twice := seen[id]
		seen[id] = true
		return twice
	})
}
