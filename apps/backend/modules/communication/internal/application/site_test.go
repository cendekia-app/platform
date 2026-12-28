package application

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/communication/internal/domain"
)

type visitedSchool struct{ SiteSchool }

func (visitedSchool) Open(context.Context) (value.ID, time.Time, error) {
	return value.ID{}, time.Time{}, nil
}
func (visitedSchool) Card(context.Context) (Card, error)                    { return Card{}, nil }
func (visitedSchool) As(ctx context.Context, _, _ value.ID) context.Context { return ctx }

// blindStore answers visitors, while the scope that asks for consent sees no rows at all.
type blindStore struct {
	SiteStore
	SiteSession
	site *d.Site
}

func (blindStore) Visit(context.Context, string) (Visit, error) {
	return Visit{Photos: []d.SitePhoto{{ID: value.NewID()}}}, nil
}
func (b blindStore) Within(_ context.Context, fn func(SiteSession) error) error { return fn(b) }
func (b blindStore) Site(context.Context) (*d.Site, error)                      { return b.site, nil }
func (blindStore) Children(context.Context) (map[string][]value.ID, error)      { return nil, nil }
func (blindStore) Agreed(context.Context, []value.ID) (map[value.ID]bool, error) {
	return nil, nil
}

// A scope without rows looks like a site without children. It must close the site instead of showing everything.
func TestShowClosesWhenConsentCannotBeRead(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		site *d.Site
		want error
	}{"no rows": {nil, d.ErrNoSite}, "closed since": {&d.Site{}, d.ErrNoSite}, "open": {&d.Site{Open: true}, nil}} {
		s := Sites{School: visitedSchool{}, Store: blindStore{site: c.site}}
		out, err := s.Show(t.Context(), "mts-contoh")
		if !errors.Is(err, c.want) || err != nil && len(out.Photos) > 0 {
			t.Errorf("%s: %v with %d photos, want %v", name, err, len(out.Photos), c.want)
		}
	}
}
