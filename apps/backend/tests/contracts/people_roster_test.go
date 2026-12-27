package contracts

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"go.uber.org/fx"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/config"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/people"
	"github.com/cendekia-app/platform/apps/backend/modules/roster"
)

// Synthetic identifiers only. No real personal data.
const (
	id        = "0193f1c2-7d1e-7a42-9b1e-6f2d3c4b5a71"
	token     = "synthetic-match-token-0001"
	isoDate   = `"2027-01-04"`
	reasonTxt = `{"reason":"Data contoh untuk pengujian"}`
)

// header modes for a probe.
const (
	noHeaders = iota
	withKey
	withIfMatch
)

func schoolRouter(t *testing.T, grant func(huma.Context, string) bool) http.Handler {
	t.Helper()
	var routes app.RoutesIn
	a := fx.New(fx.NopLogger,
		fx.Supply(config.Config{DatabaseURL: "postgres://unused:unused@127.0.0.1:1/unused", DBMaxConns: 1}),
		fx.Provide(func() context.Context { return t.Context() }, func() value.Clock { return value.SystemClock{} }),
		people.Module, roster.Module, fx.Populate(&routes))
	t.Cleanup(func() { _ = a.Stop(context.Background()) })
	if err := a.Err(); err != nil {
		t.Fatal(err)
	}
	if grant != nil {
		for i, r := range routes.All {
			routes.All[i].Contracts = func(c app.Contracts) { c.Allow = grant; r.Contracts(c) }
		}
	}
	h, err := app.NewHandler(app.HandlerIn{Log: slog.New(slog.DiscardHandler), Routes: routes.All, Resolver: memberships{}, Config: config.Config{Env: config.Local, ReqTimeout: 5 * time.Second}})
	if err != nil {
		t.Fatal(err)
	}
	return h
}

func probe(t *testing.T, h http.Handler, subject, method, path, body, unitID string, headers int) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequestWithContext(tenancy.WithSubject(t.Context(), subject), method, "/api/v1/"+path, strings.NewReader(body))
	if unitID != "" {
		req.Header.Set(tenancy.Header, unitID)
	}
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	switch headers {
	case withKey:
		req.Header.Set("Idempotency-Key", "synthetic")
	case withIfMatch:
		req.Header.Set("If-Match", `"1"`)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	return w
}

type operation struct {
	method, path, permission, body string
	headers                        int
}

