//go:build integration

package integration

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/cendekia-app/platform/apps/backend/kernel/authz"
	"github.com/cendekia-app/platform/apps/backend/kernel/db"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/modules/access"
	"github.com/cendekia-app/platform/apps/backend/modules/document"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humago"
	"go.uber.org/fx"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	"github.com/cendekia-app/platform/apps/backend/modules/org"
)

type uploadPermissions struct {
	access.Service
	want string
}

func (p *uploadPermissions) Can(_ context.Context, perm string, _ access.Target) error {
	if p.want == perm {
		return nil
	}
	return access.ErrForbidden
}

func TestDocumentUploads(t *testing.T) {
	t.Parallel()
	d := pg.NewDatabase(t)
	migrate(t, d.OwnerURL, org.Module, audit.Module, document.Module)
	ctx := t.Context()
	unit, other := value.NewID(), value.NewID()
	seedOrgUnits(t, d.Owner, value.NewID(), unit, other)
	cfg := testConfig(d.AppURL)
	cfg.ConsoleDatabaseURL = d.ConsoleURL
	var routes app.RoutesIn
	var claims document.UploadClaimer
	var console db.ConsolePool
	permissions := &uploadPermissions{}
	objects := logoObjects{}
	instance := fx.New(app.Kernel(ctx, cfg, slog.New(slog.DiscardHandler)), org.Module, audit.Module, document.Module,
		fx.Provide(func() document.LogoObjects { return objects }, func() access.Service { return permissions }, func() authz.Authorizer {
			return authz.Func(func(_ context.Context, p string) error {
				if permissions.want != p {
					return authz.ErrForbidden
				}
				return nil
			})
		}), fx.Populate(&routes, &claims, &console))
	if err := instance.Start(ctx); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = instance.Stop(context.Background()) })
	pool, err := db.OpenPool(ctx, d.AppURL, document.Name, 1)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	mux := http.NewServeMux()
	api := humago.New(mux, huma.DefaultConfig("document", "1"))
	for _, r := range routes.All {
		if r.Module == document.Name {
			r.Contracts(app.Contracts{Unit: api, Global: api, Allow: func(huma.Context, string) bool { return true }})
		}
	}
	actor := value.NewID().String()
	for _, tc := range []struct {
		purpose, perm, kind, data string
		console                   bool
	}{
		{"unit_logo", "org.unit.update", "image/png", "\x89PNG\r\n\x1a\n", false},
		{"privacy.consent_form", "privacy.consent.record", "image/jpeg", "\xff\xd8\xff", false},
		{"importer.import", "importer.import.create", "text/csv", "a,b\n", false},
		{"finance.regional_check", "finance.regional_check.create", "image/jpeg", "\xff\xd8\xff", true},
		{"billing.activation_evidence", "billing.activation_record.create", "application/pdf", "%PDF-1.7", true},
	} {
		t.Run(tc.purpose, func(t *testing.T) {
			scope := func(ctx context.Context, id value.ID, subject string) context.Context {
				c := tenancy.WithSubject(ctx, subject)
				if tc.console {
					return tenancy.WithConsoleIdentity(c)
				}
				return tenancy.With(c, tenancy.Scope{Unit: id, Subject: subject, Write: true})
			}
			issue := func(id value.ID, want int) value.ID {
				t.Helper()
				path, extra := "/uploads", ""
				if tc.console {
					path = "/console/uploads"
					extra = fmt.Sprintf(`,"unitId":%q`, id.String())
				}
				body := fmt.Sprintf(`{"purpose":%q,"contentType":%q,"sizeBytes":%d%s}`, tc.purpose, tc.kind, len(tc.data), extra)
				req := httptest.NewRequestWithContext(scope(ctx, id, actor), "POST", path, strings.NewReader(body))
				req.Header.Set("Content-Type", "application/json")
				req.Header.Set("Idempotency-Key", "request1")
				w := httptest.NewRecorder()
				mux.ServeHTTP(w, req)
				if w.Code != want {
					t.Fatalf("issue %d %s", w.Code, w.Body)
				}
				var out struct {
					ID value.ID `json:"id"`
				}
				if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil {
					t.Fatal(err)
				}
				return out.ID
			}
			permissions.want = ""
			issue(unit, 403)
			permissions.want = tc.perm
			if tc.console {
				issue(value.NewID(), 403)
			}
			id := issue(unit, 201)
			objects["uploads/"+unit.String()+"/"+id.String()] = []byte(tc.data)
			claim := func(u value.ID, subject string) error {
				c := scope(ctx, u, subject)
				if tc.console {
					c = tenancy.WithConsole(c)
					return db.InConsoleTx(c, console.Pool, func(tx pgx.Tx) error { _, err := claims.ClaimUpload(c, tx, &u, id, tc.purpose); return err })
				}
				return pgx.BeginFunc(c, pool, func(tx pgx.Tx) error {
					if err := db.ScopeTx(c, tx); err != nil {
						return err
					}
					_, err := claims.ClaimUpload(c, tx, nil, id, tc.purpose)
					return err
				})
			}
			for _, err := range []error{claim(other, actor), claim(unit, value.NewID().String())} {
				if !errors.Is(err, document.ErrUploadNotFound) {
					t.Fatalf("foreign claim: %v", err)
				}
			}
			if err := claim(unit, actor); err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(objects["units/"+unit.String()+"/"+tc.purpose+"/"+id.String()], []byte(tc.data)) {
				t.Fatal("missing verified bytes")
			}
			if err := claim(unit, actor); !errors.Is(err, document.ErrUploadNotFound) {
				t.Fatalf("repeat: %v", err)
			}
		})
	}
}

type uploadDeletes map[string]int

func (d uploadDeletes) Delete(_ context.Context, key string) error {
	d[key]++
	if d[key] == 1 {
		return errors.New("temporary failure")
	}
	return nil
}
func TestDocumentPurge(t *testing.T) {
	t.Parallel()
	d := pg.NewDatabase(t)
	migrate(t, d.OwnerURL, document.Module)
	ctx := t.Context()
	pool, err := db.OpenPool(ctx, d.ReconcileURL, document.Name, 1)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	seed := func(purpose string, hours int, claimed bool) string {
		t.Helper()
		id, u := value.NewID(), value.NewID()
		key := "uploads/" + u.String() + "/" + id.String()
		_, err := d.Owner.Exec(ctx, `INSERT INTO document.upload(id,unit_id,purpose,declared_type,declared_size,object_key,created_by,expires_at,status,claimed_at)
 VALUES($1,$2,$3,'image/png',8,$4,$5,now()-$6::int*interval '1 hour',case when $7 then 'claimed' else 'pending' end,case when $7 then now() end)`, id, u, purpose, key, value.NewID(), hours, claimed)
		if err != nil {
			t.Fatal(err)
		}
		return key
	}
	a, b := seed("unit_logo", 25, false), seed("finance.regional_check", 26, false)
	seed("unit_logo", 23, false)
	seed("unit_logo", 25, true)
	calls := uploadDeletes{}
	if err := document.PurgeUploads(ctx, pool, calls); err == nil {
		t.Fatal("lost delete failure")
	}
	for range 2 {
		if err := document.PurgeUploads(ctx, pool, calls); err != nil {
			t.Fatal(err)
		}
	}
	if len(calls) != 2 || calls[a] != 2 || calls[b] != 2 {
		t.Fatalf("unexpected deletes %v", calls)
	}
	var expired int
	if err := d.Owner.QueryRow(ctx, "select count(*) from document.upload where status='expired'").Scan(&expired); err != nil || expired != 2 {
		t.Fatalf("expired %d: %v", expired, err)
	}
}
