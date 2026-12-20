package tenancy_test

import (
	"context"
	"reflect"
	"testing"

	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

func TestScopeInContext(t *testing.T) {
	t.Parallel()
	if _, ok := tenancy.From(context.Background()); ok {
		t.Fatal("empty context has a scope")
	}
	want := tenancy.Scope{Subject: "u1", Unit: value.NewID(), Write: true}
	if got, _ := tenancy.From(tenancy.With(context.Background(), want)); !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v, want %+v", got, want)
	}
	if _, ok := tenancy.SubjectFrom(tenancy.WithSubject(context.Background(), "")); ok {
		t.Fatal("an empty subject counts as signed in")
	}
	if tenancy.IsConsole(context.Background()) {
		t.Fatal("empty context has console scope")
	}
	if !tenancy.IsConsole(tenancy.WithConsole(context.Background())) {
		t.Fatal("WithConsole did not set console scope")
	}
	if _, ok := tenancy.ActorFrom(context.Background()); ok {
		t.Fatal("empty context has an actor")
	}
	if _, ok := tenancy.ActorFrom(tenancy.WithActor(context.Background(), tenancy.Actor{Kind: tenancy.ActorSystem})); ok {
		t.Fatal("actor without subject counts as valid")
	}
	wantActor := tenancy.Actor{Kind: tenancy.ActorSystem, Subject: "seeder"}
	if got, ok := tenancy.ActorFrom(tenancy.WithActor(context.Background(), wantActor)); !ok || got != wantActor {
		t.Fatalf("got actor (%+v, %t), want (%+v, true)", got, ok, wantActor)
	}
}

func TestConsoleAndTenantAreExclusive(t *testing.T) {
	t.Parallel()
	scope := tenancy.Scope{Unit: value.NewID(), Write: true}
	console := tenancy.WithConsole(tenancy.With(t.Context(), scope))
	if _, ok := tenancy.From(console); ok {
		t.Error("console inherited tenant scope")
	}
	if tenancy.IsConsole(tenancy.With(console, scope)) {
		t.Error("tenant inherited console scope")
	}
}
