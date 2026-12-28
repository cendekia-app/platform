package application

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/transport/internal/domain"
)

var (
	ErrAccount  = errors.New("staff record required")
	ErrOff      = errors.New("transport unavailable to this account")
	ErrStudent  = errors.New("student not cleared")
	ErrConflict = errors.New("different trip command")
	ErrMissing  = errors.New("unknown route")
)

type Stale struct{ Current int32 }

func (e *Stale) Error() string { return "the roster changed" }

type Caller struct {
	Staff, Account value.ID
	Day            value.Date
	Now            time.Time
	All            bool
}

type School interface {
	Caller(context.Context, string) (Caller, error)
	Crew(context.Context, value.Date, *d.ShuttlePlan) ([]d.ShuttlePerson, error)
	Pupils(context.Context, []value.ID, map[value.ID]bool) (map[value.ID]string, error)
	Seen(context.Context, string, []value.ID) error
}

type Store interface {
	Routes(context.Context, *value.ID) ([]d.ShuttleRoute, error)
	Family(context.Context) ([]d.ChildJourney, error)
	Within(context.Context, func(Session) error) error
}

type Session interface {
	Retry(context.Context, string, []byte) (d.ShuttleSaved, bool, error)
	Load(context.Context, value.ID) (d.ShuttleRoute, error)
	Travelling(context.Context) ([]d.ShuttleRoute, error)
	Consent(context.Context, []value.ID) error
	Record(context.Context, Revision) error
}

type Service struct {
	School School
	Store  Store
}
type Command struct {
	ID          value.ID
	Version     int32
	Key, Action string
	Body        any
}
type Revision struct {
	Route       d.ShuttleRoute
	Caller      Caller
	Key, Action string
	Digest      []byte
	Mark        *d.RiderMark
}

func (s Service) Write(ctx context.Context, cmd Command) (d.ShuttleSaved, bool, error) {
	var result d.ShuttleSaved
	var replay bool
	by, err := s.School.Caller(ctx, cmd.Action)
	if err != nil {
		return result, false, err
	}
	encoded, err := json.Marshal(struct {
		Command
		Account value.ID
	}{cmd, by.Account})
	if err != nil {
		return result, false, fmt.Errorf("encode dispatch: %w", err)
	}
	digest := sha256.Sum256(encoded)
	err = s.Store.Within(ctx, func(tx Session) error {
		previous, ok, e := tx.Retry(ctx, cmd.Key, digest[:])
		if e != nil {
			return e
		}
		if ok {
			result, replay = previous, true
			return nil
		}
		route, e := cmd.route(ctx, tx, by)
		if e != nil {
			return e
		}
		if e = s.apply(ctx, tx, &route, by, cmd.Body); e != nil {
			return e
		}
		route.Version++
		result = route.ShuttleSaved
		revision := Revision{Route: route, Caller: by, Action: cmd.Action, Key: cmd.Key, Digest: digest[:]}
		if m, ok := cmd.Body.(d.RiderMark); ok {
			revision.Mark = &m
		}
		return tx.Record(ctx, revision)
	})
	return result, replay, err
}

func (c Command) route(ctx context.Context, tx Session, by Caller) (d.ShuttleRoute, error) {
	if c.Action == AddShuttle {
		return d.ShuttleRoute{ShuttleSaved: d.ShuttleSaved{ID: value.NewID()}}, nil
	}
	r, err := tx.Load(ctx, c.ID)
	if err != nil {
		return r, err
	}
	if c.Action != ChangeShuttle && r.Plan.AttendantID != by.Staff {
		return r, d.ErrCrew
	}
	if r.Version != c.Version {
		return r, &Stale{r.Version}
	}
	return r, nil
}

func (s Service) apply(ctx context.Context, tx Session, r *d.ShuttleRoute, by Caller, body any) error {
	switch x := body.(type) {
	case d.ShuttlePlan:
		if err := r.Schedule(x); err != nil {
			return err
		}
		if x.Archived {
			return nil
		}
		return s.check(ctx, tx, r.Plan, by.Day)
	case d.ShuttleDeparture:
		if err := r.Depart(x, by.Day, by.Now); err != nil {
			return err
		}
		travelling, err := tx.Travelling(ctx)
		if err != nil {
			return err
		}
		for _, other := range travelling {
			if r.Plan.Overlaps(other.Plan) {
				return d.ErrBusy
			}
		}
		return s.check(ctx, tx, r.Plan, by.Day)
	case d.RiderMark:
		return r.Mark(x, by.Now)
	case d.ShuttleCheck:
		return r.Finish(x, by.Now)
	default:
		return d.ErrInvalid
	}
}

func (s Service) check(ctx context.Context, tx Session, p d.ShuttlePlan, day value.Date) error {
	if _, err := s.School.Crew(ctx, day, &p); err != nil {
		return err
	}
	ids := p.Students()
	pupils, err := s.School.Pupils(ctx, ids, nil)
	if err != nil {
		return err
	}
	for _, id := range ids {
		if pupils[id] == "" {
			return d.ErrInvalid
		}
	}
	return tx.Consent(ctx, ids)
}
