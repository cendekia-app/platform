package application

import (
	"math/big"
	"testing"

	"pgregory.net/rapid"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// The average of report card scores is the exact mean, rounded half up to a hundredth, for any set of marks (BR-001).
func TestAveragesMatchTheExactMean(t *testing.T) {
	t.Parallel()
	rapid.Check(t, func(t *rapid.T) {
		pupils := make([]value.ID, rapid.IntRange(1, 4).Draw(t, "pupils"))
		scores := map[value.ID][]Scored{}
		held := map[value.ID]map[string][]int32{}
		for i := range pupils {
			pupils[i] = value.NewID()
			held[pupils[i]] = map[string][]int32{}
			for range rapid.IntRange(0, 12).Draw(t, "cards") {
				x := Scored{Subject: rapid.SampledFrom([]string{"IPA", "IPS", "Matematika"}).Draw(t, "subject"), Score: rapid.Int32Range(0, 100).Draw(t, "score")}
				scores[pupils[i]] = append(scores[pupils[i]], x)
				held[pupils[i]][x.Subject] = append(held[pupils[i]][x.Subject], x.Score)
			}
		}
		got := average(pupils, scores)
		for _, id := range pupils {
			for i, subject := range got.Subjects {
				all, mark := held[id][subject], got.Marks[id][i]
				if len(all) == 0 {
					if mark != nil {
						t.Fatalf("%s has no score and got %d", subject, *mark)
					}
					continue
				}
				sum := new(big.Rat)
				for _, s := range all {
					sum.Add(sum, big.NewRat(int64(s)*100, int64(len(all))))
				}
				// Half up: the only whole number in (mean - 1/2, mean + 1/2].
				gap := new(big.Rat).Sub(big.NewRat(int64(*mark), 1), sum)
				if gap.Cmp(big.NewRat(-1, 2)) <= 0 || gap.Cmp(big.NewRat(1, 2)) > 0 {
					t.Fatalf("mean of %v = %d hundredths, exactly %s", all, *mark, sum.FloatString(4))
				}
			}
		}
	})
}
