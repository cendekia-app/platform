package application

import (
	"context"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/vocational/internal/domain"
)

// Service serves the staff of a school.
type Service struct {
	Store  Store
	School School
}

type Partners struct {
	Partners  []d.Partner
	Vacancies []d.Vacancy
	Today     value.Date
}

func (s *Service) Partners(ctx context.Context) (Partners, error) {
	me, err := s.School.Caller(ctx, ReadPartner)
	if err != nil {
		return Partners{}, err
	}
	out := Partners{Today: me.Today}
	err = s.Store.Within(ctx, func(tx Session) (err error) {
		if out.Partners, err = tx.Partners(ctx); err != nil {
			return err
		}
		out.Vacancies, err = tx.Vacancies(ctx)
		return err
	})
	return out, err
}

// SavePartner adds a partner, or changes the one with p.ID at version p.Version (FR-001).
func (s *Service) SavePartner(ctx context.Context, p d.Partner) (d.Partner, error) {
	if _, err := s.School.Caller(ctx, ManagePartner); err != nil {
		return p, err
	}
	p, err := p.Clean()
	if err != nil {
		return p, err
	}
	action := "vocational.partner.update"
	if p.Version++; p.Version == 1 {
		p.ID, action = value.NewID(), "vocational.partner.create"
	}
	return p, s.Store.Within(ctx, func(tx Session) error {
		if err := tx.SavePartner(ctx, p); err != nil {
			return err
		}
		return tx.Record(ctx, Change{Action: action, Target: "vocational.partner", ID: p.ID, Fields: map[string]any{"kind": p.Kind, "archived": p.Archived}})
	})
}

// SaveVacancy publishes a vacancy, or changes the one with v.ID at version v.Version (FR-002).
func (s *Service) SaveVacancy(ctx context.Context, v d.Vacancy) (d.Vacancy, error) {
	me, err := s.School.Caller(ctx, ManagePartner)
	if err != nil {
		return v, err
	}
	if v, err = v.Clean(); err != nil {
		return v, err
	}
	action := "vocational.vacancy.update"
	err = s.Store.Within(ctx, func(tx Session) error {
		if v.Version++; v.Version == 1 {
			if v.Until.Before(me.Today) {
				return &d.FieldError{Field: "body.until", Message: "Hari terakhir melamar sudah lewat"}
			}
			v.ID, action = value.NewID(), "vocational.vacancy.create"
		} else {
			old, err := tx.Vacancy(ctx, v.ID)
			if err != nil {
				return err
			}
			v.Partner = old.Partner
		}
		p, err := tx.Partner(ctx, v.Partner)
		if err != nil {
			return err
		}
		if p.Archived && v.Version == 1 {
			return &d.FieldError{Field: "body.partnerId", Message: "Mitra ini sudah diarsipkan"}
		}
		if err := tx.SaveVacancy(ctx, v); err != nil {
			return err
		}
		return tx.Record(ctx, Change{Action: action, Target: "vocational.vacancy", ID: v.ID, Fields: map[string]any{"partner": v.Partner.String(), "until": v.Until.String(), "closed": v.Closed}})
	})
	return v, err
}
