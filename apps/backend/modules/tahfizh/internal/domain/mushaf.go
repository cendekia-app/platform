// Package domain holds the rules of memorising the Quran: which verses a pupil knows, what was heard and what was
// examined (spec 0061).
package domain

import (
	"sort"
	"strconv"
)

// Juz is the number of juz.
const Juz = 30

// Verses counts the verses of each surah.
var Verses = [114]int32{
	7, 286, 200, 176, 120, 165, 206, 75, 129, 109, 123, 111, 43, 52, 99, 128, 111, 110, 98, 135, 112, 78, 118, 64, 77, 227, 93, 88, 69, 60,
	34, 30, 73, 54, 45, 83, 182, 88, 75, 85, 54, 53, 89, 59, 37, 35, 38, 29, 18, 45, 60, 49, 62, 55, 78, 96, 29, 22, 24, 13,
	14, 11, 11, 18, 12, 12, 30, 52, 52, 44, 28, 28, 20, 56, 40, 31, 50, 40, 46, 42, 29, 19, 36, 25, 22, 17, 19, 26, 30, 20,
	15, 21, 11, 8, 8, 19, 5, 8, 8, 11, 11, 8, 3, 9, 5, 4, 7, 3, 6, 3, 5, 4, 5, 6,
}

// Verse is a verse as a person names it.
type Verse struct{ Surah, Ayah int32 }

func (v Verse) String() string { return strconv.Itoa(int(v.Surah)) + ":" + strconv.Itoa(int(v.Ayah)) }

// juzStarts are those of the Indonesian standard mushaf: table 2 of the ministry's guide for checking a mushaf (LPMQ).
// Juz 4, 7, 11, 20, 21 and 23 start elsewhere in the Madinah mushaf.
var juzStarts = [Juz]Verse{
	{1, 1}, {2, 142}, {2, 253}, {3, 92}, {4, 24}, {4, 148}, {5, 83}, {6, 111}, {7, 88}, {8, 41},
	{9, 94}, {11, 6}, {12, 53}, {15, 1}, {17, 1}, {18, 75}, {21, 1}, {23, 1}, {25, 21}, {27, 60},
	{29, 45}, {33, 31}, {36, 22}, {39, 32}, {41, 47}, {46, 1}, {51, 31}, {58, 1}, {67, 1}, {78, 1},
}

// before[i] counts the verses of the surahs before surah i+1.
var before = func() (sums [115]int32) {
	for i, n := range Verses {
		sums[i+1] = sums[i] + n
	}
	return sums
}()

// AllVerses is the number of verses.
var AllVerses = before[114]

// Position is the place of a verse from 1 to AllVerses, or 0 for a verse that does not exist.
func (v Verse) Position() int32 {
	if v.Surah < 1 || v.Surah > 114 || v.Ayah < 1 || v.Ayah > Verses[v.Surah-1] {
		return 0
	}
	return before[v.Surah-1] + v.Ayah
}

// VerseAt is the verse at a position from 1 to AllVerses.
func VerseAt(position int32) Verse {
	surah := sort.Search(114, func(i int) bool { return before[i+1] >= position })
	return Verse{Surah: int32(surah) + 1, Ayah: position - before[surah]} //nolint:gosec // surah is at most 113
}

// Range runs from the first to the last verse, both included.
type Range struct{ First, Last int32 }

// JuzRange is the verses of a juz from 1 to 30.
func JuzRange(juz int32) Range {
	r := Range{First: juzStarts[juz-1].Position(), Last: AllVerses}
	if juz < Juz {
		r.Last = juzStarts[juz].Position() - 1
	}
	return r
}

func (r Range) size() int32 { return max(r.Last-r.First+1, 0) }

func (r Range) overlap(o Range) int32 {
	return Range{First: max(r.First, o.First), Last: min(r.Last, o.Last)}.size()
}
