package domain

import (
	"cmp"
	"slices"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// How many pupils each part of an analysis needs before it says anything (BR-005).
const (
	groupsFrom  = 10
	optionsFrom = 20
	manyPupils  = 100
)

// OptionUse is how often one answer was given.
type OptionUse struct {
	Letter  string
	Correct bool
	Pupils  int32
	// Idle marks a wrong option that misled almost nobody.
	Idle bool
}

// ItemFacts is what a class did with one question. Shares are whole percentages.
type ItemFacts struct {
	Item value.ID
	// Earned is the share of the possible points: the easier the question, the higher.
	Earned int32
	Level  string
	// Separation is the share of the upper group minus the lower, nil under ten pupils.
	Separation *int32
	Weak       bool
	Options    []OptionUse
	Blank      int32
}

type Analysis struct {
	Pupils, Average, Lowest, Highest int32
	Items                            []ItemFacts
}

func share(part, whole int32) int32 {
	if whole == 0 {
		return 0
	}
	return (200*part + whole) / (2 * whole)
}

func level(earned int32) string {
	switch {
	case earned < 30:
		return "hard"
	case earned > 70:
		return "easy"
	default:
		return "medium"
	}
}

// Analyse looks at the pupils with a mark. An empty analysis means there are none yet.
func (p Paper) Analyse(results []Result) Analysis {
	type scored struct {
		Result
		mark, points int32
	}
	var rows []scored
	var sum int32
	for _, r := range results {
		mark := p.Mark(r)
		if mark == nil {
			continue
		}
		s := scored{Result: r, mark: *mark}
		for _, x := range r.Responses {
			s.points += x.Points
		}
		sum += s.mark
		rows = append(rows, s)
	}
	n := int32(len(rows)) //nolint:gosec // At most the pupils of a school.
	if n == 0 {
		return Analysis{}
	}
	slices.SortFunc(rows, func(a, b scored) int {
		return cmp.Or(cmp.Compare(b.points, a.points), cmp.Compare(a.Student.String(), b.Student.String()))
	})
	out := Analysis{Pupils: n, Average: (2*sum + n) / (2 * n), Highest: rows[0].mark, Lowest: rows[n-1].mark, Items: make([]ItemFacts, len(p.Items))}
	group := n / 2
	if n >= manyPupils {
		group = (27*n + 50) / 100
	}
	for at, item := range p.Items {
		earned := func(from []scored) int32 {
			var points int32
			for _, r := range from {
				points += r.Responses[item.ID].Points
			}
			return share(points, item.Most()*int32(len(from))) //nolint:gosec // At most the pupils of a school.
		}
		f := ItemFacts{Item: item.ID, Earned: earned(rows)}
		f.Level = level(f.Earned)
		if n >= groupsFrom {
			gap := earned(rows[:group]) - earned(rows[n-group:])
			f.Separation, f.Weak = &gap, gap < 20
		}
		f.Options, f.Blank = uses(item.Question, n, func(yield func(string)) {
			for _, r := range rows {
				yield(r.Responses[item.ID].Answer)
			}
		})
		out.Items[at] = f
	}
	return out
}

// uses counts the options of a choice. Other kinds only count what was left blank.
func uses(q Question, pupils int32, answers func(func(string))) ([]OptionUse, int32) {
	var out []OptionUse
	if q.Kind == Choice || q.Kind == Multiple {
		for i, o := range q.Content.Options {
			out = append(out, OptionUse{Letter: string(letter(i)), Correct: o.Correct})
		}
	}
	var blank int32
	answers(func(a string) {
		if a == Blank {
			blank++
			return
		}
		for i := range out {
			if slices.Contains([]byte(a), out[i].Letter[0]) {
				out[i].Pupils++
			}
		}
	})
	for i := range out {
		out[i].Idle = pupils >= optionsFrom && !out[i].Correct && out[i].Pupils*100 < pupils*5
	}
	return out, blank
}
