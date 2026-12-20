package app

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/cendekia-app/platform/apps/backend/kernel/config"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

type unitAccess map[value.ID]error

func (g unitAccess) Check(ctx context.Context, _ string, _ bool) error {
	scope, _ := tenancy.From(ctx)
	return g[scope.Unit]
}

func TestEntitlementScope(t *testing.T) {
	keys := EntitlementKeys([]Manifest{{Name: "people", Kind: Foundation}, {Name: "audit", Kind: Platform}, {Name: "finance", Kind: Daily}, {Name: "exam", Kind: Pack}})
	if len(keys) != 3 || keys["people"] != "core" || keys["finance"] != "finance" || keys["exam"] != "exam" {
		t.Fatal(keys)
	}
	u, v := value.NewID(), value.NewID()
	ids := []value.ID{u, v}
	ctx := tenancy.With(t.Context(), tenancy.Scope{Units: ids})
	scope, err := filterUnits(ctx, unitAccess{u: ErrModuleNotActive}, "finance")
	if err != nil || !slices.Equal(scope.Units, []value.ID{v}) || ids[0] != u {
		t.Fatalf("filtered scope: %v %v", scope, err)
	}
	if _, err := filterUnits(ctx, unitAccess{v: errors.New("offline")}, "finance"); err == nil {
		t.Fatal("lookup failure ignored")
	}
}

type emptyDirectory struct{}

func (emptyDirectory) Bindings(context.Context) (map[value.ID]value.ID, error) { return nil, nil }
func TestProductionRequiresGuard(t *testing.T) {
	_, err := NewHandler(HandlerIn{Config: config.Config{Env: config.Production, ClerkSecretKey: "test"}, Directory: emptyDirectory{}})
	if err == nil || !strings.Contains(err.Error(), "entitlement guard") {
		t.Fatalf("production without guard: %v", err)
	}
}
