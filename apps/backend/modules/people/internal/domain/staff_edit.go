package domain

import (
	"errors"
	"strings"
)

// StaffPatch is an edit of a staff member's identity. A nil field is left as it is; a pointer to "" clears an
// optional field (NIK, NIP, NUPTK, email, phone).
type StaffPatch struct {
	FullName, Gender, NIK, NIP, NUPTK, Email, Phone *string
}

// StaffEdit is the outcome of an edit: the audit changes and what happens to the stored NIK.
type StaffEdit struct {
	Changes    []Change
	NIKChanged bool
	NewNIK     string // the plaintext to seal, empty when cleared
}

// Edit applies p at the caller's version (FR-053). Every field is validated like a new staff member. The audit
// changes carry the NIK as changed only, never a value.
func (s *Staff) Edit(p StaffPatch, version int32) (StaffEdit, error) {
	if s.Version != version {
		return StaffEdit{}, ErrVersionMismatch
	}
	var f fields
	var out StaffEdit
	note := func(field, old, next string) {
		if old != next {
			out.Changes = append(out.Changes, Change{Field: field, Old: old, New: next})
		}
	}
	if p.FullName != nil {
		name, key := personName(*p.FullName, "body.fullName", &f)
		if name != "" {
			note("fullName", s.FullName, name)
			s.FullName, s.NameKey = name, key
		}
	}
	if p.Gender != nil {
		if g := gender(*p.Gender, "body.gender", &f); g != "" {
			note("gender", string(s.Gender), string(g))
			s.Gender = g
		}
	}
	clearable := func(field string, raw *string, current *string, check func(string, string) (string, *FieldError)) {
		if raw == nil {
			return
		}
		v := ""
		if strings.TrimSpace(*raw) != "" {
			var ferr *FieldError
			if v, ferr = check(*raw, "body."+field); ferr != nil {
				f.add(ferr)
				return
			}
		}
		note(field, *current, v)
		*current = v
	}
	clearable("nip", p.NIP, &s.NIP, NIP)
	clearable("nuptk", p.NUPTK, &s.NUPTK, NUPTK)
	clearable("phone", p.Phone, &s.Phone, phone)
	clearable("email", p.Email, &s.Email, email)
	if p.NIK != nil {
		s.editNIK(*p.NIK, &out, &f)
	}
	if err := f.err(); err != nil {
		return StaffEdit{}, err
	}
	if len(out.Changes) > 0 {
		s.Version++
	}
	return out, nil
}

// ErrNoStaffMatch means no single staff member of the foundation has that identifier (FR-054).
var ErrNoStaffMatch = errors.New("pegawai tidak ditemukan")

// MaskName keeps each word's first letter so an operator can confirm a match without learning the name.
func MaskName(name string) string {
	words := strings.Fields(name)
	for i, w := range words {
		r := []rune(w)
		words[i] = string(r[:1]) + strings.Repeat("*", len(r)-1)
	}
	return strings.Join(words, " ")
}

// ErrMatchTokenInvalid means the match token is unknown, expired or issued to someone else (FR-054).
var ErrMatchTokenInvalid = errors.New("hasil pencarian pegawai tidak berlaku lagi")

// editNIK validates a new NIK and records only that it changed. The value is for sealing and never reaches the audit.
func (s *Staff) editNIK(raw string, out *StaffEdit, f *fields) {
	v := ""
	if strings.TrimSpace(raw) != "" {
		var ferr *FieldError
		if v, ferr = NIK(raw, "body.nik"); ferr != nil {
			f.add(ferr)
			return
		}
	}
	out.NIKChanged, out.NewNIK = true, v
	out.Changes = append(out.Changes, Change{Field: "nik"})
	s.NIKLastFour = ""
	if v != "" {
		s.NIKLastFour = v[12:]
	}
}
