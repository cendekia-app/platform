package application

import (
	"context"
	"slices"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/admission/internal/domain"
)

// Form is an application as the operator writes it down.
type Form struct {
	Child    d.Child
	Guardian d.Guardian
	Consent  bool
	Seen     []string
	Score    *int32
}

func (f Form) apply(a *d.Application, i d.Intake) error {
	a.Child, a.Guardian = f.Child, f.Guardian
	a.Seen = d.Unique(f.Seen)
	for _, doc := range a.Seen {
		if !i.Asks(doc) && !slices.Contains(i.LaterDocuments, doc) {
			return &d.FieldError{Field: "body.documentsSeen", Message: "Gelombang ini tidak meminta dokumen itu"}
		}
	}
	switch {
	case i.ScoredBySteps(): // the marks of the steps make the score
	case f.Score != nil && i.Order != d.ByScore:
		return &d.FieldError{Field: "body.score", Message: "Gelombang ini tidak memakai nilai"}
	default:
		a.Score = f.Score
	}
	return nil
}

// Applications lists the applications of a wave by number (FR-011).
func (s *Service) Applications(ctx context.Context, f Filter) ([]d.Application, d.Intake, error) {
	var out []d.Application
	var i d.Intake
	if _, err := s.School.Caller(ctx); err != nil {
		return nil, i, err
	}
	f.Today = s.today()
	err := s.Store.Within(ctx, false, func(q Session) error {
		var err error
		if i, err = one(q.Intakes(ctx, f.Intake, f.Today)); err != nil {
			return err
		}
		if out, err = q.Applications(ctx, f); err != nil {
			return err
		}
		return s.countOpen(ctx, q, i, out)
	})
	if err != nil {
		return nil, i, err
	}
	return out, i, s.School.Seen(ctx, "listApplications", applicationKind, ids(out))
}

// applicationKind names applications in the audit trail.
const applicationKind = "admission.application"

func ids(rows []d.Application) []value.ID {
	out := make([]value.ID, len(rows))
	for n, a := range rows {
		out[n] = a.ID
	}
	return out
}

// Application reads one application with its wave.
func (s *Service) Application(ctx context.Context, id value.ID) (d.Application, d.Intake, error) {
	var a d.Application
	var i d.Intake
	if _, err := s.School.Caller(ctx); err != nil {
		return a, i, err
	}
	err := s.Store.Within(ctx, false, func(q Session) error {
		var err error
		if a, err = q.Application(ctx, id); err != nil {
			return err
		}
		if i, err = one(q.Intakes(ctx, a.Intake, s.today())); err != nil {
			return err
		}
		a, err = s.withOpen(ctx, q, i, a)
		return err
	})
	if err != nil {
		return a, i, err
	}
	return a, i, s.School.Seen(ctx, "getApplication", applicationKind, []value.ID{id})
}

// Register adds a family that came to the counter (FR-003).
func (s *Service) Register(ctx context.Context, intake value.ID, f Form, key string) (d.Application, d.Intake, bool, error) {
	a := d.Application{ID: value.NewID(), Intake: intake, Status: d.Registered, Version: 1}
	var i d.Intake
	by, err := s.School.Caller(ctx)
	if err != nil {
		return a, i, false, err
	}
	hash, err := fingerprint([]any{intake, f})
	if err != nil {
		return a, i, false, err
	}
	replayed := false
	err = s.Store.Within(ctx, true, func(q Session) error {
		found, err := q.Replay(ctx, "application", by.Account, key, hash)
		if err != nil {
			return err
		}
		if i, err = q.Hold(ctx, intake, s.today()); err != nil {
			return err
		}
		if found != nil {
			replayed = true
			a, err = q.Application(ctx, *found)
			return err
		}
		if err := i.Accepts(s.today()); err != nil {
			return err
		}
		a.Made, a.ConsentAt = by, by.At
		if !f.Consent {
			return &d.FieldError{Field: "body.consent", Message: "Wali harus menyetujui pemakaian data untuk pendaftaran"}
		}
		if err := s.write(ctx, q, i, &a, f); err != nil {
			return err
		}
		if err := q.AddApplication(ctx, i, &a, key, hash); err != nil {
			return err
		}
		if i, err = one(q.Intakes(ctx, intake, s.today())); err != nil {
			return err
		}
		return q.Record(ctx, applicationChange("admission.application.create", a, ""))
	})
	return a, i, replayed, err
}

func (s *Service) write(ctx context.Context, q Session, i d.Intake, a *d.Application, f Form) error {
	if err := f.apply(a, i); err != nil {
		return err
	}
	if err := a.Check(s.today()); err != nil {
		return err
	}
	known, err := q.Known(ctx, i, *a, s.today())
	if err != nil {
		return err
	}
	if known {
		return d.ErrDuplicate
	}
	return nil
}

