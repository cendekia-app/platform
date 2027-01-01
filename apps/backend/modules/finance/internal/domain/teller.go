package domain

import (
	"errors"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// Teller errors are intentionally independent of the account balance.
var (
	ErrCardBlocked     = errors.New("card blocked")
	ErrNotRegistered   = errors.New("student not registered")
	ErrStudentLookup   = errors.New("student status unavailable")
	ErrChannelDisabled = errors.New("deposit channel disabled")
)

// Card is the matched card, including a blocked one.
type Card struct {
	ID, Account value.ID
	Status      string
	Version     int32
}

// Check refuses a card belonging to a different account without disclosing its status.
func (c Card) Check(id, account value.ID) error {
	if c.ID != id || c.Account != account || id == (value.ID{}) || c.Status != "active" {
		return ErrCardBlocked
	}
	return nil
}
