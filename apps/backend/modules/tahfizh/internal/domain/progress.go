package domain

import (
	"cmp"
	"slices"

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
	Last     *Deposit // the newest that counts as a visit, of any kind but Earlier
	Next     *Verse   // where new memorisation goes on; nil at the end of the Quran
}

// Sum adds up deposits in any order. Voided ones count for nothing.
func Sum(deposits []Deposit) Progress {
	counted := slices.DeleteFunc(slices.Clone(deposits), func(d Deposit) bool { return d.Voided })
	known, revised := memorised(counted), revisions(counted)
	var p Progress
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
	p.Last = newest(counted, func(d Deposit) bool { return d.Kind != Earlier })
	p.Next = next(newest(counted, func(d Deposit) bool { return d.Kind == New }))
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

// next repeats the verses that did not go well, and otherwise goes on after the last one.
func next(d *Deposit) *Verse {
	switch {
	case d == nil:
		return nil
	case d.Fluency == Repeat:
		v := VerseAt(d.First)
		return &v
	case d.Last == AllVerses:
		return nil
	}
	v := VerseAt(d.Last + 1)
	return &v
}

func later(d, than *Deposit) bool {
	return than == nil || than.On.Before(d.On) || than.On == d.On && than.RecordedAt.Before(d.RecordedAt)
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