var schoolOperations = []operation{
	// roster
	{"GET", "roster/school-years", "roster.school_year.read", "", noHeaders},
	{"POST", "roster/school-years", "roster.school_year.create", `{"name":"2026/2027","startsOn":"2026-07-13","endsOn":"2027-06-30","semesters":[{"number":1,"startsOn":"2026-07-13","endsOn":"2026-12-19"},{"number":2,"startsOn":"2027-01-04","endsOn":"2027-06-30"}]}`, withKey},
	{"GET", "roster/school-years/" + id, "roster.school_year.read", "", noHeaders},
	{"PATCH", "roster/school-years/" + id, "roster.school_year.update", `{"endsOn":"2027-06-30"}`, withIfMatch},
	{"POST", "roster/school-years/" + id + "/activate", "roster.school_year.activate", "", withIfMatch},
	{"GET", "roster/semesters?schoolYearId=" + id, "roster.school_year.read", "", noHeaders},
	{"GET", "roster/semesters/current?on=2027-01-04", "roster.school_year.read", "", noHeaders},
	{"PATCH", "roster/semesters/" + id, "roster.school_year.update", `{"startsOn":` + isoDate + `}`, withIfMatch},
	{"GET", "roster/grade-levels?includeArchived=true", "roster.grade_level.read", "", noHeaders},
	{"POST", "roster/grade-levels/seed", "roster.grade_level.create", "", withKey},
	{"POST", "roster/grade-levels", "roster.grade_level.create", `{"code":"kelas_7","name":"Kelas 7","position":7}`, withKey},
	{"PATCH", "roster/grade-levels/" + id, "roster.grade_level.update", `{"position":8}`, withIfMatch},
	{"POST", "roster/grade-levels/" + id + "/archive", "roster.grade_level.archive", "", withIfMatch},
	{"GET", "roster/class-groups?q=7A", "roster.class_group.read", "", noHeaders},
	{"POST", "roster/class-groups", "roster.class_group.create", `{"schoolYearId":"` + id + `","gradeLevelId":"` + id + `","name":"7A","homeroomStaffId":"` + id + `"}`, withKey},
	{"GET", "roster/class-groups/" + id, "roster.class_group.read", "", noHeaders},
	{"PATCH", "roster/class-groups/" + id, "roster.class_group.update", `{"capacity":null}`, withIfMatch},
	{"POST", "roster/class-groups/" + id + "/homeroom", "roster.class_group.assign_homeroom", `{"staffId":"` + id + `","effectiveFrom":` + isoDate + `}`, withKey},
	{"GET", "roster/class-groups/" + id + "/homeroom-history", "roster.class_group.read", "", noHeaders},
	{"POST", "roster/class-groups/" + id + "/archive", "roster.class_group.archive", "", withIfMatch},
	{"GET", "roster/enrolments?status=active", "roster.enrolment.read", "", noHeaders},
	{"POST", "roster/enrolments", "roster.enrolment.create", `{"studentId":"` + id + `","semesterId":"` + id + `","classGroupId":"` + id + `","effectiveFrom":` + isoDate + `}`, withKey},
	{"POST", "roster/enrolments/" + id + "/move", "roster.enrolment.move", `{"classGroupId":"` + id + `","effectiveFrom":` + isoDate + `}`, withIfMatch},
	{"POST", "roster/enrolments/" + id + "/cancel", "roster.enrolment.cancel", `{"note":"Salah input"}`, withIfMatch},
	{"GET", "roster/students/" + id + "/class-history", "roster.enrolment.read", "", noHeaders},
	{"GET", "roster/year-rollovers", "roster.rollover.read", "", noHeaders},
	{"POST", "roster/year-rollovers", "roster.rollover.create", `{"sourceYearId":"` + id + `"}`, withKey},
	{"GET", "roster/year-rollovers/" + id, "roster.rollover.read", "", noHeaders},
	{"GET", "roster/year-rollovers/" + id + "/students?unplaced=true", "roster.rollover.read", "", noHeaders},
	{"POST", "roster/year-rollovers/" + id + "/decisions", "roster.rollover.update", `{"sourceClassGroupId":"` + id + `","outcome":"promote","targetClassGroupId":"` + id + `"}`, withIfMatch},
	{"POST", "roster/year-rollovers/" + id + "/submit", "roster.rollover.preview", "", withIfMatch},
	{"POST", "roster/year-rollovers/" + id + "/return", "roster.rollover.rollback", "", withIfMatch},
	{"POST", "roster/year-rollovers/" + id + "/lock", "roster.rollover.lock", `{"approvalReference":"SK 421.2/015/2027","acknowledgeWarnings":true}`, withIfMatch},
	{"POST", "roster/semesters/" + id + "/continue", "roster.enrolment.create", "", withKey},
	// people: students and transfers
	{"GET", "people/students?status=graduated", "people.student.list", "", noHeaders},
	{"POST", "people/students", "people.student.create", `{"fullName":"Siswa Contoh","gender":"female","birthDate":"2014-05-01","admission":{"kind":"new"}}`, withKey},
	{"GET", "people/students/" + id, "people.student.read", "", noHeaders},
	{"GET", "people/students/" + id + "/nik", "people.student.reveal", "", noHeaders},
	{"PATCH", "people/students/" + id, "people.student.update", `{"nisn":null}`, withIfMatch},
	{"GET", "people/students/" + id + "/status-history", "people.student.read", "", noHeaders},
	{"POST", "people/students/" + id + "/transfer-out", "people.student.transfer", `{"effectiveOn":` + isoDate + `,"destination":{"kind":"other_school","schoolName":"Sekolah Contoh"}}`, withIfMatch},
	{"POST", "people/students/" + id + "/graduate", "people.student.graduate", `{"effectiveOn":` + isoDate + `}`, withIfMatch},
	{"POST", "people/students/" + id + "/withdraw", "people.student.withdraw", `{"effectiveOn":` + isoDate + `,"reason":"moved_away"}`, withIfMatch},
	{"POST", "people/students/" + id + "/reinstate", "people.student.reinstate", `{"reason":"Status keliru dicatat"}`, withIfMatch},
	{"GET", "people/transfer-units", "people.transfer.read", "", noHeaders},
	{"GET", "people/incoming-transfers", "people.transfer.read", "", noHeaders},
	{"GET", "people/incoming-transfers/" + id, "people.transfer.read", "", noHeaders},
	{"POST", "people/incoming-transfers/" + id + "/accept", "people.transfer.accept", `{"effectiveOn":` + isoDate + `}`, withKey},
	{"POST", "people/incoming-transfers/" + id + "/decline", "people.transfer.decline", reasonTxt, withIfMatch},
	// people: guardians
	{"GET", "people/guardians?q=Wali", "people.guardian.list", "", noHeaders},
	{"POST", "people/guardians", "people.guardian.create", `{"fullName":"Wali Contoh","phone":"+628111111111","link":{"studentId":"` + id + `","relationship":"mother","isPrimary":true}}`, withKey},
	{"GET", "people/guardians/" + id, "people.guardian.read", "", noHeaders},
	{"PATCH", "people/guardians/" + id, "people.guardian.update", `{"email":null}`, withIfMatch},
	{"POST", "people/guardians/match", "people.guardian.match", `{"phone":"+628111111111"}`, noHeaders},
	{"GET", "people/students/" + id + "/guardians?includeEnded=true", "people.guardian.read", "", noHeaders},
	{"POST", "people/students/" + id + "/guardians", "people.guardian_link.create", `{"matchToken":"` + token + `","relationship":"father","isPrimary":false}`, withKey},
	{"PATCH", "people/guardian-links/" + id, "people.guardian_link.update", `{"isPrimary":true}`, withIfMatch},
	{"POST", "people/guardian-links/" + id + "/end", "people.guardian_link.end", reasonTxt, withIfMatch},
	{"POST", "people/guardians/" + id + "/pin", "people.guardian.set_pin", `{"pin":"482916","pinConfirmation":"482916"}`, withKey},
	{"POST", "people/guardians/" + id + "/pin/reset", "people.guardian.reset_pin", `{"pin":"482916","pinConfirmation":"482916","identityCheck":"ktp"}`, withKey},
	// people: staff
	{"GET", "people/staff?position=teacher", "people.staff.list", "", noHeaders},
	{"POST", "people/staff", "people.staff.create", `{"fullName":"Guru Contoh","gender":"male","assignment":{"position":"teacher","startsOn":` + isoDate + `}}`, withKey},
	{"GET", "people/staff/" + id, "people.staff.read", "", noHeaders},
	{"PATCH", "people/staff/" + id, "people.staff.update", `{"phone":null}`, withIfMatch},
	{"POST", "people/staff/match", "people.staff.match", `{"email":"guru@example.test"}`, noHeaders},
	{"POST", "people/staff-assignments", "people.staff_assignment.create", `{"staffId":"` + id + `","position":"operator","startsOn":` + isoDate + `}`, withKey},
	{"PATCH", "people/staff-assignments/" + id, "people.staff_assignment.update", `{"position":"treasurer"}`, withIfMatch},
	{"POST", "people/staff-assignments/" + id + "/end", "people.staff_assignment.end", `{"endsOn":` + isoDate + `}`, withIfMatch},
}

