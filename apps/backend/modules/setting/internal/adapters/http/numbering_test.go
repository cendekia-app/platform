package http_test

import (
	"context"
	"encoding/json"
	"fmt"
	nethttp "net/http"
	"strings"
	"testing"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/humatest"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	settinghttp "github.com/cendekia-app/platform/apps/backend/modules/setting/internal/adapters/http"
	"github.com/cendekia-app/platform/apps/backend/modules/setting/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/setting/internal/domain"
)

type fakeStore struct {
	series []domain.Series
	issued []domain.Issued
	err    error
}

func (f fakeStore) ListSeries(_ context.Context, after string, limit int, _ value.Date) ([]domain.Series, error) {
	var out []domain.Series
	for _, s := range f.series {
		if s.Code > after && len(out) < limit {
			out = append(out, s)
		}
	}
	return out, nil
}

func (f fakeStore) UpdateSeries(context.Context, value.ID, int32, domain.SeriesChange, value.Date) (domain.Series, error) {
	return f.series[0], f.err
}

func (f fakeStore) ListIssued(_ context.Context, _ value.ID, _ string, after int64, limit int) ([]domain.Issued, error) {
	if f.err != nil {
		return nil, f.err
	}
	var out []domain.Issued
	for _, i := range f.issued {
		if i.Seq > after && len(out) < limit {
			out = append(out, i)
		}
	}
	return out, nil
}

func newAPI(t *testing.T, store fakeStore, allow bool) humatest.TestAPI {
	t.Helper()
	_, api := humatest.New(t)
	api.UseMiddleware(func(ctx huma.Context, next func(huma.Context)) {
		next(huma.WithContext(ctx, tenancy.WithSubject(ctx.Context(), "admin")))
	})
	h := settinghttp.NewNumbering(&application.Numbering{Store: store, Clock: value.FixedClock{T: time.Date(2027, 1, 5, 3, 0, 0, 0, time.UTC)}})
	h.RegisterContracts(app.Contracts{Unit: api, Global: api, Allow: func(huma.Context, string) bool { return allow }})
	return api
}

func sample(code string) domain.Series {
	return domain.Series{ID: value.NewID(), Code: code, Title: code, Format: "KW/{YYYY}/{SEQ:6}", Reset: domain.Yearly, StartAt: 1, Version: 1, NextNumber: "KW/2027/000001"}
}

func TestListNumberSeriesPages(t *testing.T) {
	api := newAPI(t, fakeStore{series: []domain.Series{sample("A"), sample("B"), sample("C")}}, true)
	first := api.Get("/number-series?limit=2")
	var page struct {
		Items      []map[string]any `json:"items"`
		NextCursor *string          `json:"nextCursor"`
	}
	if err := json.Unmarshal(first.Body.Bytes(), &page); err != nil || first.Code != nethttp.StatusOK || len(page.Items) != 2 || page.NextCursor == nil {
		t.Fatal(first.Code, first.Body.String(), err)
	}
	second := api.Get("/number-series?limit=2&cursor=" + *page.NextCursor)
	var rest struct {
		Items      []map[string]any `json:"items"`
		NextCursor *string          `json:"nextCursor"`
	}
	if err := json.Unmarshal(second.Body.Bytes(), &rest); err != nil || len(rest.Items) != 1 || rest.Items[0]["code"] != "C" || rest.NextCursor != nil {
		t.Fatal(second.Code, second.Body.String(), err)
	}
}

func TestNumberSeriesNeedsPermission(t *testing.T) {
	api := newAPI(t, fakeStore{series: []domain.Series{sample("A")}}, false)
	if got := api.Get("/number-series"); got.Code != nethttp.StatusForbidden {
		t.Fatal(got.Code, got.Body.String())
	}
}

