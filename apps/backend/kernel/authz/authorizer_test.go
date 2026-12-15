package authz_test

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/cendekia-app/platform/apps/backend/kernel/authz"
)

func TestFuncAuthorizes(t *testing.T) {
	t.Parallel()
	errDown := errors.New("membership store down")
	var a authz.Authorizer = authz.Func(func(_ context.Context, p string) error {
		switch p {
		case "access.role.read":
			return nil
		case "access.membership.create":
			return fmt.Errorf("check %s: %w", p, authz.ErrForbidden)
		default:
			return errDown
		}
	})
	for _, tc := range []struct {
		permission string
		allowed    bool
		forbidden  bool
	}{
		{"access.role.read", true, false},
		{"access.membership.create", false, true},
		{"access.support_grant.create", false, false},
	} {
		err := a.Authorize(t.Context(), tc.permission)
		if got := err == nil; got != tc.allowed {
			t.Errorf("%s: allowed = %v, want %v", tc.permission, got, tc.allowed)
		}
		if got := errors.Is(err, authz.ErrForbidden); got != tc.forbidden {
			t.Errorf("%s: forbidden = %v, want %v", tc.permission, got, tc.forbidden)
		}
	}
}
