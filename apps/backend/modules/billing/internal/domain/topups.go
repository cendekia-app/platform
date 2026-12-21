package domain

import (
	"crypto/rand"
	"errors"
	"fmt"
	"math/big"
	"regexp"
	"strings"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

var (
	ErrTooManyPendingTopUps       = errors.New("billing: foundation already has 3 pending top-up requests")
	ErrTopUpAlreadyDecided        = errors.New("billing: top-up request already decided")
	ErrTopUpRequestNotFound       = errors.New("billing: top-up request not found")
	ErrBankReferenceUsed          = errors.New("billing: bank reference already recorded")
	ErrAdjustmentExceedsAvailable = errors.New("billing: adjustment exceeds available balance")
	ErrFoundationNotFound         = errors.New("billing: foundation not found")
	ErrInvalidTopUp               = errors.New("billing: invalid top-up")
	ErrInvalidAdjustment          = errors.New("billing: invalid adjustment")
	// ErrKeyReused refuses an idempotency key that already carried a different request.
	ErrKeyReused     = errors.New("idempotency key reused")
	ErrInvalidAlert  = errors.New("billing: invalid low-balance alert")
	ErrInvalidFilter = errors.New("billing: invalid filter")
)

const (
	MinTopUpRequestAmount   value.Rupiah = 10_000
	MaxTopUpRequestAmount   value.Rupiah = 50_000_000
	MaxPendingTopUpRequests              = 3
	MaxReceivedAmount       value.Rupiah = 1_000_000_000
	MaxAdjustmentAmount     value.Rupiah = 1_000_000_000
	MaxLowBalanceAlert      value.Rupiah = 1_000_000_000
	MinReasonLength                      = 10
	MaxReasonLength                      = 500
)

// Top-up request statuses matching billing.topup_request CHECK constraint.
const (
	TopUpStatusPending   = "pending"
	TopUpStatusVerified  = "verified"
	TopUpStatusRejected  = "rejected"
	TopUpStatusCancelled = "cancelled"
)

// Credit entry kinds matching billing.credit_entry CHECK constraint.
const (
	EntryKindTopUp      = "topup"
	EntryKindAdjustment = "adjustment"
	EntryKindReserve    = "reserve"
	EntryKindConsume    = "consume"
	EntryKindRelease    = "release"
)

var bankReferencePattern = regexp.MustCompile(`^[A-Za-z0-9./_-]+( [A-Za-z0-9./_-]+)*$`)

const topUpRefAlphabet = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZ"

// GenerateTopUpReference creates a random unique-style reference matching ^KRD-[0-9A-Z]{8}$.
func GenerateTopUpReference() (string, error) {
	var b strings.Builder
	b.WriteString("KRD-")
	maxIdx := big.NewInt(int64(len(topUpRefAlphabet)))
	for range 8 {
		n, err := rand.Int(rand.Reader, maxIdx)
		if err != nil {
			return "", fmt.Errorf("generate top-up reference: %w", err)
		}
		b.WriteByte(topUpRefAlphabet[n.Int64()])
	}
	return b.String(), nil
}

// ValidTopUpStatus reports whether status is one of the allowed top-up request statuses.
func ValidTopUpStatus(status string) bool {
	switch status {
	case TopUpStatusPending, TopUpStatusVerified, TopUpStatusRejected, TopUpStatusCancelled:
		return true
	default:
		return false
	}
}

// ValidEntryKind reports whether kind is one of the allowed credit entry kinds.
func ValidEntryKind(kind string) bool {
	switch kind {
	case EntryKindTopUp, EntryKindAdjustment, EntryKindReserve, EntryKindConsume, EntryKindRelease:
		return true
	default:
		return false
	}
}

// ValidateTopUpRequestAmount enforces BR-004 (Rp10.000 to Rp50.000.000).
func ValidateTopUpRequestAmount(amount value.Rupiah) error {
	if amount < MinTopUpRequestAmount || amount > MaxTopUpRequestAmount {
		return fmt.Errorf("%w: amount out of range", ErrInvalidTopUp)
	}
	return nil
}

// ValidateRejectReason enforces FR-017 (10 to 500 characters).
func ValidateRejectReason(reason string) error {
	if len(reason) < MinReasonLength || len(reason) > MaxReasonLength {
		return fmt.Errorf("%w: reason length", ErrInvalidTopUp)
	}
	return nil
}

// TransferInput holds the verified bank transfer details for FR-016 and FR-018.
type TransferInput struct {
	ReceivedAmount value.Rupiah
	BankReference  string
	ReceivedOn     value.Date
}

// Validate checks transfer bounds, bank reference formatting (FR-018a), and
// ensures receivedOn is not after today in Asia/Jakarta. Returns the normalized
// upper-cased bank reference.
func (t TransferInput) Validate(today value.Date) (string, error) {
	if t.ReceivedAmount < 1 || t.ReceivedAmount > MaxReceivedAmount {
		return "", fmt.Errorf("%w: receivedAmount", ErrInvalidTopUp)
	}
	if len(t.BankReference) < 3 || len(t.BankReference) > 100 || !bankReferencePattern.MatchString(t.BankReference) {
		return "", fmt.Errorf("%w: bankReference", ErrInvalidTopUp)
	}
	if t.ReceivedOn.IsZero() || t.ReceivedOn.After(today) {
		return "", fmt.Errorf("%w: receivedOn", ErrInvalidTopUp)
	}
	return strings.ToUpper(t.BankReference), nil
}

// AdjustmentInput holds a console credit balance correction (FR-019).
type AdjustmentInput struct {
	Key    string // the caller's idempotency key
	Amount value.Rupiah
	Reason string
}

// Validate checks non-zero bounds and reason length (FR-019).
func (a AdjustmentInput) Validate() error {
	if a.Amount == 0 || a.Amount < -MaxAdjustmentAmount || a.Amount > MaxAdjustmentAmount {
		return fmt.Errorf("%w: amount", ErrInvalidAdjustment)
	}
	if len(a.Reason) < MinReasonLength || len(a.Reason) > MaxReasonLength {
		return fmt.Errorf("%w: reason", ErrInvalidAdjustment)
	}
	return nil
}

// ValidateLowBalanceAlert checks threshold bounds (FR-020).
func ValidateLowBalanceAlert(alert value.Rupiah) error {
	if alert < 0 || alert > MaxLowBalanceAlert {
		return fmt.Errorf("%w: lowBalanceAlert", ErrInvalidAlert)
	}
	return nil
}

// TopUpRequest is a school's bank-transfer top-up request (FR-013..FR-017).
type TopUpRequest struct {
	ID             value.ID
	FoundationID   value.ID
	UnitID         value.ID
	Reference      string
	Amount         value.Rupiah
	Status         string
	RequestedBy    string
	RequestKey     string // set only on create
	RequestedAt    time.Time
	DecidedBy      string
	DecidedAt      *time.Time
	FundingID      *value.ID
	ReceivedAmount *value.Rupiah
	ReceivedOn     *value.Date
	RejectReason   string
	Version        int32
}

// TopUpRequestPage is a cursor-paginated slice of top-up requests.
type TopUpRequestPage struct {
	Items      []TopUpRequest
	NextCursor string
}

// CreditBalance is a foundation's prepaid credit wallet snapshot (FR-006, FR-021).
type CreditBalance struct {
	Balance         value.Rupiah
	Reserved        value.Rupiah
	Available       value.Rupiah
	LowBalanceAlert value.Rupiah
	Low             bool
	Version         int32
}

// ZeroBalance returns the default balance for a foundation without a wallet row yet (FR-021).
func ZeroBalance() CreditBalance {
	return CreditBalance{Version: 1}
}

// CreditEntry is one append-only ledger entry on a foundation's credit wallet (FR-007, FR-022).
type CreditEntry struct {
	ID            value.ID
	FoundationID  value.ID
	WalletID      value.ID
	UnitID        *value.ID
	Kind          string
	Feature       Feature
	Quantity      *int32
	Amount        value.Rupiah
	ReservationID *value.ID
	Source        string
	SourceRef     string
	Reason        string
	CreatedAt     time.Time
}

// CreditEntryPage is a cursor-paginated slice of credit entries ordered newest first, then ID.
type CreditEntryPage struct {
	Items      []CreditEntry
	NextCursor string
}

// CreditEntryFilter filters credit entries by service, kind, and Jakarta day range.
type CreditEntryFilter struct {
	Feature Feature
	Kind    string
	From    *value.Date
	To      *value.Date
}

// Validate checks filter enum values and date range ordering.
func (f CreditEntryFilter) Validate() error {
	if f.Feature != "" && !ValidFeature(f.Feature) {
		return fmt.Errorf("%w: feature", ErrInvalidFilter)
	}
	if f.Kind != "" && !ValidEntryKind(f.Kind) {
		return fmt.Errorf("%w: kind", ErrInvalidFilter)
	}
	if f.From != nil && f.To != nil && f.From.After(*f.To) {
		return fmt.Errorf("%w: from after to", ErrInvalidFilter)
	}
	return nil
}
