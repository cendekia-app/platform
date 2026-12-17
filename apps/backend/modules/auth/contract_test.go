package auth_test

import (
	"testing"

	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/modules/auth"
)

func TestSubject(t *testing.T) {
	t.Parallel()
	const account = "0193f1c2-7d1e-7a42-9b1e-6f2d3c4b5a71"
	if _, ok := auth.Subject(t.Context()); ok {
		t.Fatal("no subject reported as an account")
	}
	if _, ok := auth.Subject(tenancy.WithSubject(t.Context(), "user_2abc")); ok {
		t.Fatal("a Clerk user ID reported as an account")
	}
	id, ok := auth.Subject(tenancy.WithSubject(t.Context(), account))
	if !ok || id.String() != account {
		t.Fatalf("got %v %v, want %s", id, ok, account)
	}
}
