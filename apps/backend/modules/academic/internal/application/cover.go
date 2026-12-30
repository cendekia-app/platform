package application

import (
	"context"
	"slices"
	"strings"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/academic/internal/domain"
)

type CoverSession interface {
	Covers(ctx context.Context, year value.ID, first, last value.Date) ([]d.Cover, error)
	SaveCover(ctx context.Context, year value.ID, c d.Cover) error
}

type Teacher struct {
	ID   value.ID
	Name string
}

// Choice lists the teachers free for every hour of this block.
type Choice struct {
	d.Cover
	Free        []Teacher
	Written     bool
	UndoPartner *d.Cover
}

// Arrangement is one change, including both dates for an exchange.
type Arrangement struct {
	d.Cover
	Partner *d.Cover
}

// CoverDay reads or changes a single day with both halves of a swap in one transaction.
func (s *Service) CoverDay(ctx context.Context, year value.ID, day value.Date, edit *Arrangement) ([]Choice, error) {
	if _, err := s.School.Classes(ctx, year); err != nil {
		return nil, err
	}
	if err := s.School.Timetable(ctx); err != nil {
		return nil, err
	}
	teachers, err := s.School.Teachers(ctx, year, day)
	if err != nil {
		return nil, err
	}
	var partners []Teacher
	if edit != nil && edit.Partner != nil {
		partners, err = s.School.Teachers(ctx, year, edit.Partner.Day)
		if err != nil {
			return nil, err
		}
	}
	today := s.School.Today()
	var out []Choice
	err = s.Store.Within(ctx, edit != nil, func(tx Session) error {
		if edit != nil {
			if err := tx.HoldYear(ctx, year); err != nil {
				return err
			}
		}
		lessons, err := tx.Lessons(ctx, year)
		if err != nil {
			return err
		}
		blocks := d.Blocks(lessons)
		out, err = dayChoices(ctx, tx, year, day, today, blocks, teachers)
		if err != nil || edit == nil {
			return err
		}
		if day.Before(today) || day != edit.Day {
			return d.ErrNotFound
		}
		if err := arrange(ctx, tx, year, out, blocks, partners, *edit, today); err != nil {
			return err
		}
		out, err = dayChoices(ctx, tx, year, day, today, blocks, teachers)
		return err
	})
	return out, err
}

// The same partner check drives the screen and the write under the year lock.
func dayChoices(ctx context.Context, tx Session, year value.ID, day, today value.Date, blocks []d.Block, teachers []Teacher) ([]Choice, error) {
	rows, err := choices(ctx, tx, year, day, blocks, teachers)
	if err != nil || day.Before(today) || !slices.ContainsFunc(rows, func(r Choice) bool { return r.Status == "swap" && !r.Written }) {
		return rows, err
	}
	changes, err := tx.Covers(ctx, year, today, value.Date{})
	if err != nil {
		return nil, err
	}
	// Only today's lessons can already have journals among the remaining dates.
	entries, err := tx.Entries(ctx, year, today, today, value.ID{})
	if err != nil {
		return nil, err
	}
	for i, r := range rows {
		if r.Status != "swap" || r.Written {
			continue
		}
		for _, partner := range changes {
			if partner.Swap == r.Swap && !r.Matches(partner) && !written(partner, entries) {
				rows[i].UndoPartner = &partner
				break
			}
		}
	}
	return rows, nil
}

func written(c d.Cover, entries []d.Entry) bool {
	return slices.ContainsFunc(entries, func(e d.Entry) bool {
		return e.On == c.Day && e.Teaching == c.Teaching && e.Group == c.Group && e.First <= c.Last && e.Last >= c.First
	})
}

func choices(ctx context.Context, tx Session, year value.ID, day value.Date, blocks []d.Block, teachers []Teacher) ([]Choice, error) {
	changes, err := tx.Covers(ctx, year, day, day)
	if err != nil {
		return nil, err
	}
	entries, err := tx.Entries(ctx, year, day, day, value.ID{})
	if err != nil {
		return nil, err
	}
	rows := d.DayBlocks(blocks, changes, day)
	out := make([]Choice, len(rows))
	for i, c := range rows {
		out[i].Cover = c
		out[i].Written = written(c, entries)
		for _, t := range teachers {
			if c.Available(rows, t.ID) {
				out[i].Free = append(out[i].Free, t)
			}
		}
	}
	return out, nil
}