func TestUpdateNumberSeriesProblems(t *testing.T) {
	id := value.NewID()
	cases := []struct {
		name   string
		err    error
		header string
		body   string
		status int
		kind   string
	}{
		{"in use", domain.ErrSeriesInUse, `"1"`, `{"startAt":5}`, nethttp.StatusConflict, "series-in-use"},
		{"stale", domain.ErrStaleVersion, `"1"`, `{"startAt":5}`, nethttp.StatusPreconditionFailed, "version-mismatch"},
		{"audit down", fmt.Errorf("record: %w", domain.ErrAuditUnavailable), `"1"`, `{"startAt":5}`, nethttp.StatusServiceUnavailable, "audit-unavailable"},
		{"missing", domain.ErrSeriesNotFound, `"1"`, `{"startAt":5}`, nethttp.StatusNotFound, "not-found"},
		{"bad format", fmt.Errorf("check: %w", domain.Invalid("harus ada satu {SEQ:n}")), `"1"`, `{"format":"KW/{YYYY}"}`, nethttp.StatusUnprocessableEntity, "invalid-number-format"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			api := newAPI(t, fakeStore{series: []domain.Series{sample("A")}, err: c.err}, true)
			res := api.Patch("/number-series/"+id.String(), "If-Match: "+c.header, "Content-Type: application/json", strings.NewReader(c.body))
			var p app.ProblemDetails
			if err := json.Unmarshal(res.Body.Bytes(), &p); err != nil || res.Code != c.status || !strings.HasSuffix(p.Type, "/"+c.kind) {
				t.Fatal(res.Code, res.Body.String(), err)
			}
		})
	}
}

// TestUpdateNumberSeriesNamesTheRule: a refused format says which rule it breaks (0010 AC-017).
func TestUpdateNumberSeriesNamesTheRule(t *testing.T) {
	for format, rule := range map[string]string{
		"KW/{YYYY}/{SEQ:6}/{SEQ:2}": "tepat satu",
		"kw/{YYYY}/{SEQ:6}":         "huruf besar",
		"{YYYY}-{SEQ:12}":           "1 sampai 9",
	} {
		t.Run(format, func(t *testing.T) {
			api := newAPI(t, fakeStore{series: []domain.Series{sample("A")}}, true)
			res := api.Patch("/number-series/"+value.NewID().String(), "If-Match: \"1\"", "Content-Type: application/json", strings.NewReader(`{"format":"`+format+`"}`))
			var p app.ProblemDetails
			if err := json.Unmarshal(res.Body.Bytes(), &p); err != nil || res.Code != nethttp.StatusUnprocessableEntity || !strings.HasSuffix(p.Type, "/invalid-number-format") || !strings.Contains(p.Title, rule) {
				t.Fatal(res.Code, res.Body.String(), err)
			}
		})
	}
}

func TestUpdateNumberSeriesReturnsSeries(t *testing.T) {
	s := sample("KW")
	api := newAPI(t, fakeStore{series: []domain.Series{s}}, true)
	res := api.Patch("/number-series/"+s.ID.String(), "If-Match: \"1\"", "Content-Type: application/json", strings.NewReader(`{"startAt":5}`))
	if res.Code != nethttp.StatusOK || !strings.Contains(res.Body.String(), `"code":"KW"`) {
		t.Fatal(res.Code, res.Body.String())
	}
}

func TestListIssuedNumbers(t *testing.T) {
	id := value.NewID()
	on, _ := value.ParseDate("2027-01-05")
	store := fakeStore{issued: []domain.Issued{
		{Seq: 1, Number: "KW/2027/000001", Period: "2027", IssuedOn: on, IssuedAt: time.Date(2027, 1, 5, 3, 0, 0, 0, time.UTC)},
		{Seq: 2, Number: "KW/2027/000002", Period: "2027", IssuedOn: on, IssuedAt: time.Date(2027, 1, 5, 3, 1, 0, 0, time.UTC)},
	}}
	api := newAPI(t, store, true)
	first := api.Get("/number-series/" + id.String() + "/issued?period=2027&limit=1")
	var page struct {
		Items      []map[string]any `json:"items"`
		NextCursor *string          `json:"nextCursor"`
	}
	if err := json.Unmarshal(first.Body.Bytes(), &page); err != nil || len(page.Items) != 1 || page.NextCursor == nil || page.Items[0]["number"] != "KW/2027/000001" {
		t.Fatal(first.Code, first.Body.String(), err)
	}
	second := api.Get("/number-series/" + id.String() + "/issued?period=2027&limit=1&cursor=" + *page.NextCursor)
	if !strings.Contains(second.Body.String(), "KW/2027/000002") || strings.Contains(second.Body.String(), "000001") {
		t.Fatal(second.Code, second.Body.String())
	}
	if bad := api.Get("/number-series/" + id.String() + "/issued?period=2027&cursor=AAAA"); bad.Code != nethttp.StatusUnprocessableEntity {
		t.Fatal(bad.Code, bad.Body.String())
	}
}

func TestListIssuedUnknownSeries(t *testing.T) {
	api := newAPI(t, fakeStore{err: domain.ErrSeriesNotFound}, true)
	if res := api.Get("/number-series/" + value.NewID().String() + "/issued?period=2027"); res.Code != nethttp.StatusNotFound {
		t.Fatal(res.Code, res.Body.String())
	}
}
