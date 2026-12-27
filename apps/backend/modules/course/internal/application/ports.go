// Package application runs courses over the facts of other modules and the module's own store.
package application

import (
	"context"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/course/internal/domain"
)

const (
	ReadCohort          = "course.cohort.read"
	ManageCohort        = "course.cohort.update"
	ManageProgramme     = "course.programme.update"
	ManageAccreditation = "course.accreditation.update"
	RecordAttendance    = "course.attendance.update"
	RecordScores        = "course.score.update"
	CreateCertificate   = "course.certificate.create"
	WithdrawCertificate = "course.certificate.cancel"
	ReadFamilyProgress  = "course.progress.read"

	// comingDays is how far ahead a tutor sees.
	comingDays = 28
)

type (
	// Caller is the signed-in person. All means the permission covers the whole unit. Staff is zero without a staff record.
	Caller struct {
		Account, Staff value.ID
		At             time.Time
		Today          value.Date
		All            bool
	}
	// Person is a learner as a certificate names them.
	Person struct {
		Name, BirthPlace string
		BornOn           *value.Date
	}
	// Letterhead is the school as a certificate names it on a day.
	Letterhead struct {
		School, Number, Address, Place, Principal, PrincipalNumber string
	}
)

// School answers what other modules know. It refuses a unit without the flag.
type School interface {
	Caller(ctx context.Context, permission string) (Caller, error)
	// Student answers ErrNotFound for somebody who is no active student of the unit.
	Student(ctx context.Context, id value.ID) error
	// Names leaves out a student the unit does not know.
	Names(ctx context.Context, students []value.ID) (map[value.ID]string, error)
	Person(ctx context.Context, student value.ID) (Person, error)
	// CanTeach answers ErrNotFound for staff who do not work here on the day.
	CanTeach(ctx context.Context, staff value.ID, on value.Date) error
	StaffNames(ctx context.Context, staff []value.ID) (map[value.ID]string, error)
	Letterhead(ctx context.Context, on value.Date) (Letterhead, error)
	// Seen logs who was read about; an unlogged read shows nothing.
	Seen(ctx context.Context, operation string, students []value.ID) error
}

// Change is what a write leaves in the audit log. Fields never hold a name or a text.
type Change struct {
	Action, Target string
	ID             value.ID
	Fields         map[string]any
}

type Store interface {
	Within(ctx context.Context, fn func(Session) error) error
}

// Session is one transaction in the caller's scope.
type Session interface {
	ProgrammeSession
	CohortSession
	LessonSession
	ResultSession
	Record(ctx context.Context, c Change) error
}

type ProgrammeSession interface {
	Accreditation(ctx context.Context) (d.Accreditation, error)
	// SaveAccreditation stores version a.Version over the one before it.
	SaveAccreditation(ctx context.Context, a d.Accreditation, by value.ID, at time.Time) error
	Programmes(ctx context.Context) ([]d.Programme, error)
	Programme(ctx context.Context, id value.ID) (d.Programme, error)
	// SaveProgramme stores version p.Version over the one before it.
	SaveProgramme(ctx context.Context, p d.Programme) error
	// HoldProgramme lets one write at a time decide who is in the groups of a programme, until the transaction ends.
	HoldProgramme(ctx context.Context, id value.ID) error
}

// CohortRow is a line of the list of groups.
type CohortRow struct {
	d.Cohort
	Learners int32
	Next     *value.Date
}

type CohortSession interface {
	// Cohorts lists the groups in which staff have a session, or every group without staff.
	Cohorts(ctx context.Context, staff *value.ID, today value.Date) ([]CohortRow, error)
	Cohort(ctx context.Context, id value.ID) (d.Cohort, error)
	SaveCohort(ctx context.Context, c d.Cohort) error
	Teaches(ctx context.Context, staff, cohort value.ID) (bool, error)
	Learners(ctx context.Context, cohort value.ID) ([]d.Learner, error)
	// Learner holds the learner until the transaction ends.
	Learner(ctx context.Context, id value.ID) (d.Learner, error)
	// Elsewhere tells whether the student is, on that day, in a group of the programme that still runs.
	Elsewhere(ctx context.Context, programme, student value.ID, on value.Date) (bool, error)
	AddLearner(ctx context.Context, l d.Learner, by value.ID, at time.Time) error
	EndLearner(ctx context.Context, l d.Learner, by value.ID, at time.Time) error
}

// LessonRow is a session in a tutor's list.
type LessonRow struct {
	d.Session
	Cohort, Programme string
	Learners          int32
	Unmarked          bool
}

type LessonSession interface {
	Sessions(ctx context.Context, cohort value.ID) ([]d.Session, error)
	// Lesson holds the session until the transaction ends.
	Lesson(ctx context.Context, id value.ID) (d.Session, error)
	// Lessons lists the sessions from today until a day, and those before today that lack attendance.
	Lessons(ctx context.Context, staff *value.ID, today, until value.Date) ([]LessonRow, error)
	// HoldTutor lets one write at a time plan for a tutor, until the transaction ends.
	HoldTutor(ctx context.Context, staff value.ID) error
	SessionsOf(ctx context.Context, tutor value.ID, from, to value.Date) ([]d.Session, error)
	AddSessions(ctx context.Context, rows []d.Session, by value.ID, at time.Time) error
	CancelSession(ctx context.Context, id value.ID, reason string, by value.ID, at time.Time) error
	Marks(ctx context.Context, cohort value.ID) (d.Marks, error)
	// SaveMarks stores version version+1 of a session's attendance.
	SaveMarks(ctx context.Context, session value.ID, version int32, marks map[value.ID]string, by value.ID, at time.Time) error
}

type ResultSession interface {
	// Scores answers the scores by learner and material.
	Scores(ctx context.Context, cohort value.ID) (map[value.ID]map[value.ID]int32, error)
	// SaveScores stores the scores at the next version of the learner; nil removes one.
	SaveScores(ctx context.Context, l d.Learner, scores map[value.ID]*int32, by value.ID, at time.Time) error
	// Certificates answers those of a group, cancelled ones included, newest first.
	Certificates(ctx context.Context, cohort value.ID) ([]d.Certificate, error)
	Certificate(ctx context.Context, id value.ID) (d.Certificate, error)
	Number(ctx context.Context, on value.Date) (string, error)
	// AddCertificate answers ErrIssued when the learner has one.
	AddCertificate(ctx context.Context, c d.Certificate, by value.ID, at time.Time) error
	CancelCertificate(ctx context.Context, id value.ID, reason string, by value.ID, at time.Time) error
}