func selected(rows []Choice, c d.Cover) (Choice, error) {
	for _, r := range rows {
		if r.Matches(c) {
			if r.Written {
				return Choice{}, &d.FieldError{Field: "body.slot", Message: "Jurnal pelajaran ini sudah diisi"}
			}
			return r, nil
		}
	}
	return Choice{}, d.ErrNotFound
}

func arrange(ctx context.Context, tx Session, year value.ID, rows []Choice, blocks []d.Block, teachers []Teacher, in Arrangement, today value.Date) error {
	row, err := selected(rows, in.Cover)
	if err != nil {
		return err
	}
	if row.Version != in.Version {
		return &d.VersionError{Current: row.Version}
	}
	if row.UndoPartner != nil {
		return undo(ctx, tx, year, row.Cover, *row.UndoPartner, in)
	}
	c := row.Cover
	// A new assignment on the remaining half ends its link to the finished lesson.
	c.Swap = value.ID{}
	c.Status, c.Task, c.Replacement = in.Status, strings.TrimSpace(in.Task), in.Replacement
	invalid := &d.FieldError{Field: "body.replacement", Message: "Pilih guru yang tersedia pada jam tersebut"}
	if (in.Partner != nil) != (c.Status == "swap") || (in.Replacement != (value.ID{})) != (c.Status == "substitute") {
		return invalid
	}
	switch c.Status {
	case "regular":
		if row.Status == "swap" {
			return &d.FieldError{Field: "body.status", Message: "Pertukaran ini sudah tidak bisa dibatalkan"}
		}
		c.Task = ""
	case "vacant":
	case "substitute":
		if !free(row, c.Replacement) {
			return invalid
		}
	case "swap":
		if row.Status != "regular" || in.Partner.Day.Before(today) {
			return invalid
		}
		return exchange(ctx, tx, year, blocks, teachers, row, c, *in.Partner)
	default:
		return invalid
	}
	return recordCover(ctx, tx, year, c)
}

func exchange(ctx context.Context, tx Session, year value.ID, blocks []d.Block, teachers []Teacher, row Choice, c, second d.Cover) error {
	invalid := &d.FieldError{Field: "body.partner", Message: "Kedua guru harus luang pada jam yang ditukar"}
	other, err := choices(ctx, tx, year, second.Day, blocks, teachers)
	if err != nil {
		return err
	}
	partner, err := selected(other, second)
	if err != nil {
		return err
	}
	if partner.Status != "regular" || !free(row, partner.Staff) || !free(partner, c.Staff) {
		return invalid
	}
	c.Replacement, c.Swap = partner.Staff, value.NewID()
	partner.Status, partner.Replacement, partner.Swap = "swap", c.Staff, c.Swap
	if err := recordCover(ctx, tx, year, partner.Cover); err != nil {
		return err
	}
	return recordCover(ctx, tx, year, c)
}

func undo(ctx context.Context, tx Session, year value.ID, c, other d.Cover, in Arrangement) error {
	if in.Status != "regular" || in.Partner != nil || in.Replacement != (value.ID{}) {
		return &d.FieldError{Field: "body.status", Message: "Batalkan pertukaran terlebih dahulu"}
	}
	for _, half := range []d.Cover{c, other} {
		half.Status, half.Task, half.Replacement, half.Swap = "regular", "", value.ID{}, value.ID{}
		if err := recordCover(ctx, tx, year, half); err != nil {
			return err
		}
	}
	return nil
}

func free(row Choice, id value.ID) bool {
	return slices.ContainsFunc(row.Free, func(t Teacher) bool { return t.ID == id })
}

func recordCover(ctx context.Context, tx Session, year value.ID, c d.Cover) error {
	if err := tx.SaveCover(ctx, year, c); err != nil {
		return err
	}
	return tx.Record(ctx, Change{Action: "academic.lesson_cover.update", Target: "academic.teaching", ID: c.Teaching, Fields: map[string]any{"day": c.Day.String(), "firstHour": c.First, "status": c.Status}})
}
