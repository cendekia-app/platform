package http_test

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humago"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/access"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	financehttp "github.com/cendekia-app/platform/apps/backend/modules/finance/internal/adapters/http"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
	"github.com/cendekia-app/platform/apps/backend/modules/people"
)

type slipStore struct {
	application.ReceiptStore
	rows    []domain.ReceiptSlip
	printed map[value.ID]bool
	fail    bool
}

func (s *slipStore) Receipts(_ context.Context, f application.ReceiptFilter) ([]domain.ReceiptSlip, error) {
	if s.fail {
		return nil, errors.New("synthetic diagnostic")
	}
	var out []domain.ReceiptSlip
	for _, r := range s.rows {
		if (f.Account == nil || *f.Account == r.Account) && (f.All || slicesContains(f.Classes, r.Class)) && (f.Deposit == nil || *f.Deposit == r.Deposit) && (f.ID == nil || *f.ID == r.ID) {
			out = append(out, r)
		}
	}
	return out, nil
}

func (s *slipStore) MarkPrinted(_ context.Context, ids []value.ID, _ string) (map[value.ID]bool, error) {
	before := map[value.ID]bool{}
	for _, id := range ids {
		before[id], s.printed[id] = s.printed[id], true
	}
	return before, nil
}

func slicesContains(ids []value.ID, id value.ID) bool {
	for _, x := range ids {
		if x == id {
			return true
		}
	}
	return false
}

type classOnly struct {
	access.Service
	classes []value.ID
}

func (c classOnly) Filter(context.Context, string, value.Date) (access.Filter, error) {
	return access.Filter{ClassGroups: c.classes}, nil
}

type readLog struct {
	audit.Service
	fail bool
}

func (l readLog) RecordRead(context.Context, audit.Read) error {
	if l.fail {
		return errors.New("down")
	}
	return nil
}

type namesOnly struct{ people.Service }

func (namesOnly) ClassGroupName(context.Context, value.ID) (string, error) { return "7A", nil }

func (namesOnly) StudentsByIDs(ctx context.Context, ids []value.ID) ([]people.StudentInfo, error) {
	scope, _ := tenancy.From(ctx)
	out := make([]people.StudentInfo, len(ids))
	for i, id := range ids {
		out[i] = people.StudentInfo{ID: id, UnitID: scope.Unit, FullName: "Aisyah Putri"}
	}
	return out, nil
}

func (namesOnly) Staff(context.Context, value.ID, value.Date) (people.StaffInfo, error) {
	return people.StaffInfo{FullName: "Ibu Sari"}, nil
}

// getDepositReceipts prints what #834's print/share reads: a PDF, SALINAN from the second print, 404 for another class.
func TestDepositReceiptsPDF(t *testing.T) {
	unit, class := value.NewID(), value.NewID()
	ctx := tenancy.WithSubject(tenancy.With(t.Context(), tenancy.Scope{Unit: unit}), "teacher")
	deposit := value.NewID()
	store := &slipStore{printed: map[value.ID]bool{}, rows: []domain.ReceiptSlip{
		{ID: value.NewID(), Deposit: deposit, Account: value.NewID(), Class: class, Student: value.NewID(), Number: "TAB-1", Amount: 5000, Status: "pending", Pending: 9000, BalanceAfter: 0, Channel: "collective"},
	}}
	log := &readLog{}
	h := financehttp.NewSavings(nil)
	h.Receipts = application.Receipts{Store: store, Access: classOnly{classes: []value.ID{class}}, Audit: log, Classes: namesOnly{}, People: namesOnly{}, Clock: value.SystemClock{}}
	mux := http.NewServeMux()
	api := humago.New(mux, huma.DefaultConfig("receipts", "1"))
	api.UseMiddleware(func(c huma.Context, next func(huma.Context)) { next(huma.WithContext(c, ctx)) })
	h.RegisterContracts(app.Contracts{Unit: api, Global: api, Allow: func(huma.Context, string) bool { return true }})

	get := func(id value.ID) *httptest.ResponseRecorder {
		req := httptest.NewRequestWithContext(ctx, "GET", "/savings/deposits/"+id.String()+"/receipts", nil)
		req.Header.Set("Accept", "application/pdf")
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		return rec
	}
	for _, path := range []string{"/savings/receipts", "/savings/receipts/" + store.rows[0].ID.String()} {
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequestWithContext(ctx, "GET", path, nil))
		if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"className":"7A"`) {
			t.Errorf("missing receipt class on %s", path)
		}
	}
	store.fail = true
	if r := get(deposit); r.Code != http.StatusInternalServerError || strings.Contains(r.Body.String(), "synthetic diagnostic") {
		t.Error("dependency failure was not redacted")
	}
	store.fail = false
	zero := (value.ID{}).String()
	for _, query := range []string{"accountId", "depositId"} {
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequestWithContext(ctx, "GET", "/savings/receipts?"+query+"="+zero, nil))
		if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"items":[]`) {
			t.Errorf("zero %s: %d", query, rec.Code)
		}
	}
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequestWithContext(ctx, "GET", "/savings/receipts/"+zero, nil))
	if rec.Code != http.StatusNotFound {
		t.Errorf("zero receipt: %d", rec.Code)
	}
	if res := get(value.ID{}); res.Code != http.StatusNotFound || len(store.printed) != 0 {
		t.Errorf("zero deposit: %d, prints %d", res.Code, len(store.printed))
	}
	op := api.OpenAPI().Paths["/savings/receipts/{receiptId}"].Get
	if op.Responses["200"].Content["application/pdf"] != nil {
		t.Error("single receipt advertises PDF")
	}
	for _, param := range op.Parameters {
		if param.Name == "Accept" && strings.Contains(fmt.Sprint(param.Schema.Enum), "application/pdf") {
			t.Error("single receipt accepts PDF")
		}
	}
	res := get(deposit)
	for _, want := range []string{"Menunggu dihitung bendahara", "Rp9.000", "(7A)"} {
		if !bytes.Contains(res.Body.Bytes(), []byte(want)) {
			t.Errorf("missing %q", want)
		}
	}
	if body := res.Body.Bytes(); res.Code != http.StatusOK || res.Header().Get("Content-Type") != "application/pdf" || !bytes.HasPrefix(body, []byte("%PDF-1.4")) ||
		!bytes.Contains(body, []byte("Aisyah Putri")) || !bytes.Contains(body, []byte("Rp5.000")) || bytes.Contains(body, []byte("SALINAN")) {
		t.Fatalf("first print: %d %s %.80q", res.Code, res.Header().Get("Content-Type"), body)
	}
	if res = get(deposit); res.Code != http.StatusOK || !bytes.Contains(res.Body.Bytes(), []byte("SALINAN")) {
		t.Fatalf("second print: %d, SALINAN missing", res.Code)
	}
	if res = get(value.NewID()); res.Code != http.StatusNotFound {
		t.Fatalf("unknown deposit: %d", res.Code)
	}
	log.fail = true
	if res = get(deposit); res.Code != http.StatusServiceUnavailable || !strings.Contains(res.Body.String(), "audit-unavailable") || bytes.HasPrefix(res.Body.Bytes(), []byte("%PDF")) {
		t.Fatalf("print with a failed audit: %d %s", res.Code, res.Body.String())
	}
}
