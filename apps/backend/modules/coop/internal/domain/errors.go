package domain

import (
	"errors"
	"fmt"
)

var (
	ErrOff           = errors.New("coop: not switched on for this unit")
	ErrUnavailable   = errors.New("coop: source unavailable")
	ErrNoStaff       = errors.New("coop: account has no staff record")
	ErrNotFound      = errors.New("coop: not found")
	ErrTaskOnly      = errors.New("coop: caller has no task here")
	ErrOfficerOnly   = errors.New("coop: caller is no officer")
	ErrHoldsMoney    = errors.New("coop: officer still holds money")
	ErrMember        = errors.New("coop: is a member already")
	ErrSavingsShort  = errors.New("coop: savings are too low")
	ErrCashShort     = errors.New("coop: pot or fund has less than the amount")
	ErrStockShort    = errors.New("coop: not enough on the shelf")
	ErrStockLeft     = errors.New("coop: goods are still on the shelf")
	ErrPriceChanged  = errors.New("coop: price is not what the officer saw")
	ErrNameTaken     = errors.New("coop: product name already used")
	ErrSchoolGoods   = errors.New("coop: uniforms and textbooks are closed")
	ErrReturned      = errors.New("coop: goods came back before")
	ErrOrderChanged  = errors.New("coop: order is no longer in that state")
	ErrManyOrders    = errors.New("coop: too many open orders")
	ErrAsked         = errors.New("coop: correction was asked before")
	ErrDecided       = errors.New("coop: correction is decided")
	ErrOwnRequest    = errors.New("coop: nobody approves their own work")
	ErrUncorrectable = errors.New("coop: movement cannot be corrected")
	ErrYearOpen      = errors.New("coop: only the year before this one is divided")
	ErrNoProfit      = errors.New("coop: nothing to divide")
	ErrNobody        = errors.New("coop: a part has nobody to go to")
	ErrDivided       = errors.New("coop: profit is divided")
	ErrProfitChanged = errors.New("coop: the calculation is not what was prepared")
	ErrKeyReused     = errors.New("coop: key was used for something else")
	ErrBusy          = errors.New("coop: ledger is busy")
)

// VersionError refuses a write from an old version.
type VersionError struct{ Current int32 }

func (e *VersionError) Error() string { return fmt.Sprintf("coop: record is at version %d", e.Current) }

// FieldError names the field a person has to change.
type FieldError struct{ Field, Message string }

func (e *FieldError) Error() string { return e.Field + ": " + e.Message }

// EntryError says which entry of a list stopped it.
type EntryError struct {
	Index int
	Err   error
}

func (e *EntryError) Error() string { return fmt.Sprintf("entry %d: %v", e.Index, e.Err) }
func (e *EntryError) Unwrap() error { return e.Err }
