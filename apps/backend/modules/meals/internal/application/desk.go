package application

import (
	"context"
	"errors"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/meals/internal/domain"
)

var (
	ErrAccount    = errors.New("staff record required")
	ErrOff        = errors.New("meals unavailable")
	ErrRestricted = errors.New("restricted meal service")
	ErrMissing    = errors.New("unknown meal")
	ErrConflict   = errors.New("different meal command")
)

type Stale struct{ Current int32 }

func (e *Stale) Error() string { return "the menu changed" }

type Caller struct {
	Account, Staff value.ID
	Day            value.Date
	Now            time.Time
}
type Pupil struct {
	ID   value.ID
	Name string
}
type School interface {
	Caller(context.Context, string) (Caller, error)
	Classes(context.Context, value.Date, []d.ClassPortions) (map[value.ID]string, error)
	Enrolled(context.Context, value.ID, value.Date) ([]Pupil, error)
	Seen(context.Context, string, string, []value.ID) error
}
type Store interface {
	Week(context.Context, value.Date) ([]d.MealService, error)
	Within(context.Context, bool, func(Session) error) error
}
type Session interface {
	Current(context.Context, value.ID) (d.MealService, error)
	Allergies(context.Context, []value.ID) (map[value.ID]string, error)
	Retry(context.Context, string, []byte, time.Time) (d.MealSaved, bool, error)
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
	Meal        d.MealService
	Caller      Caller
	Key, Action string
	Digest      []byte
}

func (s Service) Week(ctx context.Context, raw string) (d.MealWeek, error) {
	by, err := s.School.Caller(ctx, ListMealWeek)
	out := d.MealWeek{Today: by.Day, Me: by.Staff}
	if err != nil {
		return out, err
	}
	day := by.Day
	if raw != "" {
		day, err = value.ParseDate(raw)
		if err != nil {
			return out, d.ErrInvalid
		}
	}
	out.Start = d.Monday(day)
	out.Items, err = s.Store.Week(ctx, out.Start)
	if err != nil {
		return out, err
	}
	ids := make([]value.ID, 0, len(out.Items))
	for _, item := range out.Items {
		ids = append(ids, item.ID)
	}
	return out, s.School.Seen(ctx, "listMealWeek", "meals.serving", ids)
}

func (s Service) Check(ctx context.Context, id, group value.ID) (d.AllergyCheck, error) {
	var out d.AllergyCheck
	by, err := s.School.Caller(ctx, ReadMealAllergies)
	if err != nil {
		return out, err
	}
	var pupils []Pupil
	var answers map[value.ID]string
	err = s.Store.Within(ctx, false, func(tx Session) error {
		meal, e := tx.Current(ctx, id)
		if e != nil {
			return e
		}
		if meal.Duty != by.Staff || !meal.NeedsCheck(by.Day, group) {
			return ErrRestricted
		}
		pupils, e = s.School.Enrolled(ctx, group, by.Day)
		if e != nil {
			return e
		}
		if len(pupils) > 200 {
			return ErrRestricted
		}
		ids := make([]value.ID, 0, len(pupils))
		for _, p := range pupils {
			ids = append(ids, p.ID)
		}
		answers, e = tx.Allergies(ctx, ids)
		return e
	})
	if err != nil {
		return out, err
	}
	out.Pupils = []d.MealPupil{}
	ids := []value.ID{}
	for _, p := range pupils {
		answer, ok := answers[p.ID]
		if !ok {
			out.Unavailable++
			continue
		}
		out.Pupils = append(out.Pupils, d.MealPupil{Name: p.Name, Allergy: answer})
		ids = append(ids, p.ID)
	}
	if err = s.School.Seen(ctx, "readMealAllergies", "meals.serving", []value.ID{id}); err != nil {
		return d.AllergyCheck{}, err
	}
	if err = s.School.Seen(ctx, "readMealAllergies", "people.student_biodata", ids); err != nil {
		return d.AllergyCheck{}, err
	}
	return out, nil
}
