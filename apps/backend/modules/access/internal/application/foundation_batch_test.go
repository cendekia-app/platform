package application_test

import (
	"context"
	"testing"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/access/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/access/internal/domain"
)

type foundationRepo struct {
	*fakeMemberships
	batches int
	roles   map[value.ID]application.Access
}

func (r *foundationRepo) FoundationAccess(context.Context, string) (map[value.ID]application.Access, error) {
	r.batches++
	return r.roles, nil
}

func TestFoundationBatchesRoles(t *testing.T) {
	t.Parallel()
	const subject = "board"
	board := member(false, domain.FoundationBoard)
	repo := &foundationRepo{fakeMemberships: &fakeMemberships{access: map[string]application.Access{subject: board}}, roles: map[value.ID]application.Access{}}
	dir := directory{}
	f := value.NewID()
	for range 20 {
		id := value.NewID()
		repo.ids = append(repo.ids, id)
		repo.roles[id] = board
		dir[id] = f
	}
	m := application.NewMemberships(repo, false)
	m.Directory = dir
	az := application.NewAuthorizer(repo, m, time.Minute, testClock, false)
	ctx := tenancy.WithSubject(t.Context(), subject)
	scope, err := m.ResolveFoundation(ctx, subject, f)
	if err != nil || len(scope.Units) != 20 {
		t.Fatalf("foundation scope: %v", err)
	}
	if err := az.Authorize(tenancy.With(ctx, scope), "org.foundation_unit.read"); err != nil {
		t.Fatal(err)
	}
	if repo.batches != 1 || repo.reads.Load() != 0 {
		t.Fatalf("batch reads=%d individual reads=%d", repo.batches, repo.reads.Load())
	}
	repo.roles[scope.Units[0]] = application.Access{Member: true}
	scope, err = m.ResolveFoundation(ctx, subject, f)
	if err != nil {
		t.Fatal(err)
	}
	if err := az.Authorize(tenancy.With(ctx, scope), "org.foundation_unit.read"); err == nil {
		t.Fatal("accepted a membership after role revocation")
	}
}
