// Package domain holds the rules of an intake: who may register, how a wave is ranked and when a seat is free.
package domain

import (
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/cendekia-app/platform/apps/backend/engines/form"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// Order is how a wave ranks its applications (BR-003).
type Order string

const (
	ByNumber Order = "registered"
	ByAge    Order = "age"
	ByScore  Order = "score"
)

type IntakeStatus string

const (
	IntakeDraft  IntakeStatus = "draft"
	IntakeOpen   IntakeStatus = "open"
	IntakeClosed IntakeStatus = "closed"
)

// Unique sorts a list of documents and names each once. It is never nil.
func Unique(documents []string) []string {
	out := append([]string{}, documents...)
	slices.Sort(out)
	return slices.Compact(out)
}

// Person is who did something and when. Account separates duties; Staff gives the name.
type Person struct {
	Account, Staff value.ID
	At             time.Time
}

// Year is the school year and grade level a wave fills.
type Year struct {
	ID         value.ID
	Name       string
	Ended      bool
	Grade      value.ID
	GradeName  string
	FirstGrade bool
	Untested   bool // no test and no mark may decide about these children (0059/FR-015)
}

// Intake is one wave (gelombang) with its own seats and order.
type Intake struct {
	ID               value.ID
	Name             string
	Year             Year
	OpensOn, EndsOn  value.Date
	Seats            int32
	Order            Order
	Audience         Audience
	Documents        []string // asked at registration
	LaterDocuments   []string // asked at re-registration (0059/FR-006)
	Track            string   // the name of this track in a wave with several (0059/FR-004)
	Form             Form
	Language         string // of the questions: id or en
	Information      string // what families read about costs and contact
	Steps            []Step
	Status           IntakeStatus
	Version          int32
	Made             Person
	Opened, Closed   *Person
	Counts           Counts
	WaitingSelection bool
	Moves            []SeatMove // only when one wave is read
}

// Counts are the applications of a wave by where they stand today.
type Counts struct {
	Registered, Ready, Offered, Reserve, Accepted, Enrolled, Expired, Withdrawn, Declined int32
}

// Held are the seats somebody has.
func (c Counts) Held() int32 { return c.Offered + c.Accepted + c.Enrolled }

// Free are the seats nobody has.
func (i Intake) Free() int32 { return max(0, i.Seats-i.Counts.Held()) }

// Check refuses a wave that cannot run (FR-001). The catalogue holds the questions it may ask.
func (i *Intake) Check(today value.Date, catalogue []form.Part) error {
	i.Name = strings.Join(strings.Fields(i.Name), " ")
	switch {
	case i.Name == "" || utf8.RuneCountInString(i.Name) > 80:
		return &FieldError{"body.name", "Isi nama gelombang, paling panjang 80 karakter"}
	case i.EndsOn.Before(i.OpensOn):
		return &FieldError{"body.endsOn", "Hari terakhir tidak boleh sebelum hari pertama"}
	case i.EndsOn.Before(today):
		return &FieldError{"body.endsOn", "Hari terakhir sudah lewat"}
	case i.Year.Ended:
		return ErrYearEnded
	case i.Audience != Everyone && i.Audience != OwnPupils:
		return &FieldError{"body.audience", "Pilih untuk siapa gelombang ini"}
	case i.Order == ByScore && i.Year.Untested:
		return ErrScoreForbidden
	}
	if err := i.checkSteps(); err != nil {
		return err
	}
	if err := i.checkPapers(); err != nil {
		return err
	}
	return i.checkForm(catalogue)
}

func (i *Intake) checkPapers() error {
	i.Documents, i.LaterDocuments = Unique(i.Documents), Unique(i.LaterDocuments)
	known := append(slices.Clone(Papers), OwnPapers[:min(len(i.Form.OwnPapers), len(OwnPapers))]...)
	for _, d := range i.Documents {
		if !slices.Contains(known, d) || slices.Contains(i.LaterDocuments, d) {
			return &FieldError{"body.documents", "Pilih setiap berkas satu kali dari daftar"}
		}
	}
	for _, d := range i.LaterDocuments {
		if !slices.Contains(known, d) {
			return &FieldError{"body.laterDocuments", "Pilih setiap berkas satu kali dari daftar"}
		}
	}
	return nil
}

func (i *Intake) checkForm(catalogue []form.Part) error {
	var err error
	if i.Track, err = line(i.Track, "body.track", "", maxTrack); err != nil {
		return err
	}
	if i.Language == "" {
		i.Language = "id"
	}
	if i.Language != "id" && i.Language != "en" {
		return &FieldError{"body.language", "Pilih bahasa formulir"}
	}
	info, ok := form.CleanText(i.Information, true)
	if !ok || utf8.RuneCountInString(info) > maxInfo {
		return &FieldError{"body.information", "Tulis paling banyak 2.000 huruf"}
	}
	i.Information = info
	return i.Form.check(catalogue)
}

// Open starts the wave (FR-002, BR-002).
func (i *Intake) Open(by Person, catalogue []form.Part) error {
	today := value.DayOf(by.At)
	switch {
	case i.Status != IntakeDraft:
		return ErrIntakeState
	case i.Made.Account == by.Account || i.Made.Staff == by.Staff:
		return ErrSamePerson
	case i.EndsOn.Before(today):
		return ErrIntakeDay
	}
	i.Status, i.Opened = IntakeOpen, &by
	return i.Check(today, catalogue)
}

// Close stops registration. Offers and reserves carry on.
func (i *Intake) Close(by Person) error {
	if i.Status != IntakeOpen {
		return ErrIntakeState
	}
	i.Status, i.Closed = IntakeClosed, &by
	return nil
}

// Accepts reports whether the wave takes a new application on a day.
func (i Intake) Accepts(day value.Date) error {
	if i.Status != IntakeOpen {
		return ErrIntakeState
	}
	if day.Before(i.OpensOn) || day.After(i.EndsOn) {
		return ErrIntakeDay
	}
	return nil
}

// OnlineRoom is how many submissions of a wave may wait at once (0039/BR-003).
func (i Intake) OnlineRoom() int { return max(200, 20*int(i.Seats)) }

// Decidable reports whether a decision may be proposed on a day. An order that compares everyone needs everyone.
func (i Intake) Decidable(day value.Date) error {
	switch {
	case i.Status == IntakeDraft:
		return ErrIntakeState
	case i.WaitingSelection:
		return ErrWaiting
	case i.Order != ByNumber && i.Accepts(day) == nil:
		return ErrTooEarly
	}
	return nil
}
