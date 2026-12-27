package postgres

import (
	"testing"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	a "github.com/cendekia-app/platform/apps/backend/modules/notify/internal/application"
)

// TestEveryApprovalRouteRenders catches a route whose label the templates refuse: its notice would be retried forever
// and never reach the approver.
func TestEveryApprovalRouteRenders(t *testing.T) {
	t.Parallel()
	for name, r := range routes {
		if r.template != a.ApprovalRequested {
			continue
		}
		m := a.Message{
			Template: r.template, To: []a.Recipient{{StaffID: value.NewID()}}, SourceKey: "event",
			Params: map[string]string{"unitName": "Sekolah", "requestKind": r.label, "count": "1"},
		}
		if _, err := a.Render(m); err != nil {
			t.Errorf("%s (%q): %v", name, r.label, err)
		}
	}
}
