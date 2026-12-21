package domain

import (
	"errors"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

var (
	ErrMissingOfficial = errors.New("appointment not found")
	ErrInEffect        = errors.New("appointment already effective")
	ErrCancelled       = errors.New("appointment cancelled")
	ErrOrder           = errors.New("appointment out of order")
	ErrStale           = errors.New("stale version")
	ErrInvalidOfficial = errors.New("invalid appointment")
	ErrReplay          = errors.New("submission differs")
)

type Appointment struct {
	ID             value.ID
	Position, Name string
	Staff          *value.ID
	Kind, Number   string
	Evidence       *value.ID
	Start          value.Date
	End            *value.Date
	Status         string
	Version        int32
	Created        time.Time
}
type AppointmentChange struct {
	ID                    value.ID
	Version               int32
	Key, Position         string
	Staff                 *value.ID
	Name                  *string
	Start                 *value.Date
	Cancel, SetIdentifier bool
	Kind, Number          string
	Evidence              *value.ID
}

func (a Appointment) Change(c AppointmentChange, today value.Date) (Appointment, error) {
	if a.Version != c.Version {
		return a, ErrStale
	}
	if a.Status == "cancelled" {
		return a, ErrCancelled
	}
	if c.Cancel || c.Start != nil && *c.Start != a.Start {
		if !a.Start.After(today) || c.Start != nil && !c.Start.After(today) {
			return a, ErrInEffect
		}
		if c.Start != nil {
			a.Start = *c.Start
		}
		if c.Cancel {
			a.Status = "cancelled"
		}
	}
	if c.Name != nil {
		a.Name = *c.Name
	}
	if c.SetIdentifier {
		a.Kind, a.Number, a.Evidence = c.Kind, c.Number, c.Evidence
	}
	return a, nil
}
func (a Appointment) Fields() map[string]string {
	staff := ""
	if a.Staff != nil {
		staff = a.Staff.String()
	}
	evidence := ""
	if a.Evidence != nil {
		evidence = a.Evidence.String()
	}
	return map[string]string{"staffId": staff, "position": a.Position, "effectiveFrom": a.Start.String(), "status": a.Status, "name": a.Name, "identifierKind": a.Kind, "identifier": a.Number, "identifierEvidenceRef": evidence}
}
