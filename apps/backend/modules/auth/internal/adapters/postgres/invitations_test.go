//go:build integration

package postgres_test

import (
	"context"
	"errors"
	"log/slog"
	"os"

	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"go.uber.org/fx"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/config"
	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	"github.com/cendekia-app/platform/apps/backend/modules/auth"
	"github.com/cendekia-app/platform/apps/backend/modules/auth/internal/adapters/postgres"
	"github.com/cendekia-app/platform/apps/backend/modules/auth/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/auth/internal/domain"
	"github.com/cendekia-app/platform/apps/backend/tests/testpg"
)

var pg *testpg.Server

func TestMain(m *testing.M) { os.Exit(testpg.Main(m, &pg)) }

type effects struct {
	grants     atomic.Int32
	mail       atomic.Int32
	foundation value.ID
	fail       bool
}

func (f *effects) Enqueue(context.Context, pgx.Tx, domain.Invitation, string) error {
	f.mail.Add(1)
	return nil
}
func (f *effects) GrantFromInvitation(context.Context, pgx.Tx, value.ID, value.ID, value.ID, []string) error {
	if f.fail {
		return errors.New("grant failed")
	}
	f.grants.Add(1)
	return nil
}
func (f *effects) Foundation(context.Context, value.ID) (value.ID, error) { return f.foundation, nil }
func (*effects) HasAccount(context.Context, value.ID) (bool, error)       { return false, nil }

// TestAcceptRace proves AC-009 with independent connections, a lost response
// and a failed grant before the successful attempts.
func TestAcceptRace(t *testing.T) {
	t.Parallel()
	d := pg.NewDatabase(t)
	ctx := t.Context()
	if err := fx.New(app.Kernel(ctx, config.Config{DatabaseURL: d.OwnerURL}, slog.New(slog.DiscardHandler)), auth.Module, audit.Module, app.Migrate).Err(); err != nil {
		t.Fatal(err)
	}
	pool, err := db.OpenPool(ctx, d.AppURL, auth.Name, 4)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	now := time.Unix(123456789, 0)
	f := &effects{foundation: value.NewID(), fail: true}
	store := postgres.Invitations{Pool: pool, Audit: audit.NewService(pool), Effects: f, Clock: value.FixedClock{T: now}}
	i, _ := domain.NewInvitation(now, value.NewID(), value.NewID(), value.NewID(), "staff@example.test", []string{"treasurer"})
	scope := tenancy.With(tenancy.WithSubject(ctx, i.InvitedBy.String()), tenancy.Scope{Unit: i.UnitID, Subject: i.InvitedBy.String(), Write: true})
	for _, want := range []bool{false, true} {
		_, replay, err := store.Create(scope, "create", i, func() (application.ClerkInvitation, error) {
			return application.ClerkInvitation{URL: "https://example.test/ticket"}, nil
		})
		if err != nil || replay != want {
			t.Fatalf("create: replay=%v err=%v", replay, err)
		}
	}
	for _, change := range []func(*domain.Invitation){
		func(v *domain.Invitation) { v.StaffID = value.NewID() },
		func(v *domain.Invitation) { v.Email = "other@example.test" },
		func(v *domain.Invitation) { v.Roles = []string{"principal"} },
	} {
		changed := i
		changed.ID = value.NewID()
		change(&changed)
		_, replay, err := store.Create(scope, "create", changed, func() (application.ClerkInvitation, error) {
			t.Fatal("issued a second invitation")
			return application.ClerkInvitation{}, nil
		})
		if replay || !errors.Is(err, domain.ErrKeyReused) {
			t.Errorf("changed request replay=%v, error=%v", replay, err)
		}
	}
	if f.mail.Load() != 1 {
		t.Fatal("duplicate delivery")
	}
	if _, _, _, err := store.Accept(ctx, "retry", i.TokenHash, "user_one", i.Email); err == nil {
		t.Fatal("grant failure committed")
	}
	f.fail = false
	var group sync.WaitGroup
	var results [2]value.ID
	for index, key := range []string{"first", "second"} {
		group.Go(func() {
			a, unit, _, err := store.Accept(ctx, key, i.TokenHash, "user_one", i.Email)
			if err != nil || unit != i.UnitID {
				t.Errorf("accept: %v", err)
			}
			results[index] = a.ID
		})
	}
	group.Wait()
	if results[0] != results[1] || f.grants.Load() != 1 {
		t.Fatal("double acceptance")
	}
	if _, _, _, err := store.Accept(ctx, "third", i.TokenHash, "user_two", i.Email); !errors.Is(err, domain.ErrInvitationUsed) {
		t.Fatalf("other identity: %v", err)
	}
	var accounts, events int
	if err := d.Owner.QueryRow(ctx, "SELECT (SELECT count(*) FROM auth.account),(SELECT count(*) FROM auth.outbox)").Scan(&accounts, &events); err != nil || accounts != 1 || events != 2 {
		t.Fatalf("accounts=%d events=%d err=%v", accounts, events, err)
	}
}
