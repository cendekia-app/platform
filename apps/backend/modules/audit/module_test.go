package audit

import (
	"context"
	"errors"
	"testing"

	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

func TestActorKinds(t *testing.T) {
	user := tenancy.WithActor(t.Context(), tenancy.Actor{Kind: tenancy.ActorUser, Subject: "u1", Role: "treasurer"})
	system := tenancy.WithActor(t.Context(), tenancy.Actor{Kind: tenancy.ActorSystem, Subject: "seed"})
	tests := []struct {
		name string
		ctx  context.Context
		kind string
		role string
	}{
		{"staff", user, "staff", "treasurer"},
		{"console", tenancy.WithConsole(user), "console", "treasurer"},
		{"system", tenancy.WithConsole(system), "system", ""},
		{"console flag in a tenant scope stays staff", tenancy.WithConsole(tenancy.With(user, tenancy.Scope{Unit: value.NewID(), Write: true})), "staff", "treasurer"},
		{"subject only", tenancy.WithSubject(t.Context(), "u2"), "staff", ""},
	}
	for _, tt := range tests {
		got, err := actor(tt.ctx)
		if err != nil || got.Kind != tt.kind || got.Role != tt.role {
			t.Errorf("%s: %+v, %v; want kind %s role %q", tt.name, got, err, tt.kind, tt.role)
		}
	}
	if _, err := actor(t.Context()); !errors.Is(err, ErrNoActor) {
		t.Fatalf("no actor: %v", err)
	}
}
