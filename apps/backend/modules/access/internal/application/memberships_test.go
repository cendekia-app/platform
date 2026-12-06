package application_test

import (
	"context"
	"errors"
	"testing"

	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/access/internal/application"
)

type fakeMemberships map[string]bool // subject → read-only

func (f fakeMemberships) Membership(_ context.Context, subject string, _ value.ID) (bool, bool, error) {
	if subject == "broken" {
		return false, false, errors.New("db down")
	}
	readOnly, ok := f[subject]
	return ok, readOnly, nil
}

func TestResolve(t *testing.T) {
	t.Parallel()
	repo := fakeMemberships{"teacher": false, "board": true}
	unit := value.NewID()
	for _, tc := range []struct {
		name      string
		subject   string
		localDev  bool
		wantWrite bool
		wantErr   error
	}{
		{"member writes", "teacher", false, true, nil},
		{"read-only member reads", "board", false, false, nil},
		{"stranger is refused", "stranger", false, false, tenancy.ErrForbidden},
		{"local subject outside local dev is a stranger", tenancy.LocalSubject, false, false, tenancy.ErrForbidden},
		{"local subject in local dev writes", tenancy.LocalSubject, true, true, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			s, err := application.NewMemberships(repo, tc.localDev).Resolve(t.Context(), tc.subject, unit)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("err = %v, want %v", err, tc.wantErr)
			}
			if err == nil && (s.Write != tc.wantWrite || s.Unit != unit || s.Subject != tc.subject) {
				t.Fatalf("scope = %+v", s)
			}
		})
	}
	if _, err := application.NewMemberships(repo, false).Resolve(t.Context(), "broken", unit); err == nil || errors.Is(err, tenancy.ErrForbidden) {
		t.Fatalf("a database error must not read as forbidden: %v", err)
	}
}
