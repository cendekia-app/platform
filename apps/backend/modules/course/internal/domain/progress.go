package domain

import "github.com/cendekia-app/platform/apps/backend/kernel/value"

// Marks says who came: by session, then by learner.
type Marks map[value.ID]map[value.ID]string

// Unmarked tells whether a session that began still lacks somebody who was in the group that day.
func (s Session) Unmarked(learners []Learner, marks Marks) bool {
	for _, l := range learners {
		if l.In(s.Day) && marks[s.ID][l.ID] == "" {
			return true
		}
	}
	return false
}

// Attendance names who came to a session. It must name exactly the learners of that day (FR-009).
func (s Session) Attendance(learners []Learner, marks map[value.ID]string) error {
	if s.Cancelled {
		return ErrCancelled
	}
	in := 0
	for _, l := range learners {
		if !l.In(s.Day) {
			continue
		}
		if in++; marks[l.ID] == "" {
			return ErrOthers
		}
	}
	if in == 0 || in != len(marks) {
		return ErrOthers
	}
	return nil
}

// Progress is how far a learner is.
type Progress struct {
	Held, Attended int32
	// HourTenths counts tenths of a lesson hour face to face, rounded down, and is 0 outside Paket A, B and C.
	HourTenths int32
}

// yearOfHours is what one credit (SKK) stands for: an hour a week in a school year of 36 weeks. The rule gives a class
// about as many credits as weekly hours, and learning centres plan 36 hours for each (spec 0065).
const yearOfHours = 36

// CreditTenths counts tenths of a credit, rounded down.
func (r Progress) CreditTenths() int32 { return r.HourTenths / yearOfHours }

// perHour is how many hours of each way of learning are worth one face to face (Permendikdasmen 13/2025, annex II).
var perHour = map[string]int64{FaceToFace: 1, Tutorial: 2, Independent: 3}

// Follow counts the sessions held while the learner was in the group (FR-011, BR-001).
func (p Programme) Follow(l Learner, sessions []Session, marks Marks) Progress {
	var out Progress
	var sixths int64 // minutes of face to face lessons, times 6
	for _, s := range sessions {
		if !s.held() || !l.In(s.Day) {
			continue
		}
		out.Held++
		if marks[s.ID][l.ID] == Present {
			out.Attended++
			sixths += int64(s.Minutes) * 6 / perHour[s.Mode]
		}
	}
	if hour := int64(lessonMinutes[p.Kind]); hour > 0 {
		out.HourTenths = int32(min(sixths*10/(6*hour), 1<<30)) //nolint:gosec // bounded
	}
	return out
}

// Attended tells whether the learner came often enough.
func (p Programme) Attended(r Progress) bool {
	return p.Share == 0 || r.Held > 0 && int64(r.Attended)*100 >= int64(p.Share)*int64(r.Held)
}

// Passed tells whether every material has a passing score.
func (p Programme) Passed(scores map[value.ID]int32) bool {
	for _, m := range p.Materials {
		if score, ok := scores[m.ID]; !ok || score < p.Pass {
			return false
		}
	}
	return true
}

const (
	Competency = "competency"
	Completion = "completion"
)

// CertificateKind tells what a school may call its certificate on that day (BR-002).
func (p Programme) CertificateKind(a Accreditation, on value.Date) string {
	if p.Kind == Skill && a.holds(on) {
		return Competency
	}
	return Completion
}

type (
	// MaterialScore is a line of a certificate.
	MaterialScore struct {
		Name  string `json:"name"`
		Score int32  `json:"score"`
	}
	// Content is what a certificate says. It does not change after the day of issue (BR-005).
	Content struct {
		School          string          `json:"school"`
		SchoolNumber    string          `json:"schoolNumber"`
		Address         string          `json:"address"`
		SignedAt        string          `json:"signedAt"`
		Principal       string          `json:"principal"`
		PrincipalNumber string          `json:"principalNumber"`
		Accreditation   string          `json:"accreditation"`
		Learner         string          `json:"learner"`
		BirthPlace      string          `json:"birthPlace"`
		BornOn          *value.Date     `json:"bornOn"`
		Programme       string          `json:"programme"`
		ProgrammeKind   string          `json:"programmeKind"`
		Joined          value.Date      `json:"joined"`
		Held            int32           `json:"held"`
		Attended        int32           `json:"attended"`
		Materials       []MaterialScore `json:"materials"`
	}
	Certificate struct {
		ID, Learner  value.ID
		Number, Kind string
		On           value.Date
		Content      Content
		Cancelled    bool
		Reason       string
	}
)

// Certify writes what a certificate says about the learner, or tells why there is none (FR-012).
func (p Programme) Certify(l Learner, r Progress, scores map[value.ID]int32) (Content, error) {
	if p.Equivalency() {
		return Content{}, ErrNoCertificate
	}
	if !p.Attended(r) || !p.Passed(scores) {
		return Content{}, ErrNotReady
	}
	out := Content{Programme: p.Name, ProgrammeKind: p.Kind, Joined: l.Joined, Held: r.Held, Attended: r.Attended, Materials: make([]MaterialScore, len(p.Materials))}
	for i, m := range p.Materials {
		out.Materials[i] = MaterialScore{Name: m.Name, Score: scores[m.ID]}
	}
	return out, nil
}
