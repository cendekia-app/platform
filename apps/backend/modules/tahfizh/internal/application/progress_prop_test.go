package application

import (
	"testing"
	"time"

	"pgregory.net/rapid"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/tahfizh/internal/domain"
)

var heardOn = value.DayOf(time.Date(2027, 2, 12, 5, 0, 0, 0, time.UTC))

func TestVerseRoundTrip(t *testing.T) {
	t.Parallel()
	rapid.Check(t, func(t *rapid.T) {
		p := rapid.Int32Range(1, d.AllVerses).Draw(t, "position")
		if got := d.VerseAt(p).Position(); got != p {
			t.Fatalf("position %d came back as %d", p, got)
		}
	})
}

func deposits() *rapid.Generator[d.Deposit] {
	return rapid.Custom(func(t *rapid.T) d.Deposit {
		first := rapid.Int32Range(1, d.AllVerses).Draw(t, "first")
		return d.Deposit{
			On:      heardOn.AddDays(-rapid.IntRange(0, 300).Draw(t, "days ago")),
			Kind:    rapid.SampledFrom([]string{d.New, d.Revision, d.Earlier, d.Reading}).Draw(t, "kind"),
			Fluency: rapid.SampledFrom([]string{d.Fluent, d.Hesitant, d.Repeat}).Draw(t, "fluency"),
			Range:   d.Range{First: first, Last: min(first+rapid.Int32Range(0, 900).Draw(t, "more"), d.AllVerses)},
			Voided:  rapid.IntRange(0, 4).Draw(t, "voided") == 0,
		}
	})
}

// AC-001: the total equals counting verse by verse, whatever the order.
func TestSumCountsEachVerseOnce(t *testing.T) {
	t.Parallel()
	rapid.Check(t, func(t *rapid.T) {
		rows := rapid.SliceOfN(deposits(), 0, 12).Draw(t, "deposits")
		known := map[int32]bool{}
		for _, r := range rows {
			if r.Voided || r.Kind == d.Revision || r.Kind == d.Reading || r.Fluency == d.Repeat {
				continue
			}
			for p := r.First; p <= r.Last; p++ {
				known[p] = true
			}
		}
		got := d.Sum(rapid.Permutation(rows).Draw(t, "order"))
		if int(got.Verses) != len(known) {
			t.Fatalf("verses = %d, want %d", got.Verses, len(known))
		}
		var perJuz, complete int32
		for _, j := range got.Juz {
			perJuz += j.Memorised
			if j.Memorised > j.Size {
				t.Fatalf("juz %d holds %d of %d", j.Juz, j.Memorised, j.Size)
			}
			if j.Complete() {
				complete++
			}
		}
		if perJuz != got.Verses || complete != got.Complete {
			t.Fatalf("juz add up to %d verses and %d complete, want %d and %d", perJuz, complete, got.Verses, got.Complete)
		}
	})
}
