package http_test

import (
	"strings"
	"testing"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/humatest"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	financehttp "github.com/cendekia-app/platform/apps/backend/modules/finance/internal/adapters/http"
)

func TestPilotMetricsRangeAndPermission(t *testing.T) {
	_, api := humatest.New(t)
	api.UseMiddleware(func(c huma.Context, next func(huma.Context)) {
		next(huma.WithContext(c, tenancy.WithSubject(c.Context(), value.NewID().String())))
	})
	staff := false
	financehttp.RegisterContracts(app.Contracts{Global: api, Unit: api, Allow: func(_ huma.Context, p string) bool { return staff && p == "finance.pilot_metrics.read" }})
	path := "/console/pilot-metrics?foundationId=" + value.NewID().String() + "&from=2026-12-28&to="
	if w := api.Get(path + "2027-01-04"); w.Code != 403 {
		t.Errorf("permission: %d", w.Code)
	}
	staff = true
	for _, end := range []string{"2027-07-05", "2026-12-28", "2026-12-21", "2027-01-05", "invalid", ""} {
		w := api.Get(path + end)
		if w.Code != 422 || end == "2027-07-05" && !strings.Contains(w.Body.String(), "range-too-long") {
			t.Errorf("%s: %d %s", end, w.Code, w.Body.String())
		}
	}
}
