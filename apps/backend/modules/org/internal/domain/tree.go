package domain

import (
	"errors"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

var (
	// ErrInvalidID means a required UUID is missing or nil.
	ErrInvalidID = errors.New("org: id wajib diisi")
	// ErrInvalidName means a name is empty or exceeds 200 characters.
	ErrInvalidName = errors.New("org: nama harus 1 sampai 200 karakter")
	// ErrInvalidLevel means a unit level is outside Levels.
	ErrInvalidLevel = errors.New("org: jenjang satuan tidak valid")
	// ErrInvalidNPSN means a supplied NPSN does not match 8 alphanumeric uppercase characters.
	ErrInvalidNPSN = errors.New("org: NPSN harus 8 karakter huruf kapital atau angka")
)

var npsnRe = regexp.MustCompile(`^[0-9A-Z]{8}$`)

// Foundation is a validated yayasan.
type Foundation struct {
	ID   value.ID
	Name string
}

// Institution is a validated lembaga under a foundation.
type Institution struct {
	ID           value.ID
	FoundationID value.ID
	Name         string
}

// Unit is a validated satuan pendidikan under an institution.
type Unit struct {
	Regency       string
	ID            value.ID
	InstitutionID value.ID
	Name          string
	Level         string
	NPSN          string
}

// ValidateFoundation validates a foundation's ID and name.
func ValidateFoundation(id value.ID, name string) (Foundation, error) {
	if id == (value.ID{}) {
		return Foundation{}, ErrInvalidID
	}
	if err := validateName(name); err != nil {
		return Foundation{}, err
	}
	return Foundation{ID: id, Name: name}, nil
}

// ValidateInstitution validates an institution's IDs and name.
func ValidateInstitution(id, foundationID value.ID, name string) (Institution, error) {
	if id == (value.ID{}) || foundationID == (value.ID{}) {
		return Institution{}, ErrInvalidID
	}
	if err := validateName(name); err != nil {
		return Institution{}, err
	}
	return Institution{ID: id, FoundationID: foundationID, Name: name}, nil
}

// ValidateUnit accepts demo units without national school identifiers (spec 0031 BR-001).
func ValidateUnit(u Unit) (Unit, error) {
	if u.ID == (value.ID{}) || u.InstitutionID == (value.ID{}) {
		return Unit{}, ErrInvalidID
	}
	if err := validateName(u.Name); err != nil {
		return Unit{}, err
	}
	if !slices.Contains(Levels, u.Level) {
		return Unit{}, ErrInvalidLevel
	}
	if u.NPSN != "" && !npsnRe.MatchString(u.NPSN) {
		return Unit{}, ErrInvalidNPSN
	}
	return u, nil
}

func validateName(name string) error {
	if strings.TrimSpace(name) == "" || utf8.RuneCountInString(name) > 200 {
		return ErrInvalidName
	}
	return nil
}

// Summary describes one visible unit and its stored parent.
type Summary struct {
	ID, InstitutionID, FoundationID  value.ID
	Name, Level, NPSN, NSM, TimeZone string
	Version                          int32
	FoundationName                   string
}

// TransferUnit is a unit a student can move to or come from.
type TransferUnit struct {
	ID   value.ID
	Name string
}
