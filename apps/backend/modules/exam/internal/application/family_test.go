package application

import (
	"testing"

	"pgregory.net/rapid"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/exam/internal/domain"
)

// However the options are shuffled, a letter means the option of the final paper (BR-004).
func TestShufflingKeepsTheLetters(t *testing.T) {
	t.Parallel()
	rapid.Check(t, func(t *rapid.T) {
		texts := []string{"satu", "dua", "tiga", "empat", "lima", "enam"}[:rapid.IntRange(2, 6).Draw(t, "options")]
		asked := make([]Asked, rapid.IntRange(1, 20).Draw(t, "questions"))
		for i := range asked {
			asked[i] = Asked{Item: value.NewID(), Kind: rapid.SampledFrom([]string{d.Choice, d.Multiple, d.Statement, d.Match}).Draw(t, "kind"), Options: texts}
		}
		exam := PupilExam{Shuffled: rapid.Bool().Draw(t, "shuffled"), Seed: rapid.Int32Min(0).Draw(t, "seed")}
		seen := map[value.ID]bool{}
		for at, q := range arrangeFor(exam, asked) {
			seen[q.Item] = true
			if !exam.Shuffled && q.Item != asked[at].Item {
				t.Fatal("an exam that is not shuffled changed its order")
			}
			for i, letter := range q.Letters {
				if texts[letter[0]-'A'] != q.Options[i] {
					t.Fatalf("%s stands for %s, not %s", letter, texts[letter[0]-'A'], q.Options[i])
				}
				if (q.Kind == d.Statement || q.Kind == d.Match) && int(letter[0]-'A') != i {
					t.Fatalf("the lines of a %s moved", q.Kind)
				}
			}
		}
		if len(seen) != len(asked) {
			t.Fatalf("%d of %d questions", len(seen), len(asked))
		}
	})
}
