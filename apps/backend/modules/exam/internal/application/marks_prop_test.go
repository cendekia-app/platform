package application

import (
	"testing"

	"pgregory.net/rapid"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/exam/internal/domain"
)

// The mark lies between 0 and 100 and never falls when an answer becomes right.
func TestMarksStayInRange(t *testing.T) {
	t.Parallel()
	rapid.Check(t, func(t *rapid.T) {
		three := []d.Option{{Text: "1", Correct: true, Match: "x"}, {Text: "2", Match: "z"}, {Text: "3", Match: "y"}}
		kinds := make([]d.Question, 0, 4)
		for _, kind := range []string{d.Choice, d.Multiple, d.Statement, d.Match} {
			kinds = append(kinds, d.Question{Kind: kind, Content: d.Content{Options: three}})
		}
		var p d.Paper
		r := d.Result{Responses: map[value.ID]d.Response{}}
		for range rapid.IntRange(1, 12).Draw(t, "items") {
			item := d.Item{ID: value.NewID(), Question: rapid.SampledFrom(kinds).Draw(t, "kind"), Points: rapid.Int32Range(1, 100).Draw(t, "points")}
			var typed string
			for i := range item.Question.Content.Options {
				if item.Question.Kind == d.Choice && i > 0 {
					break
				}
				letters := "ABC"
				switch item.Question.Kind {
				case d.Statement:
					letters = "BS"
				case d.Multiple:
					letters = string("ABC"[i])
				}
				typed += string(rapid.SampledFrom([]byte(letters)).Draw(t, "letter"))
			}
			answer, err := item.Question.ReadAnswer(typed)
			if err != nil {
				t.Fatalf("%s refused %q", item.Question.Kind, typed)
			}
			p.Items = append(p.Items, item)
			r.Responses[item.ID] = d.Response{Item: item.ID, Answer: answer, Points: item.Earn(answer)}
		}
		before := *p.Mark(r)
		fixed := rapid.SampledFrom(p.Items).Draw(t, "fixed")
		r.Responses[fixed.ID] = d.Response{Item: fixed.ID, Answer: fixed.Question.Key(), Points: fixed.Earn(fixed.Question.Key())}
		if fixed.Earn(fixed.Question.Key()) != fixed.Most() {
			t.Fatalf("the key of a %s does not earn everything", fixed.Question.Kind)
		}
		if after := *p.Mark(r); before < 0 || after > 100 || after < before {
			t.Fatalf("mark went from %d to %d", before, after)
		}
	})
}
