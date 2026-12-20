package http_test

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/humatest"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	financehttp "github.com/cendekia-app/platform/apps/backend/modules/finance/internal/adapters/http"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
)

type checkRecorder struct {
	financehttp.CheckStore
	saved domain.RegionalCheck
}

func (r *checkRecorder) RecordRegionalCheck(ctx context.Context, c domain.RegionalCheck, key string) (domain.RegionalCheck, error) {
	if !tenancy.IsConsole(ctx) || key != "review" {
		return c, domain.ErrForbidden
	}
	c.ID = value.NewID()
	r.saved = c
	return c, nil
}

func TestRegionalCheckConsole(t *testing.T) {
	_, api := humatest.New(t)
	unit, actor := value.NewID(), value.NewID()
	api.UseMiddleware(func(c huma.Context, next func(huma.Context)) {
		next(huma.WithContext(c, tenancy.WithSubject(c.Context(), actor.String())))
	})
	h := financehttp.NewSavings(nil)
	store := &checkRecorder{}
	h.Checks = store
	staff := false
	h.RegisterContracts(app.Contracts{Unit: api, Global: api, Allow: func(_ huma.Context, p string) bool { return staff && p == "finance.regional_check.create" }})
	post := func(sources string, want int) {
		t.Helper()
		w := api.Post("/console/units/"+unit.String()+"/savings-regional-checks", "Idempotency-Key: review", "Content-Type: application/json", strings.NewReader(`{"checkedOn":"2026-01-01","reviewBy":"2027-01-01","region":"Kabupaten Cirebon","authority":"Dinas Pendidikan","scope":"school_held_voluntary_savings","outcome":"no_ban_found","sources":"`+sources+`"}`))
		if w.Code != want {
			t.Fatal(w.Code, w.Body.String())
		}
		if want == 201 {
			var result financehttp.RegionalCheck
			if err := json.Unmarshal(w.Body.Bytes(), &result); err != nil || result.RecordedBy != actor || result.UnitID != unit || result.ID != store.saved.ID {
				t.Fatal("wrong attribution", err)
			}
		}
	}
	post("Dokumen peraturan daerah", 403)
	staff = true
	post("1234567890", 422)
	post("Dokumen peraturan daerah", 201)
}