func TestSchoolContracts(t *testing.T) {
	if got := len(schoolOperations); got != 34+34 {
		t.Fatalf("probes cover %d operations, want every roster and people operation", got)
	}
	closed := schoolRouter(t, nil)
	for _, op := range schoolOperations {
		t.Run(op.method+" "+op.path, func(t *testing.T) {
			if w := probe(t, closed, "operator", op.method, op.path, op.body, unit, op.headers); w.Code != 403 {
				t.Fatalf("no authorizer: %d %s", w.Code, w.Body)
			}
			h := schoolRouter(t, func(ctx huma.Context, p string) bool { return p == op.permission && allow(ctx, p) })
			w := probe(t, h, "operator", op.method, op.path, op.body, unit, op.headers)
			var problem app.ProblemDetails
			if w.Code != 501 || json.Unmarshal(w.Body.Bytes(), &problem) != nil || problem.Type != "https://cendekia.app/problems/not-implemented" {
				t.Fatalf("expected 501 problem, got %d %s", w.Code, w.Body)
			}
			if got := w.Header().Get("Content-Type"); got != "application/problem+json" {
				t.Fatalf("501 Content-Type %q, want application/problem+json", got)
			}
		})
	}
}

func TestSchoolDocument(t *testing.T) {
	h := schoolRouter(t, allow)
	for _, op := range schoolOperations {
		path, _, _ := strings.Cut(op.path, "?")
		if w := probe(t, h, "operator", op.method, path, op.body, unit, op.headers); w.Code == 404 || w.Code == 405 {
			t.Errorf("%s %s is not registered: %d", op.method, path, w.Code)
		}
	}
}

