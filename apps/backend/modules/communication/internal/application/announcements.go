// Package application writes, publishes and withdraws announcements.
package application

import (
	"context"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/communication/internal/domain"
)

// The permissions that limit where someone may write.
const (
	Update   = "communication.announcement.update"
	Publish  = "communication.announcement.publish"
	Withdraw = "communication.announcement.withdraw"
)

// Caller is the signed-in person. A board member has no staff record.
type Caller struct {
	Staff *value.ID
	At    time.Time
}

// Desk is what announcements ask of the modules that own flags, access, classes and staff.
type Desk interface {
	// Caller returns ErrOff while the unit does not use announcements.
	Caller(ctx context.Context) (Caller, error)
	Reach(ctx context.Context, permission string) (d.Reach, error)
	// ClassName returns ErrNotFound for a class outside the running or next school year.
	ClassName(ctx context.Context, class value.ID) (string, error)
	StaffNames(ctx context.Context, staff []value.ID) (map[value.ID]string, error)
}

// Query is one page, newest first.
type Query struct {
	Status string
	Reader *value.ID
	Reach  d.Reach
	After  *Position
	Limit  int
}

// Position is the last row of a page.
type Position struct {
	At time.Time
	ID value.ID
}

// Change is one audited write. It never carries the text.
type Change struct {
	Action string
	Row    d.Announcement
}

type Session interface {
	List(ctx context.Context, q Query) ([]d.Announcement, error)
	// Get locks the row when the transaction writes.
	Get(ctx context.Context, id value.ID, lock bool) (d.Announcement, error)
	// Add returns the row an earlier attempt with the same key made, if any.
	Add(ctx context.Context, a d.Announcement, key string) (d.Announcement, bool, error)
	Save(ctx context.Context, a d.Announcement) error
	// Openings counts the guardians who opened an announcement.
	Openings(ctx context.Context, id value.ID) (int32, error)
	Record(ctx context.Context, c Change) error
}

type Store interface {
	Within(ctx context.Context, write bool, fn func(Session) error) error
}

type Service struct {
	Desk  Desk
	Store Store
}

// Sheet is an announcement with what the caller may do to it.
type Sheet struct {
	d.Announcement
	Editable bool
	// OpenedBy counts the guardians who opened it. Get fills it for whoever may change a text that families read.
	OpenedBy *int32
}

func (s *Service) open(ctx context.Context, permission string) (Caller, d.Reach, error) {
	by, err := s.Desk.Caller(ctx)
	if err != nil {
		return by, d.Reach{}, err
	}
	reach, err := s.Desk.Reach(ctx, permission)
	return by, reach, err
}

func sheet(a d.Announcement, r d.Reach) Sheet {
	return Sheet{Announcement: a, Editable: a.Status != d.Withdrawn && r.Covers(a.Audience, a.Class)}
}

// List returns what the caller may read and the position after it, nil on the last page.
func (s *Service) List(ctx context.Context, status string, after *Position, limit int) ([]Sheet, *Position, error) {
	by, reach, err := s.open(ctx, Update)
	if err != nil {
		return nil, nil, err
	}
	var rows []d.Announcement
	err = s.Store.Within(ctx, false, func(tx Session) (e error) {
		rows, e = tx.List(ctx, Query{Status: status, Reader: by.Staff, Reach: reach, After: after, Limit: limit + 1})
		return e
	})
	if err != nil {
		return nil, nil, err
	}
	var next *Position
	if len(rows) > limit {
		rows = rows[:limit]
		last := rows[limit-1]
		next = &Position{At: last.CreatedAt, ID: last.ID}
		if last.PublishedAt != nil {
			next.At = *last.PublishedAt
		}
	}
	out := make([]Sheet, len(rows))
	for i, a := range rows {
		out[i] = sheet(a, reach)
	}
	return out, next, nil
}

func (s *Service) Get(ctx context.Context, id value.ID) (Sheet, error) {
	by, reach, err := s.open(ctx, Update)
	if err != nil {
		return Sheet{}, err
	}
	var out Sheet
	err = s.Store.Within(ctx, false, func(tx Session) error {
		a, err := tx.Get(ctx, id, false)
		if err != nil {
			return err
		}
		if !a.Visible(by.Staff, reach) {
			return d.ErrNotFound
		}
		out = sheet(a, reach)
		if !out.Editable || a.Status != d.Published || a.Audience == d.Staff {
			return nil
		}
		n, err := tx.Openings(ctx, id)
		out.OpenedBy = &n
		return err
	})
	if err != nil {
		return Sheet{}, err
	}
	return out, nil
}

