package application_test

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"

	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/access/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/access/internal/domain"
)

// fakeMemberships holds each subject's access, the same in every unit, and
// counts the reads.
type fakeMemberships struct {
	ids    []value.ID
	access map[string]application.Access
	reads  atomic.Int32
}

func (f *fakeMemberships) Membership(_ context.Context, subject string, _ value.ID) (application.Access, error) {
	f.reads.Add(1)
	if subject == "broken" {
		return application.Access{}, errors.New("db down")
	}
	return f.access[subject], nil
}

func (f *fakeMemberships) Roles(_ context.Context, subject string) ([]domain.Role, error) {
	f.reads.Add(1)
	if subject == "broken" {
		return nil, errors.New("db down")
	}
	return f.access[subject].Roles, nil
}

func member(readOnly bool, roles ...domain.Role) application.Access {
	return application.Access{Member: true, ReadOnly: readOnly, Roles: roles}
}

func TestResolve(t *testing.T) {
	t.Parallel()
	repo := &fakeMemberships{access: map[string]application.Access{
		"teacher":     member(false, domain.HomeroomTeacher),
		"board":       member(true, domain.FoundationBoard),
		"board-write": member(false, domain.FoundationBoard),
		"principal":   member(false, domain.FoundationBoard, domain.Principal),
		"restricted":  member(true, domain.Principal),
	}}
	unit := value.NewID()
	for _, tc := range []struct {
		name      string
		subject   string
		localDev  bool
		wantWrite bool
		wantErr   error
	}{
		{"member writes", "teacher", false, true, nil},
		{"board role never writes", "board-write", false, false, nil},
		{"principal with board role writes", "principal", false, true, nil},
		{"explicit read only wins", "restricted", false, false, nil},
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

func (f *fakeMemberships) FoundationAccess(_ context.Context, subject string) (map[value.ID]application.Access, error) {
	out := make(map[value.ID]application.Access, len(f.ids))
	for _, id := range f.ids {
		out[id] = f.access[subject]
	}
	return out, nil
}

type directory map[value.ID]value.ID

func (d directory) Bindings(context.Context) (map[value.ID]value.ID, error) { return d, nil }
func TestResolveFoundation(t *testing.T) {
	t.Parallel()
	a, b, f := value.NewID(), value.NewID(), value.NewID()
	m := application.NewMemberships(&fakeMemberships{ids: []value.ID{a, b}}, false)
	m.Directory = directory{a: f, b: value.NewID(), value.NewID(): f}
	s, err := m.ResolveFoundation(t.Context(), "principal", f)
	if err != nil || s.Write || s.Unit != (value.ID{}) || s.Foundation != f || len(s.Units) != 1 || s.Units[0] != a {
		t.Fatalf("scope %+v, %v", s, err)
	}
	if _, err = m.ResolveFoundation(t.Context(), "principal", value.NewID()); !errors.Is(err, tenancy.ErrForbidden) {
		t.Fatal(err)
	}
}