func TestSchoolScope(t *testing.T) {
	h := schoolRouter(t, allow)
	for _, tc := range []struct {
		subject, path, u string
		status           int
	}{
		{"", "people/students", unit, 401},
		{"operator", "people/students", "", 400},
		{"operator", "roster/class-groups", foundation, 403},
		{"console", "people/staff", unit, 403},
		{"operator", "people/students?limit=201", unit, 422},
		{"operator", "people/students?status=expelled", unit, 422},
		{"operator", "people/guardians?q=A", unit, 422},
		{"operator", "people/guardians?q=", unit, 422},
		{"operator", "people/guardians?q=%ZZ", unit, 422},
		{"operator", "roster/class-groups?q=%ZZ", unit, 422},
		{"operator", "people/guardians?q=%FF%FE", unit, 422},
		{"operator", "roster/class-groups?q=%C3%28ab", unit, 422},
		{"operator", "roster/semesters/current?on=2027-13-01", unit, 422},
	} {
		if w := probe(t, h, tc.subject, "GET", tc.path, "", tc.u, noHeaders); w.Code != tc.status {
			t.Errorf("%q %s: %d want %d", tc.subject, tc.path, w.Code, tc.status)
		}
	}
}

func TestSchoolInvalidBodies(t *testing.T) {
	h := schoolRouter(t, allow)
	for _, tc := range []struct {
		method, path, body string
		headers            int
	}{
		{"POST", "people/students", `{"fullName":"Siswa","gender":"female","birthDate":"2014-05-01","admission":{"kind":"transfer_in"}}`, withKey},
		{"POST", "people/students", `{"fullName":"Siswa","gender":"female","birthDate":"2014-05-01","admission":{"kind":"new"},"nisn":"123"}`, withKey},
		{"POST", "people/students", `{"fullName":"Siswa","gender":"female","birthDate":"2014-05-01","admission":{"kind":"new"},"unknown":1}`, withKey},
		{"PATCH", "people/students/" + id, `{}`, withIfMatch},
		{"PATCH", "people/students/" + id, `{"fullName":null}`, withIfMatch},
		{"POST", "people/students/" + id + "/transfer-out", `{"effectiveOn":` + isoDate + `,"destination":{"kind":"within_foundation"}}`, withIfMatch},
		{"POST", "people/students/" + id + "/transfer-out", `{"effectiveOn":` + isoDate + `,"destination":{"kind":"other_school","unitId":"` + id + `","schoolName":"Sekolah"}}`, withIfMatch},
		{"POST", "people/students/" + id + "/transfer-out", `{"effectiveOn":` + isoDate + `,"destination":{"kind":"within_foundation","unitId":"` + id + `","schoolName":"Sekolah"}}`, withIfMatch},
		{"POST", "people/students/" + id + "/transfer-out", `{"effectiveOn":` + isoDate + `,"destination":{"kind":"within_foundation","unitId":"` + id + `","npsn":"20100001"}}`, withIfMatch},
		{"POST", "people/students/" + id + "/reinstate", `{"reason":"Pendek"}`, withIfMatch},
		{"POST", "people/guardians/match", `{}`, noHeaders},
		{"POST", "people/guardians/match", `{"nik":"3201010101010001","phone":"+628111111111"}`, noHeaders},
		{"POST", "people/students/" + id + "/guardians", `{"guardianId":"` + id + `","matchToken":"` + token + `","relationship":"father","isPrimary":false}`, withKey},
		{"POST", "people/students/" + id + "/guardians", `{"relationship":"father","isPrimary":false}`, withKey},
		{"PATCH", "people/guardian-links/" + id, `{"revokeAuthority":true,"authority":{"basis":"parental_authority","evidenceRef":"` + id + `","validFrom":` + isoDate + `}}`, withIfMatch},
		{"PATCH", "people/guardian-links/" + id, `{"revokeAuthority":false}`, withIfMatch},
		{"POST", "people/guardians/" + id + "/pin", `{"pin":"12345","pinConfirmation":"12345"}`, withKey},
		{"POST", "people/guardians/" + id + "/pin/reset", `{"pin":"482916","pinConfirmation":"482916"}`, withKey},
		{"POST", "people/staff/match", `{"nik":"3201010101010001","email":"guru@example.test"}`, noHeaders},
		{"POST", "people/staff-assignments", `{"position":"teacher","startsOn":` + isoDate + `}`, withKey},
		{"POST", "people/staff-assignments", `{"staffId":"` + id + `","matchToken":"` + token + `","position":"teacher","startsOn":` + isoDate + `}`, withKey},
		{"POST", "roster/school-years", `{"name":"2026","startsOn":"2026-07-13","endsOn":"2027-06-30","semesters":[]}`, withKey},
		{"POST", "roster/school-years", `{"name":"2026/2028","startsOn":"2026-07-13","endsOn":"2027-06-30","semesters":[{"number":1,"startsOn":"2026-07-13","endsOn":"2026-12-19"},{"number":2,"startsOn":"2027-01-04","endsOn":"2027-06-30"}]}`, withKey},
		{"POST", "roster/school-years", `{"name":"2026/2027","startsOn":"2026-07-13","endsOn":"2027-06-30","semesters":[{"number":1,"startsOn":"2026-07-13","endsOn":"2026-12-19"},{"number":1,"startsOn":"2027-01-04","endsOn":"2027-06-30"}]}`, withKey},
		{"POST", "roster/school-years", `{"name":"2026/2027","startsOn":"2026-07-13","endsOn":"2027-06-30","semesters":[{"number":2,"startsOn":"2026-07-13","endsOn":"2026-12-19"},{"number":2,"startsOn":"2027-01-04","endsOn":"2027-06-30"}]}`, withKey},
		{"PATCH", "roster/grade-levels/" + id, `{"name":null}`, withIfMatch},
		{"POST", "people/students", `{"fullName":"Siswa","gender":"female","birthDate":"2014-05-01","admission":{"kind":"new"},"nis":null}`, withKey},
		{"POST", "people/guardians", `{"fullName":"Wali","email":null,"link":{"studentId":"` + id + `","relationship":"mother","isPrimary":true}}`, withKey},
		{"POST", "people/students/" + id + "/guardians", `{"guardianId":null,"matchToken":"` + token + `","relationship":"father","isPrimary":false}`, withKey},
		{"POST", "roster/class-groups", `{"schoolYearId":"` + id + `","gradeLevelId":"` + id + `","name":"7A","homeroomStaffId":"` + id + `","capacity":null}`, withKey},
		{"POST", "people/students", `{"fullName":"Siswa","gender":"female","birthDate":"2014-05-01","admission":{"kind":"new"},"acknowledgePossibleDuplicate":null}`, withKey},
		{"POST", "people/students", `{"fullName":"Siswa","gender":"female","birthDate":"2014-05-01","admission":{"kind":"new"},"identityChecks":null}`, withKey},
		{"POST", "people/guardians", `{"fullName":"Wali","acknowledgePossibleDuplicate":null,"link":{"studentId":"` + id + `","relationship":"mother","isPrimary":true}}`, withKey},
		{"POST", "people/staff", `{"fullName":"Guru Contoh","gender":"male","identifierChecks":null,"assignment":{"position":"teacher","startsOn":` + isoDate + `}}`, withKey},
		{"PATCH", "roster/class-groups/" + id, `{}`, withIfMatch},
		{"POST", "roster/enrolments/" + id + "/cancel", `{"note":"x"}`, withIfMatch},
	} {
		if w := probe(t, h, "operator", tc.method, tc.path, tc.body, unit, tc.headers); w.Code != 422 {
			t.Errorf("%s %s %s: %d, want validation error", tc.method, tc.path, tc.body, w.Code)
		}
	}
}

