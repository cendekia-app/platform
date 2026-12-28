package application

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/admission/internal/domain"
)

// Plan is a wave as the operator writes it.
type Plan struct {
	Name            string
	Year, Grade     value.ID
	OpensOn, EndsOn value.Date
	Seats           int32
	Order           d.Order
	Audience        d.Audience
	Documents       []string
	Later           []string // papers asked at re-registration
	Track           string
	Form            d.Form
	Language        string
	Information     string
	Steps           []d.Step
}

func fingerprint(v any) (string, error) {
	b, err := json.Marshal(v)
	if err != nil {
		return "", fmt.Errorf("admission request: %w", err)
	}
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:]), nil
}

func (p Plan) apply(i *d.Intake, year d.Year) {
	i.Name, i.Year, i.OpensOn, i.EndsOn, i.Seats, i.Order, i.Audience, i.Documents = p.Name, year, p.OpensOn, p.EndsOn, p.Seats, p.Order, p.Audience, p.Documents
	i.LaterDocuments, i.Track, i.Form, i.Language, i.Information = p.Later, p.Track, p.Form, p.Language, p.Information
	i.Steps = p.Steps
}

// Intakes lists the unit's waves, newest first. A zero ID lists them all.
func (s *Service) Intakes(ctx context.Context, id value.ID) ([]d.Intake, error) {
	if _, err := s.School.Caller(ctx); err != nil {
		return nil, err
	}
	var out []d.Intake
	err := s.Store.Within(ctx, false, func(q Session) error {
		var err error
		out, err = q.Intakes(ctx, id, s.today())
		return err
	})
	if err == nil && id != (value.ID{}) && len(out) == 0 {
		err = d.ErrNotFound
	}
	return out, err
}

// CreateIntake saves a draft wave (FR-001).
func (s *Service) CreateIntake(ctx context.Context, p Plan, key string) (d.Intake, bool, error) {
	by, err := s.School.Caller(ctx)
	if err != nil {
		return d.Intake{}, false, err
	}
	hash, err := fingerprint(p)
	if err != nil {
		return d.Intake{}, false, err
	}
	i := d.Intake{ID: value.NewID(), Status: d.IntakeDraft, Version: 1, Made: by}
	replayed := false
	err = s.Store.Within(ctx, true, func(q Session) error {
		found, err := q.Replay(ctx, "intake", by.Account, key, hash)
		if err != nil {
			return err
		}
		if found != nil {
			replayed = true
			i, err = one(q.Intakes(ctx, *found, s.today()))
			return err
		}
		year, err := s.School.Year(ctx, p.Year, p.Grade)
		if err != nil {
			return err
		}
		p.apply(&i, year)
		if err := s.check(ctx, q, &i); err != nil {
			return err
		}
		if err := q.AddIntake(ctx, i, key, hash); err != nil {
			return err
		}
		return q.Record(ctx, intakeChange("admission.intake.create", i))
	})
	return i, replayed, err
}

// check refuses a wave that cannot run. A wave for own pupils needs a school that takes part in central admissions (0057/BR-005).
func (s *Service) check(ctx context.Context, q Session, i *d.Intake) error {
	if err := i.Check(s.today(), s.catalogue()); err != nil || i.Audience == d.Everyone {
		return err
	}
	unit, err := unitOf(ctx)
	if err != nil {
		return err
	}
	if err := s.School.Central(ctx, unit); err != nil {
		return err
	}
	page, err := q.Portal(ctx)
	if err == nil && page.Address == "" {
		err = &d.FieldError{Field: "body.audience", Message: "Simpan alamat halaman pendaftaran sekolah dulu"}
	}
	return err
}

func one(rows []d.Intake, err error) (d.Intake, error) {
	if err != nil {
		return d.Intake{}, err
	}
	if len(rows) == 0 {
		return d.Intake{}, d.ErrNotFound
	}
	return rows[0], nil
}

func intakeChange(action string, i d.Intake) Change {
	return Change{Action: action, Target: "admission.intake", ID: i.ID, Fields: map[string]any{
		"status": i.Status, "seats": i.Seats, "order": i.Order, "audience": i.Audience, "opensOn": i.OpensOn, "endsOn": i.EndsOn,
	}}
}

// change holds a wave, checks the version the caller read, applies fn and saves the wave as its next version.
func (s *Service) change(ctx context.Context, id value.ID, version int32, fn func(q Session, i *d.Intake, by d.Person) error) (d.Intake, error) {
	by, err := s.School.Caller(ctx)
	if err != nil {
		return d.Intake{}, err
	}
	var i d.Intake
	err = s.Store.Within(ctx, true, func(q Session) error {
		if i, err = q.Hold(ctx, id, s.today()); err != nil {
			return err
		}
		if i.Version != version {
			return &d.VersionError{Current: i.Version}
		}
		if err := fn(q, &i, by); err != nil {
			return err
		}
		if err := q.SaveIntake(ctx, i); err != nil {
			return err
		}
		i, err = one(q.Intakes(ctx, id, s.today()))
		return err
	})
	return i, err
}

// UpdateIntake rewrites a draft (FR-001). An open wave keeps its seats, order and documents.
func (s *Service) UpdateIntake(ctx context.Context, id value.ID, version int32, p Plan) (d.Intake, error) {
	return s.change(ctx, id, version, func(q Session, i *d.Intake, by d.Person) error {
		if i.Status != d.IntakeDraft {
			return d.ErrIntakeState
		}
		year, err := s.School.Year(ctx, p.Year, p.Grade)
		if err != nil {
			return err
		}
		p.apply(i, year)
		i.Made = by // whoever wrote the wave last cannot open it (BR-002)
		if err := s.check(ctx, q, i); err != nil {
			return err
		}
		return q.Record(ctx, intakeChange("admission.intake.update", *i))
	})
}

// OpenIntake starts registration (FR-002).
func (s *Service) OpenIntake(ctx context.Context, id value.ID, version int32) (d.Intake, error) {
	return s.change(ctx, id, version, func(q Session, i *d.Intake, by d.Person) error {
		year, err := s.School.Year(ctx, i.Year.ID, i.Year.Grade)
		if err != nil {
			return err
		}
		i.Year = year
		if err := i.Open(by, s.catalogue()); err != nil {
			return err
		}
		return q.Record(ctx, intakeChange("admission.intake.publish", *i))
	})
}

// CloseIntake stops registration.
func (s *Service) CloseIntake(ctx context.Context, id value.ID, version int32) (d.Intake, error) {
	return s.change(ctx, id, version, func(q Session, i *d.Intake, by d.Person) error {
		if err := i.Close(by); err != nil {
			return err
		}
		return q.Record(ctx, intakeChange("admission.intake.publish", *i))
	})
}
