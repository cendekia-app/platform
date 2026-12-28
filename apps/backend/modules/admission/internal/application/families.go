package application

import (
	"context"
	"crypto/sha256"
	"errors"
	"slices"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/admission/internal/domain"
)

// Own is what the holder of a code sees.
type Own struct {
	Portal     d.Portal
	Intake     d.Intake
	Submission d.Submission
	// Application is where the office's decision stands, nil before the office took the form in.
	Application *d.Application
	Answers     []d.Answers
	// Sittings are the sessions families pick from, and those the child sits in.
	Sittings []d.Sitting
}

// Asked is the form as the family fills it in before the school decides.
func (f *Families) Asked(o Own) []d.Section { return d.AtRegistration(f.Office.Sections(o.Intake)) }

// OwnWork changes the submission of a code inside the transaction that holds it.
type OwnWork interface {
	Save(ctx context.Context, s d.Submission) error
	SaveAnswers(ctx context.Context, s d.Submission, a d.Answers, now time.Time) error
	PutPhoto(ctx context.Context, s d.Submission, document string, data []byte) error
	RemovePhoto(ctx context.Context, s d.Submission, document string) error
	Agree(ctx context.Context, application value.ID, rows []d.Agreement) error
}

// FamilyStore serves people without an account. The database shows it one page or one submission (0039/NFR-001).
type FamilyStore interface {
	// Page returns a published page with its open waves, or ErrNoPage.
	Page(ctx context.Context, address string) (d.Portal, []d.Intake, error)
	// Waiting counts the undecided submissions of a wave.
	Waiting(ctx context.Context, unit, intake value.ID) (int, error)
	// Send saves a submission under a new code and returns its ID. The same request again only gets the new code.
	Send(ctx context.Context, unit value.ID, s d.Submission, code, request d.Digest, limit int) (value.ID, error)
	// FoundationPage returns the published page of a foundation, or ErrNoPage.
	FoundationPage(ctx context.Context, address string) (d.FoundationPage, error)
	// Own holds the submission of a code while fn works on it, or returns ErrNoOwn.
	Own(ctx context.Context, code d.Digest, fn func(Own, OwnWork) error) error
}

// Families is what a family does online, with a page address or the code of their submission as their only proof.
type Families struct {
	Store  FamilyStore
	Office *Service
}

// Page shows a school's open waves (0039/FR-001).
func (f *Families) Page(ctx context.Context, address string) (d.Portal, []d.Intake, error) {
	portal, waves, err := f.Store.Page(ctx, address)
	if err != nil {
		return portal, nil, err
	}
	if err := f.online(ctx, portal.Unit, d.ErrNoPage); err != nil {
		return portal, nil, err
	}
	today := f.Office.today()
	return portal, slices.DeleteFunc(waves, func(i d.Intake) bool { return i.Accepts(today) != nil }), nil
}

// online answers a unit that does not take families online with the error of something that is not there.
func (f *Families) online(ctx context.Context, unit value.ID, hidden error) error {
	err := f.Office.School.Online(ctx, unit)
	if errors.Is(err, d.ErrOff) {
		return hidden
	}
	return err
}

// OwnForm is the form as the family fills it in.
type OwnForm struct {
	Child    d.Child
	Guardian d.Guardian
	Consent  bool
}