// Each selector branch accepts its own fields and the shared ones.
func TestSchoolSelectorBodies(t *testing.T) {
	h := schoolRouter(t, allow)
	for _, tc := range []struct {
		path, body string
		headers    int
	}{
		{"people/students/" + id + "/transfer-out", `{"effectiveOn":` + isoDate + `,"destination":{"kind":"within_foundation","unitId":"` + id + `"}}`, withIfMatch},
		{"people/students/" + id + "/transfer-out", `{"effectiveOn":` + isoDate + `,"destination":{"kind":"other_school","schoolName":"Sekolah","npsn":"20100001"}}`, withIfMatch},
		{"people/students/" + id + "/guardians", `{"guardianId":"` + id + `","relationship":"father","isPrimary":false}`, withKey},
		{"people/staff-assignments", `{"matchToken":"` + token + `","position":"teacher","startsOn":` + isoDate + `}`, withKey},
		{"people/students", `{"fullName":"Siswa","gender":"female","birthDate":"2014-05-01","admission":{"kind":"new"},"acknowledgePossibleDuplicate":true,"identityChecks":[{"kind":"nisn","source":"nisn_reference","checkedOn":` + isoDate + `,"result":"confirmed"}]}`, withKey},
		{"people/guardians", `{"fullName":"Wali","acknowledgePossibleDuplicate":false,"link":{"studentId":"` + id + `","relationship":"mother","isPrimary":true}}`, withKey},
		{"roster/school-years", `{"name":"2026/2027","startsOn":"2026-07-13","endsOn":"2027-06-30","semesters":[{"number":2,"startsOn":"2027-01-04","endsOn":"2027-06-30"},{"number":1,"startsOn":"2026-07-13","endsOn":"2026-12-19"}]}`, withKey},
		{"people/staff", `{"fullName":"Guru Contoh","gender":"male","identifierChecks":[],"assignment":{"position":"teacher","startsOn":` + isoDate + `}}`, withKey},
	} {
		if w := probe(t, h, "operator", "POST", tc.path, tc.body, unit, tc.headers); w.Code != 501 {
			t.Errorf("POST %s %s: %d, want 501 stub", tc.path, tc.body, w.Code)
		}
	}
}

