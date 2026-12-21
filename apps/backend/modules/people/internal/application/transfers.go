package application

import (
	"context"
	"errors"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/people/internal/domain"
)

var (
	ErrDestination = errors.New("invalid destination")
	ErrAccepted    = errors.New("transfer already accepted")
	ErrPending     = errors.New("transfer no longer pending")
	ErrReinstate   = errors.New("student cannot be reinstated")
)

type Departure struct {
	Student            value.ID
	Version            int32
	On                 value.Date
	Destination        *value.ID
	School, NPSN, Note string
	Reinstate          bool
}
type Offer struct {
	ID, Source                value.ID
	Accepted                  *value.ID
	Status, Name, NISN, Birth string
	Guardians                 *int32
	On                        value.Date
	Created, Expires          time.Time
	Version                   int32
}
type Decision struct {
	ID               value.ID
	Version          int32
	Key, NIS, Reason string
	On               value.Date
}
type Transfers interface {
	ChangeEnrollment(context.Context, Departure, time.Time) (domain.Student, error)
	Incoming(context.Context, *value.ID, string, string, int32, time.Time) ([]Offer, string, error)
	Decide(context.Context, Decision, time.Time) (Offer, domain.Student, error)
}
