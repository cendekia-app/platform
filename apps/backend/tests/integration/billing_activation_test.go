//go:build integration

package integration

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humago"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/fx"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	"github.com/cendekia-app/platform/apps/backend/modules/billing"
	"github.com/cendekia-app/platform/apps/backend/modules/document"
	"github.com/cendekia-app/platform/apps/backend/modules/entitlement"
	"github.com/cendekia-app/platform/apps/backend/modules/finance"
	"github.com/cendekia-app/platform/apps/backend/modules/importer"
	"github.com/cendekia-app/platform/apps/backend/modules/org"
)

type activationFixture struct {
	claims       document.UploadClaimer
	replayHeader string
	pdf          string
	finance.Service
	tenantURL, consoleURL                                         string
	owner                                                         *pgxpool.Pool
	mux                                                           *http.ServeMux
	actor, unit, second, foundation, regional, deployment, upload value.ID
	students                                                      int32
	refused, clean                                                bool
}

func (f *activationFixture) Open(_ context.Context, key string) (io.ReadCloser, error) {
	return io.NopCloser(strings.NewReader(f.pdf)), nil
}
func (f *activationFixture) Stage(ctx context.Context, tx pgx.Tx, key string, data []byte) error {
	_, err := tx.Exec(ctx, "INSERT INTO public.synthetic_object VALUES($1,$2)", key, data)
	return err
}
func (f *activationFixture) uploadFor(t *testing.T, unit value.ID) {
	t.Helper()
	f.upload = value.NewID()
	_, err := f.owner.Exec(t.Context(), `INSERT INTO document.upload(id,unit_id,purpose,declared_type,declared_size,object_key,created_by,expires_at)
 VALUES($1,$2,'billing.activation_evidence','application/pdf',$3,$4,$5,now()+interval '1 hour')`, f.upload, unit, len(f.pdf), "uploads/"+unit.String()+"/"+f.upload.String(), f.actor)
	if err != nil {
		t.Fatal(err)
	}
}
func (f *activationFixture) Completeness(context.Context, value.ID) (importer.Completeness, error) {
	return importer.Completeness{StudentsSubmitted: 1000, StudentsRecorded: f.students, ClassGroupsSubmitted: 30, ClassGroupsRecorded: 30}, nil
}
func (f *activationFixture) RegionalClearance(context.Context, value.ID, value.Date) (value.ID, error) {
	return f.regional, nil
}
func (f *activationFixture) DeploymentClearance(context.Context, value.ID, value.ID) (value.ID, error) {
	return f.deployment, nil
}
func (f *activationFixture) HasCleanWeek(context.Context, value.ID, value.Date, value.Date) (bool, error) {
	return f.clean, nil
}
func (*activationFixture) Module() string { return "finance" }
func (f *activationFixture) Allow(context.Context, value.ID, value.Date) error {
	if f.refused {
		return &entitlement.GuardRefusal{Code: "savings-not-cleared"}
	}
	return nil
}

