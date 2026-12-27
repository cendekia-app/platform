package application

import (
	"context"
	"slices"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/people/internal/domain"
)

// Permissions the card writes are audited under (spec 0026).
const (
	PermCardCreate  = "people.card.create"
	PermCardBlock   = "people.card.block"
	PermCardReplace = "people.card.replace"
)

// CardStore keeps identity cards. Every method works in the caller's unit.
type CardStore interface {
	// LatestCards finds the newest card of each holder. A holder without one is left out.
	LatestCards(ctx context.Context, kind string, holders []value.ID, on value.Date) ([]domain.Card, error)
	// IssueCards gives every active holder without a working card a new one and returns the working cards of all.
	IssueCards(ctx context.Context, kind string, holders []value.ID, now time.Time, on value.Date) ([]domain.Card, error)
	// StopCard blocks a card and, when replace is set, issues the next one and returns that.
	StopCard(ctx context.Context, id value.ID, version int32, reason string, replace bool, now time.Time, on value.Date) (domain.Card, error)
	// CardByCode finds the card a scanner read.
	CardByCode(ctx context.Context, code string, on value.Date) (domain.Card, error)
}

// Cards holds the identity card use cases (spec 0026).
type Cards struct {
	Store CardStore
	Clock value.Clock
	// On tells whether the unit has cards switched on.
	On func(context.Context) (bool, error)
}

func (u *Cards) ready(ctx context.Context) error {
	on, err := u.On(ctx)
	if err == nil && !on {
		err = domain.ErrCardsOff
	}
	return err
}

func unique(ids []value.ID) []value.ID {
	out := slices.Clone(ids)
	slices.SortFunc(out, func(a, b value.ID) int { return slices.Compare(a[:], b[:]) })
	return slices.Compact(out)
}

func (u *Cards) List(ctx context.Context, kind string, holders []value.ID) ([]domain.Card, error) {
	if err := u.ready(ctx); err != nil {
		return nil, err
	}
	return u.Store.LatestCards(ctx, kind, unique(holders), value.Today(u.Clock))
}

func (u *Cards) Issue(ctx context.Context, kind string, holders []value.ID) ([]domain.Card, error) {
	if err := u.ready(ctx); err != nil {
		return nil, err
	}
	return u.Store.IssueCards(ctx, kind, unique(holders), u.Clock.Now(), value.Today(u.Clock))
}

func (u *Cards) Block(ctx context.Context, id value.ID, version int32, reason string) (domain.Card, error) {
	return u.stop(ctx, id, version, reason, false)
}

func (u *Cards) Replace(ctx context.Context, id value.ID, version int32, reason string) (domain.Card, error) {
	return u.stop(ctx, id, version, reason, true)
}

func (u *Cards) stop(ctx context.Context, id value.ID, version int32, reason string, replace bool) (domain.Card, error) {
	if err := u.ready(ctx); err != nil {
		return domain.Card{}, err
	}
	return u.Store.StopCard(ctx, id, version, reason, replace, u.Clock.Now(), value.Today(u.Clock))
}

// Scan finds whose card a code belongs to, blocked or not.
func (u *Cards) Scan(ctx context.Context, code string) (domain.Card, error) {
	if err := u.ready(ctx); err != nil {
		return domain.Card{}, err
	}
	return u.Store.CardByCode(ctx, code, value.Today(u.Clock))
}
