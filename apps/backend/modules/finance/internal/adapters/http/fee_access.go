package http

import (
	"context"
	"errors"
	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/application"
	"github.com/danielgtaylor/huma/v2"
	"strings"
)

func feeOperation[I, O any](h *Savings, c app.Contracts, permission string, op huma.Operation) {
	if h.Fees == nil {
		app.Stub[I, O](c, "unit", permission, op)
		return
	}
	app.Handle[I, O](c, "unit", permission, op, func(ctx context.Context, in *I) (*O, error) {
		if err := h.Fees.Authorize(ctx, permission, op.Method != "GET"); err != nil {
			return nil, feeProblem(err)
		}
		// No production approval has been granted for fee authority or opening books.
		if strings.HasPrefix(permission, "finance.fee_opening_arrear.") || permission == "finance.fee_payment.record" || permission == "finance.fee_contribution.record" {
			return nil, feeProblem(application.FeeCustodyUnavailable)
		}
		return nil, feeProblem(application.FeeUnauthorised)
	})
}

func feeProblem(err error) error {
	var code application.FeeError
	if !errors.As(err, &code) {
		code = application.FeeDependency
	}
	status, title := 503, "Perubahan belum tersimpan. Coba lagi"
	switch code {
	case "module-not-active":
		status, title = 403, "Modul keuangan belum aktif"
	case "module-read-only", application.FeeReadOnly:
		status, title = 403, "Tagihan hanya dapat dilihat saat ini"
	case application.FeeForbidden:
		status, title = 403, "Anda tidak punya akses"
	case application.FeeUnauthorised:
		status, title = 422, "Unit ini belum diizinkan memungut biaya tersebut"
	case application.FeeCustodyUnavailable:
		status, title = 409, "Kas atau rekening tujuan tidak tersedia"
	}
	return &app.ProblemDetails{Type: "https://cendekia.app/problems/" + string(code), Status: status, Title: title}
}
