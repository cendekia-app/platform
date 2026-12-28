package application

import (
	"context"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/communication/internal/domain"
)

// FamilySchool refuses while the unit publishes no announcements.
type FamilySchool interface {
	Open(ctx context.Context) error
}

// ChildAnnouncement is a published text with whether this guardian opened it.
type ChildAnnouncement struct {
	d.Announcement
	Opened bool
}

// FamilyStore reads what is published for the child of a family request.
type FamilyStore interface {
	ForChild(ctx context.Context, after *Position, limit int) ([]ChildAnnouncement, error)
	// Opened keeps the first time only. It returns ErrNotFound for a text that is not for the child.
	Opened(ctx context.Context, id value.ID, at time.Time) error
}

// Family shows a guardian what the school published for them (0036 FR-011).
type Family struct {
	School FamilySchool
	Store  FamilyStore
	Clock  value.Clock
}

// Announcements lists them newest first, with the position of the next page.
func (f *Family) Announcements(ctx context.Context, after *Position, limit int) ([]ChildAnnouncement, *Position, error) {
	if err := f.School.Open(ctx); err != nil {
		return nil, nil, err
	}
	rows, err := f.Store.ForChild(ctx, after, limit+1)
	if err != nil || len(rows) <= limit {
		return rows, nil, err
	}
	rows = rows[:limit]
	last := rows[limit-1]
	return rows, &Position{At: *last.PublishedAt, ID: last.ID}, nil
}

// Opened records that the guardian opened an announcement (0037 FR-009).
func (f *Family) Opened(ctx context.Context, id value.ID) error {
	if err := f.School.Open(ctx); err != nil {
		return err
	}
	return f.Store.Opened(ctx, id, f.Clock.Now())
}
