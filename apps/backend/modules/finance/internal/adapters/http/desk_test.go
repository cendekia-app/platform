package http

import (
	"errors"
	"testing"

	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/application"
)

func TestDeskReceiptRequiresApproval(t *testing.T) {
	for _, kind := range []string{"withdrawal", "deduction"} {
		for _, status := range []string{"pending_approval", "expired", "declined", "cancelled"} {
			data, err := new(Savings).debitPDF(t.Context(), kind, application.Deduction{Status: status})
			var problem interface{ GetStatus() int }
			if len(data) != 0 || !errors.As(err, &problem) || problem.GetStatus() != 409 {
				t.Fatalf("%s %s: %v", kind, status, err)
			}
		}
	}
}
