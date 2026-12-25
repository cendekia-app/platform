package application

import (
	"context"
	"errors"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/people/internal/domain"
)

// Applicant is a child admission accepted, with the guardian who registered them (0024).
type Applicant struct {
	Name, Gender     string
	BirthDate        value.Date
	BirthPlace, NISN string
	PreviousSchool   string // set for a child who transfers in
	Guardian         string
	Relationship     string
	Phone            string
	// Biodata is what the family wrote, by part and field (0059/FR-021).
	Biodata   map[string]map[string]string
	Confirmed bool     // another child than the student people already has by this name and birth date
	By        value.ID // the account that enters the child
}

// AdmissionRefusal is why no student was made. Message is for the operator.
type AdmissionRefusal struct{ Code, Message string }

// AdmitIn records an accepted child like an ordinary new student, in the caller's transaction.
func (u *Students) AdmitIn(ctx context.Context, w StudentWriter, a Applicant) (value.ID, error) {
	now := u.clock.Now()
	c := CreateStudent{AcknowledgePossibleDuplicate: a.Confirmed}
	c.Input = domain.StudentInput{FullName: a.Name, Gender: a.Gender, BirthDate: a.BirthDate, BirthPlace: a.BirthPlace, NISN: a.NISN}
	c.Input.Admission.Kind = string(domain.AdmissionNew)
	if a.PreviousSchool != "" {
		c.Input.Admission.Kind, c.Input.Admission.OriginSchoolName = string(domain.AdmissionTransferIn), a.PreviousSchool
	}
	if a.NISN != "" {
		c.Intake = &Intake{By: a.By} // nobody asked the issuer yet, so the number stays a candidate
	}
	s, first, err := domain.NewStudent(c.Input, value.DayOf(now))
	if err != nil {
		return value.ID{}, err
	}
	s.ID = value.NewID()
	s, err = u.insert(ctx, w, c, s, nil, first, now)
	return s.ID, err
}

// RefusalOf turns a rule people applied into what the operator reads, and nil for a failure.
func RefusalOf(err error) *AdmissionRefusal {
	var fields *domain.ValidationError
	var same *domain.PossibleDuplicateError
	var full *domain.StudentQuotaError
	switch {
	case errors.As(err, &fields) && len(fields.Fields) > 0:
		return &AdmissionRefusal{"invalid", fields.Fields[0].Message}
	case errors.As(err, &same):
		return &AdmissionRefusal{"possible-duplicate", "Sudah ada murid dengan nama dan tanggal lahir yang sama"}
	case errors.As(err, &full), errors.Is(err, domain.ErrStudentQuotaExceeded):
		return &AdmissionRefusal{"student-quota-exceeded", "Kuota murid yayasan sudah penuh"}
	case errors.Is(err, domain.ErrDuplicateNIS):
		return &AdmissionRefusal{"nis-taken", "NIS berikutnya sudah dipakai. Periksa nomor awal NIS di Pengaturan."}
	}
	return nil
}
