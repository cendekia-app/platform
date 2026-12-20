// Package application derives a unit's access from its activation calendar.
package application

import (
	"context"
	"sync"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

type Activation struct {
	ID, Agreement, Foundation value.ID
	Module                    string
	Start, End                value.Date
	Quota                     int32
}

type Source interface {
	Load(context.Context) ([]Activation, error)
}

type calendar struct {
	mu    sync.Mutex
	until time.Time
	rows  []Activation
}

type Access struct {
	source Source
	clock  value.Clock
	units  sync.Map
}

func New(source Source, clock value.Clock) *Access { return &Access{source: source, clock: clock} }

// Calendar caches immutable periods, never the decision. Serialize misses only within a unit.
func (a *Access) Calendar(ctx context.Context) ([]Activation, value.Date, error) {
	scope, ok := tenancy.From(ctx)
	if !ok || scope.Unit == (value.ID{}) {
		return nil, value.Date{}, tenancy.ErrForbidden
	}
	entry, _ := a.units.LoadOrStore(scope.Unit, &calendar{})
	c := entry.(*calendar)
	c.mu.Lock()
	defer c.mu.Unlock()
	now := a.clock.Now()
	if !now.Before(c.until) {
		rows, err := a.source.Load(ctx)
		if err != nil {
			return nil, value.Date{}, err
		}
		c.rows, c.until = rows, now.Add(time.Minute)
	}
	return c.rows, value.DayOf(a.clock.Now()), nil
}

func (a *Access) Today(ctx context.Context, module string) (string, error) {
	rows, on, err := a.Calendar(ctx)
	if err != nil {
		return "", err
	}
	state, _ := Select(rows, module, on)
	return state, nil
}

// Select prefers the current period, then the nearest future one, then the last.
// During a gap, past access keeps reads open even when renewal is scheduled.
func Select(rows []Activation, module string, on value.Date) (string, *Activation) {
	var next, last *Activation
	for i := range rows {
		r := &rows[i]
		if r.Module != module {
			continue
		}
		switch {
		case r.Start.After(on):
			if next == nil || r.Start.Before(next.Start) {
				next = r
			}
		case r.End.Before(on):
			if last == nil || r.End.After(last.End) {
				last = r
			}
		default:
			return "active", r
		}
	}
	if last == nil {
		return "not_active", next
	}
	if next != nil {
		return "read_only", next
	}
	return "read_only", last
}
