//go:build integration

package integration

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"image"
	imagepng "image/png"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/modules/access"
	"github.com/cendekia-app/platform/apps/backend/modules/document"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humago"
	"go.uber.org/fx"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/server"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	"github.com/cendekia-app/platform/apps/backend/modules/org"
)

type logoObjects map[string][]byte

func (o logoObjects) Open(_ context.Context, k string) (io.ReadCloser, error) {
	return io.NopCloser(bytes.NewReader(o[k])), nil
}
func (o logoObjects) Stage(_ context.Context, _ pgx.Tx, k string, data []byte) error {
	o[k] = data
	return nil
}
func (o logoObjects) DownloadURL(_ context.Context, k string) (string, error) {
	return "https://example.org/" + k, nil
}

type logoPermissions struct {
	access.Service
	allowed bool
}

func (p *logoPermissions) Can(_ context.Context, permission string, _ access.Target) error {
	if p.allowed && permission == "org.unit.update" {
		return nil
	}
	return access.ErrForbidden
}
func (o logoObjects) SignUpload(_ context.Context, key, kind string, size int32, until time.Time) (string, error) {
	return "https://example.org/" + key, nil
}
func TestUnitProfileLetterhead(t *testing.T) {
	t.Parallel()
	d := pg.NewDatabase(t)
	migrate(t, d.OwnerURL, org.Module, audit.Module, document.Module)
	ctx := t.Context()
	unit, other := value.NewID(), value.NewID()
	seedOrgUnits(t, d.Owner, value.NewID(), unit, other)
	var routes app.RoutesIn
	var service org.Service
	clock := value.FixedClock{T: time.Now().UTC().Truncate(time.Second)}
	objects := logoObjects{}
	permissions := &logoPermissions{}
	instance := fx.New(app.Kernel(ctx, testConfig(d.AppURL), slog.New(slog.DiscardHandler)), org.Module, fx.Replace(fx.Annotate(clock, fx.As(new(value.Clock)))), audit.Module, document.Module, fx.Provide(func() document.LogoObjects { return objects }), fx.Provide(func() access.Service { return permissions }), fx.Populate(&routes, &service))
	if err := instance.Start(ctx); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = instance.Stop(context.Background()) })
	// The real router resolves the client behind Cloud Run for the audit source.
	mux := server.NewRouter(server.Options{Timeout: time.Minute, Log: slog.New(slog.DiscardHandler), TrustedProxy: true})
	api := huma.NewGroup(humago.New(mux.API(), huma.DefaultConfig("org", "1")), "/api")
	for _, r := range routes.All {
		if r.Module == org.Name || r.Module == document.Name {
			r.Contracts(app.Contracts{Unit: api, Global: api, Allow: func(huma.Context, string) bool { return true }})
		}
	}
	subject := value.NewID().String()
	scope := func(id value.ID) context.Context {
		return tenancy.With(tenancy.WithSubject(ctx, subject), tenancy.Scope{Unit: id, Write: true, Subject: subject})
	}
	seed := func(u value.ID, actor string, data []byte, expired bool) string {
		t.Helper()
		id := value.NewID()
		key := "uploads/" + u.String() + "/" + id.String()
		objects[key] = data
		_, err := d.Owner.Exec(ctx, `insert into document.upload(id,unit_id,purpose,declared_type,declared_size,object_key,created_by,expires_at) values($1,$2,'unit_logo','image/png',8,$3,$4,now()+case when $5 then interval '-1 minute' else interval '10 minutes' end)`, id, u, key, actor, expired)
		if err != nil {
			t.Fatal(err)
		}
		return id.String()
	}
	request := func(body string, v int) *httptest.ResponseRecorder {
		t.Helper()
		method := "PATCH"
		if body == "" {
			method = "GET"
		}
		req := httptest.NewRequestWithContext(scope(unit), method, "/api/unit", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("If-Match", fmt.Sprintf(`"%d"`, v))
		req.Header.Set("User-Agent", "profile-test")
		req.Header.Set("X-Forwarded-For", "198.51.100.7, 203.0.113.9")
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, req)
		return w
	}
	call := func(body string, v, want int) string {
		t.Helper()
		w := request(body, v)
		if w.Code != want {
			t.Fatalf("%d %s", w.Code, w.Body)
		}
		return w.Body.String()
	}
	var encoded bytes.Buffer
	if err := imagepng.Encode(&encoded, image.NewGray(image.Rect(0, 0, 16, 12))); err != nil {
		t.Fatal(err)
	}
	png := encoded.Bytes()
	issue := func(kind string, size, want int, problem string) document.Upload {
		t.Helper()
		req := httptest.NewRequestWithContext(scope(unit), "POST", "/api/uploads", strings.NewReader(fmt.Sprintf(`{"purpose":"unit_logo","contentType":%q,"sizeBytes":%d}`, kind, size)))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Idempotency-Key", "request1")
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, req)
		if w.Code != want || !strings.Contains(w.Body.String(), problem) {
			t.Fatalf("issue %d %s", w.Code, w.Body)
		}
		var out document.Upload
		if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil {
			t.Fatal(err)
		}
		return out
	}
	issue("image/png", 8, 403, "forbidden")
	permissions.allowed = true
	issue("image/png", 1048577, 422, "upload-too-large")
	issue("image/gif", 8, 422, "upload-type-not-allowed")
	upload := issue("image/png", len(png), 201, "")
	if upload.Method != http.MethodPut || !upload.ExpiresAt.Equal(clock.Now().Add(10*time.Minute)) || upload.Headers["Content-Length"] != fmt.Sprint(len(png)) || issue("image/png", len(png), 201, "").ID != upload.ID {
		t.Fatal(upload)
	}
	issue("image/png", 9, 409, "idempotency-conflict")
	id := upload.ID.String()
	objects["uploads/"+unit.String()+"/"+id] = png
	body := `{"address":{"street":"Jalan Mawar","village":"A","district":"B","regency":"C","province":"D","postalCode":"12345"},"phone":"+62231123456","letterheadTagline":"Mawar","timeZone":"Asia/Makassar","logoUploadId":"` + id + `"}`
	// Both operators submit the same version. The loser must observe the
	// version conflict before attempting to claim the now-consumed upload.
	results := make(chan int, 2)
	for range 2 {
		go func() { results <- request(body, 1).Code }()
	}
	first, second := <-results, <-results
	if min(first, second) != 200 || max(first, second) != 412 {
		t.Fatal(first, second)
	}
	for upload, reason := range map[string]string{id: "missing", seed(other, subject, png, false): "missing", seed(unit, value.NewID().String(), png, false): "missing", seed(unit, subject, png, true): "expired", seed(unit, subject, []byte("%PDF-123"), false): "wrong_type", seed(unit, subject, make([]byte, 2<<20), false): "too_large"} {
		var problem app.ProblemDetails
		if err := json.Unmarshal([]byte(call(`{"logoUploadId":"`+upload+`"}`, 2, 422)), &problem); err != nil || !strings.HasSuffix(problem.Type, "logo-invalid") || len(problem.Errors) != 1 || problem.Errors[0].Message != reason {
			t.Fatal(reason, problem, err)
		}
	}
	day, _ := value.ParseDate("2020-01-01")
	h, err := service.LetterheadOn(scope(unit), unit, day)
	if err != nil || !bytes.Equal(objects[h.LogoKey], png) || h.LogoType != "image/png" || h.Tagline != "Mawar" || h.Phone != "+62231123456" || h.Unit.TimeZone != "Asia/Makassar" || strings.Join(h.AddressLines, ";") != "Jalan Mawar;A, B;C, D 12345" {
		t.Fatal(h, err)
	}
	if _, err := d.Owner.Exec(ctx, `UPDATE org.unit SET name='MTs Contoh',level='mts',npsn='12345678',nsm='111122223333' WHERE id=$1`, unit); err != nil {
		t.Fatal(err)
	}
	if _, err := d.Owner.Exec(ctx, `INSERT INTO org.official_appointment (id,unit_id,position,name,identifier_kind,identifier,effective_from)
VALUES ($1,$2,'principal','Kepala B','niy','SECRET123',$3::date), ($4,$2,'principal','Future',null,null,$3::date+1)`, value.NewID(), unit, value.DayOf(clock.Now()).String(), value.NewID()); err != nil {
		t.Fatal(err)
	}
	start := time.Now()
	req := httptest.NewRequestWithContext(scope(unit), "GET", "/api/unit/letterhead", nil)
	req.Header.Set("Accept", "application/pdf")
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	pdf := w.Body.String()
	if w.Code != 200 || w.Header().Get("Content-Type") != "application/pdf" || time.Since(start) >= 2*time.Second || strings.Contains(pdf, "SECRET123") || strings.Contains(pdf, "Future") {
		t.Fatal("letterhead preview", w.Code, w.Header(), time.Since(start))
	}
	for _, field := range []string{"%PDF-", "/Count 1", "Yayasan", "MTs Contoh", "12345678", "111122223333", "Jalan Mawar", "/Subtype /Image", "/Logo Do", "Kepala B", "%%EOF"} {
		if !strings.Contains(pdf, field) {
			t.Fatal("missing", field)
		}
	}
	got := call("", 2, 200)
	for _, field := range []string{h.LogoKey, `"version":2`, `"phone":"+62231123456"`, `"street":"Jalan Mawar"`, `"letterheadTagline":"Mawar"`} {
		if !strings.Contains(got, field) {
			t.Fatal(got)
		}
	}
	if got := call(`{"logoUploadId":null,"phone":null}`, 2, 200); strings.Contains(got, "logoUrl") || strings.Contains(got, "phone") || !strings.Contains(got, "Mawar") {
		t.Fatal(got)
	}
	var total, edits int
	if err := d.Owner.QueryRow(ctx, `SELECT count(*),count(*) FILTER (WHERE unit_id=$1 AND target_id=$1 AND actor_subject=$2 AND role='operator' AND source_ip='203.0.113.9' AND user_agent='profile-test' AND changes @> '[{"field":"phone","secret":true},{"field":"logoKey","secret":true}]' AND changes::text NOT LIKE '%62231123456%' AND (changes @> '[{"field":"timeZone","new":"Asia/Makassar","old":"Asia/Jakarta"}]' OR NOT changes @> '[{"field":"timeZone"}]')) FROM audit.entry WHERE action='org.unit.update'`, unit, subject).Scan(&total, &edits); err != nil || total != 2 || edits != 2 {
		t.Fatal(total, edits, err)
	}
}

func (o logoObjects) OpenLogo(ctx context.Context, key string) (io.ReadCloser, error) {
	return o.Open(ctx, key)
}
