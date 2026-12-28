package ledger

import (
	"regexp"
	"unicode/utf8"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// accountState is what the pure core needs to know about one account.
type accountState struct {
	ID      AccountID
	Kind    Kind
	Closed  bool
	Balance value.Rupiah // on the normal side
	Last    pgtype.UUID  // the account's latest posting, the next posting's predecessor
}

// change returns the signed change a posting amount makes to an account's
// normal-side balance (BR-003): a debit raises an asset and lowers a liability.
func change(k Kind, amount value.Rupiah) value.Rupiah {
	if k.NormalSide() == Debit {
		return amount
	}
	return -amount
}

// apply runs the money rules of one validated journal over the accounts it
// touches, in posting order, without I/O. It returns each posting's balance
// after, or the first rule the journal breaks; on error nothing should be
// written. Book and the in-memory model share it, so the property tests prove
// what Postgres runs.
func apply(accounts map[AccountID]accountState, postings []Posting) ([]value.Rupiah, error) {
	after := make([]value.Rupiah, len(postings))
	for i, p := range postings {
		a, ok := accounts[p.Account]
		if !ok {
			return nil, ErrAccountNotFound
		}
		if a.Closed {
			return nil, ErrAccountClosed
		}
		c := change(a.Kind, p.Amount)
		next, err := ExactSum(a.Balance, c)
		if err != nil {
			return nil, err
		}
		if next < 0 && !a.Kind.AllowsNegative() {
			return nil, &InsufficientBalanceError{Account: a.ID, Balance: a.Balance, Shortfall: -next}
		}
		after[i] = next
	}
	return after, nil
}

var sourcePattern = regexp.MustCompile(`^[a-z]+\.[a-z_]+$`)

// validFields checks the journal fields Validate does not: source, source ref,
// day and memo (ErrInvalidJournal). Callers may not post as ledger.reversal.
func validFields(j Journal) bool {
	if len(j.Source) > 64 || !sourcePattern.MatchString(string(j.Source)) || j.Source == SourceReversal {
		return false
	}
	if j.SourceRef == (value.ID{}) || j.On.IsZero() {
		return false
	}
	return utf8.RuneCountInString(j.Memo) <= 200 && !hasControl(j.Memo)
}

func hasControl(s string) bool {
	for _, r := range s {
		if r < 0x20 || r == 0x7f {
			return true
		}
	}
	return false
}

// validReversal checks the reason and approval of a reversal (FR-006).
func validReversal(reason string, a Approval) bool {
	n := utf8.RuneCountInString(reason)
	if n < 10 || n > 500 || hasControl(reason) {
		return false
	}
	zero := value.ID{}
	return a.CorrectionID != zero && a.RequestedBy != zero && a.ApprovedBy != zero && a.RequestedBy != a.ApprovedBy
}

// negate returns the postings that undo ps, posting for posting (FR-005).
func negate(ps []Posting) []Posting {
	out := make([]Posting, len(ps))
	for i, p := range ps {
		out[i] = Posting{Account: p.Account, Amount: -p.Amount}
	}
	return out
}

// samePostings reports whether two journals move the same amounts on the same
// accounts, whatever their order (FR-004).
func samePostings(a, b []Posting) bool {
	if len(a) != len(b) {
		return false
	}
	m := make(map[AccountID]value.Rupiah, len(a))
	for _, p := range a {
		m[p.Account] = p.Amount
	}
	for _, p := range b {
		if amt, ok := m[p.Account]; !ok || amt != p.Amount {
			return false
		}
	}
	return true
}

// openDay is the earliest day a journal may be dated on (BR-007): today when it
// is after the lock, else the next posting day after the lock.
func openDay(today, lockedThrough value.Date, locked bool, next value.Date) value.Date {
	if !locked || today.After(lockedThrough) {
		return today
	}
	return next
}

// checkDay applies FR-008 to a journal's day.
func checkDay(on, lockedThrough value.Date, locked bool, open value.Date) error {
	if locked && !on.After(lockedThrough) {
		return ErrDayLocked
	}
	if on.After(open) {
		return ErrDateOutOfRange
	}
	return nil
}

// Reversals use Reverse, which copies the original postings with opposite signs.
func allowsSavingsSource(source Source) bool {
	switch source {
	case SourceGatewayRefund, SourceGatewaySettlement, SourceGatewayCapture, SourceGatewayApplication, SourceFeeInvoice, SourceFeePayment, SourceFeeContribution, SourceFeeOpeningArrear, SourceInvoiceReduction, SourceFeeReallocation, SourceFeeRefund, SourceFeeHandover, SourceFeeDeposit, SourceHandover, SourceHandoverCorrection, SourceCashTransfer, SourceShortageSettlement, SourceDayCloseDifference, SourceReversal,
		SourcePocketDeposit, SourcePocketPayout, SourcePocketSale, SourcePocketRefund, SourceStallPayment, SourcePocketTransfer,
		SourceCoopSaving, SourceCoopWithdrawal, SourceCoopLeaving, SourceCoopGoods, SourceCoopSale, SourceCoopReturn, SourceCoopCount, SourceCoopExpense, SourceCoopIncome,
		SourceCoopProfit, SourceCoopFundUse, SourceCoopTransfer:
		return false
	case SourceTellerDeposit, SourceCollectiveDeposit, SourceDepositCredit, SourceDepositCorrection, SourceMigration,
		"finance.withdrawal", "finance.deduction", "finance.payout", "finance.savings_payout":
		return true
	}
	return false
}
