package application

import (
	"context"
	"testing"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/access/internal/domain"
)

func TestHolderTriesAllRelations(t *testing.T) {
	staff, group := value.NewID(), value.NewID()
	r := NewRelations(nil, nil, noGroups{}, 0, value.SystemClock{})
	ok, err := r.matches(t.Context(), value.NewID(), staff, holding{relations: []domain.Relation{domain.RelationClass, domain.RelationCustody}}, Target{ClassGroupID: &group, HolderStaff: &staff})
	if err != nil || !ok {
		t.Error("custody relation ignored", err)
	}
}

type noGroups struct{ RosterRelations }

func (noGroups) ClassGroupsLedBy(context.Context, value.ID, value.Date) ([]value.ID, error) {
	return nil, nil
}
