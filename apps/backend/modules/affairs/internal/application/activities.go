package application

import (
	"context"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/affairs/internal/domain"
)

// Won is an achievement with the names of its pupils.
type Won struct {
	d.Achievement
	Names   map[value.ID]Pupil
	CanEdit bool
}

type WonPage struct {
	Items []Won
	More  bool
}

func (s *Service) named(ctx context.Context, me Person, rows []d.Achievement) ([]Won, error) {
	var ids []value.ID
	for _, a := range rows {
		for _, p := range a.Pupils {
			ids = append(ids, p.Student)
		}
	}
	names, err := s.School.PupilsByID(ctx, ids)
	if err != nil {
		return nil, err
	}
	out := make([]Won, len(rows))
	for i, a := range rows {
		out[i] = Won{Achievement: a, Names: names, CanEdit: owns(me, a)}
	}
	return out, nil
}

func owns(me Person, a d.Achievement) bool {
	return me.Staff != (value.ID{}) && (me.All || a.RecordedBy == me.Staff)
}

// Achievements lists what pupils achieved, newest entry first.
func (s *Service) Achievements(ctx context.Context, before value.ID, limit int) (WonPage, error) {
	if _, err := s.School.Caller(ctx, readAchievements); err != nil {
		return WonPage{}, err
	}
	me, err := s.School.Caller(ctx, writeAchievements)
	if err != nil {
		return WonPage{}, err
	}
	var rows []d.Achievement
	if err := s.Store.Achievements(ctx, false, func(tx Achievements) (e error) {
		rows, e = tx.AchievementsPage(ctx, before, limit+1)
		return e
	}); err != nil {
		return WonPage{}, err
	}
	out := WonPage{More: len(rows) > limit}
	out.Items, err = s.named(ctx, me, rows[:min(limit, len(rows))])
	return out, err
}

// achievers checks the pupils and keeps the class of the day. A pupil without a class then gets an empty one.
func (s *Service) achievers(ctx context.Context, a d.Achievement, students []value.ID) ([]d.Achiever, error) {
	known, err := s.School.PupilsByID(ctx, students)
	if err != nil {
		return nil, err
	}
	classes, err := s.School.Placements(ctx, a.AchievedOn)
	if err != nil {
		return nil, err
	}
	out := make([]d.Achiever, len(students))
	for i, id := range students {
		if _, ok := known[id]; !ok {
			return nil, d.ErrNotFound
		}
		out[i] = d.Achiever{Student: id, ClassName: classes[id].Name}
	}
	return out, nil
}

func (s *Service) prepare(ctx context.Context, a d.Achievement, students []value.ID) (Person, d.Achievement, error) {
	me, err := s.writer(ctx, writeAchievements)
	if err != nil {
		return me, a, err
	}
	if a, err = a.Clean(me.Today); err != nil {
		return me, a, err
	}
	a.Pupils, err = s.achievers(ctx, a, students)
	return me, a, err
}

func (s *Service) won(ctx context.Context, me Person, a d.Achievement) (Won, error) {
	out, err := s.named(ctx, me, []d.Achievement{a})
	if err != nil {
		return Won{}, err
	}
	return out[0], nil
}

// AddAchievement records what one or more pupils achieved.
func (s *Service) AddAchievement(ctx context.Context, key string, a d.Achievement, students []value.ID) (Won, bool, error) {
	me, a, err := s.prepare(ctx, a, students)
	if err != nil {
		return Won{}, false, err
	}
	a.ID, a.RecordedBy, a.CreatedAt, a.Version = value.NewID(), me.Staff, me.At, 1
	replay := false
	err = s.Store.Achievements(ctx, true, func(tx Achievements) error {
		id, added, err := tx.AddAchievement(ctx, a, key)
		if err != nil {
			return err
		}
		if added {
			return tx.Record(ctx, Change{Action: "affairs.achievement.create", Target: "affairs.achievement", ID: id, Fields: map[string]any{"pupils": len(students)}})
		}
		replay = true
		first, err := tx.Achievement(ctx, id, false)
		if err == nil && first.Version == 1 && first.Title != a.Title {
			err = d.ErrKeyReused
		}
		a = first
		return err
	})
	if err != nil {
		return Won{}, false, err
	}
	out, err := s.won(ctx, me, a)
	return out, replay, err
}

// locked reads an achievement for a write at the version the caller read.
func locked(ctx context.Context, tx Achievements, me Person, id value.ID, version int32) (d.Achievement, error) {
	old, err := tx.Achievement(ctx, id, true)
	switch {
	case err != nil:
		return old, err
	case !owns(me, old):
		return old, d.ErrNotFound
	case old.Version != version:
		return old, &d.VersionError{Current: old.Version}
	}
	return old, nil
}

// SaveAchievement corrects an entry of the caller, or any entry for the office and the principal.
func (s *Service) SaveAchievement(ctx context.Context, version int32, a d.Achievement, students []value.ID) (Won, error) {
	me, a, err := s.prepare(ctx, a, students)
	if err != nil {
		return Won{}, err
	}
	err = s.Store.Achievements(ctx, true, func(tx Achievements) error {
		old, err := locked(ctx, tx, me, a.ID, version)
		if err != nil {
			return err
		}
		a.RecordedBy, a.CreatedAt, a.Version = old.RecordedBy, old.CreatedAt, old.Version+1
		if err := tx.SaveAchievement(ctx, a); err != nil {
			return err
		}
		return tx.Record(ctx, Change{Action: "affairs.achievement.update", Target: "affairs.achievement", ID: a.ID, Fields: map[string]any{"pupils": len(students)}})
	})
	if err != nil {
		return Won{}, err
	}
	return s.won(ctx, me, a)
}

// DiscardAchievement removes an entry.
func (s *Service) DiscardAchievement(ctx context.Context, id value.ID, version int32) error {
	me, err := s.writer(ctx, writeAchievements)
	if err != nil {
		return err
	}
	return s.Store.Achievements(ctx, true, func(tx Achievements) error {
		if _, err := locked(ctx, tx, me, id, version); err != nil {
			return err
		}
		if err := tx.RemoveAchievement(ctx, id); err != nil {
			return err
		}
		return tx.Record(ctx, Change{Action: "affairs.achievement.discard", Target: "affairs.achievement", ID: id})
	})
}
