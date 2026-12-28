package domain

import (
	"strings"
	"time"
	"unicode/utf8"

	"github.com/cendekia-app/platform/apps/backend/engines/form"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// StudentStatus is where a student is in its unit (FR-022, FR-034).
type StudentStatus string

// Student statuses. Only Active can change; the rest are read-only (BR-003).
const (
	StudentActive         StudentStatus = "active"
	StudentTransferredOut StudentStatus = "transferred_out"
	StudentGraduated      StudentStatus = "graduated"
	StudentWithdrawn      StudentStatus = "withdrawn"
)

// StatusEvent names one entry of a student's status history.
type StatusEvent string

// Status events of the history (FR-022, FR-034).
const (
	EventRegistered    StatusEvent = "registered"
	EventTransferredIn StatusEvent = "transferred_in"
	EventGraduated     StatusEvent = "graduated"
	EventWithdrawn     StatusEvent = "withdrawn"
)

// WithdrawalReason is why a student left without graduating (FR-034).
type WithdrawalReason string

// Withdrawal reasons accepted by FR-034.
var withdrawalReasons = map[WithdrawalReason]bool{
	"moved_away": true, "dropped_out": true, "deceased": true, "other": true,
}

// Gender of a person, as recorded on the student and staff forms.
type Gender string

var genders = map[Gender]bool{"male": true, "female": true}

// AdmissionKind is how a student entered the unit.
type AdmissionKind string

// Admission kinds of a new student record (FR-022).
const (
	AdmissionNew        AdmissionKind = "new"
	AdmissionTransferIn AdmissionKind = "transfer_in"
)

// Admission is how and from where a student entered the unit.
type Admission struct {
	Kind             AdmissionKind
	OriginSchoolName string // required for transfer_in
	OriginNPSN       string
}

// Student is one pupil of a unit. Identifiers are optional; an empty string
// means none was given.
type Student struct {
	PendingNISN, PendingNIK bool
	CreatedAt               time.Time
	SourceUnit              *value.ID
	ID                      value.ID
	FullName                string
	NameKey                 string
	Gender                  Gender
	BirthDate               Day
	BirthPlace              string
	NIS                     string
	NISN                    string
	NIK                     string
	Address                 string
	Admission               Admission
	Status                  StudentStatus
	StatusSince             Day
	Version                 int32
}

// StatusEntry is one append-only line of a student's status history.
type StatusEntry struct {
	Note             string
	Event            StatusEvent
	From             StudentStatus // empty for the first entry
	To               StudentStatus
	EffectiveOn      Day
	WithdrawalReason WithdrawalReason
}

// StudentInput is a new student as the operator or an import row gives it.
// Optional fields are empty strings when absent.
type StudentInput struct {
	FullName   string
	Gender     string
	BirthDate  value.Date
	BirthPlace string
	NIS        string
	NISN       string
	NIK        string
	Address    string
	Admission  struct {
		Kind             string
		OriginSchoolName string
		OriginNPSN       string
	}
}

// Students are born at most 30 years before today and never after it (FR-023).
const maxStudentAgeYears = 30

// NewStudent checks a new student and returns it with its first status
// entry, effective today (FR-022, FR-023). Every field problem is reported
// together in one ValidationError.
func NewStudent(in StudentInput, today Day) (Student, StatusEntry, error) {
	var f fields
	s := Student{Status: StudentActive, StatusSince: today, Version: 1}

	s.FullName, s.NameKey = personName(in.FullName, "body.fullName", &f)
	s.Gender = gender(in.Gender, "body.gender", &f)
	s.BirthDate = birthDate(in.BirthDate, today, &f)
	s.BirthPlace = text(in.BirthPlace, "body.birthPlace", 100, false, &f)
	s.Address = text(in.Address, "body.address", 500, true, &f)
	s.NIS = optional(in.NIS, "body.nis", NIS, &f)
	s.NISN = optional(in.NISN, "body.nisn", NISN, &f)
	s.NIK = optional(in.NIK, "body.nik", NIK, &f)

	s.Admission.Kind = AdmissionKind(in.Admission.Kind)
	event := EventRegistered
	switch s.Admission.Kind {
	case AdmissionNew:
	case AdmissionTransferIn:
		event = EventTransferredIn
		if strings.TrimSpace(in.Admission.OriginSchoolName) == "" {
			f.add(&FieldError{Location: "body.admission.originSchoolName", Message: "Isi nama sekolah asal untuk siswa pindahan"})
		}
	default:
		f.add(&FieldError{Location: "body.admission.kind", Message: "Pilih jenis penerimaan: baru atau pindahan"})
	}
	s.Admission.OriginSchoolName = text(in.Admission.OriginSchoolName, "body.admission.originSchoolName", 200, false, &f)
	s.Admission.OriginNPSN = optional(in.Admission.OriginNPSN, "body.admission.originNpsn", NPSN, &f)

	if err := f.err(); err != nil {
		return Student{}, StatusEntry{}, err
	}
	return s, StatusEntry{Event: event, To: StudentActive, EffectiveOn: today}, nil
}

// Writable reports whether the student may change in its unit (BR-003).
func (s Student) Writable() error {
	if s.Status != StudentActive {
		return ErrStudentReadOnly
	}
	return nil
}

// Graduate ends an active student's time in the unit as a graduate (FR-034).
func (s *Student) Graduate(effectiveOn value.Date) (StatusEntry, error) {
	return s.leave(EventGraduated, StudentGraduated, effectiveOn, "")
}

// Withdraw ends an active student's time in the unit for a reason (FR-034).
func (s *Student) Withdraw(effectiveOn value.Date, reason string) (StatusEntry, error) {
	return s.leave(EventWithdrawn, StudentWithdrawn, effectiveOn, reason)
}

func (s *Student) leave(event StatusEvent, to StudentStatus, effectiveOn value.Date, reason string) (StatusEntry, error) {
	if s.Status != StudentActive {
		return StatusEntry{}, ErrStudentNotActive
	}
	var f fields
	day, ferr := ParseDay(effectiveOn, "body.effectiveOn")
	f.add(ferr)
	if ferr == nil && day.Before(s.StatusSince) {
		f.add(&FieldError{Location: "body.effectiveOn", Message: "Tanggal tidak boleh sebelum status siswa saat ini dimulai"})
	}
	if to == StudentWithdrawn && !withdrawalReasons[WithdrawalReason(reason)] {
		f.add(&FieldError{Location: "body.reason", Message: "Pilih alasan keluar: pindah domisili, putus sekolah, meninggal dunia atau lainnya"})
	}
	if err := f.err(); err != nil {
		return StatusEntry{}, err
	}
	entry := StatusEntry{Event: event, From: s.Status, To: to, EffectiveOn: day, WithdrawalReason: WithdrawalReason(reason)}
	s.Status, s.StatusSince = to, day
	s.Version++
	return entry, nil
}

func personName(raw, location string, f *fields) (name, key string) {
	v, ok := form.CleanText(raw, false)
	switch {
	case !ok:
		f.add(&FieldError{Location: location, Message: "Nama tidak boleh berisi karakter kendali"})
	case v == "":
		f.add(&FieldError{Location: location, Message: "Isi nama lengkap"})
	case utf8.RuneCountInString(v) > 150:
		f.add(&FieldError{Location: location, Message: "Nama paling panjang 150 karakter"})
	default:
		v = strings.Join(strings.Fields(v), " ")
		return v, NameKey(v)
	}
	return "", ""
}

func gender(raw, location string, f *fields) Gender {
	if !genders[Gender(raw)] {
		f.add(&FieldError{Location: location, Message: "Pilih jenis kelamin: laki-laki atau perempuan"})
		return ""
	}
	return Gender(raw)
}

func birthDate(raw value.Date, today Day, f *fields) Day {
	d, ferr := ParseDay(raw, "body.birthDate")
	switch {
	case ferr != nil:
		f.add(ferr)
	case d.After(today):
		f.add(&FieldError{Location: "body.birthDate", Message: "Tanggal lahir tidak boleh setelah hari ini"})
	case d.MidnightUTC().Before(today.MidnightUTC().AddDate(-maxStudentAgeYears, 0, 0)):
		f.add(&FieldError{Location: "body.birthDate", Message: "Tanggal lahir tidak boleh lebih dari 30 tahun yang lalu"})
	default:
		return d
	}
	return Day{}
}

func text(raw, location string, maxLen int, lineBreaks bool, f *fields) string {
	v, ok := form.CleanText(raw, lineBreaks)
	switch {
	case !ok:
		f.add(&FieldError{Location: location, Message: "Teks tidak boleh berisi karakter kendali"})
	case utf8.RuneCountInString(v) > maxLen:
		f.add(&FieldError{Location: location, Message: "Teks terlalu panjang"})
	default:
		return v
	}
	return ""
}

func optional(raw, location string, check func(string, string) (string, *FieldError), f *fields) string {
	if strings.TrimSpace(raw) == "" {
		return ""
	}
	v, ferr := check(raw, location)
	f.add(ferr)
	return v
}

// StudentPatch is an edit of an active student. A nil field is left as it
// is; a pointer to "" clears an optional field.
type StudentPatch struct {
	FullName, Gender, BirthPlace, NIS, NISN, NIK, Address *string
	BirthDate                                             *value.Date
}

// Change is one field's old and new value for the audit entry (FR-028,
// FR-058). The NIK appears only masked.
type Change struct{ Field, Old, New string }

// Edit applies a patch to an active student at the caller's version and
// returns the changes for the audit entry (FR-028). A patch that changes
// nothing returns no changes and keeps the version.
func (s *Student) Edit(p StudentPatch, version int32, today Day) ([]Change, error) {
	if err := s.Writable(); err != nil {
		return nil, err
	}
	if version != s.Version {
		return nil, ErrVersionMismatch
	}
	var f fields
	next := *s
	if p.FullName != nil {
		next.FullName, next.NameKey = personName(*p.FullName, "body.fullName", &f)
	}
	if p.Gender != nil {
		next.Gender = gender(*p.Gender, "body.gender", &f)
	}
	if p.BirthDate != nil {
		next.BirthDate = birthDate(*p.BirthDate, today, &f)
	}
	set := func(dst *string, src *string, apply func(string) string) {
		if src != nil {
			*dst = apply(*src)
		}
	}
	set(&next.BirthPlace, p.BirthPlace, func(v string) string { return text(v, "body.birthPlace", 100, false, &f) })
	set(&next.Address, p.Address, func(v string) string { return text(v, "body.address", 500, true, &f) })
	set(&next.NIS, p.NIS, func(v string) string { return optional(v, "body.nis", NIS, &f) })
	set(&next.NISN, p.NISN, func(v string) string { return optional(v, "body.nisn", NISN, &f) })
	set(&next.NIK, p.NIK, func(v string) string { return optional(v, "body.nik", NIK, &f) })
	if err := f.err(); err != nil {
		return nil, err
	}

	var changes []Change
	diff := func(field, before, after string) {
		if before != after {
			changes = append(changes, Change{Field: field, Old: before, New: after})
		}
	}
	diff("fullName", s.FullName, next.FullName)
	diff("gender", string(s.Gender), string(next.Gender))
	diff("birthDate", s.BirthDate.String(), next.BirthDate.String())
	diff("birthPlace", s.BirthPlace, next.BirthPlace)
	diff("nis", s.NIS, next.NIS)
	diff("nisn", s.NISN, next.NISN)
	if s.NIK != next.NIK {
		changes = append(changes, Change{Field: "nik", Old: MaskNIK(s.NIK), New: MaskNIK(next.NIK)})
	}
	diff("address", s.Address, next.Address)
	if len(changes) == 0 {
		return nil, nil
	}
	next.Version++
	*s = next
	return changes, nil
}
func (s *Student) TransferOut(on value.Date) (StatusEntry, error) {
	return s.leave("transferred_out", StudentTransferredOut, on, "")
}
