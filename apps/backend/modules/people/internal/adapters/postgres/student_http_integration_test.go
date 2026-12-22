//go:build integration

package postgres_test

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humago"
	"github.com/jackc/pgx/v5"
	"go.uber.org/fx"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/config"
	"github.com/cendekia-app/platform/apps/backend/kernel/server"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/access"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	"github.com/cendekia-app/platform/apps/backend/modules/entitlement"
	"github.com/cendekia-app/platform/apps/backend/modules/people"
	"github.com/cendekia-app/platform/apps/backend/modules/setting"
)

type operator struct {
	access.Service
	id value.ID
}

func (o operator) CurrentStaff(context.Context) (value.ID, error) { return o.id, nil }
func (operator) Can(context.Context, string, access.Target) error { return nil }

type quota struct {
	entitlement.Service
	extra int32
}

func (quota) Check(context.Context, string, bool) error { return nil }
func (q quota) CheckStudentQuota(_ context.Context, active, adding int32, _ value.Date) error {
	if active+adding > 1+q.extra {
		return &entitlement.QuotaError{Limit: 1000, Active: active, Adding: adding}
	}
	return nil
}

type trail struct {
	failWrite, failRead bool
	entries             []audit.Entry
}

func (a *trail) RecordRead(context.Context, audit.Read) error {
	if a.failRead {
		return errors.New("unavailable")
	}
	return nil
}
func (a *trail) Record(ctx context.Context, tx pgx.Tx, e audit.Entry) error {
	var visible bool
	if err := tx.QueryRow(ctx, "SELECT EXISTS(SELECT FROM student WHERE id=$1)", e.TargetID).Scan(&visible); err != nil || !visible {
		return errors.New("missing uncommitted row")
	}
	if a.failWrite {
		return errors.New("unavailable")
	}
	a.entries = append(a.entries, e)
	return nil
}
func randomKey() string {
	b := make([]byte, 32)
	rand.Read(b)
	return base64.StdEncoding.EncodeToString(b)
}

type manualNIS struct{ setting.Service }

func (manualNIS) Policy(_ context.Context, _ string, _ value.Date, out any) error {
	return json.Unmarshal([]byte("false"), out)
}