// Send saves the first step as a draft and returns the code to go on with it (0039/FR-002, 0059/FR-010). It never says that the child is known.
func (f *Families) Send(ctx context.Context, address string, intake value.ID, form OwnForm, key string) (string, d.Submission, error) {
	var s d.Submission
	portal, waves, err := f.Page(ctx, address)
	if err != nil {
		return "", s, err
	}
	wave := slices.IndexFunc(waves, func(i d.Intake) bool { return i.ID == intake })
	if wave < 0 {
		return "", s, d.ErrOnlineClosed
	}
	if !form.Consent {
		return "", s, &d.FieldError{Field: "body.consent", Message: "Setujui pemakaian data untuk pendaftaran"}
	}
	now := f.Office.Clock.Now()
	s = d.Submission{ID: value.NewID(), Intake: intake, State: d.SubmissionDraft, ConsentAt: now, SentAt: now, Version: 1}
	if err := s.Correct(form.Child, form.Guardian, f.Office.today()); err != nil {
		return "", s, err
	}
	hash, err := fingerprint([]any{portal.Unit, intake, form, key})
	if err != nil {
		return "", s, err
	}
	code, digest := d.NewCode()
	s.ID, err = f.Store.Send(ctx, portal.Unit, s, digest, sha256.Sum256([]byte(hash)), waves[wave].OnlineRoom())
	return code, s, err
}

// own runs fn on the submission of a code while its unit takes families online.
func (f *Families) own(ctx context.Context, code string, fn func(Own, OwnWork) error) error {
	digest, ok := d.CodeDigest(code)
	if !ok {
		return d.ErrNoOwn
	}
	return f.Store.Own(ctx, digest, func(o Own, w OwnWork) error {
		if err := f.online(ctx, o.Portal.Unit, d.ErrNoOwn); err != nil {
			return err
		}
		return fn(o, w)
	})
}

// Read shows where the family's application stands (0039/FR-004).
func (f *Families) Read(ctx context.Context, code string) (Own, error) {
	var out Own
	err := f.own(ctx, code, func(o Own, _ OwnWork) error {
		out = o
		return nil
	})
	return out, err
}

// Correct replaces the child and the guardian (0039/FR-005).
func (f *Families) Correct(ctx context.Context, code string, form OwnForm) (Own, error) {
	return f.change(ctx, code, func(o *Own, w OwnWork) error {
		if err := o.Submission.Correct(form.Child, form.Guardian, f.Office.today()); err != nil {
			return err
		}
		return w.Save(ctx, o.Submission)
	})
}

// PartAnswers is one part of the form as the family wrote it.
type PartAnswers struct {
	Part   string
	Values map[string]string
	Agreed bool // the guardian agreed to the use of a part about health or income
}

// SaveAnswers keeps one step of the form, or of the later part once the family has the seat (0059/FR-010, FR-012). What the office already
// has stays complete.
func (f *Families) SaveAnswers(ctx context.Context, code string, in PartAnswers) (Own, error) {
	return f.change(ctx, code, func(o *Own, w OwnWork) error {
		asked, err := f.open(*o)
		if err != nil {
			return err
		}
		section, old, err := partOf(asked, o.Answers, in.Part)
		if err != nil {
			return err
		}
		next, err := section.Fill(old, in.Values, in.Agreed, f.Office.Clock.Now())
		if err != nil {
			return err
		}
		if o.Submission.State == d.SubmissionWaiting {
			if err := d.Complete([]d.Section{section}, []d.Answers{next}); err != nil {
				return err
			}
		}
		return w.SaveAnswers(ctx, o.Submission, next, f.Office.Clock.Now())
	})
}

// partOf finds a part of the form and what was written in it.
func partOf(sections []d.Section, given []d.Answers, key string) (d.Section, d.Answers, error) {
	at := slices.IndexFunc(sections, func(s d.Section) bool { return s.Key == key })
	if at < 0 {
		return d.Section{}, d.Answers{}, d.ErrNotFound
	}
	old := d.Answers{Part: key}
	if i := slices.IndexFunc(given, func(a d.Answers) bool { return a.Part == key }); i >= 0 {
		old = given[i]
	}
	return sections[at], old, nil
}

// Hand sends the form to the office, the first time or after it was sent back (0059/FR-010).
func (f *Families) Hand(ctx context.Context, code string) (Own, error) {
	return f.change(ctx, code, func(o *Own, w OwnWork) error {
		// A form that was sent back came in time, so the wave may be over.
		if o.Submission.State == d.SubmissionDraft && o.Intake.Accepts(f.Office.today()) != nil {
			return d.ErrOnlineClosed
		}
		if err := o.Submission.Hand(f.Office.Clock.Now()); err != nil {
			return err
		}
		if err := d.Complete(f.Asked(*o), o.Answers); err != nil {
			return err
		}
		return w.Save(ctx, o.Submission)
	})
}

