// Package application checks the authority and evidence for each child's consent.
package application

import (
	"context"
	"errors"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/people"
)

type Decision struct {
	ID, StudentID, GuardianID, AuthorityID, PurposeID value.ID
	Decision                                          string
	NoticeID                                          value.ID
	Evidence                                          string
	UploadID                                          *value.ID
	DecidedOn                                         value.Date
	RecordedAt                                        time.Time
}

type Roles interface {
	ConsentRoles(context.Context, value.ID, value.Date) (value.ID, value.ID, error)
}

type Store interface {
	Latest(context.Context, value.ID, value.ID, string) (value.ID, error)
	Append(context.Context, Decision, string, value.ID, value.ID) (Decision, error)
}

// Standing is a guardian's latest decision for one child and purpose.
type Standing struct {
	Guardian, Authority value.ID
	Decision            string
}

type Consent struct {
	Store  Store
	Roles  Roles
	People people.Service
	Clock  value.Clock
}

type Problem string

func (p Problem) Error() string { return string(p) }

const (
	Unavailable  Problem = "consent-unavailable"
	MissingRoles Problem = "role-references-unavailable"
	Evidence     Problem = "evidence-required"
	Authority    Problem = "authority-not-verified"
	Guardian     Problem = "guardian-not-found"
	Inactive     Problem = "purpose-inactive"
	WrongNotice  Problem = "notice-not-current"
	InvalidDate  Problem = "invalid-date-range"
	Refused      Problem = "child-processing-refused"
)

func (c Consent) HasConsent(ctx context.Context, student, guardian value.ID, purpose string) (bool, error) {
	if c.People == nil {
		return false, Unavailable
	}
	id, err := c.Store.Latest(ctx, student, guardian, purpose)
	if err != nil || id == (value.ID{}) {
		return false, err
	}
	current, _, _, err := c.People.GuardianAuthority(ctx, student, guardian, value.Today(c.Clock))
	if errors.Is(err, people.ErrNotFound) {
		return false, nil
	}
	return err == nil && current == id, err
}

// MayProcess allows a use of a child's data when a guardian with verified authority agreed and nobody who speaks for the child
// refused or withdrew. current holds each guardian's authority today; a guardian without one no longer speaks for the child.
func MayProcess(standing []Standing, current map[value.ID]value.ID) bool {
	agreed := false
	for _, s := range standing {
		authority, speaks := current[s.Guardian]
		if !speaks {
			continue
		}
		if s.Decision != "given" {
			return false
		}
		agreed = agreed || authority == s.Authority
	}
	return agreed
}

func (c Consent) Record(ctx context.Context, d Decision, key string) (Decision, error) {
	scope, ok := tenancy.From(ctx)
	if !ok || !scope.Write || scope.Foundation == (value.ID{}) || c.Roles == nil {
		return Decision{}, MissingRoles
	}
	controller, processor, err := c.Roles.ConsentRoles(ctx, scope.Foundation, d.DecidedOn)
	if err != nil || controller == (value.ID{}) || processor == (value.ID{}) {
		return Decision{}, MissingRoles
	}
	today := value.Today(c.Clock)
	if d.DecidedOn.After(today) || d.DecidedOn.Before(today.AddDays(-30)) {
		return Decision{}, InvalidDate
	}
	if d.Evidence == "signed_form" && d.UploadID == nil {
		return Decision{}, Evidence
	}
	if d.Decision != "withdrawn" {
		if err := c.authorize(ctx, d, today); err != nil {
			return Decision{}, err
		}
	}
	d.ID = value.NewID()
	return c.Store.Append(ctx, d, key, controller, processor)
}

func (c Consent) authorize(ctx context.Context, d Decision, today value.Date) error {
	if c.People == nil {
		return Unavailable
	}
	if _, err := c.People.Guardian(ctx, d.GuardianID); err != nil {
		if errors.Is(err, people.ErrNotFound) {
			return Guardian
		}
		return Unavailable
	}
	for _, on := range []value.Date{d.DecidedOn, today} {
		id, _, _, err := c.People.GuardianAuthority(ctx, d.StudentID, d.GuardianID, on)
		if err != nil || id == (value.ID{}) || id != d.AuthorityID {
			return Authority
		}
	}
	return nil
}
