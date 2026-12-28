//go:build integration

package integration

import (
	"context"
	"encoding/json"
	"errors"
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
	"github.com/cendekia-app/platform/apps/backend/kernel/server"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/access"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	"github.com/cendekia-app/platform/apps/backend/modules/org"
)

// TestFeeAuthority proves that a unit collects nothing until two members of Cendekia's staff put its signed rule in force, and
// nothing again once it is stopped.
func TestFeeAuthority(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	d := pg.NewDatabase(t)
	mods := fx.Options(access.Module, audit.Module, org.Module)
	migrate(t, d.OwnerURL, mods)
	maker, checker, unit, sibling := value.NewID(), value.NewID(), value.NewID(), value.NewID()
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := d.Owner.Exec(ctx, sql, args...); err != nil {
			t.Fatal(err)
		}
	}
	exec("INSERT INTO access.console_member(account_id,created_by) VALUES($1,$1),($2,$1)", maker, checker)
	foundation, institution := value.NewID(), value.NewID()
	exec("INSERT INTO org.foundation(id,name) VALUES($1,'Yayasan Contoh')", foundation)
	exec("INSERT INTO org.institution(id,name,foundation_id) VALUES($1,'Lembaga Contoh',$2)", institution, foundation)
	exec("INSERT INTO org.unit(id,name,institution_id,level) VALUES($1,'SD Contoh',$3,'sd'),($2,'SMP Contoh',$3,'smp')", unit, sibling, institution)
	exec("INSERT INTO flag.feature_flags(key,unit_id,enabled) VALUES('org.fee_authority_approval',$1,true)", unit)

	cfg := testConfig(d.AppURL)
	cfg.ConsoleDatabaseURL = d.ConsoleURL
	clock := value.FixedClock{T: time.Date(2027, 6, 30, 3, 0, 0, 0, time.UTC)}
	var h http.Handler
	var rules org.FeeAuthorityReader
	auth := server.Middleware(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			next.ServeHTTP(w, r.WithContext(tenancy.WithConsoleIdentity(tenancy.WithSubject(r.Context(), r.Header.Get("X-Test-As")))))
		})
	})
	a := fx.New(fx.NopLogger, app.Kernel(ctx, cfg, slog.New(slog.DiscardHandler)), mods, app.OnFirstUse, app.Handler(&h), fx.Populate(&rules),
		fx.Supply(fx.Annotated{Group: "api_middleware", Target: auth}),
		fx.Replace(fx.Annotate(&clock, fx.As(new(value.Clock)))))
	if err := a.Start(ctx); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = a.Stop(context.Background()) })

	target := unit
	type rule struct {
		ID           string `json:"id"`
		Status       string `json:"status"`
		Revision     int32  `json:"revision"`
		ProposedByMe bool   `json:"proposedByMe"`
	}
	send := func(as value.ID, path, key, version, body string, status int, contains string) (out rule) {
		t.Helper()
		req := httptest.NewRequestWithContext(ctx, http.MethodPost, "/api/v1/org/console/units/"+target.String()+"/fee-authorities"+path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-Test-As", as.String())
		req.Header.Set("Idempotency-Key", key)
		if version != "" {
			req.Header.Set("If-Match", version)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		if w.Code != status || !strings.Contains(w.Body.String(), contains) {
			t.Fatalf("want %d %s, got %d %s", status, contains, w.Code, w.Body)
		}
		if status < 300 {
			if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil {
				t.Fatal(err)
			}
		}
		return out
	}
	pool, err := db.OpenPool(ctx, d.AppURL, "finance", 2)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	inForce := func(in value.ID, on string) (out org.FeeAuthority, err error) {
		t.Helper()
		c := tenancy.With(ctx, tenancy.Scope{Unit: in, Write: true})
		day, err := value.ParseDate(on)
		if err != nil {
			t.Fatal(err)
		}
		err = pgx.BeginFunc(c, pool, func(tx pgx.Tx) error {
			if err := db.ScopeTx(c, tx); err != nil {
				return err
			}
			var e error
			out, e = rules.FeeAuthority(c, tx, day)
			return e
		})
		return out, err
	}
	refused := func(name string, in value.ID, on string) {
		t.Helper()
		if _, err := inForce(in, on); !errors.Is(err, org.ErrNoFeeAuthority) {
			t.Errorf("%s: %v", name, err)
		}
	}

	decree := `{"ownership":"private","educationStream":"sekolah","allowedFeeKinds":["spp"],"acceptVoluntary":false,"reliefApproved":true,"custodyApproved":true,"openingApproved":false,
 "validFrom":"2026-07-01","validThrough":"2027-06-30","issuer":"Pengurus yayasan","decreeNumber":"012/SK/VI/2026","decreedOn":"2026-06-20","jurisdiction":"Dinas Pendidikan Contoh"}`
	refused("no rule yet", unit, "2027-01-04")
	send(maker, "", "public", "", strings.Replace(decree, "private", "public", 1), 422, "allowedFeeKinds")
	p := send(maker, "", "first", "", decree, 201, `"status":"proposed"`)
	if again := send(maker, "", "first", "", decree, 201, ""); again.ID != p.ID || !p.ProposedByMe || p.Revision != 1 {
		t.Fatalf("replay: %+v %+v", p, again)
	}
	send(checker, "", "second", "", decree, 409, "fee-authority-pending")
	refused("only proposed", unit, "2027-01-04")

	approve := `{"decision":"approve","note":"SK sudah dicocokkan."}`
	target = sibling
	off := send(maker, "", "sibling", "", decree, 201, "")
	send(checker, "/"+off.ID+"/decide", "d1", `"1"`, approve, 409, "fee-authority-approval-off")
	target = unit
	send(checker, "/"+off.ID+"/decide", "d0", `"1"`, approve, 404, "not-found")
	send(maker, "/"+p.ID+"/decide", "d2", `"1"`, approve, 403, "same-person-refused")
	send(checker, "/"+p.ID+"/decide", "d3", `"9"`, approve, 412, "version-conflict")
	send(checker, "/"+p.ID+"/decide", "d4", `"1"`, approve, 200, `"status":"approved"`)
	got, err := inForce(unit, "2027-01-04")
	if err != nil || got.Ownership != "private" || !got.ReliefApproved || got.OpeningApproved || len(got.AllowedFeeKinds) != 1 || got.AuthorityRecordID.String() != p.ID || got.Revision != 1 {
		t.Fatalf("in force: %+v, %v", got, err)
	}
	refused("after it ends", unit, "2027-07-01")
	refused("another unit", sibling, "2027-01-04")

	// A newer rule replaces the first; stopping it does not bring the first back.
	n := send(checker, "", "third", "", decree, 201, "")
	send(maker, "/"+n.ID+"/decide", "d5", `"1"`, approve, 200, `"status":"approved"`)
	if got, err := inForce(unit, "2027-01-04"); err != nil || got.Revision != 2 {
		t.Fatalf("newer rule: %+v, %v", got, err)
	}
	send(checker, "/"+n.ID+"/decide", "d6", `"2"`, `{"decision":"revoke","note":"SK dicabut yayasan."}`, 200, `"status":"revoked"`)
	refused("stopped", unit, "2027-01-04")

	// The school's own login can read its rule and never write one.
	c := tenancy.With(ctx, tenancy.Scope{Unit: unit, Write: true})
	err = pgx.BeginFunc(c, pool, func(tx pgx.Tx) error {
		if err := db.ScopeTx(c, tx); err != nil {
			return err
		}
		_, err := tx.Exec(c, "UPDATE org.fee_authority SET status='approved'")
		return err
	})
	if err == nil || !strings.Contains(err.Error(), "permission denied") {
		t.Errorf("school changed its own rule: %v", err)
	}
	clock.T = time.Date(2027, 7, 1, 3, 0, 0, 0, time.UTC)
	if replay := send(maker, "", "first", "", decree, 201, ""); replay.ID != p.ID {
		t.Fatal("proposal retry changed after its valid-through day")
	}
	send(maker, "", "expired", "", decree, 422, "validThrough")
	var trail int
	if err := d.Owner.QueryRow(ctx, "SELECT count(*) FROM audit.entry WHERE unit_id=$1 AND action LIKE 'org.fee_authority.%'", unit).Scan(&trail); err != nil || trail != 5 {
		t.Errorf("audit entries: %d, %v", trail, err)
	}
}
