package domain

import "slices"

// The scales of Cambridge and the IB (0067), each from its best grade to the one below every limit.
var scales = map[string][]string{
	"igcse":     {"A*", "A", "B", "C", "D", "E", "F", "G", "U"},
	"igcse_9_1": {"9", "8", "7", "6", "5", "4", "3", "2", "1", "U"},
	"as_level":  {"a", "b", "c", "d", "e", "U"},
	"a_level":   {"A*", "A", "B", "C", "D", "E", "U"},
	"ib_myp":    {"7", "6", "5", "4", "3", "2", "1"},
	"ib_dp":     {"7", "6", "5", "4", "3", "2", "1"},
}

// Grade is one step of a scale with the lowest score that earns it.
type Grade struct {
	Name string
	From int32
}

// Grades are the steps of the subject's scale from the best down, the last from 0. A subject without a scale has none.
func (s Subject) Grades() []Grade {
	names := scales[s.Scale]
	if len(names) != len(s.GradeLimits)+1 {
		return nil
	}
	out := make([]Grade, len(names))
	for i, name := range names {
		out[i].Name = name
		if i < len(s.GradeLimits) {
			out[i].From = s.GradeLimits[i]
		}
	}
	return out
}

// checkScale refuses limits that would leave a score without exactly one grade (0067 FR-002).
func (s Subject) checkScale() error {
	if s.Scale == "" {
		if len(s.GradeLimits) > 0 {
			return &FieldError{"body.gradeLimits", "Pilih skala nilai dulu"}
		}
		return nil
	}
	names, known := scales[s.Scale]
	switch {
	case !known:
		return &FieldError{"body.scale", "Pilih skala nilai yang tersedia"}
	case s.Reporting == Narrative:
		return &FieldError{"body.scale", "Mata pelajaran yang ditulis dengan uraian tidak memakai skala nilai"}
	case len(s.GradeLimits) != len(names)-1:
		return &FieldError{"body.gradeLimits", "Isi batas untuk setiap nilai"}
	case slices.ContainsFunc(s.GradeLimits, func(limit int32) bool { return limit < 1 || limit > 100 }):
		return &FieldError{"body.gradeLimits", "Batas nilai antara 1 dan 100"}
	}
	for i, limit := range s.GradeLimits[1:] {
		if limit >= s.GradeLimits[i] {
			return &FieldError{"body.gradeLimits", "Batas harus turun dari nilai terbaik ke nilai terendah"}
		}
	}
	return nil
}
