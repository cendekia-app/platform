// Package http is finance's HTTP adapter: Huma operations that read a request,
// call a use case and turn domain errors into RFC 9457 problems. Request and
// response types sit next to their handlers; their tags carry validation and
// documentation, from which the OpenAPI document is generated.
package http

import (
	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/application"
)

// Savings serves the savings operations.
type Savings struct {
	savings *application.Savings
}

// NewSavings returns the savings operations backed by the use cases.
func NewSavings(savings *application.Savings) *Savings { return &Savings{savings: savings} }

// Register adds the savings operations to api.
func (h *Savings) Register(api huma.API) {
	h.registerAccounts(api)
	h.registerDeposits(api)
}