func newActivationFixture(t *testing.T) *activationFixture {
	t.Helper()
	return activationWithRegion(t, false)
}
func activationWithRegion(t *testing.T, realRegion bool) *activationFixture {
	t.Helper()
	d := pg.NewDatabase(t)
	modules := []fx.Option{org.Module, audit.Module, billing.Module, document.Module}
	if realRegion {
		modules = append(modules, finance.Module)
	}
	migrate(t, d.OwnerURL, modules...)
	f := &activationFixture{owner: d.Owner, mux: http.NewServeMux(), actor: value.NewID(), unit: value.NewID(), second: value.NewID(), foundation: value.NewID(), regional: value.NewID(), deployment: value.NewID(), upload: value.NewID(), students: 974}
	f.pdf = "%PDF-1.7"
	if _, err := d.Owner.Exec(t.Context(), "CREATE TABLE public.synthetic_object(key text PRIMARY KEY, data bytea); GRANT INSERT ON public.synthetic_object TO cendekia_console"); err != nil {
		t.Fatal(err)
	}
	f.uploadFor(t, f.unit)
	ctx := t.Context()
	_, err := d.Owner.Exec(ctx, `WITH foundation AS (INSERT INTO org.foundation(id,name) VALUES($1,'Contoh') RETURNING id),
 institution AS (INSERT INTO org.institution(id,foundation_id,name) SELECT id,id,'Contoh' FROM foundation RETURNING id)
 INSERT INTO org.unit(id,institution_id,name,level) SELECT $2::uuid,id,'Contoh','mts' FROM institution UNION ALL SELECT $3::uuid,id,'Contoh','tk' FROM institution`, f.foundation, f.unit, f.second)
	if err != nil {
		t.Fatal(err)
	}
	_, err = d.Owner.Exec(ctx, `INSERT INTO billing.deployment_evidence VALUES ($1,$2,'development',1,'private','C','P',NULL,'registered','R','A','{}','[]','{}',decode(repeat('00',32),'hex'),'2027-12-31','approved',$3,$4,now())`, f.deployment, f.foundation, f.upload, f.actor)
	if err != nil {
		t.Fatal(err)
	}
	var routes app.RoutesIn
	if !realRegion {
		modules = append(modules, fx.Provide(func() finance.Service { return f }, fx.Annotate(func() entitlement.ActivationGuard { return f }, fx.ResultTags(`group:"entitlement.guards"`))))
	}
	var regional finance.Service
	cfg := testConfig(d.AppURL)
	cfg.ConsoleDatabaseURL = d.ConsoleURL
	a := fx.New(fx.NopLogger, app.Kernel(ctx, cfg, slog.New(slog.DiscardHandler)), fx.Options(modules...), fx.Populate(&regional),
		fx.Replace(fx.Annotate(&value.FixedClock{T: time.Date(2027, 1, 1, 17, 0, 0, 0, time.UTC)}, fx.As(new(value.Clock)))),
		fx.Provide(func() importer.Service { return f }, func() billing.DeploymentApprovals { return f }, func() finance.CleanWeeks { return f },
			func() document.EvidenceObjects { return f }), fx.Populate(&routes, &f.claims))
	if err := a.Start(ctx); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = a.Stop(context.Background()) })
	if realRegion {
		if _, err := d.Owner.Exec(ctx, "UPDATE org.unit SET regency=$1 WHERE id IN ($2,$3)", finance.SeedRegion, f.unit, f.second); err != nil {
			t.Fatal(err)
		}
		seed := tenancy.WithActor(tenancy.WithConsole(ctx), tenancy.Actor{Kind: tenancy.ActorSystem, Subject: "seeder"})
		if err := regional.SeedRegionalCheck(seed, f.unit); err != nil {
			t.Fatal(err)
		}
	}
	api := humago.New(f.mux, huma.DefaultConfig("activation", "1"))
	for _, route := range routes.All {
		if route.Module == billing.Name {
			route.Contracts(app.Contracts{Global: api, Unit: api, Allow: func(c huma.Context, p string) bool {
				sub, _ := tenancy.SubjectFrom(c.Context())
				return sub == f.actor.String() && (p == "billing.activation_record.create" || p == "billing.activation_record.read")
			}})
		}
	}
	f.tenantURL, f.consoleURL = d.AppURL, d.ConsoleURL
	return f
}

func (f *activationFixture) isolation(t *testing.T, tenant, console string) {
	t.Helper()
	ctx := t.Context()
	for _, url := range []string{tenant, console} {
		conn, err := pgx.Connect(ctx, url)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = conn.Close(ctx) }()
		for _, table := range []string{"activation_record", "activation_current", "deployment_evidence"} {
			var count int
			err = conn.QueryRow(ctx, "SELECT count(*) FROM billing."+pgx.Identifier{table}.Sanitize()).Scan(&count)
			var denied *pgconn.PgError
			if url == tenant && (!errors.As(err, &denied) || denied.Code != "42501") {
				t.Fatalf("expected permission denied for %s: %v", table, err)
			}
			if url == console && (err != nil || count != 0) {
				t.Fatalf("unexpected access to %s: %d %v", table, count, err)
			}
		}
	}
}

