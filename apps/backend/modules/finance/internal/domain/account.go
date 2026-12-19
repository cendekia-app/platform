// Package domain holds finance's entities, rules and errors. It is plain Go:
// no HTTP, no SQL and no framework, so every rule here is tested without I/O.
//
// Savings (Tabungan) is a per-student balance for school expenses (canteen,
// uniforms, and so on) that can be debited directly. It is not goal-based
// saving. Funds stay in the school's own account.
package domain

import (
	"errors"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// ErrAccountNotFound means the account does not exist in this unit.
var ErrAccountNotFound = errors.New("rekening tabungan tidak ditemukan")

// Account is a student's savings account.
type Account struct {
	ID              value.ID
	StudentID       value.ID
	Balance         value.Rupiah
	LedgerAccountID value.ID
	Linked          bool
	Status          string
	Version         int32
	OpenedOn        value.Date
	ClosedOn        *value.Date
	FrozenReason    *string
}
