package domain

import (
	"regexp"
	"strings"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// Book is a title. The library lends its copies.
type Book struct {
	ID                                                   value.ID
	Title, Authors, Publisher, ISBN, CallNumber, Subject string
	Year                                                 int32 // zero when unknown
	Lendable                                             bool
	Version                                              int32
}

// Clean trims the texts. A book needs a title.
func (b Book) Clean() (Book, error) {
	for _, text := range []*string{&b.Title, &b.Authors, &b.Publisher, &b.ISBN, &b.CallNumber, &b.Subject} {
		*text = strings.TrimSpace(*text)
	}
	if b.Title == "" {
		return b, &FieldError{"body.title", "Isi judul buku"}
	}
	return b, nil
}

// States of a copy. Only an available copy is lent.
const (
	Available = "available"
	Lost      = "lost"
	Damaged   = "damaged"
	Withdrawn = "withdrawn"
)

// Copy is one book on the shelf, known by the code on it.
type Copy struct {
	ID, Book value.ID
	Code     string
	State    string
	Version  int32
}

var codePattern = regexp.MustCompile(`^[A-Z0-9][A-Z0-9./-]{0,31}$`)

// Code is a copy's code as the library keeps it. Capitals do not matter, and neither does the space a reader may add.
func Code(raw string) (string, bool) {
	code := strings.ToUpper(strings.TrimSpace(raw))
	return code, codePattern.MatchString(code)
}
