package application

import (
	"context"

	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
)

// ProviderReport comes only from the merchant's authenticated reporting channel.
// Neither the HTTP body nor a staff upload can supply its contents.
type ProviderReport struct {
	Binding, Bank value.ID
	Day           value.Date
	Currency      string
	Batches       []ProviderBatch
	Refunds       []RefundResult
}
type ProviderBatch struct {
	domain.Remittance
	Reference string
}
type RefundResult struct {
	Request, Payment, Refund value.ID
	Amount                   value.Rupiah
	Status                   string
}

// ReadReport does not hold the unit's fee lock across a provider request.
func ReadReport(ctx context.Context, g PaymentGateway, day value.Date) (ProviderReport, error) {
	scope, ok := tenancy.From(ctx)
	if !ok || !scope.Write || scope.Unit == (value.ID{}) || len(scope.Units) > 0 {
		return ProviderReport{}, FeeForbidden
	}
	if g == nil {
		return ProviderReport{}, GatewayUnavailable
	}
	m, ok := g.Merchant(scope.Unit)
	if !ok || m.Unit != scope.Unit || m.Foundation != scope.Foundation || m.ID == (value.ID{}) || m.Bank == (value.ID{}) {
		return ProviderReport{}, GatewayUnavailable
	}
	r, err := g.Report(ctx, m.ID, day)
	if err != nil || !r.valid(m, day) {
		return ProviderReport{}, GatewayUnavailable
	}
	return r, nil
}
func (r ProviderReport) valid(m Merchant, day value.Date) bool {
	if r.Bank != m.Bank || r.Binding != m.ID || r.Currency != "IDR" || r.Day != day || len(r.Batches) > 100 || len(r.Refunds) > 500 {
		return false
	}
	for _, b := range r.Batches {
		if !statementReference.MatchString(b.Reference) || b.ID == (value.ID{}) || len(b.Payments) > 500 || len(b.Refunds) > 500 {
			return false
		}
	}
	return true
}

func (r RefundResult) Final() bool {
	return r.Request != (value.ID{}) && r.Payment != (value.ID{}) && r.Refund != (value.ID{}) && r.Amount >= 1 && (r.Status == "completed" || r.Status == "failed")
}
