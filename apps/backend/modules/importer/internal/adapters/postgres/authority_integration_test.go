//go:build integration

package postgres_test

import (
	"context"
	"log/slog"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/fx"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/config"
	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/access"
	"github.com/cendekia-app/platform/apps/backend/modules/auth"
	"github.com/cendekia-app/platform/apps/backend/modules/entitlement"
	"github.com/cendekia-app/platform/apps/backend/modules/importer"
	"github.com/cendekia-app/platform/apps/backend/modules/importer/internal/adapters/postgres"
	a "github.com/cendekia-app/platform/apps/backend/modules/importer/internal/application"
)

func fixture(t *testing.T) (context.Context, postgres.Store, string) {
	t.Helper()
	d := pg.NewDatabase(t)
	cfg := config.Config{Env: config.Local, DatabaseURL: d.OwnerURL, DBMaxConns: 1}
	if err := fx.New(app.Kernel(t.Context(), cfg, slog.New(slog.DiscardHandler)), importer.Module, app.Migrate).Err(); err != nil {
		t.Fatal(err)
	}
	scope := tenancy.Scope{Unit: value.NewID(), Subject: value.NewID().String(), Write: true}
	ctx := tenancy.With(tenancy.WithSubject(t.Context(), scope.Subject), scope)
	pool, err := pgxpool.New(ctx, d.AppURL)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	f := &files{scope: scope}
	return ctx, postgres.Store{Authority: allowed(), Pool: pool, Claims: f, Objects: f, People: writer{}, Roster: groups{}, Clock: value.FixedClock{T: time.Now().UTC()}, DigestKey: make([]byte, 32)}, d.WorkerURL
}

func queued(t *testing.T, ctx context.Context, s postgres.Store, commit bool) a.Import {
	t.Helper()
	now := s.Clock.Now()
	date, _ := value.ParseDate("2020-01-01")
	i, e := s.Create(ctx, a.Submission{ID: value.NewID(), JobID: value.NewID(), Created: now, Expires: now.Add(time.Hour), Key: value.NewID().String(), Hash: "hash", UploadID: value.NewID(), Name: "x.csv", Kind: "students", Source: "client_submission", Provenance: a.Provenance{Origin: "emis", Namespace: "nsm", Identifier: "001234567890", Extracted: date, Revision: "1"}})
	if e != nil {
		t.Fatal(e)
	}
	if commit {
		e = db.InTenantBatch(ctx, s.Pool, func(b *pgx.Batch) {
			b.Queue("UPDATE importer.import SET status='committing' WHERE id=$1", i.ID)
			b.Queue("UPDATE importer.job SET kind='import_commit' WHERE id=$1", i.JobID)
		})
		if e != nil {
			t.Fatal(e)
		}
	}
	return i
}

type accountState struct {
	auth.Service
	disabled bool
}

func (a *accountState) Account(_ context.Context, id value.ID) (auth.AccountInfo, error) {
	status := auth.StatusActive
	if a.disabled {
		status = auth.StatusDeactivated
	}
	return auth.AccountInfo{ID: id, Status: status}, nil
}

type roleState struct {
	access.Service
	removed    bool
	permission string
}

func (r *roleState) Can(_ context.Context, permission string, _ access.Target) error {
	r.permission = permission
	if r.removed {
		return access.ErrForbidden
	}
	return nil
}

type coreState struct {
	entitlement.Service
	lapsed bool
}

func (c *coreState) Check(_ context.Context, m string, write bool) error {
	if m != "core" || !write || c.lapsed {
		return entitlement.ErrModuleReadOnly
	}
	return nil
}
func allowed() postgres.Authority {
	return postgres.Authority{Accounts: &accountState{}, Access: &roleState{}, Core: &coreState{}}
}

func TestDeferredAuthority(t *testing.T) {
	ctx, s, _ := fixture(t)
	for _, commit := range []bool{false, true} {
		for _, denial := range []string{"unwired", "disabled", "revoked", "lapsed"} {
			account, role, core := &accountState{}, &roleState{}, &coreState{}
			s.Authority = postgres.Authority{Accounts: account, Access: role, Core: core}
			i := queued(t, ctx, s, commit)
			want := "forbidden"
			switch denial {
			case "unwired":
				s.Authority = postgres.Authority{}
			case "disabled":
				account.disabled = true
			case "revoked":
				role.removed = true
			case "lapsed":
				core.lapsed = true
				want = "module-read-only"
			}
			if e := s.Validate(ctx, i.JobID); e != nil {
				t.Fatal(e)
			}
			j, e := s.Job(ctx, i.JobID)
			if e != nil || j.Code != want || j.Status != "failed" {
				t.Fatal("job ran without authority", j.Status, j.Code, e)
			}
			status, perm := "failed", "importer.import.create"
			if commit {
				status, perm = "ready", "importer.import.commit"
			}
			got, e := s.Get(ctx, i.ID)
			if e != nil || got.Status != status || denial == "revoked" && role.permission != perm {
				t.Fatal("wrong transition", got.Status, e)
			}
		}
	}
}
