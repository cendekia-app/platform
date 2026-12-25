package domain

import (
	"slices"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

type SubmissionState string

const (
	// SubmissionDraft is being filled in by the family. The office does not see it (0059/FR-010).
	SubmissionDraft     SubmissionState = "draft"
	SubmissionWaiting   SubmissionState = "waiting"
	SubmissionReturned  SubmissionState = "returned"
	SubmissionTaken     SubmissionState = "taken"
	SubmissionRefused   SubmissionState = "refused"
	SubmissionWithdrawn SubmissionState = "withdrawn"
)

// Submission is what a family sent online (0039). The office makes an application of it.
type Submission struct {
	ID, Intake  value.ID
	State       SubmissionState
	Child       Child
	Guardian    Guardian
	ConsentAt   time.Time
	SentAt      time.Time // the first time, which decides the place in the queue; of a draft, when it was started
	Reason      string    // what the office wrote when it sent the form back or refused it
	Application *value.ID
	// From is the school of the foundation the child attends, set when that school or the guardian there sent the child (0057).
	From    *Origin
	Photos  []string // the documents that have a photo
	Version int32
	Erased  bool
}

// Origin is another school of the foundation.
type Origin struct {
	Unit value.ID
	Name string
}

// Portal is a unit's public page.
type Portal struct {
	Unit      value.ID
	Address   string
	UnitName  string
	Published bool
}

// Open reports whether the office has not answered yet.
func (s Submission) Open() bool {
	return s.State == SubmissionDraft || s.State == SubmissionWaiting || s.State == SubmissionReturned
}

// Undecided reports whether the family and the office may still change the submission.
func (s Submission) Undecided() error {
	if !s.Open() {
		return ErrSubmission
	}
	return nil
}

// Correct replaces the details. A form that was sent back reaches the office again only when the family sends it (0059/FR-010).
func (s *Submission) Correct(child Child, guardian Guardian, today value.Date) error {
	if err := s.Undecided(); err != nil {
		return err
	}
	if err := CheckDetails(&child, &guardian, today); err != nil {
		return err
	}
	s.Child, s.Guardian = child, guardian
	return nil
}

// Hand puts the form before the office. The place in the queue counts from the first time.
func (s *Submission) Hand(now time.Time) error {
	switch s.State {
	case SubmissionDraft:
		s.SentAt = now
	case SubmissionReturned:
	case SubmissionWaiting, SubmissionTaken, SubmissionRefused, SubmissionWithdrawn:
		return ErrSubmission
	}
	s.State, s.Reason = SubmissionWaiting, ""
	return nil
}

// Withdraw ends a submission the family gave up. A draft was never with the school, so it only lapses.
func (s *Submission) Withdraw() error {
	if err := s.Undecided(); err != nil || s.State == SubmissionDraft {
		return ErrSubmission
	}
	s.State, s.Reason = SubmissionWithdrawn, ""
	return nil
}

// Take links the submission to the application the office made of it.
func (s *Submission) Take(application value.ID) error {
	if err := s.Undecided(); err != nil || s.State == SubmissionDraft {
		return ErrSubmission
	}
	s.State, s.Reason, s.Application = SubmissionTaken, "", &application
	return nil
}

// Answer sends the submission back or refuses it, with the reason the family reads.
func (s *Submission) Answer(to SubmissionState, reason string) error {
	if s.State != SubmissionWaiting && (s.State != SubmissionReturned || to != SubmissionRefused) {
		return ErrSubmission
	}
	s.State, s.Reason = to, reason
	return nil
}

// Asks reports whether a wave asks for a document.
func (i Intake) Asks(document string) bool { return slices.Contains(i.Documents, document) }
