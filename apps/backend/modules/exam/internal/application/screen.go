package application

import (
	"context"
	"fmt"
	"slices"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/exam/internal/domain"
)

// arrange completes a sitting on screen: its day follows the opening time, and it keeps its code or gets one.
func (s *Service) arrange(ctx context.Context, row *d.Sitting, code string) error {
	if row.Screen == nil {
		return nil
	}
	if err := s.School.OnScreen(ctx); err != nil {
		return err
	}
	if row.Screen.Guard == d.Locked {
		if err := s.School.LockedBrowser(ctx); err != nil {
			return err
		}
	}
	row.HeldOn, row.Screen.Code = value.DayOf(row.Screen.Opens), code
	if code != "" {
		return nil
	}
	var err error
	if row.Screen.Code, err = d.NewCode(); err != nil {
		return fmt.Errorf("make exam code: %w", err)
	}
	return nil
}

// arranged is what the trail keeps of a sitting: never the code.
func arranged(row d.Sitting) map[string]any {
	return map[string]any{"heldOn": row.HeldOn.String(), "onScreen": row.Screen != nil, "guard": guardOf(row)}
}

func guardOf(row d.Sitting) string {
	if row.Screen == nil {
		return d.Unguarded
	}
	return row.Screen.Guard
}

// Arrange changes the day of a sitting and whether and when it is on screen, until somebody started or was recorded.
func (s *Service) Arrange(ctx context.Context, id value.ID, version int32, on value.Date, screen *d.Screen) (AnswerSheet, error) {
	me, err := s.School.Caller(ctx, ReadResults)
	if err != nil {
		return AnswerSheet{}, err
	}
	current, err := s.Sitting(ctx, id)
	if err != nil {
		return current, err
	}
	next := current.Sitting
	next.HeldOn, next.Screen = on, screen
	code := ""
	if current.Screen != nil {
		code = current.Screen.Code
	}
	if err := s.arrange(ctx, &next, code); err != nil {
		return current, err
	}
	if _, err := s.lesson(ctx, me, next.Teaching, next.Semester, next.HeldOn); err != nil {
		return current, err
	}
	return s.write(ctx, id, version, func(tx Session, sheet *AnswerSheet) (Change, error) {
		if sheet.Started > 0 {
			return Change{}, d.ErrHasAnswers
		}
		if screen != nil {
			if err := next.Screen.Check(sheet.Paper.Minutes); err != nil {
				return Change{}, err
			}
		}
		sheet.HeldOn, sheet.Screen = next.HeldOn, next.Screen
		return Change{Action: "exam.sitting.update", Fields: arranged(sheet.Sitting)}, tx.SaveSitting(ctx, &sheet.Sitting)
	})
}

// Progress follows a class while it works. It reads counts and states, no answer.
func (s *Service) Progress(ctx context.Context, id value.ID) (AnswerSheet, error) {
	me, sheet, pupils, err := s.open(ctx, id, false)
	if err != nil {
		return sheet, err
	}
	if sheet.Screen == nil {
		return sheet, d.ErrNotFound
	}
	me.All = true // as in AnswerSheet.load: the sitting gave access
	err = s.Store.Within(ctx, false, func(tx Session) error {
		if sheet.Paper, err = load(ctx, tx, me, nil, sheet.Sitting.Paper, false); err != nil {
			return err
		}
		seats, err := tx.Seats(ctx, id, false)
		if err != nil {
			return err
		}
		results, err := tx.Results(ctx, id)
		sheet.Rows = make([]AnswerRow, len(pupils))
		for i, p := range pupils {
			sheet.Rows[i] = AnswerRow{Pupil: p, Result: results[p.ID]}
			if seat, ok := seats[p.ID]; ok {
				sheet.Rows[i].Seat = &seat
			}
		}
		return err
	})
	return sheet, err
}

// Extend gives one pupil more time, also after handing in or when they missed the opening hours.
func (s *Service) Extend(ctx context.Context, id value.ID, version int32, student value.ID, minutes int32) (AnswerSheet, error) {
	_, err := s.write(ctx, id, version, func(tx Session, sheet *AnswerSheet) (Change, error) {
		if sheet.Screen == nil {
			return Change{}, d.ErrState
		}
		if !slices.ContainsFunc(sheet.Rows, func(r AnswerRow) bool { return r.Pupil.ID == student }) {
			return Change{}, d.ErrNotFound
		}
		if err := tx.Extend(ctx, id, student, minutes); err != nil {
			return Change{}, err
		}
		return Change{Action: "exam.sitting.extend", Fields: map[string]any{"minutes": minutes}}, tx.SaveSitting(ctx, &sheet.Sitting)
	})
	if err != nil {
		return AnswerSheet{}, err
	}
	return s.Progress(ctx, id)
}

// Release lets a pupil go on whose exam was locked. It needs no version: the class works while the teacher does this.
func (s *Service) Release(ctx context.Context, id, student value.ID) (AnswerSheet, error) {
	if _, _, _, err := s.open(ctx, id, true); err != nil {
		return AnswerSheet{}, err
	}
	err := s.Store.Within(ctx, true, func(tx Session) error {
		done, err := tx.Release(ctx, id, student)
		if err != nil {
			return err
		}
		if !done {
			return d.ErrState
		}
		return tx.Record(ctx, Change{Action: "exam.sitting.release", Target: "exam.sitting", ID: id})
	})
	if err != nil {
		return AnswerSheet{}, err
	}
	return s.Progress(ctx, id)
}

// Events tells what happened around the exam of one pupil. The read is audited: it is about a child.
func (s *Service) Events(ctx context.Context, id, student value.ID) ([]d.SeatEvent, error) {
	_, _, pupils, err := s.open(ctx, id, false)
	if err != nil {
		return nil, err
	}
	if !slices.ContainsFunc(pupils, func(p Pupil) bool { return p.ID == student }) {
		return nil, d.ErrNotFound
	}
	var out []d.SeatEvent
	if err := s.Store.Within(ctx, false, func(tx Session) (e error) {
		out, e = tx.Events(ctx, id, student)
		return e
	}); err != nil {
		return nil, err
	}
	return out, s.School.Seen(ctx, "listExamSeatEvents", "people.student", []value.ID{student})
}

// BrowserFile is the settings file a school opens on its computers. It holds no secret and is the same for every exam.
func (s *Service) BrowserFile(ctx context.Context) ([]byte, error) {
	if _, err := s.School.Caller(ctx, ReadResults); err != nil {
		return nil, err
	}
	if err := s.School.LockedBrowser(ctx); err != nil {
		return nil, err
	}
	file, err := s.Browser.File()
	if err != nil {
		return nil, fmt.Errorf("make browser file: %w", err)
	}
	return file, nil
}
