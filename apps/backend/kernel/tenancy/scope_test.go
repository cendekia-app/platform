package tenancy_test

import (
	"context"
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
	if got, _ := tenancy.From(tenancy.With(context.Background(), want)); got != want {
		t.Fatalf("got %+v, want %+v", got, want)
	}
	if _, ok := tenancy.SubjectFrom(tenancy.WithSubject(context.Background(), "")); ok {
		t.Fatal("an empty subject counts as signed in")
	}
}
