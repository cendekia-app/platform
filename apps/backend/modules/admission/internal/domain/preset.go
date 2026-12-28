package domain

import (
	"slices"
	"strings"

	"github.com/cendekia-app/platform/apps/backend/engines/form"
)

// Preset is the form a kind of school usually has. The office starts from it and changes what it wants (0059/FR-005).
type Preset struct {
	Key           string
	Levels        []string // the unit levels it is proposed to; empty for a kind that the office picks itself
	Form          Form
	Papers, Later []string // asked at registration and at re-registration
	Steps         []StepKind
	Language      string // of the family's pages, "id" or "en"
}

// A preset names its questions as "part.field", with "!" for a required one. "part.*" stands for every question of a part that is not
// asked at registration.
type outline struct {
	key           string
	levels        []string
	now, later    string
	questions     []Question
	papers, after string
	steps         []StepKind
	statements    []Statement
	english       bool
}

const family = "child.* address.* father.* mother.* guardian.* "

// The school reads and changes these before it opens a wave.
var (
	truth     = Statement{"Data dan berkas benar", "Data yang saya isi dan berkas yang saya serahkan benar dan sesuai dengan aslinya. Saya akan memberi tahu sekolah jika ada yang berubah."}
	rules     = Statement{"Tata tertib sekolah", "Saya sudah menerima dan membaca tata tertib sekolah. Saya akan mendampingi anak saya untuk mematuhinya."}
	boarding  = Statement{"Tinggal di asrama", "Saya setuju anak saya tinggal di asrama dan mengikuti jadwal, aturan izin pulang, dan aturan kunjungan yang sudah saya baca."}
	truthEN   = Statement{"True and complete information", "The information I gave and the documents I handed in are true and match the originals. I will tell the school when something changes."}
	rulesEN   = Statement{"School rules", "I received and read the rules of the school. I will help my child to follow them."}
	usual     = []Statement{truth, rules}
	inEnglish = []Statement{truthEN, rulesEN}
)

var outlines = []outline{
	{key: "preschool", levels: []string{"tk", "ra"}, now: "child.nickname!", later: family + "entry.habits health.*",
		papers: "birth_certificate family_card", after: "photo immunisation",
		steps: []StepKind{Observation, ParentInterview}},
	{key: "primary", levels: []string{"sd", "mi"}, now: "child.nickname entry.kindergarten!", later: family + "previous_school.city health.* support.*",
		papers: "birth_certificate family_card", after: "photo",
		steps: []StepKind{Observation, ParentInterview}},
	{key: "lower_secondary", levels: []string{"smp", "mts"}, now: "previous_school.npsn previous_school.city! previous_school.achievements", later: family + "previous_school.graduated_year previous_school.diploma_number health.* support.*",
		papers: "birth_certificate family_card report_card", after: "photo graduation_letter diploma",
		steps: []StepKind{WrittenTest, ChildInterview}},
	{key: "upper_secondary", levels: []string{"sma", "ma"}, now: "previous_school.npsn previous_school.city! previous_school.achievements entry.interests", later: family + "previous_school.graduated_year previous_school.diploma_number health.* support.*",
		papers: "birth_certificate family_card report_card", after: "photo graduation_letter diploma",
		steps: []StepKind{WrittenTest, ChildInterview}},
	{key: "vocational", levels: []string{"smk"}, now: "previous_school.npsn previous_school.city! previous_school.achievements", later: family + "previous_school.graduated_year previous_school.diploma_number health.* support.*",
		questions: []Question{{Kind: form.Pick, Label: "Pilihan jurusan pertama", Required: true}, {Kind: form.Pick, Label: "Pilihan jurusan kedua"}},
		papers:    "birth_certificate family_card report_card", after: "photo graduation_letter diploma health_letter",
		steps: []StepKind{WrittenTest, HealthCheck, ChildInterview}},
	{key: "boarding", levels: []string{"pesantren"}, now: "previous_school.city! entry.quran! entry.juz entry.live_in!", later: family + "previous_school.npsn previous_school.graduated_year previous_school.diploma_number entry.clothing_size entry.visitors health.*",
		papers: "birth_certificate family_card", after: "photo diploma health_letter guardian_identity",
		steps: []StepKind{QuranReading, WrittenTest, ChildInterview, ParentInterview, HealthCheck}, statements: []Statement{truth, rules, boarding}},
	{key: "diniyah", levels: []string{"mdt_ula", "mdt_wustha", "mdt_ulya"}, now: "entry.day_school entry.quran!", later: "address.* father.* mother.* guardian.*",
		papers: "birth_certificate family_card",
		steps:  []StepKind{Placement}},
	{key: "non_formal", levels: []string{"pkbm", "lkp"}, now: "entry.last_diploma! entry.job entry.reason", later: "child.* address.*",
		papers: "family_card", after: "photo diploma",
		steps: []StepKind{Placement}},
	{key: "inclusive", now: "child.nickname health.needs! health.therapy", later: family + "previous_school.npsn previous_school.city previous_school.learning_support health.* support.*",
		papers: "birth_certificate family_card expert_letter", after: "photo",
		steps: []StepKind{Observation, ParentInterview}},
	{key: "international", now: "child.citizenship! child.home_language! previous_school.grade! previous_school.city previous_school.learning_support arrival.english!", later: family + "arrival.* health.*",
		papers: "birth_certificate report_card", after: "photo passport stay_permit immunisation",
		steps: []StepKind{Placement, ChildInterview, ParentInterview}, statements: inEnglish, english: true},
}

// Presets are the forms per kind of school, written out against the catalogue.
func Presets(catalogue []form.Part) []Preset {
	out := make([]Preset, len(outlines))
	for n, o := range outlines {
		f := Form{Questions: slices.Clone(o.questions), Statements: o.statements}
		if f.Statements == nil {
			f.Statements = usual
		}
		f.ask(catalogue, o.now, false)
		f.ask(catalogue, o.later, true)
		out[n] = Preset{Key: o.key, Levels: o.levels, Form: f, Papers: strings.Fields(o.papers), Later: strings.Fields(o.after), Steps: o.steps, Language: "id"}
		if o.english {
			out[n].Language = "en"
		}
	}
	return out
}

func (f *Form) ask(catalogue []form.Part, names string, later bool) {
	for _, name := range strings.Fields(names) {
		name, required := strings.CutSuffix(name, "!")
		key, field, _ := strings.Cut(name, ".")
		part, _ := findPart(catalogue, key)
		for _, x := range part.Fields {
			taken := slices.ContainsFunc(f.Asks, func(a Ask) bool { return a.Part == key && a.Field == x.Key })
			if !taken && (field == "*" || field == x.Key) {
				f.Asks = append(f.Asks, Ask{Part: key, Field: x.Key, Later: later, Required: required})
			}
		}
	}
}

// PresetFor is the preset of a unit's level, or the empty string when the level has none.
func PresetFor(level string) string {
	for _, o := range outlines {
		if slices.Contains(o.levels, level) {
			return o.key
		}
	}
	return ""
}
