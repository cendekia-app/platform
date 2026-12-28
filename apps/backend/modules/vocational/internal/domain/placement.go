package domain

import (
	"fmt"
	"strings"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

const (
	Onsite = "onsite"
	Online = "online"
	Both   = "both"

	// JournalDays is how far back a pupil may still write.
	JournalDays = 7
	// MaxDays keeps a mistyped year from placing a pupil for a decade.
	MaxDays = 400
)

// Placement is one pupil at one partner, both days included.
type Placement struct {
	ID, Partner, Student, Supervisor value.ID
	Mentor                           string
	Starts, Ends                     value.Date
	Mode                             string
	Consent                          bool // the partner agreed in writing to online work
	Cancelled, Assessed              bool
	Reason                           string
	Version                          int32
}

// Clean checks what the office typed.
func (p Placement) Clean() (Placement, error) {
	p.Mentor = oneLine(p.Mentor)
	switch {
	case p.Mentor == "":
		return p, &FieldError{"body.mentor", "Isi nama pembimbing dari mitra"}
	case p.Ends.Before(p.Starts):
		return p, &FieldError{"body.ends", "Hari terakhir harus setelah hari pertama"}
	case p.Ends.After(p.Starts.AddDays(MaxDays)):
		return p, &FieldError{"body.ends", "Masa PKL terlalu panjang. Periksa tahunnya"}
	case p.Mode != Onsite && !p.Consent:
		return p, &FieldError{"body.consent", "PKL daring memerlukan persetujuan tertulis dari mitra"}
	}
	if p.Mode == Onsite {
		p.Consent = false
	}
	return p, nil
}

// Clashes tells whether a pupil would be at two partners on one day (BR-001).
func (p Placement) Clashes(others []Placement) bool {
	for _, o := range others {
		if o.ID != p.ID && o.Student == p.Student && !o.Cancelled && !o.Ends.Before(p.Starts) && !p.Ends.Before(o.Starts) {
			return true
		}
	}
	return false
}

func (p Placement) covers(on value.Date) bool { return !on.Before(p.Starts) && !on.After(p.Ends) }

// Open refuses a change to a placement that was cancelled or assessed.
func (p Placement) Open() error {
	if p.Cancelled || p.Assessed {
		return ErrPlacementClosed
	}
	return nil
}

// Entry is one day in the pupil's journal. Read locks it.
type Entry struct {
	Day          value.Date
	Status, Text string
	Version      int32
	Read         bool
}

// Write decides whether the pupil may store e over before, which has version 0 when the day is empty (FR-006, FR-007).
func (p Placement) Write(before, e Entry, today value.Date) (Entry, error) {
	if before.Read || !p.writable(e.Day, today) {
		return e, ErrJournalClosed
	}
	if e.Version != before.Version {
		return e, &VersionError{Current: before.Version}
	}
	if e.Text = strings.TrimSpace(e.Text); e.Text == "" {
		if e.Status == "present" {
			return e, &FieldError{"body.text", "Tulis kegiatan hari itu"}
		}
		return e, &FieldError{"body.text", "Tulis alasannya"}
	}
	e.Version++
	return e, nil
}

func (p Placement) writable(day, today value.Date) bool {
	return p.Open() == nil && p.covers(day) && !day.After(today) && !day.Before(today.AddDays(-JournalDays))
}

// Writable lists the days the pupil can still write or change, newest first.
func (p Placement) Writable(journal []Entry, today value.Date) []value.Date {
	read := make(map[value.Date]bool, len(journal))
	for _, e := range journal {
		read[e.Day] = e.Read
	}
	out := []value.Date{}
	for back := range JournalDays + 1 {
		if day := today.AddDays(-back); p.writable(day, today) && !read[day] {
			out = append(out, day)
		}
	}
	return out
}

// Visit is how the school followed the pupil on a day.
type Visit struct {
	Day       value.Date
	Way, Note string
}

// Monitor checks a visit (FR-008).
func (p Placement) Monitor(v Visit, today value.Date) (Visit, error) {
	if err := p.Open(); err != nil {
		return v, err
	}
	if !p.covers(v.Day) || v.Day.After(today) {
		return v, &FieldError{"path.day", "Pilih hari selama masa PKL, paling lambat hari ini"}
	}
	if v.Note = strings.TrimSpace(v.Note); v.Note == "" {
		return v, &FieldError{"body.note", "Tulis hasil pemantauan"}
	}
	return v, nil
}

// Goal is one learning goal of the internship, with what the workplace made of it.
type Goal struct {
	Text        string `json:"text"`
	Score       int32  `json:"score"`
	Description string `json:"description"`
}

// StandardGoals are those of the ministry's mark sheet for the subject PKL (guide of 2024, appendix 5). A school
// writes its own when the work at a partner asks for it.
var StandardGoals = []string{
	"Menerapkan soft skills yang dibutuhkan dalam dunia kerja",
	"Menerapkan norma, POS, dan K3LH yang ada pada dunia kerja",
	"Menerapkan kompetensi teknis yang sudah dipelajari di sekolah atau baru dipelajari di dunia kerja",
	"Memahami alur bisnis dunia kerja tempat PKL",
}

// Assessment is what the partner's mentor thinks of the pupil. Absent counts the days without a word; the journal
// knows the days a pupil was sick or excused.
type Assessment struct {
	Goals             []Goal
	Absent            int32
	Mentor            string
	On                value.Date
	Note, Certificate string
	Version           int32
}

// Assess checks an assessment against the last day (FR-009).
func (p Placement) Assess(a Assessment, today value.Date) (Assessment, error) {
	if p.Cancelled {
		return a, ErrPlacementClosed
	}
	if today.Before(p.Ends) {
		return a, ErrRunning
	}
	a.Mentor, a.Certificate, a.Note = oneLine(a.Mentor), oneLine(a.Certificate), strings.TrimSpace(a.Note)
	if a.Mentor == "" {
		return a, &FieldError{"body.mentor", "Isi nama pembimbing yang menilai"}
	}
	if a.On.Before(p.Starts) || a.On.After(today) {
		return a, &FieldError{"body.on", "Hari penilaian harus setelah PKL mulai dan paling lambat hari ini"}
	}
	if p.Starts.AddDays(int(a.Absent)).After(p.Ends.AddDays(1)) {
		return a, &FieldError{"body.absent", "Lebih banyak dari hari selama masa PKL"}
	}
	seen := make(map[string]bool, len(a.Goals))
	for i, g := range a.Goals {
		g.Text, g.Description = oneLine(g.Text), strings.TrimSpace(g.Description)
		if g.Text == "" || seen[g.Text] {
			return a, &FieldError{fmt.Sprintf("body.goals[%d].text", i), "Isi tujuan yang belum ada di daftar"}
		}
		seen[g.Text], a.Goals[i] = true, g
	}
	return a, nil
}

// Follow is what the school did for a placement so far.
type Follow struct {
	Entries, Unread, Visits int32
}

// Needs names what a placement lacks today (FR-010).
type Needs struct{ Visit, Reading, Assessment bool }

func (p Placement) Needs(f Follow, today value.Date) Needs {
	if p.Open() != nil || today.Before(p.Starts) {
		return Needs{}
	}
	return Needs{Visit: f.Visits == 0, Reading: f.Unread > 0, Assessment: !today.Before(p.Ends)}
}
