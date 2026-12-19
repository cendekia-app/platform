package postgres

import (
	"context"
	"errors"
	"testing"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/access"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
)

type fakeRoles struct {
	staff      value.ID
	filter     access.Filter
	treasurers []value.ID
}

func (f fakeRoles) CurrentStaff(context.Context) (value.ID, error) { return f.staff, nil }
func (f fakeRoles) MembersWithRole(context.Context, string) ([]value.ID, error) {
	return f.treasurers, nil
}
func (f fakeRoles) Filter(context.Context, string, value.Date) (access.Filter, error) {
	return f.filter, nil
}

func TestAuthorizeRoles(t *testing.T) {
	staff, own, other := value.NewID(), value.NewID(), value.NewID()
	tests := []struct {
		name  string
		roles fakeRoles
		class value.ID
		role  string
		err   error
	}{
		{"homeroom own class", fakeRoles{staff: staff, filter: access.Filter{ClassGroups: []value.ID{own}}}, own, "homeroom_teacher", nil},
		{"homeroom other class is hidden", fakeRoles{staff: staff, filter: access.Filter{ClassGroups: []value.ID{own}}}, other, "", access.ErrNotFound},
		{"treasurer", fakeRoles{staff: staff, filter: access.Filter{All: true}, treasurers: []value.ID{staff}}, own, "treasurer", nil},
		{"teller", fakeRoles{staff: staff, filter: access.Filter{All: true}}, own, "teller", nil},
		{"no relation", fakeRoles{staff: staff}, own, "", domain.ErrForbidden},
	}
	for _, tt := range tests {
		got, err := ClassDirectory{Access: tt.roles}.Authorize(t.Context(), nil, value.Date{}, domain.Selection{Class: tt.class}, true)
		if !errors.Is(err, tt.err) || got.Role != tt.role {
			t.Errorf("%s: role %q err %v, want %q %v", tt.name, got.Role, err, tt.role, tt.err)
		}
	}
}

func TestPage(t *testing.T) {
	names := []string{"Citra", "Ayu", "Budi"}
	ms := make([]domain.Candidate, len(names))
	for i, n := range names {
		ms[i] = domain.Candidate{Account: value.NewID(), Name: n}
	}
	first, next, err := page(ms, domain.Selection{Limit: 2})
	if err != nil || len(first) != 2 || first[0].Name != "Ayu" || next != "2" {
		t.Fatalf("first page %v next %q err %v", first, next, err)
	}
	rest, next, err := page(ms, domain.Selection{Limit: 2, Cursor: next})
	if err != nil || len(rest) != 1 || rest[0].Name != "Citra" || next != "" {
		t.Fatalf("second page %v next %q err %v", rest, next, err)
	}
	if _, _, err := page(ms, domain.Selection{Cursor: "x"}); !errors.Is(err, domain.ErrCursor) {
		t.Fatalf("bad cursor: %v", err)
	}
}
