package domain

import (
	"cmp"
	"slices"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// JuzState is what a pupil knows of one juz.
type JuzState struct {
	Juz             int32
	Memorised, Size int32 // verses
	Revised         *value.Date
}

// Complete reports whether every verse of the juz is memorised.
func (j JuzState) Complete() bool { return j.Memorised == j.Size }

// Progress is what the deposits of a pupil add up to (FR-003).
type Progress struct {
	Verses   int32
	Complete int32 // juz
	Juz      [Juz]JuzState
	Visit    *value.Date // the last day anybody heard the pupil
	Last     *Deposit    // the newest from memory, Earlier left out
	Next     *Verse      // where new memorisation goes on; nil without a start or when nothing is left
	known    []Range
}

// Known counts the memorised verses of a range, and how many it has.
func (p Progress) Known(of Range) (known, size int32) {
	for _, r := range p.known {
		known += r.overlap(of)
	}
	return known, of.size()
}

// Sum adds up deposits in any order. Voided ones count for nothing.
func Sum(deposits []Deposit) Progress {
	counted := slices.DeleteFunc(slices.Clone(deposits), func(d Deposit) bool { return d.Voided })
	known, revised := memorised(counted), revisions(counted)
	p := Progress{known: known}
	for _, r := range known {
		p.Verses += r.size()
	}
	for i := range p.Juz {
		number := int32(i) + 1 //nolint:gosec // 1 to 30
		whole := JuzRange(number)
		state := JuzState{Juz: number, Size: whole.size(), Revised: revised[i]}
		for _, r := range known {
			state.Memorised += r.overlap(whole)
		}
		if state.Complete() {
			p.Complete++
		}
		p.Juz[i] = state
	}
	if visit := newest(counted, func(d Deposit) bool { return d.Kind != Earlier }); visit != nil {
		p.Visit = &visit.On
	}
	p.Last = newest(counted, func(d Deposit) bool { return d.Kind == New || d.Kind == Revision })
	start := newest(counted, func(d Deposit) bool { return d.Kind == New })
	if start == nil {
		start = newest(counted, func(d Deposit) bool { return d.Kind == Earlier })
	}
	p.Next = next(start, known)
	return p
}

// memorised is every verse the deposits add, each once.
func memorised(deposits []Deposit) []Range {
	var out []Range
	for _, d := range deposits {
		if d.adds() {
			out = append(out, d.Range)
		}
	}
	return union(out)
}

// revisions is the last day each juz was revised, in whole or in part.
func revisions(deposits []Deposit) [Juz]*value.Date {
	var out [Juz]*value.Date
	for _, d := range deposits {
		if d.Kind != Revision {
			continue
		}
		for i := range out {
			if d.overlap(JuzRange(int32(i)+1)) > 0 && (out[i] == nil || out[i].Before(d.On)) { //nolint:gosec // 0 to 29
				out[i] = &d.On
			}
		}
	}
	return out
}

// newest is the latest deposit that fits, or nil.
func newest(deposits []Deposit, fits func(Deposit) bool) *Deposit {
	var out *Deposit
	for i := range deposits {
		if d := &deposits[i]; fits(*d) && later(d, out) {
			out = d
		}
	}
	return out
}

// next repeats the verses that did not go well, and otherwise goes on after the last one. Many pupils learn juz 30 from
// An-Nas back, so where the following verse is known already they go on in the nearest surah before it.
func next(d *Deposit, known []Range) *Verse {
	switch {
	case d == nil:
		return nil
	case d.Fluency == Repeat:
		return new(VerseAt(d.First))
	case d.Last < AllVerses && missing(known, Range{First: d.Last + 1, Last: d.Last + 1}) != 0:
		return new(VerseAt(d.Last + 1))
	}
	for surah := VerseAt(d.Last).Surah; surah > 0; surah-- {
		if p := missing(known, Range{First: before[surah-1] + 1, Last: before[surah]}); p != 0 {
			return new(VerseAt(p))
		}
	}
	return nil
}

// missing is the first verse of a range that is in none of the known ones, or 0. Known ranges are sorted and apart.
func missing(known []Range, of Range) int32 {
	p := of.First
	for _, r := range known {
		if r.First <= p && p <= r.Last {
			p = r.Last + 1
		}
	}
	if p > of.Last {
		return 0
	}
	return p
}

func later(d, than *Deposit) bool {
	return than == nil || newer(d.On, d.RecordedAt, than.On, than.RecordedAt)
}

// newer compares two records by their day, and those of one day by when they were written.
func newer(on value.Date, at time.Time, than value.Date, thanAt time.Time) bool {
	return than.Before(on) || than == on && thanAt.Before(at)
}

// union joins ranges that touch or overlap.
func union(ranges []Range) []Range {
	slices.SortFunc(ranges, func(a, b Range) int { return cmp.Compare(a.First, b.First) })
	var out []Range
	for _, r := range ranges {
		if n := len(out); n > 0 && r.First <= out[n-1].Last+1 {
			out[n-1].Last = max(out[n-1].Last, r.Last)
			continue
		}
		out = append(out, r)
	}
	return out
}
