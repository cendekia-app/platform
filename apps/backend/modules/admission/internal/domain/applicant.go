package domain

import (
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

type Status string

const (
	Registered Status = "registered"
	Offered    Status = "offered"
	Reserve    Status = "reserve"
	Accepted   Status = "accepted"
	Enrolled   Status = "enrolled"
	Declined   Status = "declined"
	Withdrawn  Status = "withdrawn"
	Expired    Status = "expired" // never stored: an offer whose last day passed
)

// MaxScore is 100 with two decimals.
const MaxScore = 100_00

// Child and Guardian are what the office writes down at the counter.
type Child struct {
	Name, Gender           string
	BirthDate              value.Date
	BirthPlace, NISN, From string // From is the previous school; each is empty when not given
}

type Guardian struct{ Name, Relationship, Phone string }

// Application is one child in one wave.
type Application struct {
	ID, Intake   value.ID
	Number       int32
	Status       Status
	Child        Child
	Guardian     Guardian
	ConsentAt    time.Time
	Applied      *time.Time // when the family applied online; nil at the counter
	Submission   *value.ID  // what the family sent online; it holds the answers
	Seen         []string
	Score        *int32     // hundredths, 0 to MaxScore
	Settled      []StepKind // the steps that are over: done or waived
	Sittings     []Sitting  // where the child was placed; only read with one application, like Results and History
	Results      []Result
	ReservePlace *int32
	OfferUntil   *value.Date
	DecidedOn    *value.Date // the day of the offer, the reserve place or the no
	Agreed       []Agreement // only read with one application, and for children with a seat
	Open         *int        // what is still missing at re-registration; nil unless the child has a seat
	Student      *value.ID
	Version      int32
	Made         Person
	Erased       bool
	History      []Event
}

// Event is one change of an application. Reason is empty when none was given.
type Event struct {
	From, To Status
	By       Person
	Reason   string
}

var (
	nisnPattern  = regexp.MustCompile(`^[0-9]{10}$`)
	phonePattern = regexp.MustCompile(`^\+62[1-9][0-9]{7,11}$`)
)

func line(raw, field, missing string, limit int) (string, error) {
	v := strings.Join(strings.Fields(raw), " ")
	switch {
	case v == "" && missing != "":
		return "", &FieldError{field, missing}
	case strings.ContainsFunc(v, unicode.IsControl):
		return "", &FieldError{field, "Teks tidak boleh berisi karakter kendali"}
	case utf8.RuneCountInString(v) > limit:
		return "", &FieldError{field, "Teks terlalu panjang"}
	}
	return v, nil
}

// NameKey compares names without case or spacing.
func NameKey(name string) string { return strings.ToLower(strings.Join(strings.Fields(name), " ")) }

// Check tidies the application and refuses what does not fit (FR-003).
func (a *Application) Check(today value.Date) error {
	if a.Score != nil && (*a.Score < 0 || *a.Score > MaxScore) {
		return &FieldError{"body.score", "Nilai antara 0 dan 100"}
	}
	return CheckDetails(&a.Child, &a.Guardian, today)
}

// CheckDetails tidies what the office or the family wrote down and refuses what people would refuse later.
func CheckDetails(child *Child, guardian *Guardian, today value.Date) error {
	for _, f := range []struct {
		value          *string
		field, missing string
		limit          int
	}{
		{&child.Name, "body.child.name", "Isi nama anak", 150},
		{&child.BirthPlace, "body.child.birthPlace", "", 100},
		{&child.From, "body.child.previousSchool", "", 200},
		{&guardian.Name, "body.guardian.name", "Isi nama wali", 150},
	} {
		v, err := line(*f.value, f.field, f.missing, f.limit)
		if err != nil {
			return err
		}
		*f.value = v
	}
	return checkIdentity(*child, *guardian, today)
}

func checkIdentity(child Child, guardian Guardian, today value.Date) error {
	born := child.BirthDate
	switch {
	case child.Gender != "male" && child.Gender != "female":
		return &FieldError{"body.child.gender", "Pilih jenis kelamin"}
	case born.After(today) || born.Before(today.AddDays(-30*366)):
		return &FieldError{"body.child.birthDate", "Periksa tanggal lahir"}
	case child.NISN != "" && !nisnPattern.MatchString(child.NISN):
		return &FieldError{"body.child.nisn", "NISN terdiri dari 10 angka"}
	case !slices.Contains([]string{"father", "mother", "guardian", "other"}, guardian.Relationship):
		return &FieldError{"body.guardian.relationship", "Pilih hubungan wali dengan anak"}
	case !phonePattern.MatchString(guardian.Phone):
		return &FieldError{"body.guardian.phone", "Periksa nomor HP wali"}
	}
	return nil
}

// StatusOn is the status a reader sees: an offer whose last day passed has expired.
func (a Application) StatusOn(day value.Date) Status {
	if a.Status == Offered && a.OfferUntil != nil && day.After(*a.OfferUntil) {
		return Expired
	}
	return a.Status
}

// AppliedAt is when the family applied, online or at the counter.
func (a Application) AppliedAt() time.Time {
	if a.Applied != nil {
		return *a.Applied
	}
	return a.Made.At
}

// Owner is the record that holds the answers of the family.
func (a Application) Owner() Owner {
	if a.Submission != nil {
		return Owner{Submission: a.Submission}
	}
	return Owner{Application: &a.ID}
}

// Live reports whether the application still asks for a place.
func (a Application) Live(day value.Date) bool {
	switch a.StatusOn(day) {
	case Registered, Offered, Reserve, Accepted, Enrolled:
		return true
	case Declined, Withdrawn, Expired:
	}
	return false
}

// Ready reports whether the application can be decided in wave i (FR-004). Nobody can decide about a form whose details
// are erased.
func (a Application) Ready(i Intake) bool {
	if a.Erased || a.Status != Registered || i.Order == ByScore && a.Score == nil {
		return false
	}
	if slices.ContainsFunc(i.Steps, func(s Step) bool { return !a.IsSettled(s.Kind) }) {
		return false
	}
	return a.SeenOf(i.Documents) == len(i.Documents)
}

// SeenOf counts which of these papers the office saw.
func (a Application) SeenOf(papers []string) int {
	n := 0
	for _, paper := range papers {
		if slices.Contains(a.Seen, paper) {
			n++
		}
	}
	return n
}

// Editable reports whether the details may still change.
func (a Application) Editable() error {
	if a.Status != Registered {
		return ErrState
	}
	return nil
}

func (a *Application) move(to Status, by Person, reason string) Event {
	e := Event{From: a.Status, To: to, By: by, Reason: reason}
	a.Status = to
	if to != Reserve {
		a.ReservePlace = nil
	}
	return e
}

// Accept records that the family re-registered in time (FR-008).
func (a *Application) Accept(by Person) (Event, error) {
	switch a.StatusOn(value.DayOf(by.At)) {
	case Offered:
		return a.move(Accepted, by, ""), nil
	case Expired:
		return Event{}, ErrOfferExpired
	case Registered, Reserve, Accepted, Enrolled, Declined, Withdrawn:
	}
	return Event{}, ErrState
}

// Withdraw ends an application the family gave up.
func (a *Application) Withdraw(by Person, reason string) (Event, error) {
	if !a.Live(value.DayOf(by.At)) || a.Status == Enrolled {
		return Event{}, ErrState
	}
	return a.move(Withdrawn, by, reason), nil
}

// Decline is the principal's no before the decision (FR-007).
func (a *Application) Decline(by Person, reason string) (Event, error) {
	if a.Status != Registered && a.Status != Reserve {
		return Event{}, ErrState
	}
	a.decide(by)
	return a.move(Declined, by, reason), nil
}

// Offer gives the application a seat until a day.
func (a *Application) Offer(by Person, until value.Date) Event {
	a.OfferUntil = &until
	a.decide(by)
	return a.move(Offered, by, "")
}

// Wait puts the application on the reserve list.
func (a *Application) Wait(by Person, place int32) Event {
	e := a.move(Reserve, by, "")
	a.ReservePlace = &place
	a.decide(by)
	return e
}

// Enrol links the application to the student people made of it (FR-010).
func (a *Application) Enrol(by Person, student value.ID) (Event, error) {
	if a.Status != Accepted {
		return Event{}, ErrState
	}
	a.Student = &student
	return a.move(Enrolled, by, ""), nil
}

// Reason tidies the reason someone gives for a decision about a family. It is required.
func Reason(raw, field string) (string, error) { return line(raw, field, "Tulis alasannya", 200) }