func applicationChange(action string, a d.Application, from d.Status) Change {
	fields := map[string]any{"number": a.Number, "status": a.Status, "documentsSeen": len(a.Seen)}
	if from != "" {
		fields["from"] = from
	}
	if a.Student != nil {
		fields["studentId"] = *a.Student
	}
	return Change{Action: action, Target: applicationKind, ID: a.ID, Fields: fields}
}

// edit holds the wave of an application, checks the version the caller read and applies fn.
func (s *Service) edit(ctx context.Context, id value.ID, version int32, fn func(q Session, i d.Intake, a *d.Application, by d.Person) error) (d.Application, d.Intake, error) {
	by, err := s.School.Caller(ctx)
	if err != nil {
		return d.Application{}, d.Intake{}, err
	}
	return s.editAs(ctx, by, id, version, fn)
}

// anyVersion edits an application as it stands: who records one result or picks one session does not hold the whole form.
const anyVersion = 0

func (s *Service) editAs(ctx context.Context, by d.Person, id value.ID, version int32, fn func(q Session, i d.Intake, a *d.Application, by d.Person) error) (d.Application, d.Intake, error) {
	var a d.Application
	var i d.Intake
	err := s.Store.Within(ctx, true, func(q Session) error {
		var err error
		if a, err = q.Application(ctx, id); err != nil {
			return err
		}
		if i, err = q.Hold(ctx, a.Intake, s.today()); err != nil {
			return err
		}
		// Read again under the wave's lock: another desk may have changed it meanwhile.
		if a, err = q.Application(ctx, id); err != nil {
			return err
		}
		if version != anyVersion && a.Version != version {
			return &d.VersionError{Current: a.Version}
		}
		if err := fn(q, i, &a, by); err != nil {
			return err
		}
		if i, err = one(q.Intakes(ctx, a.Intake, s.today())); err != nil {
			return err
		}
		if a, err = q.Application(ctx, id); err != nil {
			return err
		}
		a, err = s.withOpen(ctx, q, i, a)
		return err
	})
	return a, i, err
}

// UpdateApplication corrects the details, the originals seen or the score (FR-004).
func (s *Service) UpdateApplication(ctx context.Context, id value.ID, version int32, f Form) (d.Application, d.Intake, error) {
	return s.edit(ctx, id, version, func(q Session, i d.Intake, a *d.Application, _ d.Person) error {
		if err := a.Editable(); err != nil {
			return err
		}
		if err := s.write(ctx, q, i, a, f); err != nil {
			return err
		}
		if err := q.SaveApplication(ctx, *a); err != nil {
			return err
		}
		return q.Record(ctx, applicationChange("admission.application.review", *a, ""))
	})
}

func move(ctx context.Context, q Session, action string, a d.Application, e d.Event) error {
	if e.To == d.Withdrawn || e.To == d.Declined { // somebody else can have the place
		for _, x := range a.Sittings {
			if r := a.Result(x.Step); r != nil && r.Settles() {
				continue
			}
			if err := q.Seat(ctx, a.ID, x.Step, nil); err != nil {
				return err
			}
		}
	}
	if err := q.Move(ctx, a, e); err != nil {
		return err
	}
	return q.Record(ctx, applicationChange(action, a, e.From))
}

// Accept records that the family re-registered (FR-008).
func (s *Service) Accept(ctx context.Context, id value.ID, version int32) (d.Application, d.Intake, error) {
	return s.edit(ctx, id, version, func(q Session, _ d.Intake, a *d.Application, by d.Person) error {
		e, err := a.Accept(by)
		if err != nil {
			return err
		}
		return move(ctx, q, "admission.application.review", *a, e)
	})
}

// Withdraw ends an application the family gave up (FR-008).
func (s *Service) Withdraw(ctx context.Context, id value.ID, version int32, reason string) (d.Application, d.Intake, error) {
	return s.end(ctx, id, version, reason, "admission.application.review", (*d.Application).Withdraw)
}

// Decline is the principal's no (FR-007).
func (s *Service) Decline(ctx context.Context, id value.ID, version int32, reason string) (d.Application, d.Intake, error) {
	return s.end(ctx, id, version, reason, "admission.ranking.publish", (*d.Application).Decline)
}

func (s *Service) end(ctx context.Context, id value.ID, version int32, reason, action string, how func(*d.Application, d.Person, string) (d.Event, error)) (d.Application, d.Intake, error) {
	return s.edit(ctx, id, version, func(q Session, _ d.Intake, a *d.Application, by d.Person) error {
		clean, err := d.Reason(reason, "body.reason")
		if err != nil {
			return err
		}
		e, err := how(a, by, clean)
		if err != nil {
			return err
		}
		return move(ctx, q, action, *a, e)
	})
}
