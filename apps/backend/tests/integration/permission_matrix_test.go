//go:build integration

package integration

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humago"
	"github.com/jackc/pgx/v5"
	"go.uber.org/fx"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/config"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules"
	"github.com/cendekia-app/platform/apps/backend/modules/academic"
	"github.com/cendekia-app/platform/apps/backend/modules/access"
	"github.com/cendekia-app/platform/apps/backend/modules/accounting"
	"github.com/cendekia-app/platform/apps/backend/modules/administration"
	"github.com/cendekia-app/platform/apps/backend/modules/admission"
	"github.com/cendekia-app/platform/apps/backend/modules/affairs"
	"github.com/cendekia-app/platform/apps/backend/modules/attendance"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	"github.com/cendekia-app/platform/apps/backend/modules/auth"
	"github.com/cendekia-app/platform/apps/backend/modules/billing"
	"github.com/cendekia-app/platform/apps/backend/modules/boarding"
	"github.com/cendekia-app/platform/apps/backend/modules/canteen"
	"github.com/cendekia-app/platform/apps/backend/modules/communication"
	"github.com/cendekia-app/platform/apps/backend/modules/consolidation"
	"github.com/cendekia-app/platform/apps/backend/modules/coop"
	"github.com/cendekia-app/platform/apps/backend/modules/course"
	"github.com/cendekia-app/platform/apps/backend/modules/document"
	"github.com/cendekia-app/platform/apps/backend/modules/entitlement"
	"github.com/cendekia-app/platform/apps/backend/modules/events"
	"github.com/cendekia-app/platform/apps/backend/modules/exam"
	"github.com/cendekia-app/platform/apps/backend/modules/finance"
	"github.com/cendekia-app/platform/apps/backend/modules/grading"
	"github.com/cendekia-app/platform/apps/backend/modules/hr"
	"github.com/cendekia-app/platform/apps/backend/modules/importer"
	"github.com/cendekia-app/platform/apps/backend/modules/inclusive"
	"github.com/cendekia-app/platform/apps/backend/modules/integration"
	"github.com/cendekia-app/platform/apps/backend/modules/learning"
	"github.com/cendekia-app/platform/apps/backend/modules/library"
	"github.com/cendekia-app/platform/apps/backend/modules/meals"
	"github.com/cendekia-app/platform/apps/backend/modules/notify"
	"github.com/cendekia-app/platform/apps/backend/modules/org"
	"github.com/cendekia-app/platform/apps/backend/modules/payroll"
	"github.com/cendekia-app/platform/apps/backend/modules/people"
	"github.com/cendekia-app/platform/apps/backend/modules/preschool"
	"github.com/cendekia-app/platform/apps/backend/modules/privacy"
	"github.com/cendekia-app/platform/apps/backend/modules/procurement"
	"github.com/cendekia-app/platform/apps/backend/modules/quality"
	"github.com/cendekia-app/platform/apps/backend/modules/roster"
	"github.com/cendekia-app/platform/apps/backend/modules/search"
	"github.com/cendekia-app/platform/apps/backend/modules/security"
	"github.com/cendekia-app/platform/apps/backend/modules/setting"
	"github.com/cendekia-app/platform/apps/backend/modules/tahfizh"
	"github.com/cendekia-app/platform/apps/backend/modules/transport"
	"github.com/cendekia-app/platform/apps/backend/modules/vocational"
)

// servingModules are the modules that register operations today. The test
// fails when another module starts to, so it is added here.
var servingModules = map[string]fx.Option{
	academic.Name:       academic.Module,
	access.Name:         access.Module,
	accounting.Name:     accounting.Module,
	administration.Name: administration.Module,
	admission.Name:      admission.Module,
	affairs.Name:        affairs.Module,
	attendance.Name:     attendance.Module,
	audit.Name:          audit.Module,
	auth.Name:           auth.Module,
	billing.Name:        billing.Module,
	boarding.Name:       boarding.Module,
	canteen.Name:        canteen.Module,
	communication.Name:  communication.Module,
	consolidation.Name:  consolidation.Module,
	coop.Name:           coop.Module,
	course.Name:         course.Module,
	document.Name:       document.Module,
	entitlement.Name:    entitlement.Module,
	exam.Name:           exam.Module,
	finance.Name:        finance.Module,
	grading.Name:        grading.Module,
	hr.Name:             hr.Module,
	payroll.Name:        payroll.Module,
	importer.Name:       importer.Module,
	inclusive.Name:      inclusive.Module,
	learning.Name:       learning.Module,
	integration.Name:    integration.Module,
	library.Name:        library.Module,
	notify.Name:         notify.Module,
	org.Name:            org.Module,
	people.Name:         people.Module,
	preschool.Name:      preschool.Module,
	privacy.Name:        privacy.Module,
	procurement.Name:    procurement.Module,
	quality.Name:        quality.Module,
	roster.Name:         roster.Module,
	search.Name:         search.Module,
	setting.Name:        setting.Module,
	tahfizh.Name:        tahfizh.Module,
	transport.Name:      transport.Module,
	security.Name:       security.Module,
	events.Name:         events.Module,
	meals.Name:          meals.Module,
	vocational.Name:     vocational.Module,
}