func TestSchoolRequiredHeaders(t *testing.T) {
	h := schoolRouter(t, allow)
	for _, op := range schoolOperations {
		if op.headers == noHeaders {
			continue
		}
		want := http.StatusPreconditionRequired
		if op.headers == withKey {
			want = http.StatusUnprocessableEntity
		}
		w := probe(t, h, "operator", op.method, op.path, op.body, unit, noHeaders)
		if w.Code != want {
			t.Errorf("%s %s without its header: %d want %d", op.method, op.path, w.Code, want)
			continue
		}
		if want == http.StatusPreconditionRequired {
			var problem app.ProblemDetails
			if json.Unmarshal(w.Body.Bytes(), &problem) != nil || problem.Type != "https://cendekia.app/problems/precondition-required" {
				t.Errorf("%s: expected precondition-required, got %s", op.path, w.Body)
			}
		}
	}
}

func TestSchoolVersionBound(t *testing.T) {
	h := schoolRouter(t, allow)
	for version, want := range map[string]int{`"2147483647"`: 501, `"2147483648"`: 422, `"0"`: 422, `1`: 422} {
		req := httptest.NewRequestWithContext(tenancy.WithSubject(t.Context(), "operator"), "PATCH", "/api/v1/people/students/"+id, strings.NewReader(`{"nis":"2026.001"}`))
		req.Header.Set(tenancy.Header, unit)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("If-Match", version)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		if w.Code != want {
			t.Errorf("If-Match %s: %d want %d", version, w.Code, want)
		}
	}
}

