package application_test

import (
	"context"
	"errors"
	"testing"

	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/access"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
)

type boardReader struct {
	access.Service
	unit value.ID
}

func (b boardReader) Filter(ctx context.Context, permission string, _ value.Date) (access.Filter, error) {
	scope, _ := tenancy.From(ctx)
	return access.Filter{All: scope.Unit == b.unit && permission == "finance.custody.read"}, nil
}
func (b boardReader) CurrentStaff(context.Context) (value.ID, error) {
	return value.ID{}, access.ErrForbidden
}

func TestBoardCustodyReadOnly(t *testing.T) {
	id, unit := value.NewID(), value.NewID()
	ctx := tenancy.With(tenancy.WithSubject(t.Context(), id.String()), tenancy.Scope{Unit: unit, Subject: id.String()})
	r := boardReader{unit: unit}
	if actor, err := application.CashCaller(ctx, r, false); err != nil || !actor.Board || actor.Staff != (value.ID{}) {
		t.Fatalf("board: %+v %v", actor, err)
	}
	if _, err := application.CashCaller(ctx, r, true); !errors.Is(err, domain.ErrForbidden) {
		t.Fatal(err)
	}
	r.unit = value.NewID()
	if _, err := application.CashCaller(ctx, r, false); !errors.Is(err, domain.ErrForbidden) {
		t.Fatal(err)
	}
}
