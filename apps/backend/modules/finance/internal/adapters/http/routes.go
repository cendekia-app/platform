// Package http is finance's HTTP adapter: Huma operations that read a request,
// call a use case and turn domain errors into RFC 9457 problems. Request and
// response types sit next to their handlers; their tags carry validation and
// documentation, from which the OpenAPI document is generated.
package http

import (
	nethttp "net/http"

	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/org"
	"github.com/cendekia-app/platform/apps/backend/modules/people"
)

type result[T any] struct{ Body T }

type pdfOutput struct {
	Body func(huma.Context)
}

func pdfResponse() map[string]*huma.Response {
	return map[string]*huma.Response{
		"200": {
			Description: "PDF document",
			Content: map[string]*huma.MediaType{
				"application/pdf": {
					Schema: &huma.Schema{Type: "string", Format: "binary", MaxLength: new(10485760)},
				},
			},
		},
	}
}

// requireIfMatch answers 428 precondition-required when an update carries no
// If-Match header. The header is optional in the schema so that its absence is
// not a 422 validation error; a present but malformed value still is.
func requireIfMatch(ifMatch string) []error {
	if ifMatch != "" {
		return nil
	}
	return []error{&app.ProblemDetails{
		Type:   "https://cendekia.app/problems/precondition-required",
		Title:  "Muat ulang halaman, lalu coba lagi",
		Status: nethttp.StatusPreconditionRequired,
		Detail: "If-Match header is required",
	}}
}

func ifMatchErrors() []int {
	return []int{nethttp.StatusConflict, nethttp.StatusPreconditionFailed, nethttp.StatusPreconditionRequired}
}

// Savings serves the savings operations.
type Savings struct {
	Family          application.FamilySavings
	Collections     *application.Collections
	Fees            *application.FeeAccess
	Reports         application.Reports
	Requests        application.Requests
	Payouts         application.Payouts
	Names           NameDirectory
	cardLimits      cardWindow
	StudentCards    people.Cards
	Reconciliations ReconciliationStore
	Metrics         application.Metrics
	Checks          CheckStore
	Documents       *application.Documents
	Custody         application.Custody
	Tasks           application.SavingsTasks
	Org             org.Service
	Handovers       application.Handovers
	Differences     application.Differences
	DayCloses       application.DayCloses
	Cards           application.CardReader
	savings         *application.Savings
	accounts        *application.Accounts
	reads           *application.AccountReads
	Deposits        application.Deposits
	History         application.DepositHistory
	Receipts        application.Receipts
	LocalDemo       bool
}

// NewSavings returns the savings operations backed by the use cases.
func NewSavings(savings *application.Savings) *Savings { return &Savings{savings: savings} }

// Register adds the savings operations to api.
func (h *Savings) Register(api huma.API) {
	h.registerAccounts(api)
	h.registerDeposits(api)
}

// RegisterContracts registers finance's contract stubs without enabling them.
func RegisterContracts(c app.Contracts) { (&Savings{}).RegisterContracts(c) }

// RegisterContracts registers finance's contract operations, backed by the available services.
func (h *Savings) RegisterContracts(c app.Contracts) {
	h.registerFeeContracts(c)
	h.registerReconciliationContracts(c)
	h.registerMetrics(c)
	h.registerAccountContracts(c)
	h.registerCardContracts(c)
	h.registerReportContracts(c)
	h.registerDebitContracts(c)
	h.registerPayoutContracts(c)
	h.registerCustodyContracts(c)
	h.registerDepositContracts(c)
	h.registerFamily(c)
}
