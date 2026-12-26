package domain

import (
	"errors"
	"strings"
	"testing"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

func options(correct string, texts ...string) []Option {
	out := make([]Option, len(texts))
	for i, t := range texts {
		out[i] = Option{Text: t, Correct: strings.Contains(correct, string(letter(i)))}
	}
	return out
}

func ask(kind string, o []Option) Question {
	return Question{ID: value.NewID(), Grade: "Kelas 7", Topic: "Pecahan", Kind: kind, Content: Content{Text: "Pertanyaan", Options: o}}
}

var pairs = []Option{{Text: "Jawa Barat", Match: "Bandung"}, {Text: "Bali", Match: "Denpasar"}, {Text: "Aceh", Match: "Banda Aceh"}}

func TestAnswersAreMarkedByTheRuleOfTheirKind(t *testing.T) {
	t.Parallel()
	choice, multiple := ask(Choice, options("B", "1", "2", "3", "4")), ask(Multiple, options("AC", "1", "2", "3", "4"))
	statement, match := ask(Statement, options("AC", "x", "y", "z")), ask(Match, pairs)
	for q, key := range map[*Question]string{&choice: "B", &multiple: "AC", &statement: "BSB", &match: "BCA"} {
		if got := q.Key(); got != key {
			t.Errorf("%s: key = %q, want %q", q.Kind, got, key)
		}
	}
	for _, c := range []struct {
		q           Question
		typed, kept string
		points      int32
	}{
		{choice, "b", "B", 2}, {choice, "C", "C", 0}, {choice, "-", "-", 0},
		{multiple, "c, a", "AC", 2}, {multiple, "A", "A", 0}, {multiple, "ABC", "ABC", 0},
		{statement, "bsb", "BSB", 6}, {statement, "B-S", "B-S", 2}, {statement, "---", "-", 0},
		{match, "BCA", "BCA", 6}, {match, "BAC", "BAC", 2},
	} {
		got, err := c.q.ReadAnswer(c.typed)
		if err != nil || got != c.kept {
			t.Errorf("%s %q: read %q, %v", c.q.Kind, c.typed, got, err)
		}
		if p := (Item{Question: c.q, Points: 2}).Earn(got); p != c.points {
			t.Errorf("%s %q: %d points, want %d", c.q.Kind, c.typed, p, c.points)
		}
	}
	for _, c := range []struct {
		q     Question
		typed string
	}{{choice, "E"}, {choice, "AB"}, {choice, ""}, {multiple, "AA"}, {multiple, ""}, {statement, "BS"}, {statement, "BSX"}, {match, "BCD"}, {ask(Essay, nil), "A"}} {
		if got, err := c.q.ReadAnswer(c.typed); err == nil {
			t.Errorf("%s accepted %q as %q", c.q.Kind, c.typed, got)
		}
	}
}

func TestQuestionsThatCannotBeMarkedAreRefused(t *testing.T) {
	t.Parallel()
	for name, q := range map[string]Question{
		"no key": ask(Choice, options("", "1", "2")), "two keys": ask(Choice, options("AB", "1", "2")), "one option": ask(Choice, options("A", "1")),
		"same option": ask(Choice, options("A", "1", "1")), "no right option": ask(Multiple, options("", "1", "2")), "no statement": ask(Statement, nil),
		"same pair": ask(Match, []Option{{Text: "a", Match: "x"}, {Text: "b", Match: "x"}}), "empty pair": ask(Match, []Option{{Text: "a", Match: "x"}, {Text: "b"}}),
		"options in an essay": ask(Essay, options("A", "1", "2")), "unknown kind": ask("riddle", nil), "empty option": ask(Choice, options("A", "1", " ")),
	} {
		var field *FieldError
		if _, err := q.Clean(); !errors.As(err, &field) {
			t.Errorf("%s was accepted: %v", name, err)
		}
	}
}

func TestAMarkNeedsEveryAnswer(t *testing.T) {
	t.Parallel()
	a, b := Item{ID: value.NewID(), Question: ask(Choice, options("A", "1", "2")), Points: 1}, Item{ID: value.NewID(), Question: ask(Essay, nil), Points: 2}
	p := Paper{Items: []Item{a, b}}
	r := Result{Responses: map[value.ID]Response{a.ID: {Item: a.ID, Answer: "A", Points: 1}}}
	if p.Mark(r) != nil || p.Complete(r) {
		t.Error("a pupil with an unmarked essay has a mark")
	}
	r.Responses[b.ID] = Response{Item: b.ID, Points: 1}
	if m := p.Mark(r); m == nil || *m != 67 { // 2 of 3 is 66.67
		t.Errorf("mark = %v, want 67", m)
	}
	if r.Absent = true; p.Mark(r) != nil || !p.Complete(r) {
		t.Error("an absent pupil needs no answers and gets no mark")
	}
}

// Twenty pupils, worked out by hand: the first question separates them, the second is solved by everybody.
func TestAnalysisOfAKnownClass(t *testing.T) {
	t.Parallel()
	hard, easy := Item{ID: value.NewID(), Question: ask(Choice, options("A", "1", "2", "3")), Points: 1}, Item{ID: value.NewID(), Question: ask(Choice, options("B", "1", "2")), Points: 1}
	p := Paper{Items: []Item{hard, easy}}
	class := func(n, right int) []Result {
		out := make([]Result, n)
		for i := range out {
			answer := "B"
			if i < right {
				answer = "A"
			}
			out[i] = Result{Student: value.NewID(), Responses: map[value.ID]Response{
				hard.ID: {Answer: answer, Points: hard.Earn(answer)}, easy.ID: {Answer: "B", Points: 1},
			}}
		}
		return out
	}
	got := p.Analyse(append(class(20, 5), Result{Student: value.NewID(), Absent: true}))
	if got.Pupils != 20 || got.Average != 63 || got.Lowest != 50 || got.Highest != 100 { // (5×100 + 15×50) / 20 = 62.5
		t.Errorf("class = %+v", got)
	}
	first, second := got.Items[0], got.Items[1]
	if first.Earned != 25 || first.Level != "hard" || first.Separation == nil || *first.Separation != 50 || first.Weak {
		t.Errorf("first question = %+v", first) // 5 of 10 above, none of 10 below
	}
	if second.Earned != 100 || second.Level != "easy" || *second.Separation != 0 || !second.Weak {
		t.Errorf("second question = %+v", second)
	}
	if o := first.Options; o[0].Pupils != 5 || o[1].Pupils != 15 || o[1].Idle || !o[2].Idle || o[0].Idle {
		t.Errorf("options = %+v", o)
	}
	small := p.Analyse(class(9, 4))
	if small.Items[0].Separation != nil || small.Items[0].Weak || small.Items[0].Options[2].Idle {
		t.Errorf("nine pupils are too few to judge a question: %+v", small.Items[0])
	}
	if none := p.Analyse(nil); none.Pupils != 0 || none.Items != nil {
		t.Errorf("no pupils = %+v", none)
	}
}
