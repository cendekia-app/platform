// Package domain holds the rules of an announcement: what it says, who it is for and when it may change.
package domain

import (
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

var (
	ErrOff         = errors.New("communication: not switched on for this unit")
	ErrNotFound    = errors.New("communication: not found")
	ErrForbidden   = errors.New("communication: not for this audience")
	ErrState       = errors.New("communication: the announcement is no longer in that state")
	ErrNoStaff     = errors.New("communication: the caller has no staff record")
	ErrKeyReused   = errors.New("communication: submission key used for another announcement")
	ErrUnavailable = errors.New("communication: source unavailable")
)

// VersionError refuses a write from an old version.
type VersionError struct{ Current int32 }

func (e *VersionError) Error() string {
	return fmt.Sprintf("communication: record is at version %d", e.Current)
}

// FieldError names the field a person has to change.
type FieldError struct{ Field, Message string }

func (e *FieldError) Error() string { return e.Field + ": " + e.Message }

// Who an announcement is for.
const (
	Staff  = "staff"
	School = "school"
	Class  = "class"
)

const (
	Draft     = "draft"
	Published = "published"
	Withdrawn = "withdrawn"
)

type Announcement struct {
	ID                    value.ID
	Title, Body, Audience string
	Class                 *value.ID
	ClassName             *string
	Status                string
	Author                value.ID
	PublishedBy           *value.ID
	PublishedAt           *time.Time
	WithdrawnBy           *value.ID
	WithdrawnAt           *time.Time
	Note                  *string
	Version               int32
	CreatedAt             time.Time
}

// plain drops everything invisible except line breaks and makes a tab a space (BR-003).
func plain(text string) string {
	return strings.TrimSpace(strings.Map(func(r rune) rune {
		switch {
		case r == '\t':
			return ' '
		case r != '\n' && (unicode.IsControl(r) || unicode.Is(unicode.Bidi_Control, r)):
			return -1
		}
		return r
	}, text))
}

// Clean trims what a person typed and checks it. The title is one line; the body keeps its line breaks.
func (a Announcement) Clean() (Announcement, error) {
	a.Title, a.Body = strings.Join(strings.Fields(plain(a.Title)), " "), plain(a.Body)
	switch n := utf8.RuneCountInString(a.Title); {
	case n < 3 || n > 120:
		return a, &FieldError{"body.title", "Judul berisi 3 sampai 120 karakter"}
	case a.Body == "" || utf8.RuneCountInString(a.Body) > 4000:
		return a, &FieldError{"body.body", "Isi berisi 1 sampai 4.000 karakter"}
	case (a.Audience == Class) != (a.Class != nil):
		return a, &FieldError{"body.classGroupId", "Pilih kelas penerima"}
	}
	return a, nil
}

// WithdrawalNote cleans the reason for a withdrawal. A published announcement needs one, a draft may go without (FR-004).
func (a Announcement) WithdrawalNote(note *string) (*string, error) {
	text := ""
	if note != nil {
		text = plain(*note)
	}
	switch n := utf8.RuneCountInString(text); {
	case n == 0 && a.Status == Draft:
		return nil, nil //nolint:nilnil // No reason is an answer for a draft.
	case n < 5:
		return nil, &FieldError{"body.reason", "Tulis alasan menarik pengumuman, paling sedikit 5 huruf"}
	}
	return &text, nil
}

// Reach is where a person may write: the whole unit, or some classes.
type Reach struct {
	All     bool
	Classes []value.ID
}

// Covers tells whether the audience lies inside the reach. Only someone with the whole unit addresses more than a class.
func (r Reach) Covers(audience string, class *value.ID) bool {
	if r.All {
		return true
	}
	if audience != Class || class == nil {
		return false
	}
	for _, c := range r.Classes {
		if c == *class {
			return true
		}
	}
	return false
}

// Visible tells whether someone reads the announcement: whoever may write to its audience reads it in every state, and
// the rest of the staff reads what is published for the staff or the school.
func (a Announcement) Visible(reader *value.ID, r Reach) bool {
	if r.Covers(a.Audience, a.Class) || reader != nil && *reader == a.Author {
		return true
	}
	return a.Status == Published && a.Audience != Class
}
