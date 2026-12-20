package domain

import (
	"errors"
	"net/mail"
	"regexp"
	"slices"
	"strings"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

var (
	ErrStaffExists      = errors.New("pegawai sudah terdaftar di yayasan ini")
	ErrAssignmentExists = errors.New("pegawai sudah punya jabatan ini di unit ini")
	ErrAssignmentEnded  = errors.New("tugas pegawai sudah berakhir")
	phonePattern        = regexp.MustCompile(`^\+62[1-9][0-9]{7,11}$`)
)

// StaffInput contains the submitted identity and first position (FR-052).
type StaffInput struct {
	FullName, Gender, NIK, NIP, NUPTK, Email, Phone string
	Position                                        string
	StartsOn                                        value.Date
}

// Staff belongs to a foundation. Only assignments for the caller's unit
// are loaded. The plaintext NIK is returned separately for sealing.
type Staff struct {
	ID                       value.ID
	FullName, NameKey        string
	Gender                   Gender
	NIP, NUPTK, Email, Phone string
	NIKLastFour              string // empty when no NIK is stored
	Version                  int32
	Assignments              []StaffAssignment
}

func NewStaff(in StaffInput) (Staff, string, error) {
	var f fields
	s := Staff{ID: value.NewID(), Version: 1}
	s.FullName, s.NameKey = personName(in.FullName, "body.fullName", &f)
	s.Gender = gender(in.Gender, "body.gender", &f)
	nik := optional(in.NIK, "body.nik", NIK, &f)
	s.NIP = optional(in.NIP, "body.nip", NIP, &f)
	s.NUPTK = optional(in.NUPTK, "body.nuptk", NUPTK, &f)
	s.Phone = optional(in.Phone, "body.phone", phone, &f)
	s.Email = optional(in.Email, "body.email", email, &f)
	a := newAssignment(in.Position, in.StartsOn, "body.assignment.", &f)
	if err := f.err(); err != nil {
		return Staff{}, "", err
	}
	s.Assignments = []StaffAssignment{a}
	return s, nik, nil
}

func phone(raw, location string) (string, *FieldError) {
	if !phonePattern.MatchString(raw) {
		return "", &FieldError{Location: location, Message: "Gunakan nomor telepon Indonesia yang diawali +62"}
	}
	return raw, nil
}

func email(raw, location string) (string, *FieldError) {
	addr, err := mail.ParseAddress(raw)
	if err != nil || len(raw) > 254 || addr.Address != raw {
		return "", &FieldError{Location: location, Message: "Alamat email tidak valid"}
	}
	return raw, nil
}

type StaffAssignment struct {
	ID               value.ID
	Position         string
	StartsOn, EndsOn value.Date // inclusive, zero end means open
	Version          int32
}

func checkPosition(position, location string, f *fields) {
	switch position {
	case "principal", "vice_principal", "teacher", "treasurer", "administration", "operator", "counselor", "librarian", "support", "other":
	default:
		f.add(&FieldError{Location: location, Message: "Pilih jabatan yang tersedia"})
	}
}

func newAssignment(position string, starts value.Date, prefix string, f *fields) StaffAssignment {
	checkPosition(position, prefix+"position", f)
	if starts.IsZero() {
		f.add(&FieldError{Location: prefix + "startsOn", Message: "Isi tanggal mulai tugas"})
	}
	return StaffAssignment{ID: value.NewID(), Position: position, StartsOn: starts, Version: 1}
}

func (a StaffAssignment) Active(on value.Date) bool {
	return !on.Before(a.StartsOn) && (a.EndsOn.IsZero() || !on.After(a.EndsOn))
}

func (s Staff) Positions(on value.Date) []string {
	positions := make([]string, 0, len(s.Assignments))
	for _, a := range s.Assignments {
		if a.Active(on) {
			positions = append(positions, a.Position)
		}
	}
	slices.Sort(positions)
	return positions
}

// Both new and edited assignments are open-ended. A previous holder of
// the same position must have ended strictly before the new start.
func (s Staff) checkOverlap(candidate StaffAssignment) error {
	for _, a := range s.Assignments {
		if a.ID != candidate.ID && a.Position == candidate.Position && (a.EndsOn.IsZero() || !a.EndsOn.Before(candidate.StartsOn)) {
			return ErrAssignmentExists
		}
	}
	return nil
}

func (s Staff) AddAssignment(position string, starts value.Date) (StaffAssignment, error) {
	var f fields
	a := newAssignment(position, starts, "body.", &f)
	if err := f.err(); err != nil {
		return StaffAssignment{}, err
	}
	if err := s.checkOverlap(a); err != nil {
		return StaffAssignment{}, err
	}
	return a, nil
}

func (s Staff) editable(id value.ID, version int32) (StaffAssignment, error) {
	for _, a := range s.Assignments {
		if a.ID != id {
			continue
		}
		if a.Version != version {
			return StaffAssignment{}, ErrVersionMismatch
		}
		if !a.EndsOn.IsZero() {
			return StaffAssignment{}, ErrAssignmentEnded
		}
		a.Version++
		return a, nil
	}
	return StaffAssignment{}, ErrNotFound
}

func (s Staff) ChangePosition(id value.ID, version int32, position string) (StaffAssignment, error) {
	a, err := s.editable(id, version)
	if err != nil {
		return StaffAssignment{}, err
	}
	var f fields
	checkPosition(position, "body.position", &f)
	if err := f.err(); err != nil {
		return StaffAssignment{}, err
	}
	a.Position = position
	if err := s.checkOverlap(a); err != nil {
		return StaffAssignment{}, err
	}
	return a, nil
}

// EndAssignment returns the changed row and the number of positions
// remaining the next day for people.staff_assignment_ended (FR-055).
func (s Staff) EndAssignment(id value.ID, version int32, end value.Date) (StaffAssignment, int32, error) {
	a, err := s.editable(id, version)
	if err != nil {
		return StaffAssignment{}, 0, err
	}
	if end.IsZero() || end.Before(a.StartsOn) {
		return StaffAssignment{}, 0, &FieldError{Location: "body.endsOn", Message: "Tanggal selesai tidak boleh sebelum tanggal mulai"}
	}
	a.EndsOn = end
	var left int32
	for _, other := range s.Assignments {
		if other.ID != id && other.Active(end.AddDays(1)) {
			left++
		}
	}
	return a, left, nil
}

// Matches follows FR-056. Only NIP and NUPTK support a prefix query.
func (s Staff) Matches(query string) bool {
	q := NameKey(query)
	return strings.Contains(s.NameKey, q) || strings.HasPrefix(s.NIP, q) || strings.HasPrefix(s.NUPTK, q)
}
