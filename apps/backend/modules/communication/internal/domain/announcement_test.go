package domain

import (
	"errors"
	"strings"
	"testing"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

func TestClean(t *testing.T) {
	t.Parallel()
	class := value.NewID()
	ok := Announcement{Title: "  Rapat \t \u202ewali murid\u200f ", Body: "Senin pukul 08.00\n\u202eDi aula\u0000 ", Audience: Class, Class: &class}
	got, err := ok.Clean()
	if err != nil || got.Title != "Rapat wali murid" || got.Body != "Senin pukul 08.00\nDi aula" {
		t.Errorf("cleaned to %q %q, %v", got.Title, got.Body, err)
	}
	for field, bad := range map[string]Announcement{
		"body.title":        {Title: "ab\u202e", Body: "x", Audience: School},
		"body.body":         {Title: "Judul", Body: strings.Repeat("é", 4001), Audience: School},
		"body.classGroupId": {Title: "Judul", Body: "x", Audience: Class},
	} {
		var e *FieldError
		if _, err := bad.Clean(); !errors.As(err, &e) || e.Field != field {
			t.Errorf("%s: %v", field, err)
		}
	}
}

func TestWithdrawalNote(t *testing.T) {
	t.Parallel()
	text := func(s string) *string { return &s }
	for name, c := range map[string]struct {
		status string
		note   *string
		want   string
		ok     bool
	}{
		"published":                       {Published, text(" Salah\ttanggal "), "Salah tanggal", true},
		"published without a reason":      {Published, nil, "", false},
		"published with nothing to read":  {Published, text("\u202e\u202e\u202e\u202e\u202e"), "", false},
		"published with two letters":      {Published, text(" ab  "), "", false},
		"a draft without a reason":        {Draft, nil, "", true},
		"a draft with an empty reason":    {Draft, text("     "), "", true},
		"a draft with a reason too short": {Draft, text(" ab  "), "", false},
	} {
		got, err := Announcement{Status: c.status}.WithdrawalNote(c.note)
		if (err == nil) != c.ok || (got == nil) != (c.want == "") || got != nil && *got != c.want {
			t.Errorf("%s: %v, %v", name, got, err)
		}
	}
}

func TestVisible(t *testing.T) {
	t.Parallel()
	own, other, author, reader := value.NewID(), value.NewID(), value.NewID(), value.NewID()
	homeroom := Reach{Classes: []value.ID{own}}
	for name, c := range map[string]struct {
		a     Announcement
		by    *value.ID
		reach Reach
		want  bool
	}{
		"published for the school":       {Announcement{Audience: School, Status: Published}, &reader, Reach{}, true},
		"draft for the school":           {Announcement{Audience: School, Status: Draft}, &reader, homeroom, false},
		"withdrawn for the staff":        {Announcement{Audience: Staff, Status: Withdrawn}, &reader, Reach{}, false},
		"own class":                      {Announcement{Audience: Class, Class: &own, Status: Draft}, &reader, homeroom, true},
		"another class":                  {Announcement{Audience: Class, Class: &other, Status: Published}, &reader, homeroom, false},
		"what one wrote last year":       {Announcement{Audience: Class, Class: &other, Status: Published, Author: author}, &author, Reach{}, true},
		"a board member without a staff": {Announcement{Audience: Staff, Status: Published}, nil, Reach{}, true},
		"the principal":                  {Announcement{Audience: Class, Class: &other, Status: Withdrawn}, &reader, Reach{All: true}, true},
	} {
		if got := c.a.Visible(c.by, c.reach); got != c.want {
			t.Errorf("%s: %v", name, got)
		}
	}
}
