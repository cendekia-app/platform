package domain

import (
	"errors"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

var (
	ErrSignupClosed      = errors.New("billing: sign-up is closed")
	ErrSignupNotFound    = errors.New("billing: sign-up not found")
	ErrSignupDecided     = errors.New("billing: sign-up is no longer open")
	ErrSignupAccepted    = errors.New("billing: sign-up is already accepted")
	ErrSignupLimit       = errors.New("billing: too many sign-ups")
	ErrSignupUnavailable = errors.New("billing: sign-up needs the other modules")
	ErrEmailUnverified   = errors.New("billing: sender has no verified email address")
	ErrFoundationUnknown = errors.New("billing: foundation not found")
)

// Sign-up states (0052).
const (
	SignupSubmitted = "submitted"
	SignupAccepted  = "accepted"
	SignupDeclined  = "declined"
	SignupCancelled = "cancelled"
)

// A person sends at most SignupLimit requests in SignupWindow (BR-001).
const (
	SignupLimit  = 5
	SignupWindow = 30 * 24 * time.Hour
)

const (
	maxSignupUnits    = 10
	maxSignupStudents = 100_000
)

var (
	npsnPattern  = regexp.MustCompile(`^[0-9A-Z]{8}$`)
	nsmPattern   = regexp.MustCompile(`^[0-9]{12}$`)
	phonePattern = regexp.MustCompile(`^\+62[1-9][0-9]{7,11}$`)
)

// SignupContent is what a school asks for.
type SignupContent struct {
	FoundationName string
	PlanCode       string
	Modules        []string
	Note           string
	Contact        SignupContact
	Units          []SignupUnit
}

// SignupContact is the person who asks. It is empty once a request was declined or cancelled (FR-006).
type SignupContact struct{ Name, Role, Phone, Email string }

type SignupUnit struct {
	Name     string
	Level    string
	NPSN     string
	NSM      string
	Students int32
}

type Signup struct {
	SignupContent
	ID            value.ID
	State         string
	FoundationID  *value.ID
	DeclineReason string
	DecidedAt     *time.Time
	SubmittedAt   time.Time
	Version       int32
}

type SignupPage struct {
	Items      []Signup
	NextCursor string
}

// Clean trims what a person typed and says which field is wrong.
func (c SignupContent) Clean() (SignupContent, error) {
	c.FoundationName, c.Note = strings.TrimSpace(c.FoundationName), strings.TrimSpace(c.Note)
	c.Contact.Name, c.Contact.Role = strings.TrimSpace(c.Contact.Name), strings.TrimSpace(c.Contact.Role)
	c.Modules = slices.Compact(slices.Sorted(slices.Values(c.Modules)))
	if err := c.checkFields(); err != nil {
		return c, *err
	}
	return c.cleanUnits()
}

func (c SignupContent) checkFields() *FieldError {
	switch {
	case !fits(c.FoundationName, 200):
		return &FieldError{"foundationName", "Isi nama yayasan atau penyelenggara"}
	case !fits(c.Contact.Name, 150):
		return &FieldError{"contact.name", "Isi nama Anda"}
	case !fits(c.Contact.Role, 100):
		return &FieldError{"contact.role", "Isi jabatan Anda"}
	case !phonePattern.MatchString(c.Contact.Phone):
		return &FieldError{"contact.phone", "Isi nomor ponsel Indonesia yang aktif"}
	case len(c.Modules) == 0:
		return &FieldError{"modules", "Pilih paling sedikit satu kebutuhan"}
	case utf8.RuneCountInString(c.Note) > 500:
		return &FieldError{"note", "Tulis paling banyak 500 huruf"}
	case len(c.Units) == 0 || len(c.Units) > maxSignupUnits:
		return &FieldError{"units", "Isi 1 sampai 10 sekolah"}
	}
	return nil
}

func (c SignupContent) cleanUnits() (SignupContent, error) {
	c.Units = slices.Clone(c.Units)
	for i := range c.Units {
		if err := c.Units[i].clean(); err != nil {
			return c, FieldError{"units[" + strconv.Itoa(i) + "]." + err.Field, err.Message}
		}
		for _, other := range c.Units[:i] {
			if u := c.Units[i]; (u.NPSN != "" && u.NPSN == other.NPSN) || (u.NSM != "" && u.NSM == other.NSM) {
				return c, FieldError{"units[" + strconv.Itoa(i) + "].npsn", "Nomor ini sudah dipakai sekolah lain di formulir"}
			}
		}
	}
	return c, nil
}

func (u *SignupUnit) clean() *FieldError {
	u.Name = strings.TrimSpace(u.Name)
	switch {
	case !fits(u.Name, 200):
		return &FieldError{"name", "Isi nama sekolah"}
	case u.NPSN == "" && u.NSM == "":
		return &FieldError{"npsn", "Isi NPSN atau NSM"}
	case u.NPSN != "" && !npsnPattern.MatchString(u.NPSN):
		return &FieldError{"npsn", "NPSN terdiri dari 8 angka atau huruf besar"}
	case u.NSM != "" && !nsmPattern.MatchString(u.NSM):
		return &FieldError{"nsm", "NSM terdiri dari 12 angka"}
	case u.Students < 1 || u.Students > maxSignupStudents:
		return &FieldError{"students", "Isi perkiraan jumlah murid"}
	}
	return nil
}

func fits(s string, most int) bool { return s != "" && utf8.RuneCountInString(s) <= most }
