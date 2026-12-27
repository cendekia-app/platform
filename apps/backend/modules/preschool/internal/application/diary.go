package application

import (
	"context"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/preschool/internal/domain"
)

// Diary is the day of a class with the names of its children.
type Diary struct {
	d.ClassDay
	ClassName string
	Pupils    []Named
	Today     value.Date
	Mine      bool // the caller may write it now
}

// Diary opens the day of a class. A day nobody wrote has version 0.
func (s *Service) Diary(ctx context.Context, class value.ID, day value.Date) (Diary, error) {
	me, c, err := s.class(ctx, class, ReadDiary)
	if err != nil {
		return Diary{}, err
	}
	if day.IsZero() {
		day = me.Today
	}
	out := Diary{ClassName: c.Name, Today: me.Today}
	if out.Pupils, err = s.School.Pupils(ctx, class, day); err != nil {
		return out, err
	}
	if err := s.Store.Within(ctx, func(tx Session) (err error) {
		out.ClassDay, err = tx.ClassDay(ctx, class, day)
		return err
	}); err != nil {
		return out, err
	}
	writer, err := s.School.Caller(ctx, WriteDiary)
	if err != nil {
		return out, err
	}
	out.Mine = writer.reaches(class) && d.CanWrite(day, me.Today)
	return out, s.School.Seen(ctx, "getClassDiary", ids(out.Pupils))
}

// DiaryText is what the teacher sends in.
type DiaryText struct {
	Activity string
	Notes    []d.ChildNote
	Send     bool
}

// SaveDiary writes the day of a class, and sends it to the guardians when asked (FR-010, FR-011).
func (s *Service) SaveDiary(ctx context.Context, class value.ID, day value.Date, version int32, text DiaryText) (Diary, error) {
	me, c, err := s.class(ctx, class, WriteDiary)
	if err != nil {
		return Diary{}, err
	}
	if !d.CanWrite(day, me.Today) {
		return Diary{}, d.ErrDayClosed
	}
	out := Diary{ClassName: c.Name, Today: me.Today, Mine: true}
	if out.Pupils, err = s.School.Pupils(ctx, class, day); err != nil {
		return out, err
	}
	err = s.Store.Within(ctx, func(tx Session) error {
		current, err := tx.ClassDay(ctx, class, day)
		if err != nil {
			return err
		}
		if current.Version != version {
			return &d.VersionError{Current: current.Version}
		}
		if out.ClassDay, err = current.Write(text.Activity, text.Notes, ids(out.Pupils), text.Send, me.At); err != nil {
			return err
		}
		if out.Version == 1 {
			out.ID = value.NewID()
		}
		if err := tx.SaveClassDay(ctx, out.ClassDay, me.Account); err != nil {
			return err
		}
		return tx.Record(ctx, Change{Action: "preschool.diary.update", Target: "roster.class_group", ID: class, Fields: map[string]any{"day": day.String(), "sent": out.Sent != nil}})
	})
	return out, err
}