// loginRoles are spec 0005's seven login roles (NFR-003); the board's
// membership is read-only.
var loginRoles = []string{"operator", "treasurer", "teller", "homeroom_teacher", "teacher", "principal", "foundation_board", "console_staff"}

// implicitPermissions belong to every signed-in account (spec 0005).
var implicitPermissions = []string{
	"auth.me.read", "auth.invitation.inspect", "auth.invitation.accept",
	"org.me.read", "org.level.read", "access.me.read", "notify.provider_event.receive", "finance.gateway_event.receive",
	"access.mobile_child.read", // the caller's own children, empty for everybody else (spec 0036)
	// A family without an account proves itself with a code (spec 0039).
	"admission.portal.read", "admission.own_application.read", "admission.own_application.create",
	"admission.own_application.update", "admission.own_application.respond", "admission.evidence.create",
	// A school asks to join before it has an account (spec 0052).
	"billing.signup_catalogue.read", "billing.signup_application.read", "billing.signup_application.submit",
	"billing.signup_application.cancel",
	"attendance.device.connect",
	"integration.open.read",          // a program with a key of the school (spec 0058)
	"communication.public_site.read", // any visitor of a public school site (spec 0072)
}

type matrixOperation struct {
	module, id, method, path, permission string
	unit                                 bool
}