func (f *Families) change(ctx context.Context, code string, fn func(*Own, OwnWork) error) (Own, error) {
	err := f.own(ctx, code, func(o Own, w OwnWork) error { return fn(&o, w) })
	if err != nil {
		return Own{}, err
	}
	return f.Read(ctx, code)
}

// PutPhoto adds or replaces the photo of a document (0039/FR-005).
func (f *Families) PutPhoto(ctx context.Context, code, document string, data []byte) (Own, error) {
	return f.change(ctx, code, func(o *Own, w OwnWork) error {
		if err := openPaper(*o, document); err != nil {
			return err
		}
		if err := d.CheckPhoto(data); err != nil {
			return err
		}
		return w.PutPhoto(ctx, o.Submission, document, data)
	})
}

// RemovePhoto takes a photo back.
func (f *Families) RemovePhoto(ctx context.Context, code, document string) (Own, error) {
	return f.change(ctx, code, func(o *Own, w OwnWork) error {
		if err := openPaper(*o, document); err != nil {
			return err
		}
		return w.RemovePhoto(ctx, o.Submission, document)
	})
}

// applicant is who the audit trail names when a family acts without an account.
const applicant = "system:applicant"

// Answer takes the offered seat or gives the application up (0039/FR-009).
func (f *Families) Answer(ctx context.Context, code string, accept bool) (Own, error) {
	o, err := f.Read(ctx, code)
	if err != nil {
		return o, err
	}
	if o.Application == nil {
		return f.change(ctx, code, func(o *Own, w OwnWork) error {
			if accept {
				return d.ErrSubmission
			}
			if err := o.Submission.Withdraw(); err != nil {
				return err
			}
			return w.Save(ctx, o.Submission)
		})
	}
	return f.Office.answerOffer(asApplicant(ctx, o.Portal.Unit), o, accept)
}

// A renewal changes the submission version even if the application is unchanged.
// Check both versions under the wave lock and answer from the committed move.
func (s *Service) answerOffer(ctx context.Context, o Own, accept bool) (Own, error) {
	current, _, err := s.editAs(ctx, d.Person{At: s.Clock.Now()}, o.Application.ID, o.Application.Version, func(q Session, _ d.Intake, a *d.Application, by d.Person) error {
		form, err := q.HoldSubmission(ctx, o.Submission.ID)
		if err != nil {
			return err
		}
		if form.Erased || form.Version != o.Submission.Version || form.Application == nil || *form.Application != a.ID {
			return d.ErrNoOwn
		}
		answer := func() (d.Event, error) { return a.Withdraw(by, "") }
		if accept {
			answer = func() (d.Event, error) { return a.Accept(by) }
		}
		e, err := answer()
		if err != nil {
			return err
		}
		return move(ctx, q, "admission.application.review", *a, e)
	})
	if err != nil {
		return Own{}, err
	}
	o.Application.Status, o.Application.OfferUntil, o.Application.ReservePlace = current.Status, current.OfferUntil, current.ReservePlace
	o.Application.Version, o.Application.DecidedOn = current.Version, current.DecidedOn
	// Giving the seat up also frees the sessions that are still to come.
	o.Application.Sittings = slices.DeleteFunc(o.Application.Sittings, func(mine d.Sitting) bool {
		return !slices.ContainsFunc(current.Sittings, func(x d.Sitting) bool { return x.ID == mine.ID })
	})
	return o, nil
}

func unitOf(ctx context.Context) (value.ID, error) {
	scope, ok := tenancy.From(ctx)
	if !ok || scope.Unit == (value.ID{}) {
		return value.ID{}, d.ErrUnavailable
	}
	return scope.Unit, nil
}
