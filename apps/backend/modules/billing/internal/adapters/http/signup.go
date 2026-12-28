package http

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/obs"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/billing/internal/domain"
)

type sendSignupInput struct{ Body SignupRequest }

type listSignupsInput struct {
	PageParams
	State string `query:"state" enum:"submitted,accepted,declined,cancelled" doc:"Only requests in this state."`
}

type SignupPath struct {
	SignupID value.ID `path:"signupId" format:"uuid" maxLength:"36" doc:"Request ID."`
}

type acceptSignupInput struct {
	SignupPath
	VersionHeaders
	Body AcceptSignup
}

type declineSignupInput struct {
	SignupPath
	VersionHeaders
	Body DeclineSignup
}

// registerSignup serves people who may not have an account yet; each reaches only their own request.
func (h *Console) registerSignup(c app.Contracts) {
	own := map[string]any{app.AllowUnlinked: true}
	app.Handle(c, "global", "billing.signup_catalogue.read", huma.Operation{
		OperationID: "listPublishedPlans", Method: "GET", Path: "/signup/plans", Summary: "List public prices",
		Description: "Needs no sign-in. Problems: signup-closed.", Security: []map[string][]string{}, Metadata: map[string]any{app.Public: true, app.AllowUnlinked: true},
	}, h.listPublishedPlans)
	app.Handle(c, "global", "billing.signup_application.read", huma.Operation{
		OperationID: "getMySignup", Method: "GET", Path: "/signup", Summary: "Read the caller's request to join",
		Description: "The newest one. Needs a session but no account.", Metadata: own,
	}, h.getMySignup)
	app.Handle(c, "global", "billing.signup_application.submit", huma.Operation{
		OperationID: "sendSignup", Method: "PUT", Path: "/signup", Summary: "Ask to join", Metadata: own, Errors: []int{409},
		Description: "Files the caller's request or replaces the open one. Edits require the signupId and version read. Problems: signup-closed, signup-accepted, " +
			"signup-decided, signup-limit, email-unverified, plan-not-found.",
		RequestBody: &huma.RequestBody{Description: "The whole form."},
	}, h.sendSignup)
	app.Handle(c, "global", "billing.signup_application.cancel", huma.Operation{
		OperationID: "cancelMySignup", Method: "POST", Path: "/signup/cancel", Summary: "Withdraw the caller's request", Metadata: own, Errors: []int{409},
		Description: "Erases the sender's contact details. Problems: signup-decided.",
	}, h.cancelMySignup)
}

func (h *Console) registerSignupReview(c app.Contracts) {
	app.Handle(c, "console", "billing.signup_review.read", huma.Operation{
		OperationID: "listSignups", Method: "GET", Path: "/console/signups", Summary: "List requests to join", Description: "Newest first.",
	}, h.listSignups)
	app.Handle(c, "console", "billing.signup_review.read", huma.Operation{
		OperationID: "getSignup", Method: "GET", Path: "/console/signups/{signupId}", Summary: "Read a request to join", Description: "With its schools and sender.",
	}, h.getSignup)
	app.Handle(c, "console", "billing.signup_review.decide", huma.Operation{
		OperationID: "acceptSignup", Method: "POST", Path: "/console/signups/{signupId}/accept", Summary: "Accept a request to join", Errors: []int{409, 412, 428},
		Description: "Ties it to a foundation that exists and opens no access. Problems: signup-decided, foundation-not-found.",
		RequestBody: &huma.RequestBody{Description: "The foundation."},
	}, h.acceptSignup)
	app.Handle(c, "console", "billing.signup_review.decide", huma.Operation{
		OperationID: "declineSignup", Method: "POST", Path: "/console/signups/{signupId}/decline", Summary: "Decline a request to join", Errors: []int{409, 412, 428},
		Description: "Erases the sender's contact details. Problems: signup-decided.",
		RequestBody: &huma.RequestBody{Description: "The reason."},
	}, h.declineSignup)
}

func (h *Console) listPublishedPlans(ctx context.Context, _ *struct{}) (*result[PublishedPlans], error) {
	plans, err := h.Signups.Offer(ctx)
	if err != nil {
		return nil, signupProblem(ctx, err)
	}
	out := PublishedPlans{Items: make([]PublishedPlan, len(plans))}
	for i, p := range plans {
		out.Items[i] = PublishedPlan{
			Code: p.Code, Name: p.Name, Term: p.Term, RatePerStudentMonth: int64(p.RatePerStudentMonth), TermMultiplierBP: p.TermMultiplierBP,
			UnitFloorMonth: int64(p.UnitFloorMonth), OnboardingFee: int64(p.OnboardingFee),
		}
	}
	return &result[PublishedPlans]{Body: out}, nil
}