func TestSchoolPatchFields(t *testing.T) {
	h := schoolRouter(t, allow)
	type field struct {
		key, value string
		nullable   bool
	}
	for _, tc := range []struct {
		path   string
		fields []field
	}{
		{"people/students/" + id, []field{
			{"fullName", `"Siswa Contoh"`, false}, {"gender", `"male"`, false}, {"birthDate", `"2014-05-01"`, false},
			{"birthPlace", `"Bandung"`, true}, {"nis", `"2026.001"`, true}, {"nisn", `"0012345678"`, true},
			{"nik", `"3201010101010001"`, true}, {"address", `"Jalan Contoh"`, true},
			{"identityChecks", `[{"kind":"nisn","source":"nisn_reference","checkedOn":"2027-01-04","result":"confirmed"}]`, false},
		}},
		{"people/guardians/" + id, []field{
			{"fullName", `"Wali Contoh"`, false}, {"nik", `"3201010101010002"`, true},
			{"phone", `"+628111111112"`, true}, {"email", `"wali@example.test"`, true},
		}},
		{"people/staff/" + id, []field{
			{"fullName", `"Guru Contoh"`, false}, {"gender", `"female"`, false}, {"nip", `"198001012005011001"`, true},
			{"nuptk", `"1234567890123456"`, true}, {"nik", `"3201010101010003"`, true},
			{"email", `"guru@example.test"`, true}, {"phone", `"+628111111113"`, true},
		}},
		{"people/guardian-links/" + id, []field{{"relationship", `"guardian"`, false}, {"isPrimary", `true`, false}}},
		{"roster/school-years/" + id, []field{{"startsOn", `"2026-07-13"`, false}, {"endsOn", `"2027-06-30"`, false}}},
		{"roster/semesters/" + id, []field{{"startsOn", `"2027-01-04"`, false}, {"endsOn", `"2027-06-30"`, false}}},
		{"roster/grade-levels/" + id, []field{{"name", `"Kelas 7"`, false}, {"position", `7`, false}}},
		{"roster/class-groups/" + id, []field{{"name", `"7B"`, false}, {"gradeLevelId", `"` + id + `"`, false}, {"capacity", `32`, true}}},
	} {
		for i, f := range tc.fields {
			t.Run(tc.path+"/"+f.key, func(t *testing.T) {
				check := func(body string, want int) {
					t.Helper()
					if w := probe(t, h, "operator", "PATCH", tc.path, body, unit, withIfMatch); w.Code != want {
						t.Errorf("%s: got %d, want %d: %s", body, w.Code, want, w.Body)
					}
				}
				other := tc.fields[(i+1)%len(tc.fields)]
				check(`{"`+other.key+`":`+other.value+`}`, 501)
				want := 422
				if f.nullable {
					want = 501
				}
				check(`{"`+f.key+`":null}`, want)
				check(`{"`+f.key+`":`+f.value+`}`, 501)
			})
		}
	}
}
