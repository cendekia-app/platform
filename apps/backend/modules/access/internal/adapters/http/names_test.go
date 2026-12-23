package http

import (
	"context"
	"errors"
	"testing"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/access/internal/application"
)

type roll struct {
	application.Administration
	members []Membership
}

func (r roll) List(context.Context, string, string, value.ID) ([]Membership, error) {
	return append([]Membership(nil), r.members...), nil
}

func TestMembershipsCarryNames(t *testing.T) {
	known, unseen := value.NewID(), value.NewID()
	store := roll{members: []Membership{
		{AccountID: value.NewID(), StaffID: &known}, {AccountID: value.NewID(), StaffID: &unseen}, {AccountID: value.NewID()},
	}}
	var asked []value.ID
	h := handler{store: store, names: func(_ context.Context, staff []value.ID) (map[value.ID]string, error) {
		asked = staff
		return map[value.ID]string{known: "Siti Contoh"}, nil
	}}
	in := &listMembershipsInput{}
	in.Limit = 2
	page, err := h.listMemberships(t.Context(), in)
	if err != nil || len(page.Body.Items) != 2 || len(asked) != 2 {
		t.Fatalf("page = %+v, asked %d, %v", page, len(asked), err)
	}
	if n := page.Body.Items[0].DisplayName; n == nil || *n != "Siti Contoh" {
		t.Error("a member the unit may see has no name")
	}
	if page.Body.Items[1].DisplayName != nil {
		t.Error("a member without a visible staff record got a name")
	}
	one, err := h.getMembership(t.Context(), &AccountPath{AccountID: value.NewID()})
	if err != nil || one.Body.DisplayName == nil {
		t.Error("one membership has no name", err)
	}

	h.names = func(context.Context, []value.ID) (map[value.ID]string, error) { return nil, errors.New("offline") }
	if _, err := h.listMemberships(t.Context(), in); err == nil {
		t.Error("a failed lookup passed as members without names")
	}
	h.names = nil
	if _, err := h.listMemberships(t.Context(), in); err != nil {
		t.Error("the list needs names", err)
	}
}
