package domain

import (
	"cmp"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

var (
	ErrRolloverExists       = errors.New("roster: the source year already has a plan")
	ErrRolloverYear         = errors.New("roster: the next year does not follow the active year")
	ErrRolloverLocked       = errors.New("roster: the plan is locked")
	ErrRolloverDecision     = errors.New("roster: the decision does not fit every pupil")
	ErrRolloverBlocked      = errors.New("roster: the plan has open checks")
	ErrRolloverNotSubmitted = errors.New("roster: the plan is not submitted")
	ErrRolloverStale        = errors.New("roster: the plan changed after it was submitted")
	ErrRolloverEarly        = errors.New("roster: the next year cannot open yet")
	ErrRolloverSamePerson   = errors.New("roster: the plan needs a second person")
	ErrNotContinuable       = errors.New("roster: the semester cannot be continued")
)

// RolloverReview is how long a plan stays open for review after its first submission (BR-004).
const RolloverReview = 48 * time.Hour

// Outcome is what the school decided for one pupil.
type Outcome string

// Outcomes of a school year (BR-002).
const (
	Promote  Outcome = "promote"
	Repeat   Outcome = "repeat"
	Graduate Outcome = "graduate"
)

// RolloverPlan is one unit's move from its active year to the next.
type RolloverPlan struct {
	ID, Source, Target  value.ID
	Status              string // draft | submitted | locked
	Editor, Submitter   string // sign-in subjects
	Digest              []byte
	Approval            string
	Submitted, LockedAt *time.Time // Submitted is the first submission
	CreatedAt           time.Time
	Version             int32
}

// RolloverPupil is an active pupil and the class they finish the source year in, if any.
type RolloverPupil struct {
	Student   value.ID
	Class     *value.ID
	Name, NIS string
	Since     value.Date // the day they became active here
}

// RolloverDecision is made for the class the pupil was in; it lapses when that class changes.
type RolloverDecision struct {
	Student     value.ID
	Source      *value.ID
	Outcome     Outcome
	Target      *value.ID
	Reason      string
	Reference   string
	GraduatesOn *value.Date
}

// RolloverCheck is one thing that blocks a plan or that the principal must acknowledge.
type RolloverCheck struct {
	Code, Severity string
	Count          int32
	Total          *value.Rupiah
}

// Severities of a check.
const (
	Blocker = "blocker"
	Warning = "warning"
)

// Rollover is a plan with everything it is judged on.
type Rollover struct {
	RolloverPlan
	SourceYear, TargetYear SchoolYear
	Grades                 []GradeLevel // not archived, by position
	Classes                []ClassGroup // of both years, not archived
	Pupils                 []RolloverPupil
	Decisions              map[value.ID]RolloverDecision
}

// NextSchoolYear is the year after y. Semesters move by whole weeks so they keep their weekdays.
func NextSchoolYear(y SchoolYear) (SchoolYear, error) {
	start := y.Period.End.AddDays(1)
	first := start.MidnightUTC()
	end := value.DateFromUTC(first.AddDate(1, 0, 0)).AddDays(-1)
	semesters := make([]SemesterInput, 2)
	for i, s := range y.Semesters {
		p := Period{Start: s.Period.Start.AddDays(364), End: s.Period.End.AddDays(364)}
		if p.Start.Before(start) {
			p.Start = start
		}
		if p.End.After(end) {
			p.End = end
		}
		semesters[i] = SemesterInput{Number: s.Number, Period: p}
	}
	return NewSchoolYear(fmt.Sprintf("%d/%d", first.Year(), first.Year()+1), Period{Start: start, End: end}, semesters)
}

// CopyClass opens the same class in the next year. It has no teacher when nobody leads it at the end of the year.
func CopyClass(g ClassGroup, from, to SchoolYear) ClassGroup {
	last, _ := g.Homeroom(from.Period.End)
	return ClassGroup{
		ID: value.NewID(), SchoolYearID: to.ID, GradeLevelID: g.GradeLevelID, Name: g.Name, Capacity: g.Capacity, Version: 1,
		History: []HomeroomAssignment{{ID: value.NewID(), StaffID: last.StaffID, EffectiveFrom: to.Period.Start}},
	}
}

func (r Rollover) class(id *value.ID) (ClassGroup, bool) {
	if id == nil {
		return ClassGroup{}, false
	}
	i := slices.IndexFunc(r.Classes, func(g ClassGroup) bool { return g.ID == *id })
	if i < 0 {
		return ClassGroup{}, false
	}
	return r.Classes[i], true
}

func (r Rollover) grade(id value.ID) int {
	return slices.IndexFunc(r.Grades, func(g GradeLevel) bool { return g.ID == id })
}

func (r Rollover) of(year value.ID) []ClassGroup {
	var out []ClassGroup
	for _, g := range r.Classes {
		if g.SchoolYearID == year {
			out = append(out, g)
		}
	}
	return out
}

// SourceClasses are the classes pupils leave, by grade and name.
func (r Rollover) SourceClasses() []ClassGroup {
	out := r.of(r.Source)
	slices.SortFunc(out, func(a, b ClassGroup) int {
		return cmp.Or(cmp.Compare(r.grade(a.GradeLevelID), r.grade(b.GradeLevelID)), strings.Compare(a.Name, b.Name))
	})
	return out
}

// section is what tells classes of one grade apart: "A" in "4A" and "Kelas 4A".
func (r Rollover) section(g ClassGroup) string {
	name := strings.ToLower(g.Name)
	if i := r.grade(g.GradeLevelID); i >= 0 {
		label := strings.TrimPrefix(strings.ToLower(r.Grades[i].Name), "kelas ")
		name = strings.TrimPrefix(strings.TrimPrefix(name, "kelas "), label)
	}
	return strings.Trim(name, " -.")
}

// Propose moves every pupil with a class to the next grade, in the class of the same section or the only one (FR-002).
// Pupils in the last grade are left for the school to decide.
func (r Rollover) Propose() []RolloverDecision {
	targets := map[value.ID]*value.ID{}
	for _, from := range r.of(r.Source) {
		next := r.grade(from.GradeLevelID) + 1
		if next == 0 || next == len(r.Grades) || r.MayGraduate(from.GradeLevelID) {
			continue
		}
		var in []ClassGroup
		for _, g := range r.of(r.Target) {
			if g.GradeLevelID == r.Grades[next].ID {
				in = append(in, g)
			}
		}
		if len(in) == 1 {
			targets[from.ID] = &in[0].ID
			continue
		}
		for _, g := range in {
			if r.section(g) == r.section(from) {
				targets[from.ID] = &g.ID
			}
		}
	}
	var out []RolloverDecision
	for _, p := range r.Pupils {
		if p.Class != nil && targets[*p.Class] != nil {
			out = append(out, RolloverDecision{Student: p.Student, Source: p.Class, Outcome: Promote, Target: targets[*p.Class]})
		}
	}
	return out
}

// MayGraduate allows the last grade, and XII in a school that also has XIII (BR-002).
func (r Rollover) MayGraduate(grade value.ID) bool {
	i := r.grade(grade)
	return i >= 0 && (i == len(r.Grades)-1 || r.Grades[i].Code == "xii" && r.Grades[i+1].Code == "xiii")
}

// Decision is the pupil's decision if it still fits their class and the day they became active.
func (r Rollover) Decision(p RolloverPupil) (RolloverDecision, bool) {
	d, ok := r.Decisions[p.Student]
	return d, ok && same(d.Source, p.Class) && !p.joinedAfter(d)
}

// joinedAfter reports a graduation dated before the pupil became active here.
func (p RolloverPupil) joinedAfter(d RolloverDecision) bool {
	return d.GraduatesOn != nil && d.GraduatesOn.Before(p.Since)
}

func same(a, b *value.ID) bool { return a == b || a != nil && b != nil && *a == *b }

// Decide applies one decision to the pupils, or to every pupil of a class. It fits all of them or none (FR-003).
func (r Rollover) Decide(students []value.ID, class *value.ID, d RolloverDecision, today value.Date) ([]RolloverDecision, error) {
	if r.Status == "locked" {
		return nil, ErrRolloverLocked
	}
	var out []RolloverDecision
	for _, p := range r.Pupils {
		if class != nil && same(class, p.Class) || slices.Contains(students, p.Student) {
			d.Student, d.Source = p.Student, p.Class
			if !r.fits(d, today) {
				return nil, ErrRolloverDecision
			}
			if p.joinedAfter(d) {
				return nil, &FieldError{Location: "body.graduatesOn", Message: "Tanggal lulus lebih awal dari tanggal murid dicatat"}
			}
			out = append(out, d)
		}
	}
	if len(out) == 0 || class == nil && len(out) != len(students) {
		return nil, ErrRolloverDecision
	}
	return out, nil
}

func (r Rollover) fits(d RolloverDecision, today value.Date) bool {
	source, placed := r.class(d.Source)
	if d.Outcome == Graduate {
		return placed && r.MayGraduate(source.GradeLevelID) && r.graduates(d, today)
	}
	target, ok := r.class(d.Target)
	if !ok || target.SchoolYearID != r.Target || d.GraduatesOn != nil {
		return false
	}
	from, to := r.grade(source.GradeLevelID), r.grade(target.GradeLevelID)
	if d.Outcome == Repeat {
		return placed && to == from && d.Reason != "" && d.Reference != ""
	}
	// A pupil without a class this year is placed wherever the school decides.
	return d.Outcome == Promote && (!placed || to == from+1) && d.Reason == "" && d.Reference == ""
}

func (r Rollover) graduates(d RolloverDecision, today value.Date) bool {
	return d.Target == nil && d.Reason == "" && d.Reference != "" &&
		d.GraduatesOn != nil && r.SourceYear.Period.Contains(*d.GraduatesOn) && !d.GraduatesOn.After(today)
}

// Checks lists what the plan itself still needs. unavailable are the teachers who do not work here on the first day.
func (r Rollover) Checks(unavailable map[value.ID]bool) []RolloverCheck {
	var undecided, invalid, teachers, full int32
	filled := map[value.ID]int32{}
	for _, p := range r.Pupils {
		d, ok := r.Decision(p)
		if !ok {
			undecided++
			continue
		}
		if d.Outcome == Graduate {
			continue
		}
		// Today does not matter here: only graduations look at it.
		if !r.fits(d, r.SourceYear.Period.End) {
			invalid++
			continue
		}
		filled[*d.Target]++
	}
	for _, g := range r.of(r.Target) {
		if filled[g.ID] == 0 {
			continue
		}
		if h, ok := g.Homeroom(r.TargetYear.Period.Start); !ok || unavailable[*h.StaffID] {
			teachers++
		}
		if g.Capacity != nil && filled[g.ID] > *g.Capacity {
			full++
		}
	}
	var out []RolloverCheck
	for _, c := range []RolloverCheck{
		{Code: "undecided", Severity: Blocker, Count: undecided}, {Code: "class_invalid", Severity: Blocker, Count: invalid},
		{Code: "teacher_invalid", Severity: Blocker, Count: teachers}, {Code: "over_capacity", Severity: Warning, Count: full},
	} {
		if c.Count > 0 {
			out = append(out, c)
		}
	}
	return out
}

// Teachers lead the classes that receive pupils on the first day.
func (r Rollover) Teachers() []value.ID {
	var out []value.ID
	for _, g := range r.of(r.Target) {
		if h, ok := g.Homeroom(r.TargetYear.Period.Start); ok && !slices.Contains(out, *h.StaffID) {
			out = append(out, *h.StaffID)
		}
	}
	return out
}

// Leaving splits the decided pupils into graduates and those who stay.
func (r Rollover) Leaving() (graduates, staying []RolloverDecision) {
	for _, p := range r.Pupils {
		d, ok := r.Decision(p)
		switch {
		case !ok:
		case d.Outcome == Graduate:
			graduates = append(graduates, d)
		default:
			staying = append(staying, d)
		}
	}
	return graduates, staying
}

// Fingerprint covers every decision, class, teacher and date the principal agrees to. It holds IDs, never pupil names.
func (r Rollover) Fingerprint() ([]byte, error) {
	type class struct {
		ID, Grade value.ID
		Name      string
		Capacity  *int32
		Teacher   *value.ID
	}
	in := struct {
		Period    Period
		Semesters [2]Period
		Classes   []class
		Pupils    []RolloverDecision
	}{Period: r.TargetYear.Period, Semesters: [2]Period{r.TargetYear.Semesters[0].Period, r.TargetYear.Semesters[1].Period}}
	for _, g := range r.of(r.Target) {
		h, _ := g.Homeroom(r.TargetYear.Period.Start)
		in.Classes = append(in.Classes, class{g.ID, g.GradeLevelID, g.Name, g.Capacity, h.StaffID})
	}
	slices.SortFunc(in.Classes, func(a, b class) int { return strings.Compare(a.ID.String(), b.ID.String()) })
	for _, p := range r.Pupils {
		d, ok := r.Decision(p)
		if !ok {
			d = RolloverDecision{Student: p.Student, Source: p.Class}
		}
		in.Pupils = append(in.Pupils, d)
	}
	slices.SortFunc(in.Pupils, func(a, b RolloverDecision) int { return strings.Compare(a.Student.String(), b.Student.String()) })
	raw, err := json.Marshal(in)
	if err != nil {
		return nil, fmt.Errorf("encode rollover: %w", err)
	}
	sum := sha256.Sum256(raw)
	return sum[:], nil
}

// OpensAt is the first moment the principal may open the year (BR-004).
func (r Rollover) OpensAt() time.Time {
	opens := r.TargetYear.Period.Start.MidnightUTC().Add(-7 * time.Hour) // midnight in Jakarta
	if r.Submitted != nil && r.Submitted.Add(RolloverReview).After(opens) {
		opens = r.Submitted.Add(RolloverReview)
	}
	return opens
}

// Blocked reports whether a check still stands in the way.
func Blocked(checks []RolloverCheck, acknowledged bool) bool {
	return slices.ContainsFunc(checks, func(c RolloverCheck) bool { return c.Severity == Blocker || !acknowledged })
}

// Continuable reports whether pupils may be carried into the year's second semester: from a month before it starts until it ends.
func (y SchoolYear) Continuable(semester value.ID, today Day) error {
	if y.Status == Closed {
		return ErrSchoolYearClosed
	}
	s := y.Semesters[1]
	if y.Status != Active || s.ID != semester || today.Before(s.Period.Start.AddDays(-31)) || today.After(s.Period.End) {
		return ErrNotContinuable
	}
	return nil
}