// address checks the text and that the caller may write to the audience.
func (s *Service) address(ctx context.Context, a d.Announcement, reach d.Reach) (d.Announcement, error) {
	a, err := a.Clean()
	if err != nil {
		return a, err
	}
	if !reach.Covers(a.Audience, a.Class) {
		return a, d.ErrForbidden
	}
	a.ClassName = nil
	if a.Class != nil {
		name, err := s.Desk.ClassName(ctx, *a.Class)
		if err != nil {
			return a, err
		}
		a.ClassName = &name
	}
	return a, nil
}

// Create saves a draft. The bool tells that an earlier attempt already did.
func (s *Service) Create(ctx context.Context, key string, a d.Announcement) (Sheet, bool, error) {
	by, reach, err := s.open(ctx, Update)
	if err != nil {
		return Sheet{}, false, err
	}
	if by.Staff == nil {
		return Sheet{}, false, d.ErrNoStaff
	}
	if a, err = s.address(ctx, a, reach); err != nil {
		return Sheet{}, false, err
	}
	a.ID, a.Status, a.Author, a.Version, a.CreatedAt = value.NewID(), d.Draft, *by.Staff, 1, by.At
	var saved d.Announcement
	var again bool
	err = s.Store.Within(ctx, true, func(tx Session) error {
		if saved, again, err = tx.Add(ctx, a, key); err != nil || again {
			return err
		}
		return tx.Record(ctx, Change{"communication.announcement.create", saved})
	})
	if err != nil {
		return Sheet{}, false, err
	}
	if again && (saved.Title != a.Title || saved.Body != a.Body || saved.Audience != a.Audience || !sameClass(saved.Class, a.Class)) {
		return Sheet{}, false, d.ErrKeyReused
	}
	return sheet(saved, reach), again, nil
}

func sameClass(a, b *value.ID) bool { return a == b || a != nil && b != nil && *a == *b }

// change reads the row under a lock, lets fn alter it and saves the next version.
func (s *Service) change(ctx context.Context, permission string, id value.ID, version int32, fn func(Caller, d.Reach, *d.Announcement) error) (Sheet, error) {
	by, reach, err := s.open(ctx, permission)
	if err != nil {
		return Sheet{}, err
	}
	if by.Staff == nil {
		return Sheet{}, d.ErrNoStaff
	}
	var a d.Announcement
	err = s.Store.Within(ctx, true, func(tx Session) (e error) {
		if a, e = tx.Get(ctx, id, true); e != nil {
			return e
		}
		switch {
		case !a.Visible(by.Staff, reach):
			return d.ErrNotFound
		case !reach.Covers(a.Audience, a.Class):
			return d.ErrForbidden
		case a.Version != version:
			return &d.VersionError{Current: a.Version}
		}
		if e = fn(by, reach, &a); e != nil {
			return e
		}
		if e = tx.Save(ctx, a); e != nil {
			return e
		}
		a.Version++
		return tx.Record(ctx, Change{permission, a})
	})
	return sheet(a, reach), err
}

// Edit replaces a draft.
func (s *Service) Edit(ctx context.Context, id value.ID, version int32, in d.Announcement) (Sheet, error) {
	// The class is read before the transaction: roster has its own connection.
	_, reach, err := s.open(ctx, Update)
	if err != nil {
		return Sheet{}, err
	}
	if in, err = s.address(ctx, in, reach); err != nil {
		return Sheet{}, err
	}
	return s.change(ctx, Update, id, version, func(_ Caller, _ d.Reach, a *d.Announcement) error {
		if a.Status != d.Draft {
			return d.ErrState
		}
		a.Title, a.Body, a.Audience, a.Class, a.ClassName = in.Title, in.Body, in.Audience, in.Class, in.ClassName
		return nil
	})
}

func (s *Service) Publish(ctx context.Context, id value.ID, version int32) (Sheet, error) {
	return s.change(ctx, Publish, id, version, func(by Caller, _ d.Reach, a *d.Announcement) error {
		if a.Status != d.Draft {
			return d.ErrState
		}
		a.Status, a.PublishedBy, a.PublishedAt = d.Published, by.Staff, &by.At
		return nil
	})
}

// Withdraw takes a published announcement away with a reason, or throws a draft out.
func (s *Service) Withdraw(ctx context.Context, id value.ID, version int32, note *string) (Sheet, error) {
	return s.change(ctx, Withdraw, id, version, func(by Caller, _ d.Reach, a *d.Announcement) error {
		if a.Status == d.Withdrawn {
			return d.ErrState
		}
		reason, err := a.WithdrawalNote(note)
		if err != nil {
			return err
		}
		a.Status, a.WithdrawnBy, a.WithdrawnAt, a.Note = d.Withdrawn, by.Staff, &by.At, reason
		return nil
	})
}
