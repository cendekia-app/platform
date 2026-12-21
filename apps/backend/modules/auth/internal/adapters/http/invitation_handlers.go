package http

import (
	"context"
	"errors"
	nethttp "net/http"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/modules/access"
	"github.com/cendekia-app/platform/apps/backend/modules/auth/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/auth/internal/domain"
)

// invitationHandlers runs the invitation use cases. With no use case every
// operation answers 501, exactly like a contract stub.
type invitationHandlers struct{ uc *application.StaffInvitations }

const problemBase = "https://cendekia.app/problems/"

func problem(status int, slug, title string) error {
	return &app.ProblemDetails{Type: problemBase + slug, Title: title, Status: status}
}

var errNotImplemented = problem(nethttp.StatusNotImplemented, "not-implemented", "Fitur ini belum tersedia")

// invitationProblem maps a refusal to its problem. It never copies the error
// text, which may hold an address.
func invitationProblem(err error) error {
	switch {
	case errors.Is(err, domain.ErrKeyReused):
		return problem(nethttp.StatusUnprocessableEntity, "idempotency-key-reused", "Kunci permintaan sudah dipakai untuk undangan lain")
	case errors.Is(err, domain.ErrAccountExists):
		return problem(nethttp.StatusConflict, "account-exists", "Staf ini sudah punya akun")
	case errors.Is(err, domain.ErrInvitationPending):
		return problem(nethttp.StatusConflict, "invitation-pending", "Staf ini masih punya undangan yang belum dipakai")
	case errors.Is(err, domain.ErrInvitationNotFound):
		return problem(nethttp.StatusNotFound, "invitation-not-found", "Undangan tidak ditemukan")
	case errors.Is(err, access.ErrInvitationInvalid):
		return problem(nethttp.StatusUnprocessableEntity, "invitation-no-longer-valid", "Undangan ini sudah tidak berlaku. Minta undangan baru.")
	case errors.Is(err, domain.ErrInvitationExpired):
		return problem(nethttp.StatusConflict, "invitation-expired", "Tautan undangan ini sudah tidak berlaku")
	case errors.Is(err, domain.ErrInvitationRevoked):
		return problem(nethttp.StatusConflict, "invitation-revoked", "Undangan ini sudah dibatalkan")
	case errors.Is(err, domain.ErrInvitationUsed):
		return problem(nethttp.StatusConflict, "invitation-used", "Undangan ini sudah dipakai")
	case errors.Is(err, domain.ErrEmailMismatch):
		return problem(nethttp.StatusForbidden, "invitation-email-mismatch", "Email akun Anda berbeda dengan email undangan")
	case errors.Is(err, access.ErrRoleNotGrantable):
		return problem(nethttp.StatusUnprocessableEntity, "role-not-grantable", "Peran ini tidak bisa Anda berikan")
	case errors.Is(err, tenancy.ErrForbidden):
		return problem(nethttp.StatusForbidden, "forbidden", "Anda tidak punya akses untuk ini")
	case errors.Is(err, application.ErrIdentityUnavailable):
		return problem(nethttp.StatusServiceUnavailable, "identity-provider-unavailable", "Layanan masuk sedang tidak tersedia, coba lagi sebentar")
	case errors.Is(err, application.ErrUnavailable):
		return errNotImplemented
	}
	return err
}

func toInvitation(i domain.Invitation) Invitation {
	return Invitation{ID: i.ID, Purpose: i.Purpose, StaffID: i.StaffID, AccountID: i.AccountID, Roles: i.Roles,
		MaskedEmail: i.MaskedEmail(), Status: i.Status, ExpiresAt: i.ExpiresAt, InvitedBy: i.InvitedBy,
		AcceptedAt: i.AcceptedAt, CreatedAt: i.CreatedAt, Version: i.Version}
}

func (h invitationHandlers) create(ctx context.Context, in *createInvitationInput) (*keyed[Invitation], error) {
	if h.uc == nil {
		return nil, errNotImplemented
	}
	inv, replay, err := h.uc.Create(ctx, in.IdempotencyKey, in.Body.StaffID, in.Body.Email, in.Body.Roles)
	if err != nil {
		return nil, lifecycleProblem(err)
	}
	return &keyed[Invitation]{IdempotentReplayed: replayed(replay), Body: toInvitation(inv)}, nil
}

func (h invitationHandlers) inspect(ctx context.Context, in *inspectInvitationInput) (*result[InvitationPreview], error) {
	if h.uc == nil {
		return nil, errNotImplemented
	}
	p, err := h.uc.Preview(ctx, in.Token)
	if err != nil {
		return nil, lifecycleProblem(err)
	}
	if p.Invitation.Board != nil {
		return &result[InvitationPreview]{Body: InvitationPreview{Kind: "board", Status: p.Invitation.Status, MaskedEmail: p.Invitation.MaskedEmail(), Roles: p.Invitation.Roles, ExpiresAt: p.Invitation.ExpiresAt}}, nil
	}
	return &result[InvitationPreview]{Body: InvitationPreview{Kind: "staff", Status: p.Invitation.Status, UnitName: &p.UnitName,
		MaskedEmail: p.Invitation.MaskedEmail(), Roles: p.Invitation.Roles, ExpiresAt: p.Invitation.ExpiresAt}}, nil
}

func (h invitationHandlers) accept(ctx context.Context, in *acceptInvitationInput) (*keyed[AcceptedInvitation], error) {
	if h.uc == nil {
		return nil, errNotImplemented
	}
	user, _ := ctx.Value(clerkUserKey{}).(string)
	a, unit, replay, err := h.uc.Accept(ctx, in.IdempotencyKey, in.Body.Token, user)
	if err != nil {
		return nil, lifecycleProblem(err)
	}
	out := AcceptedInvitation{Account: Account{ID: a.ID, Kind: a.Kind, StaffID: a.StaffID, FoundationID: a.FoundationID,
		Status: a.Status, CreatedAt: a.CreatedAt, Version: a.Version}, UnitID: &unit}
	if a.Kind == "board" {
		out.UnitID = nil
	}
	return &keyed[AcceptedInvitation]{IdempotentReplayed: replayed(replay), Body: out}, nil
}

// replayed is the Idempotent-Replayed header value; empty omits the header.
func replayed(replay bool) string {
	if replay {
		return "true"
	}
	return ""
}
