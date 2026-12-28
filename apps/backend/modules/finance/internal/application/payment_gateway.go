package application

import (
	"context"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// PaymentGateway resolves an approved school merchant, issues by a stable order ID
// and authenticates the provider before any tenant scope is opened.
type PaymentGateway interface {
	Merchant(unit value.ID) (Merchant, bool)
	Report(context.Context, value.ID, value.Date) (ProviderReport, error)
	Issue(context.Context, GatewayOrder) (Instrument, error)
	Verify(binding value.ID, raw []byte, signature string, now time.Time) (ProviderCredit, error)
}
type Merchant struct {
	ID, Unit, Foundation, Bank value.ID
	Name                       string
	Lifetime                   time.Duration
}
type GatewayOrder struct {
	ID, Binding value.ID
	Amount      value.Rupiah
	Channel     string
	ExpiresAt   time.Time
}
type Instrument struct {
	Account string
	QRCode  []byte
}

type ProviderCredit struct {
	Merchant              Merchant
	Event, Payment, Order value.ID
	Amount, Quoted        value.Rupiah
	Channel               string
	PaidAt                time.Time
}

const (
	InvalidSignature   FeeError = "invalid-signature"
	GatewayUnavailable FeeError = "gateway-unavailable"
	OnlineFlag                  = "finance.online_payments"
	GuardianFeesFlag            = "finance.guardian_fee_web"
)