func (f *activationFixture) request(t *testing.T, actor, key, body, query string, status int, want string) string {
	t.Helper()
	method := "POST"
	if body == "" {
		method = "GET"
	}
	req := httptest.NewRequestWithContext(tenancy.WithSubject(t.Context(), actor), method, "/console/activation-records"+query, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Idempotency-Key", key)
	w := httptest.NewRecorder()
	f.mux.ServeHTTP(w, req)
	f.replayHeader = w.Header().Get("Idempotent-Replayed")
	if w.Code != status || !strings.Contains(w.Body.String(), want) {
		t.Fatalf("%s: want %d %s, got %d %s", key, status, want, w.Code, w.Body.String())
	}
	return w.Body.String()
}

func (f *activationFixture) body(unit value.ID, extra string) string {
	return fmt.Sprintf(`{"unitId":"%s","activatedOn":"2027-01-02","signedDocumentUploadId":"%s"%s}`, unit, f.upload, extra)
}

func TestActivationEvidence(t *testing.T) {
	t.Parallel()
	f := newActivationFixture(t)
	actor, body := f.actor.String(), f.body(f.unit, "")
	for _, role := range []string{"principal", "foundation_board"} {
		f.request(t, role, "deny", body, "", 403, "forbidden")
		f.request(t, role, "deny", "", "", 403, "forbidden")
	}
	f.students = 940
	got := f.request(t, actor, "create", body, "", 422, "completeness-below-threshold")
	if !strings.Contains(got, "9400") || !strings.Contains(got, "10000") {
		t.Fatal(got)
	}
	f.students = 974
	regional := f.regional
	f.regional = value.ID{}
	f.request(t, actor, "create", body, "", 409, "savings-not-cleared")
	f.regional = regional
	f.refused = true
	f.request(t, actor, "create", body, "", 409, "savings-not-cleared")
	f.refused = false
	evidence := f.deployment
	f.deployment = value.NewID()
	f.request(t, actor, "create", body, "", 409, "deployment-not-cleared")
	f.deployment = evidence
	if _, err := f.owner.Exec(t.Context(), "UPDATE document.upload SET expires_at=now()-interval '1 minute'"); err != nil {
		t.Fatal(err)
	}
	f.request(t, actor, "create", body, "", 422, "upload-not-found")
	f.request(t, actor, "", "", "", 200, `"items":[]`)
	if _, err := f.owner.Exec(t.Context(), "UPDATE document.upload SET expires_at=now()+interval '1 minute'"); err != nil {
		t.Fatal(err)
	}
	f.pdf = "not-a-pd"
	f.request(t, actor, "create", body, "", 422, "upload-not-found")
	f.pdf = "%PDF-1.7"
	got = f.request(t, actor, "create", body, "", 201, `"studentCompleteness":9740`)
	f.isolation(t, f.tenantURL, f.consoleURL)
	for _, v := range []string{actor, f.upload.String(), regional.String(), evidence.String(), `"classGroupCompleteness":10000`} {
		if !strings.Contains(got, v) {
			t.Fatal(got)
		}
	}
}

func TestActivationHistory(t *testing.T) {
	t.Parallel()
	f := newActivationFixture(t)
	actor, body := f.actor.String(), f.body(f.unit, "")
	original := f.request(t, actor, "create", body, "", 201, "9740")
	var r struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal([]byte(original), &r); err != nil {
		t.Fatal(err)
	}
	f.request(t, actor, "duplicate", body, "", 409, "activation-exists")
	f.uploadFor(t, f.unit)
	correction := strings.Replace(f.body(f.unit, `,"supersedes":"`+r.ID+`","supersedeReason":"Tanggal yang benar sudah diperiksa"`), "01-02", "01-03", 1)
	f.request(t, actor, "backdated", strings.Replace(correction, "01-03", "01-01", 1), "", 422, "Tanggal aktivasi tidak boleh mendahului tanggal sebelumnya")
	f.request(t, actor, "create", correction, "", 422, "idempotency-key-reused")
	f.request(t, actor, "fix", correction, "", 201, r.ID)
	if _, err := f.owner.Exec(t.Context(), "UPDATE billing.activation_current SET record_id=$1 WHERE unit_id=$2", r.ID, f.unit); err == nil {
		t.Fatal("head moved backwards")
	}
	if f.request(t, actor, "fix", correction, "", 201, r.ID) == "" {
		t.Fatal("empty replay")
	}
	f.request(t, actor, "stale", correction, "", 409, "activation-exists")
	if original != f.request(t, actor, "create", body, "", 201, r.ID) {
		t.Fatal("changed replay")
	}
	f.uploadFor(t, f.second)
	f.request(t, actor, "second", f.body(f.second, ""), "", 422, "first-unit-not-proven")
	override := f.body(f.second, `,"overrideReason":"Persetujuan tertulis dari yayasan"`)
	f.refused = true
	f.request(t, actor, "override", override, "", 409, "savings-not-cleared")
	f.refused = false
	f.request(t, actor, "override", override, "", 201, "Persetujuan tertulis")
	history := f.request(t, actor, "", "", "", 200, "9740")
	if strings.Contains(history, "overrideReason") || strings.Contains(history, "supersedeReason") {
		t.Fatal("list exposed reasons")
	}
	page := f.request(t, actor, "", "", "?limit=1&foundationId="+f.foundation.String(), 200, "nextCursor")
	var p struct {
		Next string `json:"nextCursor"`
	}
	if err := json.Unmarshal([]byte(page), &p); err != nil {
		t.Fatal(err)
	}
	f.request(t, actor, "", "", "?cursor="+p.Next, 200, "2027-01-03")
	f.request(t, actor, "", "", "?foundationId="+value.NewID().String(), 200, `"items":[]`)
	var count int
	err := f.owner.QueryRow(t.Context(), `SELECT count(*) FROM audit.entry WHERE action='billing.activation_record.create' AND actor_subject=$1 AND changes::text LIKE '%9740%'`, actor).Scan(&count)
	if err != nil || count != 3 {
		t.Fatalf("audit count %d: %v", count, err)
	}
	if _, err := f.owner.Exec(t.Context(), "DELETE FROM billing.activation_record"); err == nil {
		t.Fatal("mutable history")
	}
}

func TestActivationAtomicity(t *testing.T) {
	t.Parallel()
	f := newActivationFixture(t)
	actor, body := f.actor.String(), f.body(f.unit, "")
	// Force the final step of the transaction to fail after insert and pointer advancement.
	if _, err := f.owner.Exec(t.Context(), "ALTER TABLE audit.entry ADD CONSTRAINT reject_activation CHECK (action <> 'billing.activation_record.create')"); err != nil {
		t.Fatal(err)
	}
	f.request(t, actor, "retry", body, "", 503, "service-unavailable")
	f.request(t, actor, "", "", "", 200, `"items":[]`)
	if _, err := f.owner.Exec(t.Context(), "ALTER TABLE audit.entry DROP CONSTRAINT reject_activation"); err != nil {
		t.Fatal(err)
	}
	f.request(t, actor, "retry", body, "", 201, "9740")
	f.uploadFor(t, f.second)
	f.clean = true
	f.request(t, actor, "next", f.body(f.second, ""), "", 201, "9740")
}

func TestActivationRejectsAnotherUnitsUpload(t *testing.T) {
	t.Parallel()
	f := newActivationFixture(t)
	f.request(t, f.actor.String(), "foreign-first", f.body(f.second, ""), "", 422, "upload-not-found")
	var clean bool
	if err := f.owner.QueryRow(t.Context(), `SELECT NOT EXISTS(SELECT FROM billing.activation_record) AND NOT EXISTS(SELECT FROM billing.activation_current) AND NOT EXISTS(SELECT FROM audit.entry) AND NOT EXISTS(SELECT FROM public.synthetic_object)`).Scan(&clean); err != nil || !clean {
		t.Fatalf("foreign attachment: %v", err)
	}
	f.request(t, f.actor.String(), "original", f.body(f.unit, ""), "", 201, "9740")
	f.clean = true
	f.regional = value.NewID()
	f.request(t, f.actor.String(), "foreign-upload", f.body(f.second, ""), "", 422, "upload-not-found")
	f.isolation(t, f.tenantURL, f.consoleURL)
}

func TestActivationRejectsAnotherFoundationsApproval(t *testing.T) {
	t.Parallel()
	f := newActivationFixture(t)
	f.deployment = value.NewID()
	_, err := f.owner.Exec(t.Context(), `INSERT INTO billing.deployment_evidence VALUES ($1,$2,'development',1,'private','C','P',NULL,'registered','R','A','{}','[]','{}',decode(repeat('00',32),'hex'),'2027-12-31','approved',$3,$4,now())`, f.deployment, value.NewID(), f.upload, f.actor)
	if err != nil {
		t.Fatal(err)
	}
	f.request(t, f.actor.String(), "foreign-deployment", f.body(f.unit, ""), "", 409, "deployment-not-cleared")
	f.request(t, f.actor.String(), "", "", "", 200, `"items":[]`)
}

func TestActivationRejectsAnotherUnitsRegionalCheck(t *testing.T) {
	t.Parallel()
	f := activationWithRegion(t, true)
	f.uploadFor(t, f.second)
	f.request(t, f.actor.String(), "foreign-region", f.body(f.second, ""), "", 409, "savings-not-cleared")
	f.request(t, f.actor.String(), "", "", "", 200, `"items":[]`)
	f.uploadFor(t, f.unit)
	f.request(t, f.actor.String(), "right-region", f.body(f.unit, ""), "", 201, "9740")
}

func TestActivationReplayHeader(t *testing.T) {
	t.Parallel()
	f := newActivationFixture(t)
	body := f.body(f.unit, "")
	for _, want := range []string{"", "true"} {
		f.request(t, f.actor.String(), "same", body, "", 201, "9740")
		if f.replayHeader != want {
			t.Fatalf("Idempotent-Replayed = %q, want %q", f.replayHeader, want)
		}
	}
}

func TestActivationDeploymentEnvironment(t *testing.T) {
	t.Parallel()
	f := newActivationFixture(t)
	f.deployment = value.NewID()
	_, err := f.owner.Exec(t.Context(), `INSERT INTO billing.deployment_evidence VALUES ($1,$2,'staging',1,'private','C','P',NULL,'registered','R','A','{}','[]','{}',decode(repeat('00',32),'hex'),'2027-12-31','approved',$3,$4,now())`, f.deployment, f.foundation, f.upload, f.actor)
	if err != nil {
		t.Fatal(err)
	}
	f.request(t, f.actor.String(), "other-env", f.body(f.unit, ""), "", 409, "deployment-not-cleared")
}

func TestActivationCorrectionRequiresEvidence(t *testing.T) {
	t.Parallel()
	f := newActivationFixture(t)
	actor := f.actor.String()
	f.request(t, actor, "original", f.body(f.unit, ""), "", 201, "9740")
	f.uploadFor(t, f.second)
	body := f.body(f.second, `,"overrideReason":"Persetujuan tertulis dari yayasan"`)
	var prior struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal([]byte(f.request(t, actor, "next", body, "", 201, "9740")), &prior); err != nil {
		t.Fatal(err)
	}
	f.uploadFor(t, f.second)
	extra := `,"supersedes":"` + prior.ID + `","supersedeReason":"Tanggal sudah diperiksa kembali"`
	f.request(t, actor, "correction", f.body(f.second, extra), "", 422, "first-unit-not-proven")
	f.request(t, actor, "correction", f.body(f.second, extra+`,"overrideReason":"Persetujuan tertulis masih berlaku"`), "", 201, "9740")
}

func TestActivationPublicationLock(t *testing.T) {
	t.Parallel()
	f := newActivationFixture(t)
	ctx := t.Context()
	activation, err := f.owner.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = activation.Rollback(ctx) }()
	if _, err := activation.Exec(ctx, "SELECT billing.lock_deployment($1,'development')", f.foundation); err != nil {
		t.Fatal(err)
	}
	publisher, err := f.owner.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = publisher.Rollback(ctx) }()
	if _, err := publisher.Exec(ctx, "SET LOCAL lock_timeout='150ms'"); err != nil {
		t.Fatal(err)
	}
	_, err = publisher.Exec(ctx, `INSERT INTO billing.deployment_evidence VALUES ($1,$2,'development',2,'private','C','P',NULL,'registered','R','A','{}','[]','{}',decode(repeat('00',32),'hex'),'2027-12-31','refused',$3,$4,now())`, value.NewID(), f.foundation, f.upload, f.actor)
	var blocked *pgconn.PgError
	if !errors.As(err, &blocked) || blocked.Code != "55P03" {
		t.Fatalf("expected publisher to wait for activation transaction, got %v", err)
	}
}

