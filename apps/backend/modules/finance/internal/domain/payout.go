package domain

import (
	"errors"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

var (
	ErrPayoutDatePast    = errors.New("payout-date-past")
	ErrPayoutClassBusy   = errors.New("payout-class-busy")
	ErrPayoutNothing     = errors.New("payout-nothing")
	ErrPayoutState       = errors.New("payout-state")
	ErrPayoutPaid        = errors.New("payout-has-payments")
	ErrPayoutMaker       = errors.New("payout-maker")
	ErrPayoutNotDue      = errors.New("payout-not-due")
	ErrPayoutAmount      = errors.New("payout-amount-changed")
	ErrAccountFrozen     = errors.New("account-frozen")
	ErrDebitPending      = errors.New("debit-pending")
	ErrPayoutUncounted   = errors.New("deposit-pending")
	ErrNothingToPay      = errors.New("nothing-to-pay")
	ErrPayoutClassAbsent = errors.New("payout-class-missing")
)

// Reasons an account is listed for payout. The leaving reasons are people's status events.
const (
	PayoutScheduled   = "scheduled"
	LeftGraduated     = "graduated"
	LeftWithdrawn     = "withdrawn"
	LeftTransferred   = "transferred_out"
	payoutReasonRunes = 200
)

// PayoutClass is one class of a payout day. Remaining is live; Paid is what was handed out in this payout.
type PayoutClass struct {
	Class           value.ID
	Remaining, Paid int32
	RemainingAmount value.Rupiah
	PaidAmount      value.Rupiah
}

// PayoutBatch is one day on which some classes collect their savings.
type PayoutBatch struct {
	ID          value.ID
	PayOn       value.Date
	Status      string
	Reason      *string
	RequestedBy value.ID
	RequestedAt time.Time
	DecidedBy   *value.ID
	DecidedAt   *time.Time
	EndedBy     *value.ID
	EndedAt     *time.Time
	Version     int32
	Classes     []PayoutClass
}

// Live reports whether the payout still counts pupils who have not collected.
func (b PayoutBatch) Live() bool { return b.Status == "waiting" || b.Status == "open" }

// Paid counts the payments made in the payout.
func (b PayoutBatch) Paid() int32 {
	var n int32
	for _, c := range b.Classes {
		n += c.Paid
	}
	return n
}

// PayoutPlan is what the treasurer asks the principal to approve.
type PayoutPlan struct {
	Key     string
	PayOn   value.Date
	Classes []value.ID
}

// Validate checks the plan on today and returns its classes once each.
func (p PayoutPlan) Validate(a CashActor, today value.Date) (PayoutPlan, error) {
	if !a.Treasurer {
		return p, ErrForbidden
	}
	if p.PayOn.Before(today) {
		return p, ErrPayoutDatePast
	}
	classes := slices.Clone(p.Classes)
	slices.SortFunc(classes, func(x, y value.ID) int { return strings.Compare(x.String(), y.String()) })
	p.Classes = slices.Compact(classes)
	if len(p.Classes) == 0 || slices.Contains(p.Classes, value.ID{}) {
		return p, ErrInvalidStatus
	}
	return p, nil
}

// PayoutDecision moves a payout: approve, reject, cancel or close.
type PayoutDecision struct {
	ID             value.ID
	Version        int32
	Action, Reason string
}

// Decide returns the payout after d, or why the actor may not do it (BR-003).
func (b PayoutBatch) Decide(a CashActor, d PayoutDecision, now time.Time) (PayoutBatch, error) {
	if err := b.mayDecide(a, d.Action); err != nil {
		return b, err
	}
	if b.Version != d.Version {
		return b, ErrStaleVersion
	}
	reason := strings.TrimSpace(d.Reason)
	if n := utf8.RuneCountInString(reason); (d.Action == "reject" || d.Action == "cancel") && (n < 3 || n > payoutReasonRunes) {
		return b, ErrInvalidStatus
	}
	staff := a.Staff
	switch d.Action {
	case "approve":
		b.Status, b.DecidedBy, b.DecidedAt = "open", &staff, &now
	case "reject":
		b.Status, b.DecidedBy, b.DecidedAt, b.Reason = "rejected", &staff, &now, &reason
	case "cancel":
		if b.Paid() > 0 {
			return b, ErrPayoutPaid
		}
		b.Status, b.EndedBy, b.EndedAt, b.Reason = "cancelled", &staff, &now, &reason
	case "close":
		b.Status, b.EndedBy, b.EndedAt = "closed", &staff, &now
	}
	b.Version++
	return b, nil
}

func (b PayoutBatch) mayDecide(a CashActor, action string) error {
	var role, state bool
	switch action {
	case "approve", "reject":
		role, state = a.Principal, b.Status == "waiting"
	case "cancel":
		role, state = a.Treasurer, b.Live()
	case "close":
		role, state = a.Treasurer, b.Status == "open"
	default:
		return ErrInvalidStatus
	}
	if !role {
		return ErrForbidden
	}
	if a.Principal && action != "cancel" && action != "close" && b.RequestedBy == a.Staff {
		return ErrPayoutMaker
	}
	if !state {
		return ErrPayoutState
	}
	return nil
}

// DuePayout is a savings account whose whole balance may be handed to a guardian.
type DuePayout struct {
	Account, Student value.ID
	Name             string
	Class            *value.ID
	Batch            *value.ID
	Reason           string // PayoutScheduled or why the pupil left
	LeftOn           *value.Date
	Balance          value.Rupiah
	// What stops the payment for now.
	Frozen, DebitPending, DepositPending bool
}

// Left reports whether the pupil left, so paying the balance closes the account.
func (d DuePayout) Left() bool { return d.LeftOn != nil }

// Blocked returns why the account cannot be paid now (FR-007), or nil. A pupil who stays may be paid while a deposit
// waits to be counted: it joins the next balance. For a pupil who left it would arrive in a closed account.
func (d DuePayout) Blocked() error {
	switch {
	case d.Frozen:
		return ErrAccountFrozen
	case d.DebitPending:
		return ErrDebitPending
	case d.Left() && d.DepositPending:
		return ErrPayoutUncounted
	case d.Balance <= 0:
		return ErrNothingToPay
	}
	return nil
}

// Payout is one balance handed to a guardian.
type Payout struct {
	ID, Account, Student value.ID
	Batch, Class         *value.ID
	Reason               string
	Amount               value.Rupiah
	PaidFrom             value.ID
	PostingDate          value.Date
	ReceiptNumber        string
	Guardian, PaidBy     value.ID
	PaidAt               time.Time
	ClosedAccount        bool
}

// PayCommand is the replay identity of a payment. The PIN is never part of it.
type PayCommand struct {
	Key                         string
	Account, PaidFrom, Guardian value.ID
	// Amount is the balance the guardian was shown.
	Amount value.Rupiah
}