func TestStudentHTTP(t *testing.T) {
	d := pg.NewDatabase(t)
	cfg := config.Config{Env: config.Local, DatabaseURL: d.OwnerURL, DBMaxConns: 2, PeopleDigestKey: randomKey(), PeopleEncryptionKeyV1: randomKey()}
	log := slog.New(slog.DiscardHandler)
	if err := fx.New(app.Kernel(t.Context(), cfg, log), people.Module, app.Migrate).Err(); err != nil {
		t.Fatal(err)
	}
	cfg.DatabaseURL = d.AppURL
	unit, foundation := value.NewID(), value.NewID()
	current := unit
	ctx := func() context.Context {
		return tenancy.With(tenancy.WithSubject(t.Context(), "operator"), tenancy.Scope{Unit: current, Foundation: foundation, Subject: "operator", Write: true})
	}
	var service people.Service
	limits := &quota{}
	router := func(a *trail) http.Handler {
		var routes app.RoutesIn
		opts := []fx.Option{app.Kernel(t.Context(), cfg, log), people.Module, fx.Populate(&routes, &service), fx.Provide(func() access.Service { return operator{id: unit} }, func() entitlement.Service { return limits }, func() setting.Service { return manualNIS{} })}
		if a != nil {
			opts = append(opts, fx.Provide(func() audit.Service { return a }))
		}
		instance := fx.New(opts...)
		if err := instance.Start(t.Context()); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = instance.Stop(context.Background()) })
		mux := server.NewRouter(server.Options{Timeout: time.Minute, Log: log, TrustedProxy: true})
		api := huma.NewGroup(humago.New(mux.API(), huma.DefaultConfig("student test", "1")), "/api")
		api.UseMiddleware(func(c huma.Context, next func(huma.Context)) { next(huma.WithContext(c, ctx())) })
		for _, r := range routes.All {
			if r.Module == people.Name {
				r.Contracts(app.Contracts{Unit: api, Global: api, Allow: func(huma.Context, string) bool { return true }})
			}
		}
		return mux
	}
	call := func(api http.Handler, method, path, match, body string) *httptest.ResponseRecorder {
		req := httptest.NewRequestWithContext(ctx(), method, "/api"+path, strings.NewReader(body))
		if body != "" {
			req.Header.Set("Content-Type", "application/json")
		}
		if match != "" {
			req.Header.Set("If-Match", match)
		} else if method == "POST" {
			req.Header.Set("Idempotency-Key", value.NewID().String())
		}
		w := httptest.NewRecorder()
		api.ServeHTTP(w, req)
		return w
	}
	get := func(api http.Handler, path string) *httptest.ResponseRecorder { return call(api, "GET", path, "", "") }
	const body = `{"fullName":"Synthetic Student","birthDate":"2016-05-12","gender":"male","nis":"A-123","nisn":"0161234567","nik":"3201010101010001","admission":{"kind":"new"}}`
	create := func(api http.Handler) *httptest.ResponseRecorder {
		return call(api, "POST", "/students", "", body)
	}
	expect := func(w *httptest.ResponseRecorder, status int) {
		t.Helper()
		if w.Code != status {
			t.Fatalf("status %d want %d", w.Code, status)
		}
		if status == 503 && (!strings.Contains(w.Body.String(), "audit-unavailable") || strings.Contains(w.Body.String(), "birthDate")) {
			t.Fatal("unsafe audit response")
		}
	}
	absent := router(nil)
	expect(create(absent), 503)
	a := &trail{failWrite: true}
	api := router(a)
	expect(create(api), 503)
	var count int
	if err := d.Owner.QueryRow(ctx(), "SELECT count(*) FROM people.student").Scan(&count); err != nil || count != 0 {
		t.Fatal("failed audit committed")
	}
	a.failWrite = false
	a.failRead = true
	response := create(api)
	a.failRead = false
	if strings.Contains(response.Body.String(), "birthDate") || strings.Contains(response.Body.String(), "address") {
		t.Error("sensitive write response")
	}
	expect(response, 201)
	var student struct {
		ID value.ID `json:"id"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &student); err != nil || student.ID == (value.ID{}) {
		t.Fatal("missing student")
	}
	if !strings.Contains(response.Body.String(), `"status":"active"`) {
		t.Fatal("missing initial status")
	}
	for _, query := range []string{
		"SELECT count(*) FROM people.student_status_entry WHERE event='registered' AND student_id=$1",
		"SELECT count(*) FROM people.outbox WHERE name='people.student_created' AND payload->>'studentId'=$1::uuid::text",
	} {
		if err := d.Owner.QueryRow(ctx(), query, student.ID).Scan(&count); err != nil || count != 1 {
			t.Fatal("missing or repeated registration", err)
		}
	}
	path := "/students/" + student.ID.String()
	duplicate := create(api)
	expect(duplicate, 422)
	if !strings.Contains(duplicate.Body.String(), student.ID.String()) || !strings.Contains(duplicate.Body.String(), "possible-duplicate") {
		t.Fatal("missing duplicate candidates")
	}
	expect(get(absent, path), 503)
	a.failRead = true
	expect(get(api, path), 503)
	expect(get(api, path+"/nik"), 503)
	a.failRead = false
	row, err := service.Student(ctx(), student.ID)
	if err != nil || row.NISN != "" || row.FoundationID != foundation {
		t.Fatal("pending NISN exposed")
	}
	check := func(version, body string) *httptest.ResponseRecorder {
		return call(api, "PATCH", path, "\""+version+"\"", body)
	}
	confirm := `{"identityChecks":[{"kind":"nisn","source":"verval_pd","checkedOn":"2026-01-01","result":"confirmed"},{"kind":"nik","source":"dukcapil_civil_record","checkedOn":"2026-01-01","result":"confirmed"}]}`
	expect(check("1", confirm), 200)
	var sealed []byte
	if err := d.Owner.QueryRow(ctx(), "SELECT nik_ciphertext FROM people.student WHERE id=$1", student.ID).Scan(&sealed); err != nil {
		t.Fatal(err)
	}
	key, _ := base64.StdEncoding.DecodeString(cfg.PeopleEncryptionKeyV1)
	block, _ := aes.NewCipher(key)
	gcm, _ := cipher.NewGCM(block)
	n := gcm.NonceSize()
	if len(sealed) <= n {
		t.Fatal("missing sealed identifier")
	}
	for _, pair := range [][2]value.ID{{unit, student.ID}, {value.NewID(), student.ID}, {unit, value.NewID()}} {
		_, err := gcm.Open(nil, sealed[:n], sealed[n:], []byte("student.nik:"+pair[0].String()+":"+pair[1].String()))
		if (err == nil) != (pair[0] == unit && pair[1] == student.ID) {
			t.Error("wrong student identifier binding")
		}
	}
	expect(check("1", confirm), 412)
	expect(check("2", `{"nisn":"0161234568","identityChecks":[{"kind":"nisn","source":"nisn_reference","checkedOn":"2026-01-01","result":"conflict"}]}`), 200)
	rows, err := service.StudentsByIDs(ctx(), []value.ID{student.ID})
	if err != nil || len(rows) != 1 || rows[0].NISN != "0161234567" {
		t.Fatal("verified NISN lost")
	}
	detail := get(api, path)
	expect(detail, 200)
	if !strings.Contains(detail.Body.String(), "************0001") || strings.Contains(detail.Body.String(), "3201010101010001") {
		t.Fatal("incorrect masking")
	}
	expect(get(api, path+"/nik"), 200)
	expect(get(api, path+"/status-history"), 200)
	list := get(api, "/students?q=01612")
	expect(list, 200)
	if !strings.Contains(list.Body.String(), student.ID.String()) || strings.Contains(list.Body.String(), "0161234567") {
		t.Fatal("prefix search failed or exposed identifier")
	}
	if !strings.Contains(detail.Body.String(), `"nisn":"pending"`) {
		t.Error("issuer conflict did not show pending review")
	}
	current = value.NewID()
	expect(get(api, path), 404)
	over := create(api)
	expect(over, 422)
	if !strings.Contains(over.Body.String(), "student-quota-exceeded") || !strings.Contains(over.Body.String(), "(1.000 siswa)") || !strings.Contains(over.Body.String(), `"message":"1000","location":"quota.limit"`) {
		t.Fatal("missing quota guard or limit", over.Body)
	}
	if _, err := service.Student(ctx(), student.ID); !errors.Is(err, people.ErrNotFound) {
		t.Fatal("foreign student visible")
	}
	current = unit
	a.failWrite = true
	expect(check("3", `{"address":"Synthetic address"}`), 503)
	a.failWrite = false
	a.failRead = true
	saved := check("3", `{"address":"Synthetic address"}`)
	expect(saved, 200)
	if !strings.Contains(saved.Body.String(), `"version":4`) {
		t.Fatal("missing new version")
	}
	stale := check("3", `{"address":"Other address"}`)
	expect(stale, 412)
	if !strings.Contains(stale.Body.String(), "version-conflict") {
		t.Fatal("missing conflict")
	}
	expect(call(api, "PATCH", path, "", `{"address":"Other address"}`), 428)
	for _, reason := range []string{"", `,"reason":"pindah_kota"`} {
		w := call(api, "POST", path+"/withdraw", "\"4\"", `{"effectiveOn":"2028-02-01"`+reason+`}`)
		expect(w, 422)
		if !strings.Contains(w.Body.String(), "validation-failed") {
			t.Error("AC-034: missing validation problem")
		}
	}
	expect(call(api, "POST", path+"/withdraw", "\"4\"", `{"effectiveOn":"2028-02-01","reason":"moved_away"}`), 200)
	if !strings.Contains(get(api, path+"/status-history").Body.String(), `"withdrawalReason":"moved_away"`) {
		t.Error("AC-034: missing withdrawal entry")
	}
	if err := d.Owner.QueryRow(ctx(), "SELECT count(*) FROM people.outbox WHERE name='people.student_status_changed' AND payload->>'studentId'=$1::uuid::text", student.ID).Scan(&count); err != nil || count != 1 {
		t.Error("AC-034: status change not published once", count, err)
	}
	if len(a.entries) != 5 {
		t.Fatalf("write audits %d", len(a.entries))
	}
	a.failRead = false
	limits.extra = 2
	post := func(data string) *httptest.ResponseRecorder { return call(api, "POST", "/students", "", data) }
	base := `{"fullName":"Other student","birthDate":"2016-05-12","gender":"male","admission":{"kind":"new"}`
	for _, tc := range []struct{ fields, problem string }{
		{`"nis":"A-123"`, "duplicate-nis"},
		{`"nisn":"0161234567","identityChecks":[{"kind":"nisn","source":"verval_pd","checkedOn":"2026-01-01","result":"confirmed"}]`, "duplicate-nisn"},
	} {
		w := post(base + "," + tc.fields + "}")
		expect(w, 409)
		if !strings.Contains(w.Body.String(), tc.problem) {
			t.Error("missing", tc.problem)
		}
	}
	for _, tc := range []struct{ field, bad string }{
		{"nisn", "123456789"}, {"nik", "12345"}, {"nis", "A B"}, {"birthDate", value.SystemClock{}.Now().AddDate(0, 0, 1).Format(time.DateOnly)}, {"admission.originNpsn", "1234567"},
	} {
		data := base + "," + `"` + tc.field + `":"` + tc.bad + `"}`
		switch tc.field {
		case "birthDate":
			data = strings.Replace(base+"}", "2016-05-12", tc.bad, 1)
		case "admission.originNpsn":
			data = strings.Replace(base+"}", `"kind":"new"`, `"kind":"transfer_in","originSchoolName":"Example","originNpsn":"`+tc.bad+`"`, 1)
		}
		w := post(data)
		expect(w, 422)
		var problem struct {
			Type   string
			Errors []struct{ Location string }
		}
		if json.Unmarshal(w.Body.Bytes(), &problem) != nil || !strings.HasSuffix(problem.Type, "validation-failed") || len(problem.Errors) != 1 || problem.Errors[0].Location != "body."+tc.field || strings.Contains(w.Body.String(), tc.bad) {
			t.Error("incorrect validation for", tc.field)
		}
	}
	expect(post(base+"}"), 201)
	other := strings.Replace(base, "Other student", "other student", 1)
	warning := post(other + "}")
	expect(warning, 422)
	if !strings.Contains(warning.Body.String(), "candidateIds") {
		t.Fatal("missing candidates")
	}
	expect(post(other+`,"acknowledgePossibleDuplicate":true}`), 201)
}
