package domain

import (
	"errors"
	"regexp"
	"slices"
	"testing"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

func TestScreenHours(t *testing.T) {
	t.Parallel()
	opens := time.Date(2027, 2, 12, 8, 0, 0, 0, time.UTC)
	for name, tc := range map[string]struct {
		open time.Duration
		ok   bool
	}{
		"just long enough":  {90 * time.Minute, true},
		"a minute short":    {89 * time.Minute, false},
		"closes before":     {-time.Hour, false},
		"fourteen days":     {14 * 24 * time.Hour, true},
		"over fourteen day": {14*24*time.Hour + time.Second, false},
	} {
		err := Screen{Opens: opens, Closes: opens.Add(tc.open)}.Check(90)
		var field *FieldError
		if (err == nil) != tc.ok || err != nil && !errors.As(err, &field) {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func TestCodesAreEasyToReadOut(t *testing.T) {
	t.Parallel()
	form := regexp.MustCompile(`^[A-HJKMNP-Z2-9]{6}$`) // as the table checks
	seen := map[string]bool{}
	for range 200 {
		code, err := NewCode()
		if err != nil || !form.MatchString(code) || seen[code] {
			t.Fatalf("code %q, %v", code, err)
		}
		seen[code] = true
	}
}

func TestOrderIsAPupilsOwn(t *testing.T) {
	t.Parallel()
	a := Order(7, 0, 30)
	if !slices.Equal(a, Order(7, 0, 30)) || slices.Equal(a, Order(8, 0, 30)) || slices.Equal(a, Order(7, 1, 30)) {
		t.Error("the order does not follow seed and place")
	}
	slices.Sort(a)
	for i, x := range a {
		if i != x {
			t.Fatalf("not every question once: %v", a)
		}
	}
}

// What a pupil answers on screen earns the same as when a teacher types it (AC-007), and blanks earn nothing (BR-003).
func TestCollect(t *testing.T) {
	t.Parallel()
	two := []Option{{Text: "a", Correct: true}, {Text: "b"}}
	p := Paper{Items: []Item{{ID: value.NewID(), Question: Question{Kind: Choice, Content: Content{Options: two}}, Points: 3},
		{ID: value.NewID(), Question: Question{Kind: Statement, Content: Content{Options: two}}, Points: 1},
		{ID: value.NewID(), Question: Question{Kind: Essay}, Points: 5}, {ID: value.NewID(), Question: Question{Kind: Short}, Points: 2}}}
	choice, lines, essay, short := p.Items[0].ID, p.Items[1].ID, p.Items[2].ID, p.Items[3].ID
	seat := Seat{Answers: map[value.ID]string{choice: "A", essay: "karena"}}
	if r := p.Collect(seat, Result{}); p.Complete(r) || len(r.Responses) != 0 {
		t.Errorf("a pupil still working has %v", r.Responses)
	}
	seat.Over = true
	r := p.Collect(seat, Result{Responses: map[value.ID]Response{choice: {Item: choice, Answer: "B"}}})
	if p.Complete(r) {
		t.Error("complete while the essay waits for the teacher")
	}
	if r.Responses[choice].Points != 3 || r.Responses[lines].Answer != Blank || r.Responses[short].Points != 0 {
		t.Errorf("collected %v", r.Responses)
	}
	r = p.Collect(seat, Result{Absent: true, Responses: map[value.ID]Response{essay: {Item: essay, Points: 4}}})
	if mark := p.Mark(r); mark == nil || *mark != 58 { // 7 of 12
		t.Errorf("mark %v, want 58", mark)
	}
}
