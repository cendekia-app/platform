package access

import (
	"testing"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/access/internal/application"
)

type binding struct {
	RelationSource
	mark int
}

func TestSingleBinding(t *testing.T) {
	svc := service{relations: application.NewRelations(nil, nil, nil, time.Minute, value.SystemClock{})}
	first := &binding{}
	svc.Bind(first)
	svc.Bind(&binding{mark: 1})
	if svc.source != first {
		t.Fatal("second binding replaced authorization sources")
	}
}

func TestEmptyFilter(t *testing.T) {
	if !(Filter{}).IsEmpty() || (Filter{All: true}).IsEmpty() || (Filter{ClassGroups: []value.ID{value.NewID()}}).IsEmpty() || (Filter{HolderStaff: new(value.NewID())}).IsEmpty() {
		t.Fatal("incorrect record visibility")
	}
}
