package application

import (
	"context"

	d "github.com/cendekia-app/platform/apps/backend/modules/communication/internal/domain"
)

// FamilySchool refuses while the unit publishes no announcements.
type FamilySchool interface {
	Open(ctx context.Context) error
}

// FamilyStore reads what is published for the child of a family request.
type FamilyStore interface {
	ForChild(ctx context.Context, after *Position, limit int) ([]d.Announcement, error)
}

// Family shows a guardian what the school published for them (0036 FR-011).
type Family struct {
	School FamilySchool
	Store  FamilyStore
}

// Announcements lists them newest first, with the position of the next page.
func (f *Family) Announcements(ctx context.Context, after *Position, limit int) ([]d.Announcement, *Position, error) {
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
