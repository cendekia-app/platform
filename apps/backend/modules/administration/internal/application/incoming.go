package application

import (
	"context"
	"errors"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/administration/internal/domain"
)

const incomingTarget = "administration.incoming_letter"

// IncomingPage is part of the register of incoming letters.
type IncomingPage struct {
	Items []d.Incoming
	More  bool
}

// Incoming lists incoming letters, latest entry first.
func (s *Service) Incoming(ctx context.Context, search string, p Page) (IncomingPage, error) {
	if _, err := s.School.Caller(ctx); err != nil {
		return IncomingPage{}, err
	}
	limit := p.Limit
	p.Limit++
	var out IncomingPage
	err := s.Store.Incoming(ctx, false, func(tx IncomingLetters) (e error) {
		out.Items, e = tx.IncomingLetters(ctx, search, p)
		return e
	})
	out.Items, out.More = firstOf(out.Items, limit)
	return out, err
}

// AddIncoming registers a letter under the next number of its series.
func (s *Service) AddIncoming(ctx context.Context, key string, i d.Incoming) (d.Incoming, bool, error) {
	me, err := s.School.Caller(ctx)
	if err != nil {
		return i, false, err
	}
	if i, err = i.Clean(me.Today); err != nil {
		return i, false, err
	}
	replay := false
	err = s.Store.Incoming(ctx, true, func(tx IncomingLetters) error {
		first, err := tx.EarlierIncoming(ctx, me.Account, key)
		if err == nil {
			if first.Version == 1 && (first.Sender != i.Sender || first.Summary != i.Summary) {
				return d.ErrKeyReused
			}
			i, replay = first, true
			return nil
		}
		if !errors.Is(err, d.ErrNotFound) {
			return err
		}
		i.ID, i.Version = value.NewID(), 1
		if i.Number, err = tx.Number(ctx, IncomingSeries, i.ReceivedOn); err != nil {
			return err
		}
		if err := tx.AddIncoming(ctx, i, me.Account, key); err != nil {
			return err
		}
		return tx.Record(ctx, Change{Action: "administration.incoming_letter.create", Target: incomingTarget, ID: i.ID})
	})
	return i, replay, err
}

// SaveIncoming corrects an entry. It keeps its number.
func (s *Service) SaveIncoming(ctx context.Context, version int32, i d.Incoming) (d.Incoming, error) {
	me, err := s.School.Caller(ctx)
	if err != nil {
		return i, err
	}
	if i, err = i.Clean(me.Today); err != nil {
		return i, err
	}
	err = s.Store.Incoming(ctx, true, func(tx IncomingLetters) error {
		old, err := tx.IncomingLetter(ctx, i.ID)
		if err != nil {
			return err
		}
		if err := atVersion(old.Version, version); err != nil {
			return err
		}
		i.Number, i.Version = old.Number, old.Version+1
		if err := tx.SaveIncoming(ctx, i); err != nil {
			return err
		}
		return tx.Record(ctx, Change{Action: "administration.incoming_letter.update", Target: incomingTarget, ID: i.ID})
	})
	return i, err
}
