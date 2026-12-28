package domain

import "github.com/cendekia-app/platform/apps/backend/kernel/value"

// Goal is what a pupil should know by a day: verses by heart, how far they read, or both (FR-007).
type Goal struct {
	Learn *Range
	Read  *Bookmark
	By    value.Date
}

// Bookmark is a page of a book to reach.
type Bookmark struct {
	Book value.ID
	Page int32
}

// Aim builds a goal. A school may name surahs from the back, An-Nas to Al-A'la: that means those surahs as a whole.
func Aim(learn *Passage, read *Bookmark, by, today value.Date, books []Book) (Goal, error) {
	g := Goal{Read: read, By: by}
	switch {
	case learn == nil && read == nil:
		return g, &FieldError{"body.goal", "Isi target hafalan atau target membaca"}
	case by.Before(today):
		return g, &FieldError{"body.goal.by", "Pilih hari ini atau setelahnya"}
	}
	if learn != nil {
		p := *learn
		if p.First.Surah > p.Last.Surah && p.First.Position() > 0 && p.Last.Position() > 0 {
			p = Passage{First: Verse{Surah: p.Last.Surah, Ayah: 1}, Last: Verse{Surah: p.First.Surah, Ayah: Verses[p.First.Surah-1]}}
		}
		r, err := p.verses("body.goal.learn")
		if err != nil {
			return g, err
		}
		g.Learn = &r
	}
	if read != nil {
		if err := (Pages{Book: read.Book, First: read.Page, Last: read.Page}).check(books); err != nil {
			return g, &FieldError{"body.goal.read", "Halaman ini tidak ada di buku itu"}
		}
	}
	return g, nil
}
