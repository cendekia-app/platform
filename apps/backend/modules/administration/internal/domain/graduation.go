package domain

import (
	"slices"
	"strings"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// MaxMark is 100 in hundredths, the unit of every mark here.
const MaxMark = 10000

// Mean rounds half up to a whole hundredth. It is nil without marks.
func Mean(hundredths []int32) *int32 {
	if len(hundredths) == 0 {
		return nil
	}
	// A pupil has a few hundred marks of at most MaxMark, far below the limit of the sum.
	var sum, n int32
	for _, m := range hundredths {
		sum += m
		n++
	}
	return new((2*sum + n) / (2 * n))
}

// What a graduate still lacks.
const (
	MissingDecision = "decision"
	MissingMark     = "mark"
	MissingNISN     = "nisn"
	MissingBirth    = "birth"
)

// Graduate is one pupil of a graduation. Marks follow the subjects of the graduation, nil where there is none yet.
type Graduate struct {
	Pupil
	Graduated                               *bool // nil until decided
	Marks                                   []*int32
	LetterNumber, TranscriptNumber, Diploma string
}

// Passed tells whether the pupil gets documents.
func (g Graduate) Passed() bool { return g.Graduated != nil && *g.Graduated }

// Average is the mean of the marks as the documents print them, nil while one is missing.
func (g Graduate) Average() *int32 {
	marks := make([]int32, len(g.Marks))
	for i, m := range g.Marks {
		if m == nil {
			return nil
		}
		marks[i] = *m
	}
	return Mean(marks)
}

// Missing lists what stops the documents of this pupil.
func (g Graduate) Missing() []string {
	if g.Graduated == nil {
		return []string{MissingDecision}
	}
	if !*g.Graduated {
		return nil
	}
	var out []string
	if g.Average() == nil {
		out = append(out, MissingMark)
	}
	if g.NISN == "" {
		out = append(out, MissingNISN)
	}
	if g.BirthPlace == "" || g.BornOn.IsZero() {
		out = append(out, MissingBirth)
	}
	return out
}

// Graduation is the decision of one school year with everybody it is about.
type Graduation struct {
	ID, SchoolYear value.ID
	YearName       string
	DecidedOn      value.Date
	Classes        []value.ID
	Subjects       []string
	State          State
	Reason, Number string // Number of the decision
	Revision       int32  // how often it was issued
	IssuedOn       *value.Date
	Head           *Head
	Pupils         []Graduate
	Version        int32
}

// Clean trims the subjects and checks the marks against them.
func (g *Graduation) Clean() error {
	for i, name := range g.Subjects {
		g.Subjects[i] = strings.TrimSpace(name)
		if g.Subjects[i] == "" {
			return &FieldError{"body.subjects", "Isi nama setiap mata pelajaran"}
		}
		if slices.ContainsFunc(g.Subjects[:i], func(other string) bool { return strings.EqualFold(other, g.Subjects[i]) }) {
			return &FieldError{"body.subjects", "Ada mata pelajaran yang sama"}
		}
	}
	for _, p := range g.Pupils {
		if len(p.Marks) != len(g.Subjects) {
			return &FieldError{"body.pupils", "Jumlah nilai harus sama dengan jumlah mata pelajaran"}
		}
	}
	return nil
}

// Complete tells whether every document can be made.
func (g *Graduation) Complete() bool {
	return len(g.Subjects) > 0 && slices.ContainsFunc(g.Pupils, Graduate.Passed) &&
		!slices.ContainsFunc(g.Pupils, func(p Graduate) bool { return len(p.Missing()) > 0 })
}

// Edit replaces what a draft holds. A pupil without an entry starts again, and everybody keeps the numbers they have. A numbered
// decision stays in its school year.
func (g *Graduation) Edit(to Graduation) error {
	if g.State != Draft {
		return ErrState
	}
	if g.Number != "" && to.SchoolYear != g.SchoolYear {
		return &FieldError{"body.decidedOn", "Tanggal harus di tahun ajaran yang sama"}
	}
	g.SchoolYear, g.YearName, g.DecidedOn, g.Classes, g.Subjects = to.SchoolYear, to.YearName, to.DecidedOn, to.Classes, to.Subjects
	at := make(map[value.ID]int, len(g.Pupils))
	for i := range g.Pupils {
		at[g.Pupils[i].ID] = i
		g.Pupils[i].Graduated, g.Pupils[i].Marks = nil, make([]*int32, len(g.Subjects))
	}
	for _, p := range to.Pupils {
		if i, ok := at[p.ID]; ok {
			g.Pupils[i].Graduated, g.Pupils[i].Marks = p.Graduated, p.Marks
			continue
		}
		g.Pupils = append(g.Pupils, p)
	}
	g.Version++
	return nil
}

// Enrol makes the pupils of the chosen classes the pupils of the graduation. One who left the classes stays only when a document
// already carries a number; one who is new still needs a decision.
func (g *Graduation) Enrol(roster []Pupil) {
	entered := make(map[value.ID]Graduate, len(g.Pupils))
	for _, p := range g.Pupils {
		entered[p.ID] = p
	}
	out := make([]Graduate, 0, len(roster))
	for _, p := range roster {
		line, ok := entered[p.ID]
		if !ok {
			line.Marks = make([]*int32, len(g.Subjects))
		}
		line.Pupil = p
		out = append(out, line)
		delete(entered, p.ID)
	}
	for _, p := range g.Pupils {
		if _, left := entered[p.ID]; left && p.LetterNumber != "" {
			out = append(out, p)
		}
	}
	g.Pupils = out
}

func (g *Graduation) Submit() error {
	switch {
	case g.State != Draft:
		return ErrState
	case !g.Complete():
		return ErrIncomplete
	}
	g.State, g.Reason = Submitted, ""
	g.Version++
	return nil
}

// Return sends a submitted or an issued graduation back to the office.
func (g *Graduation) Return(reason string) error {
	if g.State == Draft {
		return ErrState
	}
	g.State, g.Reason = Draft, reason
	g.Version++
	return nil
}

// Issue fixes the graduation. Its documents carry the day of the decision; transcripts are dated on the day they are issued, and
// never before the decision. The caller adds the numbers.
func (g *Graduation) Issue(head Head, today value.Date) error {
	switch {
	case !g.State.open():
		return ErrState
	case head.Principal == "":
		return ErrNoPrincipal
	case !g.Complete():
		return ErrIncomplete
	}
	if today.Before(g.DecidedOn) {
		today = g.DecidedOn
	}
	g.State, g.Reason, g.Head, g.IssuedOn = Issued, "", &head, &today
	g.Revision++
	g.Version++
	return nil
}

// SetDiplomas records the national diploma numbers of graduates. Pupils left out keep theirs.
func (g *Graduation) SetDiplomas(numbers map[value.ID]string) error {
	if g.State != Issued {
		return ErrState
	}
	left := len(numbers)
	for i, p := range g.Pupils {
		if number, ok := numbers[p.ID]; ok && p.Passed() {
			g.Pupils[i].Diploma = strings.TrimSpace(number)
			left--
		}
	}
	if left > 0 {
		return ErrNotFound
	}
	g.Version++
	return nil
}
