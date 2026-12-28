package security

import (
	"context"
	"errors"
	"testing"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/access"
	"github.com/cendekia-app/platform/apps/backend/modules/roster"
	a "github.com/cendekia-app/platform/apps/backend/modules/security/internal/application"
)

type noEmployee struct {
	access.Service
	err error
}

func (n noEmployee) CurrentStaff(context.Context) (value.ID, error) { return value.ID{}, n.err }

func TestNoEmployeeCannotReadGateBook(t *testing.T) {
	for _, cause := range []error{nil, access.ErrForbidden} {
		s := school{Desk: roster.Desk{Access: noEmployee{err: cause}}}
		for _, permission := range []string{a.ReadGateBook, a.ConfirmEarlyLeave} {
			if _, err := s.officer(t.Context(), a.Caller{}, value.NewID().String(), permission); !errors.Is(err, a.ErrAccount) {
				t.Fatalf("read without staff record: %v", err)
			}
		}
	}
}
