package application

import (
	"context"
	"maps"
	"slices"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/exam/internal/domain"
)

// AddFile keeps a picture or a sound for the caller's questions.
func (s *Service) AddFile(ctx context.Context, data []byte) (d.File, error) {
	me, _, err := s.writer(ctx, ReadQuestions)
	if err != nil {
		return d.File{}, err
	}
	file, err := d.NewFile(data)
	if err != nil {
		return file, err
	}
	file.ID = value.NewID()
	err = s.Store.Within(ctx, true, func(tx Session) error {
		if err := tx.AddFile(ctx, me.Staff, &file); err != nil {
			return err
		}
		return tx.Record(ctx, Change{Action: "exam.file.create", Target: "exam.file", ID: file.ID, Fields: map[string]any{"mediaType": file.Type}})
	})
	return file, err
}

// File hands out a file of the school's questions. It holds no pupil's data.
func (s *Service) File(ctx context.Context, id value.ID) (d.File, error) {
	if _, err := s.School.Caller(ctx, ReadQuestions); err != nil {
		return d.File{}, err
	}
	var out d.File
	err := s.Store.Within(ctx, false, func(tx Session) (e error) {
		out, e = tx.File(ctx, id)
		return e
	})
	return out, err
}

// checkFiles refuses a question whose pictures or sounds the school does not have.
func checkFiles(ctx context.Context, tx Session, c d.Content) error {
	wanted := c.Files()
	if len(wanted) == 0 {
		return nil
	}
	types, err := tx.FileTypes(ctx, slices.Collect(maps.Keys(wanted)))
	if err != nil {
		return err
	}
	return c.CheckFiles(types)
}
