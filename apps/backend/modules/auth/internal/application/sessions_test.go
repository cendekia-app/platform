package application_test

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/auth/internal/application"
)

type sessionStore struct {
	reads   atomic.Int64
	roleErr error
}

func (s *sessionStore) ByClerkUser(context.Context, string) (*application.Account, error) {
	s.reads.Add(1)
	return &application.Account{ID: value.NewID(), Status: "active", Kind: "staff"}, nil
}

func (s *sessionStore) RequiresMFA(context.Context, value.ID) (bool, error) { return false, s.roleErr }

// TestConcurrentSessionReads proves AC-023 on a cold instance. A role lookup
// failure on a write must not leave a warm permission decision behind.
func TestConcurrentSessionReads(t *testing.T) {
	t.Parallel()
	store := &sessionStore{}
	sessions := application.NewSessions(store, store, value.FixedClock{})
	var group sync.WaitGroup
	for range 100 {
		group.Go(func() {
			s, err := sessions.Lookup(t.Context(), "user_test", false)
			if err != nil || s.Account == nil {
				t.Error("session lookup failed")
			}
		})
	}
	group.Wait()
	if n := store.reads.Load(); n != 1 {
		t.Fatalf("%d account reads, want 1", n)
	}
	store.roleErr = errors.New("offline")
	for _, write := range []bool{true, false} {
		if _, err := sessions.Lookup(t.Context(), "user_test", write); !errors.Is(err, store.roleErr) {
			t.Fatal("role outage did not fail closed")
		}
	}
}