func TestActivationConcurrentCorrections(t *testing.T) {
	t.Parallel()
	f := newActivationFixture(t)
	var prior struct{ ID string }
	if err := json.Unmarshal([]byte(f.request(t, f.actor.String(), "first", f.body(f.unit, ""), "", 201, "9740")), &prior); err != nil {
		t.Fatal(err)
	}
	extra := `,"supersedes":"` + prior.ID + `","supersedeReason":"Tanggal sudah diperiksa kembali"`
	f.request(t, f.actor.String(), "reuse", f.body(f.unit, extra), "", 422, "upload-not-found")
	results := make(chan int, 2)
	start := make(chan struct{})
	for range 2 {
		f.uploadFor(t, f.unit)
		req := httptest.NewRequestWithContext(tenancy.WithSubject(t.Context(), f.actor.String()), "POST", "/console/activation-records", strings.NewReader(f.body(f.unit, extra)))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Idempotency-Key", f.upload.String())
		go func() { <-start; w := httptest.NewRecorder(); f.mux.ServeHTTP(w, req); results <- w.Code }()
	}
	close(start)
	a, b := <-results, <-results
	if min(a, b) != 201 || max(a, b) != 409 {
		t.Fatalf("corrections returned %d and %d", a, b)
	}
	var ok bool
	if err := f.owner.QueryRow(t.Context(), "SELECT count(*)=2 FROM document.upload WHERE status='claimed'").Scan(&ok); err != nil || !ok {
		t.Fatalf("incorrect claim count: %v", err)
	}
}