func signupResult(ctx context.Context, s domain.Signup, err error) (*result[Signup], error) {
	if err != nil {
		return nil, signupProblem(ctx, err)
	}
	return &result[Signup]{Body: signupBody(s)}, nil
}

func (h *Console) getMySignup(ctx context.Context, _ *struct{}) (*result[Signup], error) {
	s, err := h.Signups.Mine(ctx)
	return signupResult(ctx, s, err)
}

func (h *Console) sendSignup(ctx context.Context, in *sendSignupInput) (*result[Signup], error) {
	s, err := h.Signups.Send(ctx, in.Body.SignupID, in.Body.Version, in.Body.content())
	return signupResult(ctx, s, err)
}

func (h *Console) cancelMySignup(ctx context.Context, _ *struct{}) (*result[Signup], error) {
	s, err := h.Signups.Cancel(ctx)
	return signupResult(ctx, s, err)
}

func (h *Console) listSignups(ctx context.Context, in *listSignupsInput) (*result[SignupPage], error) {
	page, err := h.Signups.List(consoleContext(ctx), in.State, in.Cursor, int(in.Limit))
	if err != nil {
		return nil, signupProblem(ctx, err)
	}
	out := SignupPage{Items: make([]Signup, len(page.Items))}
	for i, s := range page.Items {
		out.Items[i] = signupBody(s)
	}
	if page.NextCursor != "" {
		out.NextCursor = &page.NextCursor
	}
	return &result[SignupPage]{Body: out}, nil
}

func (h *Console) getSignup(ctx context.Context, in *SignupPath) (*result[Signup], error) {
	s, err := h.Signups.Get(consoleContext(ctx), in.SignupID)
	return signupResult(ctx, s, err)
}

func (h *Console) acceptSignup(ctx context.Context, in *acceptSignupInput) (*result[Signup], error) {
	version, err := parseIfMatch(in.IfMatch)
	if err != nil {
		return nil, app.Problem(422, "Data belum sesuai", err)
	}
	s, err := h.Signups.Accept(consoleContext(ctx), in.SignupID, version, in.Body.FoundationID)
	return signupResult(ctx, s, err)
}

func (h *Console) declineSignup(ctx context.Context, in *declineSignupInput) (*result[Signup], error) {
	version, err := parseIfMatch(in.IfMatch)
	if err != nil {
		return nil, app.Problem(422, "Data belum sesuai", err)
	}
	s, err := h.Signups.Decline(consoleContext(ctx), in.SignupID, version, in.Body.Reason)
	return signupResult(ctx, s, err)
}

var signupProblems = []struct {
	err         error
	status      int
	code, title string
}{
	{domain.ErrSignupUnavailable, 501, "not-implemented", "Fitur ini belum tersedia"},
	{domain.ErrSignupClosed, 404, "signup-closed", "Pendaftaran sekolah belum dibuka"},
	{domain.ErrSignupNotFound, 404, "not-found", "Permohonan tidak ditemukan"},
	{domain.ErrSignupAccepted, 409, "signup-accepted", "Permohonan Anda sudah diterima"},
	{domain.ErrSignupDecided, 409, "signup-decided", "Permohonan sudah berubah. Buka lagi dan baca versi terbaru."},
	{domain.ErrSignupLimit, 409, "signup-limit", "Anda sudah mengirim 5 permohonan dalam 30 hari. Coba lagi nanti."},
	{domain.ErrEmailUnverified, 409, "email-unverified", "Verifikasi alamat email Anda dulu"},
	{domain.ErrFoundationUnknown, 404, "foundation-not-found", "Yayasan tidak ditemukan"},
	{domain.ErrPlanNotFound, 404, "plan-not-found", "Paket ini tidak lagi ditawarkan. Pilih paket lain."},
	{domain.ErrInvalidCursor, 422, "invalid-cursor", "Muat ulang daftar permohonan"},
}

func signupProblem(ctx context.Context, err error) error {
	var field domain.FieldError
	if errors.As(err, &field) {
		return &app.ProblemDetails{Status: 422, Type: problemPrefix + "validation-failed", Title: "Periksa isian", Errors: []app.ProblemDetail{{Location: "body." + field.Field, Message: field.Message}}}
	}
	var stale domain.VersionConflictError
	if errors.As(err, &stale) {
		return mapPlanError(err)
	}
	for _, p := range signupProblems {
		if errors.Is(err, p.err) {
			return namedProblem(p.status, p.code, p.title, nil)
		}
	}
	obs.ContextLogger(ctx, slog.Default()).ErrorContext(ctx, "sign-up operation failed", "error_type", fmt.Sprintf("%T", err))
	return namedProblem(503, "service-unavailable", "Permohonan belum bisa diproses. Coba lagi nanti.", nil)
}
