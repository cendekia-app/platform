package application

import (
	"context"
	"regexp"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/admission/internal/domain"
)

const submissionKind = "admission.submission"

// Sent is a submission as the office opens it.
type Sent struct {
	Submission d.Submission
	Intake     d.Intake
	Double     bool              // the child may already have applied
	Links      map[string]string // a photo by document, opened for a short time
}

var addressPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{1,38}[a-z0-9]$`)

// caller is the staff member once the unit also takes families online.
func (s *Service) caller(ctx context.Context) (d.Person, error) {
	by, err := s.School.Caller(ctx)
	if err != nil {
		return by, err
	}
	unit, err := unitOf(ctx)
	if err != nil {
		return by, err
	}
	return by, s.School.Online(ctx, unit)
}

// Portal reads the unit's page. It is empty until somebody saved it.
func (s *Service) Portal(ctx context.Context) (d.Portal, error) {
	var out d.Portal
	if _, err := s.caller(ctx); err != nil {
		return out, err
	}
	err := s.Store.Within(ctx, false, func(q Session) error {
		var err error
		out, err = q.Portal(ctx)
		return err
	})
	return out, err
}

// SavePortal gives the page its address and opens or closes it (0039/FR-001).
func (s *Service) SavePortal(ctx context.Context, address string, published bool) (d.Portal, error) {
	out := d.Portal{Address: address, Published: published}
	if _, err := s.caller(ctx); err != nil {
		return out, err
	}
	if !addressPattern.MatchString(address) {
		return out, &d.FieldError{Field: "body.address", Message: "Pakai 3 sampai 40 huruf kecil, angka, atau tanda hubung"}
	}
	var err error
	if out.UnitName, err = s.School.UnitName(ctx); err != nil {
		return out, err
	}
	if out.Unit, err = unitOf(ctx); err != nil {
		return out, err
	}
	err = s.Store.Within(ctx, true, func(q Session) error {
		if err := q.SavePortal(ctx, out); err != nil {
			return err
		}
		return q.Record(ctx, Change{Action: "admission.portal.update", Target: "admission.portal", ID: out.Unit, Fields: map[string]any{"address": address, "published": published}})
	})
	return out, err
}

// Submissions lists what families sent for a wave, oldest first.
func (s *Service) Submissions(ctx context.Context, intake value.ID) ([]d.Submission, error) {
	if _, err := s.caller(ctx); err != nil {
		return nil, err
	}
	var out []d.Submission
	err := s.Store.Within(ctx, false, func(q Session) error {
		if _, err := one(q.Intakes(ctx, intake, s.today())); err != nil {
			return err
		}
		var err error
		out, err = q.Submissions(ctx, intake)
		return err
	})
	if err != nil {
		return nil, err
	}
	seen := make([]value.ID, len(out))
	for n, x := range out {
		seen[n] = x.ID
	}
	return out, s.School.Seen(ctx, "listSubmissions", submissionKind, seen)
}

// Submission opens one with its photos (0039/FR-006).
func (s *Service) Submission(ctx context.Context, id value.ID) (Sent, error) {
	if _, err := s.caller(ctx); err != nil {
		return Sent{}, err
	}
	var out Sent
	err := s.Store.Within(ctx, false, func(q Session) error {
		var err error
		out, err = s.sent(ctx, q, id)
		return err
	})
	if err != nil {
		return out, err
	}
	if out.Links, err = s.links(ctx, out.Submission); err != nil {
		return out, err
	}
	return out, s.School.Seen(ctx, "getSubmission", submissionKind, []value.ID{id})
}

func (s *Service) sent(ctx context.Context, q Session, id value.ID) (Sent, error) {
	var out Sent
	var err error
	if out.Submission, err = q.Submission(ctx, id); err != nil {
		return out, err
	}
	if out.Intake, err = one(q.Intakes(ctx, out.Submission.Intake, s.today())); err != nil {
		return out, err
	}
	if out.Submission.Undecided() != nil || out.Submission.Erased {
		return out, nil
	}
	if out.Double, err = q.Known(ctx, out.Intake, d.Application{Child: out.Submission.Child}, s.today()); err != nil || out.Double {
		return out, err
	}
	out.Double, err = q.Twin(ctx, out.Submission)
	return out, err
}

func (s *Service) links(ctx context.Context, x d.Submission) (map[string]string, error) {
	out := make(map[string]string, len(x.Photos))
	if len(x.Photos) == 0 {
		return out, nil
	}
	unit, err := unitOf(ctx)
	if err != nil {
		return nil, err
	}
	if s.Photos == nil {
		return nil, d.ErrUnavailable
	}
	for _, document := range x.Photos {
		if out[document], err = s.Photos.Link(ctx, unit, x.ID, document); err != nil {
			return nil, err
		}
	}
	return out, nil
}

// work holds the wave of a submission, checks the version the operator read and applies fn.
func (s *Service) work(ctx context.Context, id value.ID, version int32, fn func(q Session, i d.Intake, x *d.Submission, by d.Person) error) (Sent, error) {
	by, err := s.caller(ctx)
	if err != nil {
		return Sent{}, err
	}
	var out Sent
	err = s.Store.Within(ctx, true, func(q Session) error {
		x, err := q.Submission(ctx, id)
		if err != nil {
			return err
		}
		i, err := q.Hold(ctx, x.Intake, s.today())
		if err != nil {
			return err
		}
		if x, err = q.Submission(ctx, id); err != nil {
			return err
		}
		if x.Version != version {
			return &d.VersionError{Current: x.Version}
		}
		if err := fn(q, i, &x, by); err != nil {
			return err
		}
		out, err = s.sent(ctx, q, id)
		return err
	})
	if err != nil {
		return out, err
	}
	out.Links, err = s.links(ctx, out.Submission)
	return out, err
}

func saveSubmission(ctx context.Context, q Session, x d.Submission) error {
	if err := q.SaveSubmission(ctx, x); err != nil {
		return err
	}
	return q.Record(ctx, Change{Action: "admission.application.review", Target: submissionKind, ID: x.ID, Fields: map[string]any{"status": x.State}})
}

// TakeIn makes an application of a submission (0039/FR-007). The family applied in time, so the wave may be past its
// last day or closed.
func (s *Service) TakeIn(ctx context.Context, id value.ID, version int32, seen []string) (Sent, error) {
	return s.work(ctx, id, version, func(q Session, i d.Intake, x *d.Submission, by d.Person) error {
		a := d.Application{ID: value.NewID(), Intake: i.ID, Status: d.Registered, Version: 1, Made: by, ConsentAt: x.ConsentAt, Applied: &x.SentAt}
		if err := x.Take(a.ID); err != nil {
			return err
		}
		if err := s.write(ctx, q, i, &a, Form{Child: x.Child, Guardian: x.Guardian, Seen: seen}); err != nil {
			return err
		}
		hash, err := fingerprint(x.ID)
		if err != nil {
			return err
		}
		if err := q.AddApplication(ctx, i, &a, "submission-"+x.ID.String(), hash); err != nil {
			return err
		}
		if err := q.Record(ctx, applicationChange("admission.application.create", a, "")); err != nil {
			return err
		}
		return saveSubmission(ctx, q, *x)
	})
}

// AnswerSubmission sends a submission back or refuses it (0039/FR-008).
func (s *Service) AnswerSubmission(ctx context.Context, id value.ID, version int32, to d.SubmissionState, reason string) (Sent, error) {
	return s.work(ctx, id, version, func(q Session, _ d.Intake, x *d.Submission, _ d.Person) error {
		clean, err := d.Reason(reason, "body.reason")
		if err != nil {
			return err
		}
		if err := x.Answer(to, clean); err != nil {
			return err
		}
		return saveSubmission(ctx, q, *x)
	})
}

// RenewCode gives a family that lost its code a new one (0039/FR-010).
func (s *Service) RenewCode(ctx context.Context, id value.ID, version int32) (string, error) {
	code, digest := d.NewCode()
	_, err := s.work(ctx, id, version, func(q Session, _ d.Intake, x *d.Submission, _ d.Person) error {
		if x.Erased {
			return d.ErrSubmission
		}
		if err := q.RenewCode(ctx, x.ID, digest); err != nil {
			return err
		}
		return q.Record(ctx, Change{Action: "admission.application.review", Target: submissionKind, ID: x.ID, Fields: map[string]any{"codeRenewed": true}})
	})
	return code, err
}