// TestPermissionMatrix is spec 0005 AC-001 and AC-002 (NFR-003): every
// registered operation is called as each login role, and the permission
// check lets it through exactly when listRoles says the role holds the
// operation's permission. A refused call is 403 and never reaches the
// handler. Console permissions and console staff wait for console
// membership (ST-04.7), so they are refused for now.
func TestPermissionMatrix(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	d := pg.NewDatabase(t)
	mods := make([]fx.Option, 0, len(servingModules))
	for _, m := range servingModules {
		mods = append(mods, m)
	}
	migrate(t, d.OwnerURL, mods...)
	unit, f := value.NewID(), value.NewID()
	seedOrgUnits(t, d.Owner, f, unit)
	seed := &pgx.Batch{}
	// Test role permissions with the features available. Disabled custody
	// features also return 403, independently of the caller's permissions.
	seed.Queue(`INSERT INTO flag.feature_flags(key,unit_id,enabled)
 VALUES ('finance.cash_custody',$1,true),('finance.bank_statements',$1,true),('finance.online_payments',$1,true),('finance.guardian_fee_web',$1,true),('finance.day_close',$1,true),
 ('finance.deduction',$1,true),('finance.withdrawal',$1,true),('finance.payout',$1,true),('admission.office',$1,true),('people.biodata',$1,true),('admission.online',$1,true),('admission.central',$1,true),('attendance.devices',$1,true),('search.automation',$1,true),('search.timeline',$1,true),('attendance.daily_register',$1,true),('attendance.leave_notices',$1,true),('grading.report_cards',$1,true),('communication.announcements',$1,true),('communication.family_messages',$1,true),('exam.paper_exams',$1,true),('exam.screen_exams',$1,true),('exam.locked_browser',$1,true),('learning.class_work',$1,true),('learning.online_work',$1,true),('affairs.student_life',$1,true),('affairs.counselling',$1,true),('administration.office',$1,true),('preschool.daily_care',$1,true),('tahfizh.progress',$1,true),('boarding.residence',$1,true),('boarding.health_post',$1,true),('inclusive.learning_plans',$1,true),('course.programmes',$1,true),('vocational.internships',$1,true),('payroll.pay_runs',$1,true),('accounting.books',$1,true),('consolidation.foundation',$1,true),('consolidation.governance',$1,true),('importer.reports',$1,true),('quality.leadership',$1,true),('library.circulation',$1,true),('integration.api',$1,true),('hr.staff_office',$1,true),('canteen.pocket_money',$1,true),('procurement.purchasing',$1,true),('procurement.inventory',$1,true),('procurement.repairs',$1,true),('transport.shuttle',$1,true),('events.programme',$1,true),('security.gate',$1,true),('coop.cooperative',$1,true),('communication.school_site',$1,true),('meals.kitchen',$1,true)`, unit)
	agreementID := value.NewID()
	seed.Queue(`INSERT INTO entitlement.agreement(id,foundation_id,reference,plan_code,student_quota,starts_on,ends_on,created_by)
VALUES($1,$2,'test','test',1000,'2000-01-01','2100-01-01','test')`, agreementID, f)
	for _, key := range []string{"core", "finance", "attendance", "admission", "academic", "grading", "communication", "exam", "learning", "affairs", "administration", "preschool", "tahfizh", "boarding", "inclusive", "course", "vocational", "accounting", "quality", "consolidation", "library", "hr", "payroll", "canteen", "coop", "procurement", "transport", "security", "events", "meals"} {
		seed.Queue(`INSERT INTO entitlement.activation(id,agreement_id,unit_id,module,starts_on,ends_on,created_by)
VALUES($1,$2,$3,$4,'2000-01-01','2100-01-01','test')`, value.NewID(), agreementID, unit, key)
	}
	if err := d.Owner.SendBatch(ctx, seed).Close(); err != nil {
		t.Fatal(err)
	}
	for _, role := range loginRoles {
		if _, err := d.Owner.Exec(ctx, `INSERT INTO access.membership (unit_id, subject, read_only) VALUES ($1, $2, $3)`,
			unit, role, role == "foundation_board"); err != nil {
			t.Fatal(err)
		}
		if _, err := d.Owner.Exec(ctx, `INSERT INTO access.membership_role (unit_id, subject, role) VALUES ($1, $2, $2)`,
			unit, role); err != nil {
			t.Fatal(err)
		}
	}
	router := signedInHandler(t, d.AppURL, mods...)
	// The signed webhook uses a provider identity, never a staff session.
	req := httptest.NewRequestWithContext(ctx, http.MethodPost, "/api/v1/notify/provider-events", strings.NewReader("[]"))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized || !strings.Contains(rec.Body.String(), "/problems/invalid-signature") {
		t.Errorf("unsigned provider webhook: status %d, want 401 invalid-signature", rec.Code)
	}
	held := rolePermissions(t, router)
	ops := matrixOperations(t)

	for _, op := range ops {
		if op.unit {
			for _, header := range []string{"", unit.String()} {
				req := httptest.NewRequestWithContext(tenancy.WithConsoleIdentity(tenancy.WithSubject(ctx, "console_staff")), op.method, op.path, strings.NewReader("{}"))
				req.Header.Set(testSubject, "console_staff")
				req.Header.Set("Content-Type", "application/json")
				if header != "" {
					req.Header.Set(tenancy.Header, header)
				}
				rec := httptest.NewRecorder()
				router.ServeHTTP(rec, req)
				if rec.Code != http.StatusForbidden || !strings.Contains(rec.Body.String(), "no-membership") {
					t.Errorf("%s console identity with unit header %t: status %d, want 403 no-membership", op.id, header != "", rec.Code)
				}
			}
		}
		for _, role := range loginRoles {
			_, holds := held[role][op.permission]
			// Spec 0008: whoever may export follows their own export job here; the handler refuses import jobs.
			if op.id == "getImporterJob" && !holds {
				_, holds = held[role]["importer.export.read"]
			}
			want := slices.Contains(implicitPermissions, op.permission) ||
				(holds && role != "console_staff" && !strings.Contains(op.path, "/console/"))
			req := httptest.NewRequestWithContext(ctx, op.method, op.path, strings.NewReader("{}"))
			req.Header.Set(testSubject, role)
			req.Header.Set("Content-Type", "application/json")
			if strings.Contains(op.path, "/foundation/") {
				req.Header.Set(tenancy.FoundationHeader, f.String())
			}
			if op.unit {
				req.Header.Set(tenancy.Header, unit.String())
			}
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, req)
			got := rec.Code != http.StatusForbidden
			// Spec 0042: past the permission, counselling also asks for the counsellor's position, which nobody here has.
			if op.permission == "affairs.counselling.read" && strings.Contains(rec.Body.String(), "/problems/affairs-counsellors-only") {
				got = true
			}
			// Spec 0044: the same for the librarian's position.
			if op.permission == "library.loan.read" && strings.Contains(rec.Body.String(), "/problems/library-librarians-only") {
				got = true
			}
			if got != want {
				t.Errorf("%s %s (%s) as %s: status %d, allowed = %v, want %v", op.module, op.id, op.permission, role, rec.Code, got, want)
			}
		}
	}
	if n := len(ops) * len(loginRoles); n < 100 {
		t.Errorf("only %d operation × role calls; expected every operation of the build", n)
	}
}

