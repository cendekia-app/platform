package domain

import (
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/cendekia-app/platform/apps/backend/engines/form"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

const (
	maxQuestions  = 20
	maxOwnPapers  = 5
	maxTrack      = 60
	maxLabel      = 120
	maxInfo       = 2000
	maxStatements = 8
	maxStatement  = 3000
	ownPart       = "own" // the part of the school's own questions
	entryPart     = "entry"
	numberCeiling = 100_000
)

// Papers are the papers a wave may ask for. OwnPapers are free places that the school names itself (0059/FR-006).
var (
	Papers = []string{
		"birth_certificate", "family_card", "guardian_identity", "report_card", "graduation_letter", "photo", "diploma", "transfer_letter", "achievement",
		"aid_card", "immunisation", "health_letter", "expert_letter", "conduct_letter", "baptism", "passport", "stay_permit",
	}
	OwnPapers = []string{"own_a", "own_b", "own_c", "own_d", "own_e"}
)

// AllPapers names every place a photo may have.
func AllPapers() []string { return slices.Concat(Papers, OwnPapers) }

// Ask is one question of the catalogue in the form of a wave.
type Ask struct {
	Part     string `json:"part"`
	Field    string `json:"field"`
	Later    bool   `json:"later,omitempty"` // asked at re-registration instead of at registration
	Required bool   `json:"required,omitempty"`
}

// Question is one the school added itself. Its place in the list is its key, because an open wave never changes.
type Question struct {
	Kind     form.Kind `json:"kind"`
	Label    string    `json:"label"`
	Choices  []string  `json:"choices,omitempty"`
	Later    bool      `json:"later,omitempty"`
	Required bool      `json:"required,omitempty"`
}

// Form is what a wave asks beside the child and the guardian (0059/FR-005).
type Form struct {
	Asks      []Ask      `json:"asks,omitempty"`
	Questions []Question `json:"questions,omitempty"`
	OwnPapers []string   `json:"ownPapers,omitempty"` // the names of own_a, own_b and so on
	// Statements are what the guardian agrees to at re-registration.
	Statements []Statement `json:"statements,omitempty"`
}

// Section is one part of the form as one wave asks it.
type Section struct {
	form.Part
	Later, Required map[string]bool // by the key of a field
}

// Answers are what somebody wrote in one part. Agreed is when the guardian agreed to the use of a part about health or income (FR-024).
type Answers struct {
	Part   string
	Values map[string]string
	Agreed *time.Time
}

// Owner is the record that holds the answers: what a family sent online, or an application made at the counter.
type Owner struct{ Submission, Application *value.ID }

// Record is the ID of the owner.
func (o Owner) Record() value.ID {
	if o.Submission != nil {
		return *o.Submission
	}
	if o.Application != nil {
		return *o.Application
	}
	return value.ID{}
}

// AnswerError names the answers that are wrong, or the required ones that are missing.
type AnswerError struct {
	Missing  bool
	Problems []form.Problem // Field is "part.field"
}

func (e *AnswerError) Error() string {
	return "admission: " + strconv.Itoa(len(e.Problems)) + " answers do not fit"
}

// entry holds what only an intake asks. It stays with the application and never becomes biodata.
var entry = form.Part{Key: entryPart, Label: "Pilihan dan kesiapan", LabelEN: "Choices and readiness", Fields: []form.Field{
	form.YesNoField("kindergarten", "Pernah belajar di TK, RA, atau PAUD", "Attended kindergarten"),
	form.TextField("habits", "Kebiasaan anak di rumah", "The child's habits at home"),
	form.LineField("interests", "Mata pelajaran atau bidang yang diminati", "Subjects of interest"),
	form.LineField("day_school", "Sekolah di pagi hari", "Day school"),
	form.PickField("quran", "Kemampuan membaca Al-Qur'an", "Reading of the Qur'an", form.Option("none", "Belum bisa", "Not yet"), form.Option("iqra", "Iqra atau jilid", "Beginner's book"),
		form.Option("reading", "Al-Qur'an, belum lancar", "Qur'an, not fluent"), form.Option("fluent", "Al-Qur'an, lancar", "Qur'an, fluent")),
	form.NumberField("juz", "Hafalan (juz)", "Memorised (juz)", 0, 30),
	form.YesNoField("live_in", "Bersedia tinggal di asrama", "Willing to live in"),
	form.PickField("clothing_size", "Ukuran pakaian", "Clothing size", form.Option("xs", "XS", "XS"), form.Option("s", "S", "S"), form.Option("m", "M", "M"), form.Option("l", "L", "L"),
		form.Option("xl", "XL", "XL"), form.Option("xxl", "XXL", "XXL")),
	form.TextField("visitors", "Yang boleh menjenguk dan menjemput", "Who may visit and collect"),
	form.PickField("last_diploma", "Ijazah terakhir", "Last diploma", form.Option("none", "Belum punya", "None"), form.Option("primary", "SD, MI, atau Paket A", "Primary school"),
		form.Option("lower_secondary", "SMP, MTs, atau Paket B", "Lower secondary school"), form.Option("upper_secondary", "SMA, SMK, MA, atau Paket C", "Upper secondary school"), form.Option("higher", "Perguruan tinggi", "Higher education")),
	form.LineField("job", "Pekerjaan sekarang", "Current job"),
	form.TextField("reason", "Alasan mendaftar", "Reason to apply"),
}}

// Catalogue is every part a wave may ask: the biodata of people with what only an intake asks after the previous school. The name of the
// previous school stands on the first step already.
func Catalogue(biodata []form.Part) []form.Part {
	out := make([]form.Part, 0, len(biodata)+1)
	for _, p := range biodata {
		if p.Key != "previous_school" {
			out = append(out, p)
			continue
		}
		p.Fields = slices.DeleteFunc(slices.Clone(p.Fields), func(f form.Field) bool { return f.Key == "name" })
		out = append(out, p, entry)
	}
	return out
}

func findPart(catalogue []form.Part, key string) (form.Part, bool) {
	i := slices.IndexFunc(catalogue, func(p form.Part) bool { return p.Key == key })
	if i < 0 {
		return form.Part{}, false
	}
	return catalogue[i], true
}

// check tidies the form and refuses what the catalogue does not know (BR-001).
func (f *Form) check(catalogue []form.Part) error {
	seen := map[string]bool{}
	for _, a := range f.Asks {
		part, _ := findPart(catalogue, a.Part)
		if _, ok := part.Find(a.Field); !ok || seen[a.Part+"."+a.Field] {
			return &FieldError{"body.form.asks", "Pilih setiap isian satu kali dari daftar"}
		}
		seen[a.Part+"."+a.Field] = true
	}
	if len(f.Questions) > maxQuestions {
		return &FieldError{"body.form.questions", "Paling banyak 20 pertanyaan tambahan"}
	}
	for n := range f.Questions {
		if err := f.Questions[n].check("body.form.questions." + strconv.Itoa(n)); err != nil {
			return err
		}
	}
	if len(f.OwnPapers) > maxOwnPapers {
		return &FieldError{"body.form.ownPapers", "Paling banyak 5 berkas tambahan"}
	}
	for n, name := range f.OwnPapers {
		clean, err := line(name, "body.form.ownPapers."+strconv.Itoa(n), "Isi nama berkas", maxLabel)
		if err != nil {
			return err
		}
		f.OwnPapers[n] = clean
	}
	return f.checkStatements()
}

func (q *Question) check(at string) error {
	label, err := line(q.Label, at+".label", "Isi pertanyaannya", maxLabel)
	if err != nil {
		return err
	}
	q.Label = label
	if !slices.Contains([]form.Kind{form.Line, form.Text, form.Number, form.Date, form.Pick}, q.Kind) {
		return &FieldError{at + ".kind", "Pilih bentuk jawaban dari daftar"}
	}
	if q.Kind != form.Pick {
		q.Choices = nil
		return nil
	}
	seen := map[string]bool{}
	for n, c := range q.Choices {
		clean, err := line(c, at+".choices", "Isi setiap pilihan", maxLabel)
		if err != nil {
			return err
		}
		if seen[NameKey(clean)] {
			return &FieldError{at + ".choices", "Tulis setiap pilihan satu kali"}
		}
		seen[NameKey(clean)] = true
		q.Choices[n] = clean
	}
	if len(q.Choices) < 2 || len(q.Choices) > 30 {
		return &FieldError{at + ".choices", "Isi 2 sampai 30 pilihan untuk " + q.Label}
	}
	return nil
}

// Sections lists what the form asks in the order of the catalogue, the school's own questions last.
func (f Form) Sections(catalogue []form.Part) []Section {
	var out []Section
	for _, p := range catalogue {
		s := Section{Part: p, Later: map[string]bool{}, Required: map[string]bool{}}
		s.Fields = nil
		for _, field := range p.Fields {
			i := slices.IndexFunc(f.Asks, func(a Ask) bool { return a.Part == p.Key && a.Field == field.Key })
			if i >= 0 {
				s.Fields = append(s.Fields, field)
				s.Later[field.Key], s.Required[field.Key] = f.Asks[i].Later, f.Asks[i].Required
			}
		}
		if len(s.Fields) > 0 {
			out = append(out, s)
		}
	}
	if len(f.Questions) == 0 {
		return out
	}
	own := Section{Part: form.Part{Key: ownPart, Label: "Pertanyaan sekolah", LabelEN: "Questions of the school"}, Later: map[string]bool{}, Required: map[string]bool{}}
	for n, q := range f.Questions {
		field := form.Field{Key: "q" + strconv.Itoa(n+1), Kind: q.Kind, Label: q.Label, LabelEN: q.Label}
		switch q.Kind {
		case form.Line:
			field.Max = 120
		case form.Text:
			field.Max = 1000
		case form.Number:
			field.Max = numberCeiling
		case form.Pick:
			for i, c := range q.Choices {
				field.Choices = append(field.Choices, form.Option("c"+strconv.Itoa(i+1), c, c))
			}
		case form.Date, form.Digits, form.Phone:
		}
		own.Fields = append(own.Fields, field)
		own.Later[field.Key], own.Required[field.Key] = q.Later, q.Required
	}
	return append(out, own)
}

// AtRegistration leaves out what is asked only once the family has a seat.
func AtRegistration(sections []Section) []Section { return askedWhen(sections, false) }

// AtReRegistration is the rest: what a family with a seat still fills in (FR-012).
func AtReRegistration(sections []Section) []Section { return askedWhen(sections, true) }

func askedWhen(sections []Section, later bool) []Section {
	var out []Section
	for _, s := range sections {
		s.Fields = slices.DeleteFunc(slices.Clone(s.Fields), func(f form.Field) bool { return s.Later[f.Key] != later })
		if len(s.Fields) > 0 {
			out = append(out, s)
		}
	}
	return out
}

// NeedsAgreement reports whether the guardian agrees to this part apart from the form (FR-024).
func (s Section) NeedsAgreement() bool { return s.Key == "health" || s.Key == "support" }

// Fill puts new answers over the old ones of the part. Only the questions of this section change: an answer to a question that is not
// asked now stays. An empty answer takes the old one back.
func (s Section) Fill(old Answers, answers map[string]string, agreed bool, now time.Time) (Answers, error) {
	clean, problems := s.Clean(answers)
	if len(problems) > 0 {
		wrong := make([]form.Problem, len(problems))
		for n, p := range problems {
			wrong[n] = form.Problem{Field: strings.TrimSuffix(s.Key+"."+p.Field, "."), Message: p.Message}
		}
		return old, &AnswerError{Problems: wrong}
	}
	out := Answers{Part: s.Key, Values: map[string]string{}, Agreed: old.Agreed}
	for key, v := range old.Values {
		if _, asked := s.Find(key); !asked {
			out.Values[key] = v
		}
	}
	for key, v := range clean {
		out.Values[key] = v
	}
	if s.NeedsAgreement() {
		switch {
		case !agreed && len(out.Values) > 0:
			return old, &FieldError{"body.agreed", "Wali perlu menyetujui pemakaian data ini dulu"}
		case !agreed:
			out.Agreed = nil
		case out.Agreed == nil:
			out.Agreed = &now
		}
	}
	return out, nil
}

// Missing names the required questions without an answer as "part.field".
func Missing(sections []Section, given []Answers) []string {
	out := []string{}
	for _, s := range sections {
		i := slices.IndexFunc(given, func(a Answers) bool { return a.Part == s.Key })
		for _, f := range s.Fields {
			if s.Required[f.Key] && (i < 0 || given[i].Values[f.Key] == "") {
				out = append(out, s.Key+"."+f.Key)
			}
		}
	}
	return out
}

// Complete refuses a form that lacks a required answer (FR-010).
func Complete(sections []Section, given []Answers) error {
	missing := Missing(sections, given)
	if len(missing) == 0 {
		return nil
	}
	e := &AnswerError{Missing: true, Problems: make([]form.Problem, len(missing))}
	for n, field := range missing {
		e.Problems[n] = form.Problem{Field: field, Message: "Isi bagian ini"}
	}
	return e
}
