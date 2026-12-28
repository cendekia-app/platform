package application

import (
	"context"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/billing/internal/domain"
)

const (
	permSignupDecide = "billing.signup_review.decide"
	signupTarget     = "billing.signup"
)

// Applicant is the signed-in person who asks, who need not have a Cendekia account.
type Applicant interface {
	// Key names the person without revealing who they are. It is empty when nobody signed in.
	Key(ctx context.Context) string
	VerifiedEmail(ctx context.Context) (string, error)
}

// SignupDecision is what console staff decided: a foundation to accept, or a reason to decline.
type SignupDecision struct {
	Signup     value.ID
	Version    int32
	Foundation *value.ID
	Reason     string
	By         string
	At         time.Time
}

// SignupStore keeps requests. The methods that take an applicant reach only that person's.
type SignupStore interface {
	// Offer lists the plans that are published and active.
	Offer(ctx context.Context) ([]domain.Plan, error)
	Latest(ctx context.Context, applicant string) (domain.Signup, error)
	// Send replaces the open request, or adds one. version is the one the person was changing, 0 for a new request.
	Send(ctx context.Context, applicant string, version int32, in domain.Signup) error
	Cancel(ctx context.Context, applicant string) error
	List(ctx context.Context, state, cursor string, limit int) (domain.SignupPage, error)
	Get(ctx context.Context, id value.ID) (domain.Signup, error)
	Decide(ctx context.Context, d SignupDecision, rec domain.AuditRecord) error
}

// Signups takes requests of schools that want to join and lets console staff decide them (spec 0052).
type Signups struct {
	Store       SignupStore
	Applicant   Applicant
	Foundations FoundationLookup
	Open        func(context.Context) (bool, error)
	Clock       value.Clock
}

func (s *Signups) open(ctx context.Context) error {
	on, err := s.Open(ctx)
	if err != nil {
		return err
	}
	if !on {
		return domain.ErrSignupClosed
	}
	return nil
}

// Offer lists the plans a school that is not a customer may see (FR-001).
func (s *Signups) Offer(ctx context.Context) ([]domain.Plan, error) {
	if err := s.open(ctx); err != nil {
		return nil, err
	}
	return s.Store.Offer(ctx)
}

func (s *Signups) Mine(ctx context.Context) (domain.Signup, error) {
	key := s.Applicant.Key(ctx)
	if key == "" {
		return domain.Signup{}, domain.ErrSignupUnavailable
	}
	return s.Store.Latest(ctx, key)
}

// Send files or changes the caller's request (FR-003).
func (s *Signups) Send(ctx context.Context, id *value.ID, version int32, content domain.SignupContent) (domain.Signup, error) {
	if err := s.open(ctx); err != nil {
		return domain.Signup{}, err
	}
	key := s.Applicant.Key(ctx)
	if key == "" {
		return domain.Signup{}, domain.ErrSignupUnavailable
	}
	content, err := content.Clean()
	if err != nil {
		return domain.Signup{}, err
	}
	offer, err := s.Store.Offer(ctx)
	if err != nil {
		return domain.Signup{}, err
	}
	if !slices.ContainsFunc(offer, func(p domain.Plan) bool { return p.Code == content.PlanCode }) {
		return domain.Signup{}, domain.ErrPlanNotFound
	}
	if content.Contact.Email, err = s.Applicant.VerifiedEmail(ctx); err != nil {
		return domain.Signup{}, err
	}
	in := domain.Signup{SignupContent: content, ID: value.NewID(), State: domain.SignupSubmitted, SubmittedAt: s.Clock.Now()}
	if (version == 0) != (id == nil) {
		return domain.Signup{}, domain.ErrSignupDecided
	}
	if id != nil {
		in.ID = *id
	}
	if err := s.Store.Send(ctx, key, version, in); err != nil {
		return domain.Signup{}, err
	}
	return s.Store.Latest(ctx, key)
}

func (s *Signups) Cancel(ctx context.Context) (domain.Signup, error) {
	key := s.Applicant.Key(ctx)
	if key == "" {
		return domain.Signup{}, domain.ErrSignupUnavailable
	}
	if err := s.Store.Cancel(ctx, key); err != nil {
		return domain.Signup{}, err
	}
	return s.Store.Latest(ctx, key)
}

func (s *Signups) List(ctx context.Context, state, cursor string, limit int) (domain.SignupPage, error) {
	return s.Store.List(ctx, state, cursor, clampLimit(limit))
}

func (s *Signups) Get(ctx context.Context, id value.ID) (domain.Signup, error) {
	return s.Store.Get(ctx, id)
}

// Accept ties the request to a foundation that console staff made or found (FR-005).
func (s *Signups) Accept(ctx context.Context, id value.ID, version int32, foundation value.ID) (domain.Signup, error) {
	known, err := s.Foundations.Exists(ctx, foundation)
	if err != nil {
		return domain.Signup{}, err //nolint:wrapcheck // The adapter names what it asked.
	}
	if !known {
		return domain.Signup{}, domain.ErrFoundationUnknown
	}
	return s.decide(ctx, SignupDecision{Signup: id, Version: version, Foundation: &foundation}, domain.SignupAccepted)
}

func (s *Signups) Decline(ctx context.Context, id value.ID, version int32, reason string) (domain.Signup, error) {
	reason = strings.TrimSpace(reason)
	if n := utf8.RuneCountInString(reason); n < 10 || n > 500 {
		return domain.Signup{}, domain.FieldError{Field: "reason", Message: "Tulis alasan 10 sampai 500 huruf"}
	}
	return s.decide(ctx, SignupDecision{Signup: id, Version: version, Reason: reason}, domain.SignupDeclined)
}

func (s *Signups) decide(ctx context.Context, d SignupDecision, state string) (domain.Signup, error) {
	d.By, d.At = actorSubject(ctx), s.Clock.Now()
	rec := domain.AuditRecord{Action: permSignupDecide, TargetType: signupTarget, TargetID: d.Signup, Changes: []domain.AuditChange{{Field: "state", Old: domain.SignupSubmitted, New: state}}}
	if d.Foundation != nil {
		rec.Changes = append(rec.Changes, domain.AuditChange{Field: "foundationId", New: d.Foundation.String()})
	}
	if err := s.Store.Decide(ctx, d, rec); err != nil {
		return domain.Signup{}, err
	}
	return s.Store.Get(ctx, d.Signup)
}
