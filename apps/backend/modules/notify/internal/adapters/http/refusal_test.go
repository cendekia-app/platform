package http

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	a "github.com/cendekia-app/platform/apps/backend/modules/notify/internal/application"

	"github.com/cendekia-app/platform/apps/backend/modules/access"
)

// noInbox is the inbox of somebody without a staff record in the unit, such as a member of the foundation board.
type noInbox struct{ a.Inbox }

func (noInbox) Count(context.Context) (a.UnreadCount, error) {
	return a.UnreadCount{}, fmt.Errorf("read the caller: %w", access.ErrForbidden)
}

func TestInboxRefusalIsNotAnOutage(t *testing.T) {
	_, err := noInbox{}.Count(t.Context())
	got, ok := errors.AsType[*app.ProblemDetails](problem(err))
	if !ok || got.Status != 403 || got.Type != "https://cendekia.app/problems/forbidden" {
		t.Fatalf("got %+v, want 403 forbidden", got)
	}
}