func TestActivationConcurrentClaims(t *testing.T) {
	t.Parallel()
	f := newActivationFixture(t)
	ctx := tenancy.WithConsole(tenancy.WithSubject(t.Context(), f.actor.String()))
	pool, err := pgxpool.New(ctx, f.consoleURL)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	claim := func(unit, id value.ID) error {
		return db.InConsoleTx(ctx, pool, func(tx pgx.Tx) error {
			_, err := f.claims.ClaimUpload(ctx, tx, &unit, id, "billing.activation_evidence")
			return err
		})
	}
	for _, err := range []error{claim(f.second, f.upload), claim(f.unit, value.NewID())} {
		if !errors.Is(err, document.ErrUploadNotFound) {
			t.Fatalf("foreign or missing upload: %v", err)
		}
	}
	results := make(chan error, 2)
	for range 2 {
		go func() { results <- claim(f.unit, f.upload) }()
	}
	first, second := <-results, <-results
	if first != nil {
		first, second = second, first
	}
	if first != nil || !errors.Is(second, document.ErrUploadNotFound) {
		t.Fatalf("claim results: %v, %v", first, second)
	}
}

func TestActivationConsoleUploadIsolation(t *testing.T) {
	t.Parallel()
	f := newActivationFixture(t)
	ctx := tenancy.With(t.Context(), tenancy.Scope{Unit: f.unit, Subject: f.actor.String(), Write: true})
	conn, err := pgx.Connect(ctx, f.tenantURL)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = conn.Close(ctx) }()
	tx, err := conn.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if err = db.ScopeTx(ctx, tx); err != nil {
		t.Fatal(err)
	}
	regional := value.NewID()
	if _, err = f.owner.Exec(ctx, `INSERT INTO document.upload(id,unit_id,purpose,declared_type,declared_size,object_key,created_by,expires_at)
 VALUES($1,$2,'finance.regional_check','application/pdf',8,$3,$4,now()+interval '1 hour')`, regional, f.unit, "uploads/"+f.unit.String()+"/"+regional.String(), f.actor); err != nil {
		t.Fatal(err)
	}
	var visible bool
	if err = tx.QueryRow(ctx, "SELECT EXISTS(SELECT FROM document.upload WHERE id IN ($1,$2))", f.upload, regional).Scan(&visible); err != nil || visible {
		t.Fatalf("tenant can see console upload: %v, err %v", visible, err)
	}
	var denied *pgconn.PgError
	_, err = tx.Exec(ctx, "UPDATE document.upload SET object_key=$1 WHERE id=$2", "changed", f.upload)
	if !errors.As(err, &denied) || denied.Code != "42501" {
		t.Fatalf("expected object key update to fail with 42501, got %v", err)
	}
}
