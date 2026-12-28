package application

import (
	"context"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/auth/internal/domain"
)

// StudentReady is the standing of a student who may sign in now.
const StudentReady = "ready"

// StudentRecords is what auth asks about a student in a unit scope.
type StudentRecords interface {
	// Standing says whether the student may have an account now: StudentReady, or what is in the way. It answers
	// ErrMissing for a student who is not in the unit.
	Standing(ctx context.Context, student value.ID) (string, error)
	BornOn(ctx context.Context, student value.ID) (value.Date, error)
}

// BirthDateAttempts counts tries on an invitation.
type BirthDateAttempts interface {
	// CountAttempt records one more try, also when the request fails later, and returns how many are left. Past the last
	// one it answers domain.ErrInvitationRevoked.
	CountAttempt(ctx context.Context, invitation value.ID) (left int, err error)
	// EndAttempts revokes the invitation after its last wrong try.
	EndAttempts(ctx context.Context, invitation value.ID) error
}

// StudentAccess lets a school link a student to a sign-in (spec 0038).
type StudentAccess struct {
	PersonAccess
	Records StudentRecords
}

// StudentStatus is everything an operator needs to give or end one student's access.
type StudentStatus struct {
	Standing   string
	Link       *domain.PersonLink
	Invitation *domain.PersonInvitation
}

// Status reads one student's access in the scoped unit.
func (s StudentAccess) Status(ctx context.Context, student value.ID) (StudentStatus, error) {
	var out StudentStatus
	var err error
	if out.Standing, err = s.Records.Standing(ctx, student); err != nil {
		return out, err
	}
	out.Link, out.Invitation, err = s.latest(ctx, student)
	return out, err
}

// StudentAdmission admits a student whom the school and a parent allow, and who knows their date of birth.
type StudentAdmission struct {
	Records  StudentRecords
	Attempts BirthDateAttempts
}

// Ready implements Admission.
func (s StudentAdmission) Ready(ctx context.Context, student value.ID) error {
	standing, err := s.Records.Standing(ctx, student)
	if err != nil {
		return err
	}
	if standing != StudentReady {
		return domain.ErrStudentNotReady
	}
	return nil
}

// Prove implements Admission with the date of birth, written as 2016-05-12. The try is counted before the date is
// compared, so tries sent at the same moment cannot exceed the limit.
func (s StudentAdmission) Prove(ctx context.Context, inv domain.PersonInvitation, date string) error {
	left, err := s.Attempts.CountAttempt(ctx, inv.ID)
	if err != nil {
		return err
	}
	born, err := s.Records.BornOn(ctx, inv.PersonID)
	if err != nil {
		return err
	}
	if given, err := value.ParseDate(date); err == nil && given == born {
		return nil
	}
	if left > 0 {
		return domain.BirthDateWrongError{AttemptsLeft: left}
	}
	if err := s.Attempts.EndAttempts(ctx, inv.ID); err != nil {
		return err
	}
	return domain.ErrInvitationRevoked
}
