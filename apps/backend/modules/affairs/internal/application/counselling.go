package application

import (
	"context"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/affairs/internal/domain"
)

// noteTarget names notes in the read log. The pupil stays out of it: that a pupil sees the counsellor is itself confidential.
const noteTarget = "affairs.counselling_note"

// Talk is a pupil in the counsellor's list.
type Talk struct {
	Counselled
	Pupil Pupil
	Class Class
}

// Counselled lists the pupils with notes, the latest meeting first.
func (s *Service) Counselled(ctx context.Context) ([]Talk, error) {
	me, err := s.School.Counsellor(ctx)
	if err != nil {
		return nil, err
	}
	var rows []Counselled
	if err := s.Store.Confidential(ctx, false, func(tx Counselling) (e error) {
		rows, e = tx.Counselled(ctx)
		return e
	}); err != nil {
		return nil, err
	}
	students, notes := make([]value.ID, len(rows)), make([]value.ID, len(rows))
	for i, r := range rows {
		students[i], notes[i] = r.Latest.Student, r.Latest.ID
	}
	pupils, err := s.School.PupilsByID(ctx, students)
	if err != nil {
		return nil, err
	}
	classes, err := s.School.Placements(ctx, me.Today)
	if err != nil {
		return nil, err
	}
	out := make([]Talk, len(rows))
	for i, r := range rows {
		out[i] = Talk{Counselled: r, Pupil: pupils[r.Latest.Student], Class: classes[r.Latest.Student]}
	}
	return out, s.School.Seen(ctx, "listCounselled", noteTarget, notes)
}

// File is everything counsellors wrote about one pupil, the latest meeting first.
type File struct {
	Me    value.ID
	Pupil Pupil
	Class Class
	Notes []d.Note
}

// Counselling opens the notes about the pupil of one note.
func (s *Service) Counselling(ctx context.Context, note value.ID) (File, error) {
	me, err := s.School.Counsellor(ctx)
	if err != nil {
		return File{}, err
	}
	out := File{Me: me.Staff}
	if err := s.Store.Confidential(ctx, false, func(tx Counselling) error {
		first, err := tx.Note(ctx, note, false)
		if err != nil {
			return err
		}
		out.Notes, err = tx.Notes(ctx, first.Student)
		return err
	}); err != nil {
		return out, err
	}
	student, ids := out.Notes[0].Student, make([]value.ID, len(out.Notes))
	for i, n := range out.Notes {
		ids[i] = n.ID
	}
	pupils, err := s.School.PupilsByID(ctx, []value.ID{student})
	if err != nil {
		return out, err
	}
	classes, err := s.School.Placements(ctx, me.Today)
	if err != nil {
		return out, err
	}
	out.Pupil, out.Class = pupils[student], classes[student]
	return out, s.School.Seen(ctx, "getCounselling", noteTarget, ids)
}

// AddNote writes a note and opens the pupil's file.
func (s *Service) AddNote(ctx context.Context, key string, n d.Note) (File, bool, error) {
	me, err := s.School.Counsellor(ctx)
	if err != nil {
		return File{}, false, err
	}
	if n, err = n.Clean(me.Today); err != nil {
		return File{}, false, err
	}
	pupils, err := s.School.PupilsByID(ctx, []value.ID{n.Student})
	if err != nil {
		return File{}, false, err
	}
	if _, ok := pupils[n.Student]; !ok {
		return File{}, false, d.ErrNotFound
	}
	n.ID, n.Counsellor, n.CreatedAt, n.Version = value.NewID(), me.Staff, me.At, 1
	replay := false
	err = s.Store.Confidential(ctx, true, func(tx Counselling) error {
		id, added, err := tx.AddNote(ctx, n, key)
		if err != nil {
			return err
		}
		if added {
			return tx.Record(ctx, Change{Action: "affairs.counselling.create", Target: noteTarget, ID: id})
		}
		replay = true
		first, err := tx.Note(ctx, id, false)
		if err == nil && first.Version == 1 && (first.Student != n.Student || first.HeldOn != n.HeldOn) {
			err = d.ErrKeyReused
		}
		n = first
		return err
	})
	if err != nil {
		return File{}, false, err
	}
	out, err := s.Counselling(ctx, n.ID)
	return out, replay, err
}

// SaveNote changes a note of the caller. Its pupil stays.
func (s *Service) SaveNote(ctx context.Context, version int32, n d.Note) (File, error) {
	me, err := s.School.Counsellor(ctx)
	if err != nil {
		return File{}, err
	}
	if n, err = n.Clean(me.Today); err != nil {
		return File{}, err
	}
	err = s.Store.Confidential(ctx, true, func(tx Counselling) error {
		old, err := tx.Note(ctx, n.ID, true)
		switch {
		case err != nil:
			return err
		case old.Counsellor != me.Staff:
			return d.ErrNotFound
		case old.Version != version:
			return &d.VersionError{Current: old.Version}
		}
		n.Version = old.Version + 1
		if err := tx.SaveNote(ctx, n); err != nil {
			return err
		}
		return tx.Record(ctx, Change{Action: "affairs.counselling.update", Target: noteTarget, ID: n.ID})
	})
	if err != nil {
		return File{}, err
	}
	return s.Counselling(ctx, n.ID)
}
