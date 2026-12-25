package domain

import (
	"errors"
	"fmt"
)

var (
	ErrOff           = errors.New("canteen: not switched on for this unit")
	ErrUnavailable   = errors.New("canteen: source unavailable")
	ErrNoStaff       = errors.New("canteen: account has no staff record")
	ErrNotFound      = errors.New("canteen: not found")
	ErrKeepersOnly   = errors.New("canteen: caller does not keep pocket money")
	ErrBankOnly      = errors.New("canteen: only the treasurer records the bank account")
	ErrHoldsMoney    = errors.New("canteen: keeper still holds pocket money")
	ErrBalanceShort  = errors.New("canteen: balance of the pupil is too low")
	ErrCashShort     = errors.New("canteen: pot or stall has less than the amount")
	ErrLimit         = errors.New("canteen: limit of the day is reached")
	ErrBalanceHigh   = errors.New("canteen: balance of the pupil gets too high")
	ErrTotalHigh     = errors.New("canteen: pocket money of the unit gets too high")
	ErrNameTaken     = errors.New("canteen: stall name already used")
	ErrOutside       = errors.New("canteen: outside stalls take no pocket money")
	ErrOwed          = errors.New("canteen: stall is still owed money")
	ErrCardUnknown   = errors.New("canteen: no such card")
	ErrCardBlocked   = errors.New("canteen: card is blocked")
	ErrReturned      = errors.New("canteen: purchase was returned before")
	ErrNotToday      = errors.New("canteen: purchase is not of today")
	ErrTooOld        = errors.New("canteen: purchase arrived too late")
	ErrMenuChanged   = errors.New("canteen: menu is not what the cashier saw")
	ErrAsked         = errors.New("canteen: correction was asked before")
	ErrDecided       = errors.New("canteen: correction is decided")
	ErrOwnRequest    = errors.New("canteen: nobody decides their own request")
	ErrUncorrectable = errors.New("canteen: movement cannot be corrected")
	ErrKeyReused     = errors.New("canteen: key was used for something else")
	ErrBusy          = errors.New("canteen: ledger is busy")
)

// VersionError refuses a write from an old version.
type VersionError struct{ Current int32 }

func (e *VersionError) Error() string {
	return fmt.Sprintf("canteen: record is at version %d", e.Current)
}

// FieldError names the field a person has to change.
type FieldError struct{ Field, Message string }

func (e *FieldError) Error() string { return e.Field + ": " + e.Message }

// EntryError says which pupil of a list stopped it.
type EntryError struct {
	Index int
	Err   error
}

func (e *EntryError) Error() string { return fmt.Sprintf("entry %d: %v", e.Index, e.Err) }
func (e *EntryError) Unwrap() error { return e.Err }
