package application

import (
	"context"
	"strings"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/course/internal/domain"
)

// Service serves the staff of a unit.
type Service struct {
	School School
	Store  Store
}

type Catalogue struct {
	Programmes    []d.Programme
	Accreditation d.Accreditation
}

func (s *Service) Programmes(ctx context.Context) (Catalogue, error) {
	var out Catalogue
	if _, err := s.School.Caller(ctx, ReadCohort); err != nil {
		return out, err
	}
	err := s.Store.Within(ctx, func(tx Session) (err error) {
		if out.Programmes, err = tx.Programmes(ctx); err != nil {
			return err
		}
		out.Accreditation, err = tx.Accreditation(ctx)
		return err
	})
	return out, err
}

// office admits only somebody whose permission covers the whole unit.
func (s *Service) office(ctx context.Context, permission string) (Caller, error) {
	me, err := s.School.Caller(ctx, permission)
	if err == nil && !me.All {
		err = d.ErrNotFound
	}
	return me, err
}

// SaveProgramme makes a programme, or changes the one with p.ID at version p.Version (FR-001).
func (s *Service) SaveProgramme(ctx context.Context, p d.Programme) (d.Programme, error) {
	if _, err := s.office(ctx, ManageProgramme); err != nil {
		return p, err
	}
	action := "course.programme.update"
	err := s.Store.Within(ctx, func(tx Session) error {
		var before []d.Material
		if p.Version == 0 {
			p.ID, action = value.NewID(), "course.programme.create"
		} else {
			old, err := tx.Programme(ctx, p.ID)
			if err != nil {
				return err
			}
			if before = old.Materials; old.Kind != p.Kind {
				return &d.FieldError{Field: "body.kind", Message: "Jenis program tidak bisa diubah. Buat program baru"}
			}
		}
		var err error
		if p, err = p.Clean(before); err != nil {
			return err
		}
		p.Version++
		if err := tx.SaveProgramme(ctx, p); err != nil {
			return err
		}
		return tx.Record(ctx, Change{Action: action, Target: "course.programme", ID: p.ID, Fields: map[string]any{"kind": p.Kind, "materials": len(p.Materials), "pass": p.Pass, "share": p.Share, "archived": p.Archived}})
	})
	return p, err
}

// SetAccreditation records what lets the school issue competency certificates (FR-002).
func (s *Service) SetAccreditation(ctx context.Context, a d.Accreditation) error {
	me, err := s.office(ctx, ManageAccreditation)
	if err != nil {
		return err
	}
	if a.Number = strings.TrimSpace(a.Number); a.Number == "" {
		return &d.FieldError{Field: "body.number", Message: "Isi nomor akreditasi"}
	}
	a.Version++
	return s.Store.Within(ctx, func(tx Session) error {
		if err := tx.SaveAccreditation(ctx, a, me.Account, me.At); err != nil {
			return err
		}
		return tx.Record(ctx, Change{Action: "course.accreditation.update", Target: "course.accreditation", ID: me.Account, Fields: map[string]any{"until": a.Until.String()}})
	})
}
