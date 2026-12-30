package domain

import (
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// What a rubric can be put on.
const (
	OnAssessment = "assessment"
	OnAssignment = "assignment"
	OnQuestion   = "question"
)

// Bounds of a rubric (BR-001).
const (
	mostCriteria = 10
	fewestLevels = 2
	mostLevels   = 6
	MostPoints   = 100
)

// Level is one step of a criterion.
type Level struct {
	Name        string `json:"name" minLength:"1" maxLength:"40" pattern:"^[^\\x00-\\x1f]*$"`
	Description string `json:"description" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$"`
	Points      int32  `json:"points" minimum:"0" maximum:"100"`
}

func (Level) SchemaDescription() string { return "One level of a criterion and the points it earns." }

// Criterion is one thing a teacher judges.
type Criterion struct {
	Name   string  `json:"name" minLength:"1" maxLength:"80" pattern:"^[^\\x00-\\x1f]*$"`
	Levels []Level `json:"levels" minItems:"2" maxItems:"6"`
}

func (Criterion) SchemaDescription() string { return "One criterion of a rubric with its levels." }

// Rubric is the wording a teacher writes once.
type Rubric struct {
	ID, Author value.ID
	Title      string
	Criteria   []Criterion
	Retired    bool
	Version    int32
}

// Most is the highest total the criteria give.
func Most(criteria []Criterion) int32 {
	var sum int32
	for _, c := range criteria {
		var best int32
		for _, l := range c.Levels {
			best = max(best, l.Points)
		}
		sum += best
	}
	return sum
}

// Sum adds the points of the chosen levels, one per criterion, as a person would by hand. It reports false for a choice
// the criteria do not have.
func Sum(criteria []Criterion, levels []int32) (int32, bool) {
	if len(levels) != len(criteria) {
		return 0, false
	}
	var sum int32
	for i, at := range levels {
		if at < 0 || int(at) >= len(criteria[i].Levels) {
			return 0, false
		}
		sum += criteria[i].Levels[at].Points
	}
	return sum, true
}

// Clean trims the texts and refuses a rubric that cannot score.
func (r Rubric) Clean() (Rubric, error) {
	r.Title = oneLine(r.Title)
	if r.Title == "" || long(r.Title, 80) {
		return r, &FieldError{"body.title", "Isi nama rubrik, paling panjang 80 huruf"}
	}
	if len(r.Criteria) == 0 || len(r.Criteria) > mostCriteria {
		return r, &FieldError{"body.criteria", "Isi 1 sampai 10 kriteria"}
	}
	criteria := make([]Criterion, len(r.Criteria))
	for i, c := range r.Criteria {
		clean, err := c.clean()
		if err != nil {
			return r, err
		}
		if slices.ContainsFunc(criteria[:i], func(o Criterion) bool { return strings.EqualFold(o.Name, clean.Name) }) {
			return r, &FieldError{"body.criteria", "Nama kriteria tidak boleh sama"}
		}
		criteria[i] = clean
	}
	r.Criteria = criteria
	if most := Most(criteria); most < 1 || most > MostPoints {
		return r, &FieldError{"body.criteria", "Skor tertinggi rubrik antara 1 dan 100"}
	}
	return r, nil
}

func oneLine(s string) string { return strings.Join(strings.Fields(s), " ") }

func long(s string, most int) bool { return utf8.RuneCountInString(s) > most }

func (c Criterion) clean() (Criterion, error) {
	c.Name, c.Levels = oneLine(c.Name), slices.Clone(c.Levels)
	if c.Name == "" || long(c.Name, 80) {
		return c, &FieldError{"body.criteria", "Isi nama setiap kriteria, paling panjang 80 huruf"}
	}
	if len(c.Levels) < fewestLevels || len(c.Levels) > mostLevels {
		return c, &FieldError{"body.criteria", "Setiap kriteria punya 2 sampai 6 tingkat"}
	}
	for n, l := range c.Levels {
		l.Name, l.Description = oneLine(l.Name), oneLine(l.Description)
		if l.Name == "" || long(l.Name, 40) || long(l.Description, 200) {
			return c, &FieldError{"body.criteria", "Isi nama setiap tingkat, paling panjang 40 huruf"}
		}
		if l.Points < 0 || l.Points > MostPoints {
			return c, &FieldError{"body.criteria", "Skor tiap tingkat antara 0 dan 100"}
		}
		if slices.ContainsFunc(c.Levels[:n], func(o Level) bool { return strings.EqualFold(o.Name, l.Name) }) {
			return c, &FieldError{"body.criteria", "Nama tingkat dalam satu kriteria tidak boleh sama"}
		}
		c.Levels[n] = l
	}
	return c, nil
}

// Work names what a rubric is put on. Part is the question of a sitting and zero otherwise.
type Work struct {
	Kind     string
	ID, Part value.ID
}

// RubricUse is the copy of a rubric on one work, with the levels chosen per pupil.
type RubricUse struct {
	Work
	Criteria []Criterion
	Levels   map[value.ID][]int32
}

// Judge gives the score of one pupil and the levels to keep. chosen are levels picked now, typed is a score given as a
// number. With a rubric the two never differ; without one (a nil use) only a typed score exists. No levels and no score
// clears.
func (u *RubricUse) Judge(student value.ID, chosen []int32, typed *int32) (score *int32, keep []int32, err error) {
	differs := &FieldError{"body.levels", "Pekerjaan ini dinilai dengan rubrik. Pilih tingkat untuk setiap kriteria"}
	switch {
	case u == nil:
		if chosen != nil {
			return nil, nil, &FieldError{"body.levels", "Pekerjaan ini tidak memakai rubrik"}
		}
		return typed, nil, nil
	case chosen != nil:
		sum, ok := Sum(u.Criteria, chosen)
		if !ok {
			return nil, nil, &FieldError{"body.levels", "Pilih satu tingkat yang ada untuk setiap kriteria"}
		}
		if typed != nil && *typed != sum {
			return nil, nil, differs
		}
		return &sum, chosen, nil
	case typed == nil:
		return nil, nil, nil
	}
	// The same score sent again, for instance beside a remedial score, keeps its levels.
	had := u.Levels[student]
	if sum, ok := Sum(u.Criteria, had); ok && sum == *typed {
		return typed, had, nil
	}
	return nil, nil, differs
}

// Judged is one criterion as a family reads it.
type Judged struct {
	Criterion   string `json:"criterion" maxLength:"80" pattern:"^[^\\x00-\\x1f]*$"`
	Level       string `json:"level" maxLength:"40" pattern:"^[^\\x00-\\x1f]*$"`
	Description string `json:"description" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$"`
	Points      int32  `json:"points" minimum:"0" maximum:"100"`
	Most        int32  `json:"most" minimum:"0" maximum:"100" doc:"The highest points of this criterion."`
}

// judged writes out what the levels mean.
func judged(criteria []Criterion, levels []int32) []Judged {
	if _, ok := Sum(criteria, levels); !ok {
		return nil
	}
	out := make([]Judged, len(criteria))
	for i, c := range criteria {
		l := c.Levels[levels[i]]
		out[i] = Judged{Criterion: c.Name, Level: l.Name, Description: l.Description, Points: l.Points, Most: Most(criteria[i : i+1])}
	}
	return out
}

// Heading is what a published result says about the work. SchoolYear and Semester are set for a grade book column.
type Heading struct {
	Title      string `json:"title" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$"`
	Subject    string `json:"subject" maxLength:"100" pattern:"^[^\\x00-\\x1f]*$"`
	SchoolYear string `json:"schoolYear" maxLength:"50" pattern:"^[^\\x00-\\x1f]*$"`
	Semester   int32  `json:"semester" minimum:"0" maximum:"2"`
}

// PublishedLevels is the levels of one work as a family reads them, frozen when the score was published.
type PublishedLevels struct {
	Heading
	Label    string   `json:"label" maxLength:"40" pattern:"^[^\\x00-\\x1f]*$" doc:"Which question of an exam, empty otherwise."`
	Criteria []Judged `json:"criteria" maxItems:"10"`
}

// ChildResult is what was published about one work of a child.
type ChildResult struct {
	Work   value.ID
	Result PublishedLevels
}

// Publication says what families read about one work.
type Publication struct {
	Heading
	Labels map[value.ID]string // the question each part is now, for the work of a sitting
	Pupils []value.ID          // nil publishes everybody's
}

// Publish is the result of one pupil under this use, or false when they have no levels.
func (u RubricUse) Publish(student value.ID, p Publication) (PublishedLevels, bool) {
	rows := judged(u.Criteria, u.Levels[student])
	return PublishedLevels{Heading: p.Heading, Label: p.Labels[u.Part], Criteria: rows}, rows != nil
}
