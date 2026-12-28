package domain

import (
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// Audience is who may come into a wave (0057/FR-001).
type Audience string

const (
	Everyone  Audience = "everyone"
	OwnPupils Audience = "foundation"
)

// Onward is one pupil of this school in a wave of another school of the foundation. The details of the child stay out of it.
type Onward struct {
	ID, Student, School, Intake, Submission value.ID
	Attempt                                 int32
	Guardian                                *value.ID // who sent their own child
	By                                      *value.ID // or the account in the office that sent the pupil
	Key                                     string
	SentAt                                  time.Time
}

// Standing is what the school of origin and the guardian see of a submission in the other school (0057/BR-003).
type Standing struct {
	// Version is that of the submission.
	Version     int32
	Submission  SubmissionState
	Reason      string
	Application *Application
	Erased      bool
}

// State is the state of the submission until the office took it in, and of the application after that.
func (s Standing) State(today value.Date) string {
	if s.Application != nil {
		return string(s.Application.StatusOn(today))
	}
	return string(s.Submission)
}

// Again reports whether the pupil may be sent to the same wave once more (0057/BR-004).
func (s Standing) Again() bool {
	return s.Submission == SubmissionWithdrawn || s.Application != nil && s.Application.Status == Withdrawn
}

// Gap is why a pupil cannot be sent onward. The office reads it beside the name.
type Gap string

const (
	NoGap       Gap = ""
	GapInactive Gap = "inactive"
	GapGuardian Gap = "no_guardian"
	GapPhone    Gap = "no_phone"
	GapDetails  Gap = "details"
	GapSent     Gap = "already_sent"
)

// GapError refuses the one child of a guardian.
type GapError struct{ Gap Gap }

func (e *GapError) Error() string { return "admission: the pupil cannot be sent: " + string(e.Gap) }

// FoundationPage is the public page of a foundation, kept by its office.
type FoundationPage struct {
	Office    value.ID
	Address   string
	Name      string
	Published bool
}

// Inflow is what a wave gets besides its applications.
type Inflow struct{ Waiting, Own int32 }

// PageName checks the name families read on the page of a foundation.
func PageName(raw string) (string, error) {
	return line(raw, "body.name", "Isi nama yang dibaca keluarga", 200)
}
