package postgres

import (
	"context"
	"slices"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/administration"
	"github.com/cendekia-app/platform/apps/backend/modules/affairs"
	"github.com/cendekia-app/platform/apps/backend/modules/attendance"
	"github.com/cendekia-app/platform/apps/backend/modules/boarding"
	"github.com/cendekia-app/platform/apps/backend/modules/finance"
	"github.com/cendekia-app/platform/apps/backend/modules/grading"
	"github.com/cendekia-app/platform/apps/backend/modules/roster"
	a "github.com/cendekia-app/platform/apps/backend/modules/search/internal/application"
)

// All permitted projections share a tenant transaction. A denied source
// contributes neither a query nor a placeholder.
func (s Store) History(ctx context.Context, h a.History) ([]a.Entry, error) {
	out := []a.Entry{}
	err := db.InTenantTx(ctx, s.Pool, "open pupil history", func(tx db.TenantTx) error {
		for _, source := range []struct {
			key  string
			read func(context.Context, db.TenantTx, a.History) ([]a.Entry, error)
		}{
			{"attendance", register}, {"score", scores}, {"due", fees}, {"award", awards},
			{"incident", incidents}, {"visit", visits}, {"letter", letters},
		} {
			if !h.Allowed[source.key] {
				continue
			}
			rows, err := source.read(ctx, tx, h)
			if err != nil {
				return err
			}
			out = append(out, rows...)
		}
		return nil
	})
	return out, err
}

func ownClass(h a.History) *value.ID {
	if h.Principal {
		return nil
	}
	return &h.Class
}

func register(ctx context.Context, tx db.TenantTx, h a.History) ([]a.Entry, error) {
	var days []value.Date
	var err error
	if !h.Principal {
		days, err = roster.HomeroomDays(ctx, tx, h.Staff, h.Class, h.First, h.Today)
		if err != nil {
			return nil, err
		}
	}
	records, err := attendance.DailyMarks(ctx, tx, h.First, h.Today, ownClass(h), &h.Student)
	if err != nil {
		return nil, err
	}
	out := []a.Entry{}
	for _, v := range records {
		if !h.Principal && !slices.Contains(days, v.Day) {
			continue
		}
		kind := v.Status
		if v.Late {
			kind = "late"
		}
		out = append(out, a.Entry{Kind: kind, Day: v.Day})
	}
	return out, nil
}

func scores(ctx context.Context, tx db.TenantTx, h a.History) ([]a.Entry, error) {
	rows, err := grading.ReportMarks(ctx, tx, h.Student, ownClass(h), h.First, h.Today)
	if err != nil {
		return nil, err
	}
	out := make([]a.Entry, len(rows))
	for i, v := range rows {
		out[i] = a.Entry{Kind: "score", Day: v.Day, Detail: v.Subject + " · " + v.Score}
	}
	return out, nil
}

func fees(ctx context.Context, tx db.TenantTx, h a.History) ([]a.Entry, error) {
	rows, err := finance.OutstandingFees(ctx, tx, h.Student)
	if err != nil {
		return nil, err
	}
	out := make([]a.Entry, len(rows))
	for i, v := range rows {
		out[i] = a.Entry{Kind: "due", Day: v.Due, Detail: v.Title, Balance: v.Balance}
	}
	return out, nil
}

func awards(ctx context.Context, tx db.TenantTx, h a.History) ([]a.Entry, error) {
	rows, err := affairs.AwardsOf(ctx, tx, h.Student, h.First, h.Today)
	if err != nil {
		return nil, err
	}
	out := make([]a.Entry, len(rows))
	for i, v := range rows {
		out[i] = a.Entry{Kind: "award", Day: v.Day, Detail: v.Title}
	}
	return out, nil
}

func incidents(ctx context.Context, tx db.TenantTx, h a.History) ([]a.Entry, error) {
	rows, err := affairs.ConfirmedIncidents(ctx, tx, h.Student, h.First, h.Today)
	if err != nil {
		return nil, err
	}
	out := make([]a.Entry, len(rows))
	for i, v := range rows {
		out[i] = a.Entry{Kind: "incident", Day: v.Day, Detail: v.Title}
	}
	return out, nil
}

func visits(ctx context.Context, tx db.TenantTx, h a.History) ([]a.Entry, error) {
	days, err := boarding.VisitDays(ctx, tx, h.Staff, h.Student, h.Zone, h.First, h.Today)
	if err != nil {
		return nil, err
	}
	out := make([]a.Entry, len(days))
	for i, day := range days {
		out[i] = a.Entry{Kind: "visit", Day: day}
	}
	return out, nil
}

func letters(ctx context.Context, tx db.TenantTx, h a.History) ([]a.Entry, error) {
	rows, err := administration.IssuedLetters(ctx, tx, h.Student, h.First, h.Today)
	if err != nil {
		return nil, err
	}
	out := make([]a.Entry, len(rows))
	for i, v := range rows {
		out[i] = a.Entry{Kind: "letter", Day: v.Day, Detail: v.Number}
	}
	return out, nil
}
