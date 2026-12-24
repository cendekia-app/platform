package domain_test

import (
	"errors"
	"testing"
	"time"

	"pgregory.net/rapid"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/tahfizh/internal/domain"
)

var today = value.DateFromUTC(time.Date(2027, 1, 20, 0, 0, 0, 0, time.UTC))

func TestMushaf(t *testing.T) {
	t.Parallel()
	if domain.AllVerses != 6236 {
		t.Fatalf("verses = %d, want 6236", domain.AllVerses)
	}
	next := int32(1)
	for juz := int32(1); juz <= domain.Juz; juz++ {
		r := domain.JuzRange(juz)
		if r.First != next || r.Last < r.First {
			t.Fatalf("juz %d runs from %d to %d, want it to start at %d", juz, r.First, r.Last, next)
		}
		next = r.Last + 1
	}
	if next != domain.AllVerses+1 {
		t.Fatalf("juz end at %d", next-1)
	}
	for _, c := range []struct {
		juz  int32
		last domain.Verse
	}{{3, domain.Verse{Surah: 3, Ayah: 91}}, {6, domain.Verse{Surah: 5, Ayah: 82}}, {10, domain.Verse{Surah: 9, Ayah: 93}}, {19, domain.Verse{Surah: 27, Ayah: 59}}, {20, domain.Verse{Surah: 29, Ayah: 44}}, {22, domain.Verse{Surah: 36, Ayah: 21}}} {
		if got := domain.VerseAt(domain.JuzRange(c.juz).Last); got != c.last {
			t.Errorf("juz %d ends at %s, want %s as printed in the MSI", c.juz, got, c.last)
		}
	}
}

func TestVerseRoundTrip(t *testing.T) {
	t.Parallel()
	rapid.Check(t, func(t *rapid.T) {
		p := rapid.Int32Range(1, domain.AllVerses).Draw(t, "position")
		if got := domain.VerseAt(p).Position(); got != p {
			t.Fatalf("position %d came back as %d", p, got)
		}
	})
}

// AC-002
func TestHeard(t *testing.T) {
	t.Parallel()
	v := func(surah, ayah int32) domain.Verse { return domain.Verse{Surah: surah, Ayah: ayah} }
	for name, c := range map[string]struct {
		first, last domain.Verse
		on          value.Date
		kind        string
		field       string
		err         error
	}{
		"one surah":                {first: v(112, 1), last: v(112, 4)},
		"several surahs":           {first: v(78, 1), last: v(114, 6)},
		"verse 8 of Al-Fatihah":    {first: v(1, 1), last: v(1, 8), field: "body.last"},
		"surah 115":                {first: v(115, 1), last: v(115, 1), field: "body.first"},
		"backwards":                {first: v(2, 10), last: v(2, 9), field: "body.last"},
		"tomorrow":                 {first: v(1, 1), last: v(1, 7), on: today.AddDays(1), err: domain.ErrClosedDay},
		"30 days ago":              {first: v(1, 1), last: v(1, 7), on: today.AddDays(-30)},
		"31 days ago":              {first: v(1, 1), last: v(1, 7), on: today.AddDays(-31), err: domain.ErrClosedDay},
		"known for a year already": {first: v(1, 1), last: v(1, 7), on: today.AddDays(-400), kind: domain.Earlier},
	} {
		if c.on.IsZero() {
			c.on = today
		}
		if c.kind == "" {
			c.kind = domain.New
		}
		_, err := domain.Heard(domain.Deposit{On: c.on, Kind: c.kind, Fluency: domain.Fluent}, c.first, c.last, today)
		var field *domain.FieldError
		switch {
		case c.field != "" && (!errors.As(err, &field) || field.Field != c.field):
			t.Errorf("%s: error = %v, want one at %s", name, err, c.field)
		case c.field == "" && !errors.Is(err, c.err):
			t.Errorf("%s: error = %v, want %v", name, err, c.err)
		}
	}
}

func deposits() *rapid.Generator[domain.Deposit] {
	return rapid.Custom(func(t *rapid.T) domain.Deposit {
		first := rapid.Int32Range(1, domain.AllVerses).Draw(t, "first")
		return domain.Deposit{
			On:      today.AddDays(-rapid.IntRange(0, 300).Draw(t, "days ago")),
			Kind:    rapid.SampledFrom([]string{domain.New, domain.Revision, domain.Earlier}).Draw(t, "kind"),
			Fluency: rapid.SampledFrom([]string{domain.Fluent, domain.Hesitant, domain.Repeat}).Draw(t, "fluency"),
			Range:   domain.Range{First: first, Last: min(first+rapid.Int32Range(0, 900).Draw(t, "more"), domain.AllVerses)},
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
		for _, d := range rows {
			if d.Voided || d.Kind == domain.Revision || d.Fluency == domain.Repeat {
				continue
			}
			for p := d.First; p <= d.Last; p++ {
				known[p] = true
			}
		}
		got := domain.Sum(rapid.Permutation(rows).Draw(t, "order"))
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

func TestSum(t *testing.T) {
	t.Parallel()
	juz30 := domain.JuzRange(30)
	got := domain.Sum([]domain.Deposit{
		{On: today.AddDays(-3), Kind: domain.New, Fluency: domain.Fluent, Range: juz30},
		{On: today.AddDays(-1), Kind: domain.Revision, Fluency: domain.Repeat, Range: juz30},
	})
	if got.Complete != 1 || got.Verses != 564 || got.Next != nil {
		t.Fatalf("juz 30 gives %d juz, %d verses, next %v", got.Complete, got.Verses, got.Next)
	}
	if got.Last.Kind != domain.Revision || got.Juz[29].Revised == nil || *got.Juz[29].Revised != today.AddDays(-1) || got.Juz[28].Revised != nil {
		t.Fatalf("last = %+v, revised = %v", got.Last, got.Juz[29].Revised)
	}
	first := domain.Range{First: domain.Verse{Surah: 2, Ayah: 1}.Position(), Last: domain.Verse{Surah: 2, Ayah: 5}.Position()}
	if next := domain.Sum([]domain.Deposit{{On: today, Kind: domain.New, Fluency: domain.Hesitant, Range: first}}).Next; *next != (domain.Verse{Surah: 2, Ayah: 6}) {
		t.Fatalf("next = %s, want 2:6", next)
	}
	if next := domain.Sum([]domain.Deposit{{On: today, Kind: domain.New, Fluency: domain.Repeat, Range: first}}).Next; *next != (domain.Verse{Surah: 2, Ayah: 1}) {
		t.Fatalf("next = %s, want 2:1 again", next)
	}
}