// signedInHandler is handler with sign-in turned on, so auth's middleware
// leaves the test subject in place instead of making every request the
// local developer. No request carries a token, so Clerk is never called.
func signedInHandler(t *testing.T, appURL string, modules ...fx.Option) http.Handler {
	t.Helper()
	return signedInHandlerWithLog(t, appURL, slog.New(slog.DiscardHandler), modules...)
}

func signedInHandlerWithLog(t *testing.T, appURL string, log *slog.Logger, modules ...fx.Option) http.Handler {
	t.Helper()
	cfg := testConfig(appURL)
	cfg.ClerkSecretKey = "not-a-real-key"
	var h http.Handler
	a := fx.New(app.Kernel(t.Context(), cfg, log), app.OnFirstUse, testAuth, fx.Options(modules...), app.Handler(&h))
	if err := a.Start(t.Context()); err != nil {
		t.Fatal(err)
	}
	// nil: the testing package holds finished cleanups, and so the whole application, until the last parallel test ends.
	t.Cleanup(func() { _, a = a.Stop(context.WithoutCancel(t.Context())), nil })
	return h
}

// rolePermissions reads listRoles: each role's permissions.
func rolePermissions(t *testing.T, router http.Handler) map[string]map[string]string {
	t.Helper()
	req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/api/v1/access/roles?limit=200", nil)
	req.Header.Set(testSubject, "operator")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	var page struct {
		Items []struct {
			Key         string `json:"key"`
			Permissions []struct {
				Key      string `json:"key"`
				Relation string `json:"relation"`
			} `json:"permissions"`
		} `json:"items"`
	}
	if rec.Code != http.StatusOK || json.Unmarshal(rec.Body.Bytes(), &page) != nil {
		t.Fatalf("listRoles: %d %s", rec.Code, rec.Body)
	}
	held := map[string]map[string]string{}
	for _, r := range page.Items {
		held[r.Key] = map[string]string{}
		for _, p := range r.Permissions {
			held[r.Key][p.Key] = p.Relation
		}
	}
	return held
}

var pathParam = regexp.MustCompile(`\{[^}]+\}`)

// matrixOperations registers every module's operations on bare APIs and
// returns one callable request per operation.
func matrixOperations(t *testing.T) []matrixOperation {
	t.Helper()
	var routes app.RoutesIn
	a := fx.New(fx.NopLogger,
		fx.Supply(config.Config{DatabaseURL: "postgres://unused:unused@127.0.0.1:1/unused", DBMaxConns: 1}),
		fx.Provide(func() value.Clock { return value.SystemClock{} }, func() context.Context { return t.Context() }),
		modules.All, fx.Populate(&routes))
	if err := a.Err(); err != nil {
		t.Fatal(err)
	}
	bare := func() huma.API {
		cfg := huma.DefaultConfig("t", "0")
		cfg.OpenAPIPath, cfg.DocsPath, cfg.SchemasPath = "", "", ""
		return humago.New(http.NewServeMux(), cfg)
	}
	var ops []matrixOperation
	for _, r := range routes.All {
		if r.Register == nil && r.Contracts == nil {
			continue
		}
		if _, ok := servingModules[r.Module]; !ok {
			t.Fatalf("module %s registers operations; add it to servingModules", r.Module)
		}
		unitAPI, globalAPI := bare(), bare()
		if r.Register != nil {
			if r.Tenant {
				r.Register(unitAPI)
			} else {
				r.Register(globalAPI)
			}
		}
		if r.Contracts != nil {
			r.Contracts(app.Contracts{Global: globalAPI, Unit: unitAPI})
		}
		for _, api := range []huma.API{unitAPI, globalAPI} {
			for path, item := range api.OpenAPI().Paths {
				for method, op := range map[string]*huma.Operation{
					http.MethodGet: item.Get, http.MethodPut: item.Put, http.MethodPost: item.Post,
					http.MethodPatch: item.Patch, http.MethodDelete: item.Delete,
				} {
					if op == nil {
						continue
					}
					perm, _ := op.Metadata["permission"].(string)
					ops = append(ops, matrixOperation{
						module: r.Module, id: op.OperationID, method: method, permission: perm, unit: api == unitAPI,
						path: "/api/v1/" + r.Module + pathParam.ReplaceAllStringFunc(path, func(string) string { return value.NewID().String() }),
					})
				}
			}
		}
	}
	return ops
}
