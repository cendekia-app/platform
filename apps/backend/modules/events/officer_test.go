package events

import (
	"context"
	"errors"
	"testing"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/access"
	a "github.com/cendekia-app/platform/apps/backend/modules/events/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/roster"
)

type noEmployee struct {
	access.Service
	err error
}

func (n noEmployee) CurrentStaff(context.Context) (value.ID, error) { return value.ID{}, n.err }

func TestNoEmployeeCannotReadProgramme(t *testing.T) {
	for _, cause := range []error{nil, access.ErrForbidden} {
		s := school{Desk: roster.Desk{Access: noEmployee{err: cause}}}
		for _, permission := range []string{a.ReadProgramme, a.MarkProgramme} {
			if _, err := s.officer(t.Context(), a.Caller{}, value.NewID().String(), permission); !errors.Is(err, a.ErrAccount) {
				t.Fatalf("read without staff record: %v", err)
			}
		}
	}
}
