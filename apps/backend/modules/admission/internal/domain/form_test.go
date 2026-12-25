package domain

import (
	"errors"
	"maps"
	"slices"
	"testing"
	"time"

	"github.com/cendekia-app/platform/apps/backend/engines/form"
)

func sampleCatalogue() []form.Part {
	return []form.Part{
		{Key: "child", Fields: []form.Field{form.LineField("nickname", "Panggilan", "Nickname"), form.LineField("tribe", "Suku", "Tribe")}},
		{Key: "health", Sensitive: true, Fields: []form.Field{form.LineField("allergy", "Alergi", "Allergy")}},
	}
}

func TestFormCheck(t *testing.T) {
	t.Parallel()
	pick := func(choices ...string) Question { return Question{Kind: form.Pick, Label: "Jurusan", Choices: choices} }
	for name, c := range map[string]struct {
		form Form
		good bool
	}{
		"empty":            {Form{}, true},
		"known":            {Form{Asks: []Ask{{Part: "child", Field: "nickname"}}, Questions: []Question{pick(" TKJ ", "RPL")}, OwnPapers: []string{"Surat RT"}}, true},
		"unknown part":     {Form{Asks: []Ask{{Part: "secrets", Field: "nickname"}}}, false},
		"unknown field":    {Form{Asks: []Ask{{Part: "child", Field: "salary"}}}, false},
		"asked twice":      {Form{Asks: []Ask{{Part: "child", Field: "nickname"}, {Part: "child", Field: "nickname", Later: true}}}, false},
		"one choice":       {Form{Questions: []Question{pick("TKJ")}}, false},
		"same choice":      {Form{Questions: []Question{pick("TKJ", "tkj")}}, false},
		"no label":         {Form{Questions: []Question{{Kind: form.Line, Label: " "}}}, false},
		"kind of nobody":   {Form{Questions: []Question{{Kind: form.Phone, Label: "HP"}}}, false},
		"many questions":   {Form{Questions: slices.Repeat([]Question{{Kind: form.Line, Label: "Q"}}, 21)}, false},
		"many papers":      {Form{OwnPapers: slices.Repeat([]string{"Surat"}, 6)}, false},
		"paper of no name": {Form{OwnPapers: []string{""}}, false},
	} {
		if err := c.form.check(sampleCatalogue()); (err == nil) != c.good {
			t.Errorf("%s: %v", name, err)
		}
	}
}

// AC-005 and AC-013: what a step keeps, what it refuses and what the form still lacks.
func TestFillAndMissing(t *testing.T) {
	t.Parallel()
	now := time.Date(2027, 2, 12, 5, 0, 0, 0, time.UTC)
	f := Form{Asks: []Ask{{Part: "child", Field: "nickname", Required: true}, {Part: "health", Field: "allergy", Required: true}, {Part: "child", Field: "tribe", Later: true, Required: true}},
		Questions: []Question{{Kind: form.Pick, Label: "Jurusan", Choices: []string{"TKJ", "RPL"}, Required: true}}}
	sections := AtRegistration(f.Sections(sampleCatalogue()))
	if got := Missing(sections, nil); !slices.Equal(got, []string{"child.nickname", "health.allergy", "own.q1"}) {
		t.Fatalf("missing %v", got)
	}
	child, health, own := sections[0], sections[1], sections[2]

	var wrong *AnswerError
	for name, c := range map[string]struct {
		section Section
		answers map[string]string
	}{"later question": {child, map[string]string{"tribe": "Jawa"}}, "choice of nobody": {own, map[string]string{"q1": "TKJ"}}} {
		if _, err := c.section.Fill(Answers{}, c.answers, false, now); !errors.As(err, &wrong) || wrong.Missing {
			t.Errorf("%s: %v", name, err)
		}
	}
	old := Answers{Part: "child", Values: map[string]string{"nickname": "Sari", "tribe": "Jawa"}}
	got, err := child.Fill(old, map[string]string{"nickname": ""}, false, now)
	if err != nil || !maps.Equal(got.Values, map[string]string{"tribe": "Jawa"}) {
		t.Errorf("a cleared answer leaves %v (%v)", got.Values, err)
	}

	var refused *FieldError
	if _, err := health.Fill(Answers{}, map[string]string{"allergy": "Kacang"}, false, now); !errors.As(err, &refused) {
		t.Errorf("health without agreement: %v", err)
	}
	agreed, err := health.Fill(Answers{}, map[string]string{"allergy": "Kacang"}, true, now)
	if err != nil || agreed.Agreed == nil || !agreed.Agreed.Equal(now) {
		t.Errorf("health with agreement: %+v (%v)", agreed, err)
	}
	if again, _ := health.Fill(agreed, map[string]string{"allergy": "Susu"}, true, now.Add(time.Hour)); !again.Agreed.Equal(now) {
		t.Errorf("the first agreement moved to %v", again.Agreed)
	}
	if none, err := health.Fill(agreed, map[string]string{"allergy": ""}, false, now); err != nil || none.Agreed != nil || len(none.Values) != 0 {
		t.Errorf("a withdrawn agreement leaves %+v (%v)", none, err)
	}

	full := []Answers{{Part: "child", Values: map[string]string{"nickname": "Sari"}}, agreed, {Part: "own", Values: map[string]string{"q1": "c1"}}}
	if err := Complete(sections, full); err != nil {
		t.Errorf("a full form: %v", err)
	}
	if err := Complete(sections, full[:2]); !errors.As(err, &wrong) || !wrong.Missing || wrong.Problems[0].Field != "own.q1" {
		t.Errorf("a form without the last answer: %v", err)
	}
}
