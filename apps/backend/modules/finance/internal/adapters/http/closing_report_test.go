package http

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/humatest"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
	"github.com/cendekia-app/platform/apps/backend/modules/org"
)

type reportAudit = audit.Service

func (f *reportFixture) RecordRead(_ context.Context, r audit.Read) error {
	f.prints = append(f.prints, r)
	return f.err
}

type reportFixture struct {
	org.Service
	reportAudit
	prints []audit.Read
	err    error
	application.DayCloseStore
	treasurer bool
	staff     value.ID
	row       domain.DayClose
}

func (f *reportFixture) LetterheadOn(context.Context, value.ID, value.Date) (org.Letterhead, error) {
	return org.Letterhead{Unit: org.UnitInfo{Name: "Sekolah Contoh"}, AddressLines: []string{"Jalan Contoh"}}, nil
}
func (f *reportFixture) CurrentStaff(context.Context) (value.ID, error) { return f.staff, nil }
func (f *reportFixture) CurrentRoles(context.Context) ([]string, error) {
	if f.treasurer {
		return []string{"treasurer"}, nil
	}
	return []string{"principal"}, nil
}
func (f *reportFixture) MembersWithRole(_ context.Context, role string) ([]value.ID, error) {
	if role == "principal" && !f.treasurer || role == "treasurer" && f.treasurer {
		return []value.ID{f.staff}, nil
	}
	return nil, nil
}
func (f *reportFixture) DayCloses(context.Context, application.DayCloseFilter) ([]domain.DayClose, error) {
	return []domain.DayClose{f.row}, nil
}

func closingAPI(t *testing.T) (humatest.TestAPI, *reportFixture, string) {
	t.Helper()
	_, api := humatest.New(t)
	scope := tenancy.Scope{Unit: value.NewID()}
	api.UseMiddleware(func(c huma.Context, next func(huma.Context)) {
		next(huma.WithContext(c, tenancy.With(tenancy.WithSubject(c.Context(), "principal"), scope)))
	})
	f := &reportFixture{staff: value.NewID(), row: domain.DayClose{ID: value.NewID(), Date: value.Today(value.SystemClock{}), Status: "counted", Report: "BA/2027/1", Expected: 60000, Counted: 50000, Note: "Selisih kas", Lines: []domain.CloseLine{{Kind: "handover_in", Count: 60, Amount: 60000}}, Denominations: []domain.DenominationCount{{Denomination: domain.Denomination{Value: 10000, Form: "note"}, Quantity: 5}}, Custody: []domain.CustodyHeld{{Staff: value.NewID(), Amount: 12000}}, Streams: []domain.StreamClose{{Stream: "fees", Expected: 90000, Counted: 88000}}}}
	h := Savings{Org: f, DayCloses: application.DayCloses{Audit: f, Roles: f, Store: f}}
	h.registerDayCloseContracts(app.Contracts{Unit: api, Allow: func(huma.Context, string) bool { return true }})
	path := "/savings/day-closes/" + f.row.ID.String()
	return api, f, path
}

func TestClosingReportPDF(t *testing.T) {
	api, f, path := closingAPI(t)
	if r := api.Get(path, "Accept: application/pdf"); r.Code != 409 || !strings.Contains(r.Body.String(), "day-close-not-locked") {
		t.Fatal(r.Code, r.Body.String())
	}
	if r := api.Get(path); r.Code != 200 || !json.Valid(r.Body.Bytes()) {
		t.Fatal(r.Code, r.Body.String())
	}
	if len(f.prints) != 0 {
		t.Fatal("unexpected print audit")
	}
	f.row.Status = "locked"
	f.err = errors.New("audit failed")
	if r := api.Get(path, "Accept: application/pdf"); r.Code != 503 || strings.Contains(r.Body.String(), "%PDF") {
		t.Errorf("audit failure returned %d", r.Code)
	}
	f.err = nil
	times := make([]time.Duration, 0, 50)
	for range 50 {
		start := time.Now()
		r := api.Get(path, "Accept: application/pdf")
		times = append(times, time.Since(start))
		if r.Code != 200 || r.Header().Get("Content-Type") != "application/pdf" {
			t.Fatal(r.Code, r.Header())
		}
		for _, s := range []string{"%PDF-1.4", "Sekolah Contoh", "Jalan Contoh", "BA/2027/1", "Serah terima", "Kertas", "-Rp 10.000", "Selisih kas", "Rp 12.000", "Biaya sekolah di brankas", "-Rp 2.000", "Bendahara", "Kepala sekolah", "%%EOF"} {
			if !strings.Contains(r.Body.String(), s) {
				t.Fatal("missing", s)
			}
		}
	}
	if len(f.prints) != 51 {
		t.Fatalf("got %d print audits", len(f.prints))
	}
	for _, r := range f.prints {
		if r.Operation != "getDayClose" || r.Purpose != "print" || r.TargetType != "finance.day_close" || r.TargetCount != 1 || !slices.Equal(r.TargetIDs, []value.ID{f.row.ID}) {
			t.Fatalf("print audit: %+v", r)
		}
	}
	slices.Sort(times)
	if times[47] > 2*time.Second {
		t.Fatalf("p95 %v", times[47])
	}
}

func TestDayCloseBlindRecount(t *testing.T) {
	api, f, path := closingAPI(t)
	f.treasurer = true
	f.row.CreatedBy = f.staff
	f.row.Attempts = 1
	r := api.Get(path)
	var fields map[string]json.RawMessage
	if r.Code != 200 || json.Unmarshal(r.Body.Bytes(), &fields) != nil {
		t.Fatal(r.Code, r.Body.String())
	}
	for _, key := range []string{"openingAmount", "expectedAmount", "countedAmount", "differenceAmount", "lines", "denominations", "streams"} {
		if _, found := fields[key]; found {
			t.Errorf("leaked %s", key)
		}
	}

	f.row.Recounters = []value.ID{value.NewID()}
	if r = api.Get(path); r.Code != 200 || strings.Contains(r.Body.String(), "expectedAmount") {
		t.Fatal("another staff recount disclosed results")
	}
	f.row.Recounters = append(f.row.Recounters, f.staff)
	if r = api.Get(path); r.Code != 200 || !strings.Contains(r.Body.String(), "expectedAmount") {
		t.Fatal("recounter cannot see results")
	}
	f.treasurer = false
	f.row.Recounters = nil
	if r = api.Get(path); r.Code != 200 || !strings.Contains(r.Body.String(), "expectedAmount") {
		t.Fatal("principal cannot see results")
	}
}

// Every line the API can name has words on the printed report, so no amount stands without a reason.
func TestClosingReportNamesEveryLine(t *testing.T) {
	t.Parallel()
	field, _ := reflect.TypeFor[DayCloseLine]().FieldByName("Kind")
	for kind := range strings.SplitSeq(field.Tag.Get("enum"), ",") {
		if closeLineLabels[kind] == "" {
			t.Errorf("the closing report has no label for %s", kind)
		}
	}
}
