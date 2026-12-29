package http_test

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	financehttp "github.com/cendekia-app/platform/apps/backend/modules/finance/internal/adapters/http"
	a "github.com/cendekia-app/platform/apps/backend/modules/finance/internal/application"
)

type callbackProvider struct {
	a.PaymentGateway
	credit a.ProviderCredit
}

func (p callbackProvider) Verify(value.ID, []byte, string, time.Time) (a.ProviderCredit, error) {
	return p.credit, nil
}

func (callbackProvider) Enabled(context.Context, string, value.ID, bool) (bool, error) {
	return true, nil
}

type callbackStore struct {
	a.CollectionStore
	err      error
	attempts int
}

func (s *callbackStore) Capture(context.Context, a.ProviderCredit, bool) error {
	s.attempts++
	return s.err
}

func TestGatewayCallbackRetriesStorageFailure(t *testing.T) {
	t.Parallel()
	m := a.Merchant{ID: value.NewID(), Unit: value.NewID(), Foundation: value.NewID()}
	provider := callbackProvider{credit: a.ProviderCredit{Merchant: m, Amount: 150003}}
	store := &callbackStore{err: errors.New("notice storage unavailable")}
	h := financehttp.NewSavings(nil)
	h.Collections = &a.Collections{Store: store, Gateway: provider, Flags: provider, Entitlement: &financeGuard{}, Clock: value.FixedClock{}}
	api := documentAPI(t, h)
	for attempt, want := range []int{http.StatusServiceUnavailable, http.StatusNoContent} {
		response := api.Post("/gateway-webhooks/"+m.ID.String(), "Content-Type: application/json", strings.NewReader("{}"))
		if response.Code != want || store.attempts != attempt+1 {
			t.Fatalf("attempt %d: got HTTP %d after %d captures, want %d", attempt+1, response.Code, store.attempts, want)
		}
		store.err = nil
	}
}
