//go:build integration

package integration

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"go.uber.org/fx"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules"
)

func TestStaffAccessBoundaries(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	d := pg.NewDatabase(t)
	migrate(t, d.OwnerURL, modules.All)
	f, u, other, ag := value.NewID(), value.NewID(), value.NewID(), value.NewID()
	seedOrgUnits(t, d.Owner, f, u, other)
	b := &pgx.Batch{}
	member := func(unit value.ID, role string) value.ID {
		id := value.NewID()
		kind := "staff"
		var staff any = value.NewID()
		if role == "foundation_board" {
			kind = "board"
			staff = nil
		} else {
			b.Queue("INSERT INTO people.staff(id,unit_id,foundation_id,full_name,name_key,gender) VALUES ($1,$2,$3,'Synthetic','synthetic','female')", staff, unit, f)
			b.Queue("INSERT INTO people.staff_assignment(id,unit_id,foundation_id,staff_id,position,starts_on) VALUES ($1,$2,$3,$4,'teacher','2026-07-01')", value.NewID(), unit, f, staff)
		}
		b.Queue("INSERT INTO auth.account(id,clerk_user_id,kind,staff_id,foundation_id) VALUES($1,$2,$3,$4,$5)", id, id.String(), kind, staff, f)
		b.Queue("INSERT INTO access.membership(unit_id,account_id,foundation_id,read_only) VALUES($1,$2,$3,$4)", unit, id, f, staff == nil)
		b.Queue("INSERT INTO access.membership_role(unit_id,account_id,role) VALUES($1,$2,$3)", unit, id, role)
		return id
	}
	op, principal, teacher := member(u, "operator"), member(u, "principal"), member(u, "homeroom_teacher")
	teller, board, outside := member(u, "teller"), member(u, "foundation_board"), member(other, "teller")
	b.Queue(`INSERT INTO entitlement.agreement(id,foundation_id,reference,plan_code,student_quota,starts_on,ends_on,created_by)
VALUES($1,$2,'test','test',1000,'2026-12-15','2027-06-30','test')`, ag, f)
	b.Queue(`INSERT INTO entitlement.activation(id,agreement_id,unit_id,module,starts_on,ends_on,created_by)
VALUES($1,$2,$3,'core','2026-12-15','2027-06-30','test')`, value.NewID(), ag, u)
	console := value.NewID()
	b.Queue("INSERT INTO access.console_member(account_id,created_by) VALUES($1,$1)", console)
	if err := d.Owner.SendBatch(ctx, b).Close(); err != nil {
		t.Fatal(err)
	}
	clock := &value.FixedClock{T: time.Date(2027, 1, 4, 3, 0, 0, 0, time.UTC)}
	cfg := testConfig(d.AppURL)
	cfg.ClerkSecretKey = "sk_test_synthetic"
	cfg.ConsoleDatabaseURL = d.ConsoleURL
	var h http.Handler
	a := fx.New(fx.NopLogger, app.Kernel(ctx, cfg, slog.New(slog.DiscardHandler)), modules.All, testAuth, app.OnFirstUse, app.Handler(&h), fx.Replace(fx.Annotate(clock, fx.As(new(value.Clock)))))
	if err := a.Start(ctx); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = a.Stop(context.Background()) })
	call := func(t *testing.T, id value.ID, method, path, body string, status int, want string) string {
		t.Helper()
		c := ctx
		if id == console {
			c = tenancy.WithConsoleIdentity(tenancy.WithSubject(c, id.String()))
		}
		req := httptest.NewRequestWithContext(c, method, "/api/v1/"+path, strings.NewReader(body))
		req.Header.Set(testSubject, id.String())
		req.Header.Set(tenancy.Header, u.String())
		if method == "POST" {
			req.Header.Set("Idempotency-Key", value.NewID().String())
			req.Header.Set("Content-Type", "application/json")
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != status || !strings.Contains(rec.Body.String(), want) {
			var p struct{ Type string }
			_ = json.Unmarshal(rec.Body.Bytes(), &p)
			t.Fatalf("%s %s: got %d %s, expected status %d and response marker", method, path, rec.Code, p.Type, status)
		}
		return rec.Body.String()
	}
	reads := func(t *testing.T, where string, args ...any) (n int) {
		t.Helper()
		if err := d.Owner.QueryRow(ctx, "SELECT count(*) FROM audit.read_entry WHERE "+where, args...).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	// Spec 0009 AC-022: Cendekia staff see a school's pupils only while its principal allows it.
	t.Run("support session", func(t *testing.T) {
		const students, grants = "people/students", "access/support-grants"
		granted := func() string {
			var g struct{ ID string }
			if err := json.Unmarshal([]byte(call(t, principal, "POST", grants, `{"access":"read","hours":4,"reason":"Memeriksa daftar murid"}`, 201, "active")), &g); err != nil {
				t.Fatal(err)
			}
			return g.ID
		}
		call(t, console, "GET", students, "", 403, "no-membership")
		grant := granted()
		call(t, console, "GET", students, "", 200, "items")
		if n := reads(t, `operation='listStudents' AND purpose='support' AND actor_kind='console' AND support_grant_id=$1`, grant); n != 1 {
			t.Fatalf("%d read entries name the grant, want 1", n)
		}
		call(t, console, "POST", students, `{"fullName":"Synthetic Student","birthDate":"2016-05-12","gender":"male","admission":{"kind":"new"}}`, 403, "")
		call(t, principal, "POST", grants+"/"+grant+"/revoke", "", 200, "revoked")
		call(t, console, "GET", students, "", 403, "no-membership")
		granted()
		call(t, console, "GET", students, "", 200, "items")
		clock.T = clock.T.Add(4 * time.Hour)
		call(t, console, "GET", students, "", 403, "no-membership")
	})
	t.Run("account protections", func(t *testing.T) {
		account := "auth/accounts/" + op.String()
		for _, action := range []string{"/deactivate", "/reactivate", "/reset-sign-in"} {
			call(t, op, "POST", account+action, "{}", 422, "self-account-action")
			call(t, op, "POST", "auth/accounts/"+outside.String()+action, "{}", 404, "not-found")
		}
		call(t, op, "GET", "auth/accounts/"+outside.String(), "", 404, "not-found")
		call(t, principal, "POST", account+"/deactivate", "{}", 422, "last-operator")
		call(t, principal, "POST", account+"/reset-sign-in", `{"newEmail":"invalid"}`, 422, "")
		call(t, op, "POST", "auth/accounts/"+principal.String()+"/reset-sign-in", `{"newEmail":"other@example.invalid"}`, 422, "role-not-grantable")
		// A move that is allowed gets as far as the sign-in provider, which this test does not have.
		call(t, op, "POST", "auth/accounts/"+teacher.String()+"/reset-sign-in", `{"newEmail":"other@example.invalid"}`, 503, "identity-provider-unavailable")
		call(t, principal, "POST", account+"/reset-sign-in", `{"newEmail":"other@example.invalid"}`, 503, "identity-provider-unavailable")
		// The same teacher leads another school of the foundation, where this operator grants nothing.
		if _, err := d.Owner.Exec(ctx, "INSERT INTO access.membership(unit_id,account_id,foundation_id) VALUES($1,$2,$3)", other, teacher, f); err != nil {
			t.Fatal(err)
		}
		if _, err := d.Owner.Exec(ctx, "INSERT INTO access.membership_role(unit_id,account_id,role) VALUES($1,$2,'principal')", other, teacher); err != nil {
			t.Fatal(err)
		}
		call(t, op, "POST", "auth/accounts/"+teacher.String()+"/reset-sign-in", `{"newEmail":"other@example.invalid"}`, 422, "role-not-grantable")
		if _, err := d.Owner.Exec(ctx, "DELETE FROM access.membership_role WHERE unit_id=$1 AND account_id=$2", other, teacher); err != nil {
			t.Fatal(err)
		}
		if _, err := d.Owner.Exec(ctx, "DELETE FROM access.membership WHERE unit_id=$1 AND account_id=$2", other, teacher); err != nil {
			t.Fatal(err)
		}
		invite := `{"email":"example@example.invalid","staffId":"` + value.NewID().String() + `","roles":["principal"]}`
		call(t, op, "POST", "auth/invitations", invite, 422, "role-not-grantable")
		call(t, teacher, "POST", "auth/invitations", invite, 403, "forbidden")
		call(t, teacher, "POST", "auth/invitations/"+value.NewID().String()+"/resend", "", 403, "forbidden")
		var active bool
		if err := d.Owner.QueryRow(ctx, "SELECT status='active' FROM auth.account WHERE id=$1", op).Scan(&active); err != nil || !active {
			t.Fatal("operator disabled", err)
		}
	})
	t.Run("sensitive reads and core writes", func(t *testing.T) {
		const body = `{"fullName":"Synthetic Student","birthDate":"2016-05-12","gender":"male","nis":"A-123","nik":"3201010101013456","identityChecks":[{"kind":"nik","source":"dukcapil_civil_record","checkedOn":"2027-01-04","result":"confirmed"}],"admission":{"kind":"new"}}`
		const students = "people/students"
		result := call(t, op, "POST", students, body, 201, "active")
		var student struct{ ID value.ID }
		if err := json.Unmarshal([]byte(result), &student); err != nil {
			t.Fatal(err)
		}
		path := students + "/" + student.ID.String()
		masked := call(t, teller, "GET", path, "", 200, `"nikMasked":"************3456"`)
		if strings.Contains(masked, "3201010101013456") {
			t.Fatal("unmasked detail")
		}
		call(t, teller, "GET", path+"/nik", "", 403, "forbidden")
		call(t, principal, "GET", path+"/nik", "", 200, "3201010101013456")
		for operation, actor := range map[string]value.ID{"getStudent": teller, "revealStudentNik": principal} {
			var n int
			if err := d.Owner.QueryRow(ctx, `SELECT count(*) FROM audit.read_entry WHERE unit_id=$1 AND operation=$2 AND actor_subject=$3 AND target_ids=ARRAY[$4::uuid] AND purpose='view'`, u, operation, actor.String(), student.ID).Scan(&n); err != nil || n != 1 {
				t.Fatal(operation, n, err)
			}
		}
		// Spec 0009 AC-008: a list without a NIK or birth date is not a sensitive read.
		if list := call(t, teller, "GET", students, "", 200, student.ID.String()); strings.Contains(list, "nik") || strings.Contains(list, "birthDate") {
			t.Fatal("the list shows sensitive fields")
		}
		if n := reads(t, `operation='listStudents' AND actor_kind<>'console'`); n != 0 {
			t.Fatalf("%d read entries for a plain list, want 0", n)
		}
		call(t, board, "GET", path, "", 200, "nikMasked")
		call(t, board, "POST", students, body, 403, "")
		pool, err := db.OpenPool(ctx, d.AppURL, "people", 1)
		if err != nil {
			t.Fatal(err)
		}
		defer pool.Close()
		readOnly := tenancy.With(ctx, tenancy.Scope{Unit: u, Foundation: f, Subject: board.String()})
		err = db.InTenantBatch(readOnly, pool, func(batch *pgx.Batch) {
			batch.Queue(`INSERT INTO people.student(id,unit_id,foundation_id,full_name,name_key,gender,birth_date,admission_kind,status_since) VALUES($1,$2,$3,'Synthetic','synthetic','male','2016-05-12','new','2027-01-04')`, value.NewID(), u, f)
		})
		if err == nil || !strings.Contains(err.Error(), "42501") {
			t.Fatalf("board insert: %v", err)
		}
		clock.T = time.Date(2027, 7, 1, 3, 0, 0, 0, time.UTC)
		call(t, op, "POST", students, body, 403, "module-read-only")
		call(t, op, "GET", students, "", 200, student.ID.String())
		call(t, op, "GET", path, "", 200, "nikMasked")
	})
}
