package postgres

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/people/internal/application"
)

// Admit makes a student and the guardian link of one applicant behind a savepoint, so a refusal leaves nothing.
func (s *StudentStore) Admit(ctx context.Context, tx pgx.Tx, students *application.Students, a application.Applicant, now time.Time) (value.ID, *application.AdmissionRefusal, error) {
	point, err := tx.Begin(ctx)
	if err != nil {
		return value.ID{}, nil, fmt.Errorf("admit student: %w", err)
	}
	defer func() { _ = point.Rollback(ctx) }() // a no-op after Commit
	var student value.ID
	err = s.WriteIn(ctx, point, func(w application.StudentWriter) error {
		student, err = students.AdmitIn(ctx, w, a)
		return err
	})
	if refusal := application.RefusalOf(err); refusal != nil {
		return value.ID{}, refusal, nil
	}
	if err != nil {
		return value.ID{}, nil, fmt.Errorf("admit student: %w", err)
	}
	// A brother or sister's guardian is found by name and phone within the unit, like in an import.
	rows, err := s.ImportGuardians(ctx, point, []application.GuardianRow{{
		StudentID: student, FullName: a.Guardian, Relationship: a.Relationship, Phone: a.Phone, IsPrimary: true, HasPrimary: true,
	}}, now)
	if err != nil {
		return value.ID{}, nil, err
	}
	if rows[0].RecordID == nil {
		refusal := &application.AdmissionRefusal{Code: "guardian", Message: "Periksa data wali"}
		if len(rows[0].Issues) > 0 {
			refusal.Message = rows[0].Issues[0].Message
		}
		return value.ID{}, refusal, nil
	}
	action := "people.guardian.create"
	if rows[0].Action != "created" {
		action = "people.guardian_link.create"
	}
	if err := s.audit.Record(ctx, point, application.AuditEntry{Permission: action, TargetID: *rows[0].RecordID}); err != nil {
		return value.ID{}, nil, fmt.Errorf("audit guardian: %w", err)
	}
	if err := s.admitBiodata(ctx, point, student, a.Biodata, now); err != nil {
		return value.ID{}, nil, err
	}
	if err := point.Commit(ctx); err != nil {
		return value.ID{}, nil, fmt.Errorf("admit student: %w", mapError(err))
	}
	return student, nil, nil
}

func textPurpose(ctx context.Context, purpose string, record value.ID) (string, error) {
	scope, ok := tenancy.From(ctx)
	if !ok || record == (value.ID{}) || purpose == "" {
		return "", application.ErrUnavailable
	}
	unit := scope.Unit
	if unit == (value.ID{}) {
		return "", application.ErrUnavailable
	}
	return purpose + ":" + unit.String() + ":" + record.String(), nil
}

// SealText encrypts a short text of another module under a purpose of its own.
func (v *Vault) SealText(ctx context.Context, purpose string, record value.ID, plain string) ([]byte, int16, error) {
	aad, err := textPurpose(ctx, purpose, record)
	if err != nil {
		return nil, 0, err
	}
	out, err := v.encrypt([]byte(plain), []byte(aad))
	return out, 1, err
}

func (v *Vault) OpenText(ctx context.Context, purpose string, record value.ID, ciphertext []byte, version int16) (string, error) {
	aad, err := textPurpose(ctx, purpose, record)
	if err != nil {
		return "", err
	}
	return v.open(version, ciphertext, aad)
}
