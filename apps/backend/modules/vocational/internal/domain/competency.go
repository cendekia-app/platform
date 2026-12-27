package domain

import (
	"fmt"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

const (
	Competent = "competent"
	NotYet    = "not_yet"
	Absent    = "absent"

	// competentFrom is the lowest score of a competent pupil (BR-004).
	competentFrom = 80
)

// Test is one competency test with the pupils who sit it.
type Test struct {
	ID                                     value.ID
	Scheme, Pattern, Body, Examiner, Place string
	On                                     value.Date
	Cancelled                              bool
	Reason                                 string
	Version                                int32
}

// Result is how a pupil did. An empty Outcome means that nobody recorded it.
type Result struct {
	Student     value.ID
	Outcome     string
	Score       *int32
	Certificate string
}

func (t Test) Clean() (Test, error) {
	t.Scheme, t.Body, t.Examiner, t.Place = oneLine(t.Scheme), oneLine(t.Body), oneLine(t.Examiner), oneLine(t.Place)
	switch "" {
	case t.Scheme:
		return t, &FieldError{"body.scheme", "Isi nama skema"}
	case t.Body:
		return t, &FieldError{"body.body", "Isi nama lembaga penguji"}
	case t.Examiner:
		return t, &FieldError{"body.examiner", "Isi nama penguji"}
	}
	return t, nil
}

// Open refuses a change to a test that was cancelled or has results.
func (t Test) Open(results []Result) error {
	if t.Cancelled || Judged(results) {
		return ErrTestClosed
	}
	return nil
}

// Judged tells whether somebody recorded results.
func Judged(results []Result) bool { return len(results) > 0 && results[0].Outcome != "" }

// Judge checks the results of everybody who sits the test (FR-012).
func (t Test) Judge(sitting, results []Result, today value.Date) ([]Result, error) {
	if t.Cancelled {
		return nil, ErrTestClosed
	}
	if today.Before(t.On) {
		return nil, ErrTestNotBegun
	}
	waiting := make(map[value.ID]bool, len(sitting))
	for _, r := range sitting {
		waiting[r.Student] = true
	}
	out := make([]Result, len(results))
	for i, r := range results {
		field := fmt.Sprintf("body.items[%d]", i)
		if !waiting[r.Student] {
			return nil, &FieldError{field, "Murid ini tidak ikut uji, atau tertulis dua kali"}
		}
		delete(waiting, r.Student)
		r.Certificate = oneLine(r.Certificate)
		if message := r.wrong(); message != "" {
			return nil, &FieldError{field, message}
		}
		out[i] = r
	}
	if len(waiting) > 0 {
		return nil, &FieldError{"body.items", "Isi hasil semua murid"}
	}
	return out, nil
}

func (r Result) wrong() string {
	switch {
	case r.Outcome == Absent && r.Score != nil:
		return "Murid yang tidak hadir tidak punya nilai"
	case r.Outcome == Competent && r.Score != nil && *r.Score < competentFrom:
		return "Nilai murid yang kompeten paling rendah 80"
	case r.Outcome == NotYet && r.Score != nil && *r.Score >= competentFrom:
		return "Nilai 80 ke atas berarti kompeten"
	case r.Outcome != Competent && r.Certificate != "":
		return "Nomor sertifikat hanya untuk murid yang kompeten"
	}
	return ""
}
