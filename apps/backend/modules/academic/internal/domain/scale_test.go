package domain

import (
	"errors"
	"slices"
	"testing"
)

// AC-001 of spec 0067.
func TestLimitsFallFromTheBestGradeDown(t *testing.T) {
	base := Subject{Code: "PHY", Name: "Fisika", NameEnglish: " Physics ", Reporting: Score, Position: 1, Scale: "ib_dp"}
	with := func(change func(*Subject), limits ...int32) error {
		s := base
		s.GradeLimits = limits
		change(&s)
		_, err := s.Clean()
		return err
	}
	same := func(*Subject) {}
	if err := with(same, 80, 70, 55, 40, 25, 1); err != nil {
		t.Errorf("good limits: %v", err)
	}
	if err := with(func(s *Subject) { s.Scale = "" }); err != nil {
		t.Errorf("no scale: %v", err)
	}
	for name, c := range map[string]struct {
		field  string
		change func(*Subject)
		limits []int32
	}{
		"rising":     {"body.gradeLimits", same, []int32{80, 70, 71, 40, 25, 10}},
		"repeated":   {"body.gradeLimits", same, []int32{80, 70, 70, 40, 25, 10}},
		"missing":    {"body.gradeLimits", same, []int32{80, 70, 55, 40, 25}},
		"too many":   {"body.gradeLimits", same, []int32{80, 70, 55, 40, 25, 10, 5}},
		"above 100":  {"body.gradeLimits", same, []int32{101, 70, 55, 40, 25, 10}},
		"zero":       {"body.gradeLimits", same, []int32{80, 70, 55, 40, 25, 0}},
		"no scale":   {"body.gradeLimits", func(s *Subject) { s.Scale = "" }, []int32{80}},
		"unknown":    {"body.scale", func(s *Subject) { s.Scale = "gpa" }, []int32{80}},
		"only words": {"body.scale", func(s *Subject) { s.Reporting = Narrative }, []int32{80, 70, 55, 40, 25, 10}},
	} {
		var field *FieldError
		if err := with(c.change, c.limits...); !errors.As(err, &field) || field.Field != c.field {
			t.Errorf("%s: %v, want a refusal of %s", name, err, c.field)
		}
	}
}

func TestGradesEndBelowEveryLimit(t *testing.T) {
	s := Subject{Scale: "as_level", GradeLimits: []int32{80, 70, 60, 50, 40}}
	want := []Grade{{"a", 80}, {"b", 70}, {"c", 60}, {"d", 50}, {"e", 40}, {"U", 0}}
	if got := s.Grades(); !slices.Equal(got, want) {
		t.Errorf("grades = %v, want %v", got, want)
	}
	if got := (Subject{}).Grades(); got != nil {
		t.Errorf("a subject without a scale has %v", got)
	}
}
