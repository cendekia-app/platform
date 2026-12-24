package http

import (
	"context"
	"errors"
	"fmt"
	nethttp "net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/auth/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/auth/internal/domain"
	"github.com/cendekia-app/platform/apps/backend/modules/people"
)

// GuardianInvitation is the latest invitation of a guardian. The address is only shown masked.
type GuardianInvitation struct {
	ID          value.ID  `json:"id" format:"uuid" maxLength:"36"`
	GuardianID  value.ID  `json:"guardianId" format:"uuid" maxLength:"36"`
	MaskedEmail string    `json:"maskedEmail" maxLength:"260" pattern:"^[^\\x00-\\x1f\\x7f]*$" example:"s***@gmail.com"`
	Status      string    `json:"status" enum:"pending,accepted,revoked,expired"`
	ExpiresAt   time.Time `json:"expiresAt"`
	CreatedAt   time.Time `json:"createdAt"`
}

// SchemaDescription documents the schema.
func (GuardianInvitation) SchemaDescription() string {
	return "An invitation for a guardian to sign in."
}

// GuardianAccountLink is a guardian's sign-in in this unit.
type GuardianAccountLink struct {
	ID         value.ID  `json:"id" format:"uuid" maxLength:"36"`
	GuardianID value.ID  `json:"guardianId" format:"uuid" maxLength:"36"`
	LinkedAt   time.Time `json:"linkedAt"`
}

// SchemaDescription documents the schema.
func (GuardianAccountLink) SchemaDescription() string {
	return "The account a guardian uses to see their children in this unit."
}

// GuardianChild is a child the guardian could see.
type GuardianChild struct {
	ID       value.ID `json:"id" format:"uuid" maxLength:"36"`
	FullName string   `json:"fullName" maxLength:"150" pattern:"^[^\\x00-\\x1f\\x7f]*$"`
}

// SchemaDescription documents the schema.
func (GuardianChild) SchemaDescription() string {
	return "A child with verified authority and consent for this guardian."
}

// GuardianAccess is what an operator needs to give or end a guardian's access.
type GuardianAccess struct {
	GuardianID value.ID             `json:"guardianId" format:"uuid" maxLength:"36"`
	PINSet     bool                 `json:"pinSet" doc:"The guardian set a PIN at the school desk. Without it no invitation can be sent."`
	Children   []GuardianChild      `json:"children" maxItems:"100" nullable:"false" doc:"Children the guardian may see: authority verified and consent mobile_view given. Empty while the family portal is off."`
	Link       *GuardianAccountLink `json:"link,omitempty" nullable:"false" doc:"Present while the guardian can sign in."`
	Invitation *GuardianInvitation  `json:"invitation,omitempty" nullable:"false" doc:"The latest invitation, whatever its state."`
}

// SchemaDescription documents the schema.
func (GuardianAccess) SchemaDescription() string {
	return "One guardian's access to the family portal of this unit."
}

// InviteGuardianRequest names the guardian and the address to send the link to.
type InviteGuardianRequest struct {
	GuardianID value.ID `json:"guardianId" format:"uuid" maxLength:"36"`
	Email      string   `json:"email" format:"email" minLength:"3" maxLength:"254" doc:"The guardian's own address. It is used for this email and stored only as a masked hint."`
}

// SchemaDescription documents the schema.
func (InviteGuardianRequest) SchemaDescription() string { return "Whom to invite and where." }

// GuardianInvitationPreview is what the holder of a link may see.
type GuardianInvitationPreview struct {
	Status      string    `json:"status" enum:"pending,accepted,revoked,expired"`
	UnitName    string    `json:"unitName" maxLength:"150" pattern:"^[^\\x00-\\x1f\\x7f]*$"`
	MaskedEmail string    `json:"maskedEmail" maxLength:"260" pattern:"^[^\\x00-\\x1f\\x7f]*$"`
	ExpiresAt   time.Time `json:"expiresAt"`
}

// SchemaDescription documents the schema.
func (GuardianInvitationPreview) SchemaDescription() string {
	return "The school behind a guardian invitation. It names no guardian and no child."
}

// AcceptGuardianInvitationRequest proves the link and the person.
type AcceptGuardianInvitationRequest struct {
	Token string `json:"token" minLength:"43" maxLength:"43" pattern:"^[A-Za-z0-9_-]{43}$" doc:"The token from the invitation link."`
	PIN   string `json:"pin" minLength:"6" maxLength:"6" pattern:"^[0-9]{6}$" doc:"The PIN the guardian set at the school desk. Five wrong attempts lock it."`
}

// SchemaDescription documents the schema.
func (AcceptGuardianInvitationRequest) SchemaDescription() string {
	return "The invitation token and the guardian's desk PIN."
}

type guardianPath struct {
	GuardianID value.ID `path:"guardianId" format:"uuid" maxLength:"36" doc:"Guardian that is meant."`
}

type inviteGuardianInput struct {
	KeyHeaders
	Body InviteGuardianRequest
}

type guardianLinkPath struct {
	LinkID value.ID `path:"linkId" format:"uuid" maxLength:"36" doc:"Guardian access that is meant."`
}

type acceptGuardianInput struct {
	Body AcceptGuardianInvitationRequest
}

type guardianHandlers struct{ uc *application.GuardianAccess }

func (h guardianHandlers) register(c app.Contracts) {
	registerGuardian(h, c, unitScope, "auth.guardian_account_link.read", huma.Operation{
		OperationID: "getGuardianAccess", Method: nethttp.MethodGet, Path: "/guardian-access/{guardianId}",
		Summary:     "Akses wali",
		Description: "Shows whether a guardian can sign in, whether they are ready to be invited, and the latest invitation.",
	}, h.status)
	registerGuardian(h, c, unitScope, "auth.guardian_pairing.confirm", huma.Operation{
		OperationID: "inviteGuardian", Method: nethttp.MethodPost, Path: "/guardian-invitations",
		Summary: "Undang wali", DefaultStatus: nethttp.StatusCreated,
		Description: "Emails a guardian a single-use link valid for seven days and replaces an earlier open one. The guardian needs a PIN and at least one child with verified authority and consent. Problems: guardian-pin-missing, guardian-has-no-visible-child, guardian-has-account, identity-provider-unavailable.",
		RequestBody: &huma.RequestBody{Description: "The guardian and their email address."},
		Errors:      append([]int{nethttp.StatusConflict}, bodyErrors...),
	}, h.invite)
	registerGuardian(h, c, unitScope, "auth.guardian_pairing.confirm", huma.Operation{
		OperationID: "revokeGuardianInvitation", Method: nethttp.MethodPost, Path: "/guardian-invitations/{invitationId}/revoke",
		Summary: "Batalkan undangan wali", Errors: []int{nethttp.StatusConflict},
		Description: "Cancels an open invitation; its link stops working. Problems: invitation-not-pending.",
	}, h.revokeInvitation)
	registerGuardian(h, c, unitScope, "auth.guardian_account_link.revoke", huma.Operation{
		OperationID: "revokeGuardianAccess", Method: nethttp.MethodPost, Path: "/guardian-access/{linkId}/revoke",
		Summary:     "Akhiri akses wali",
		Description: "Ends the guardian's access in this unit from the next request on. Their access in other units and any staff role stay.",
	}, h.revokeLink)
	registerGuardian(h, c, globalScope, "auth.invitation.inspect", huma.Operation{
		OperationID: "inspectGuardianInvitation", Method: nethttp.MethodPost, Path: "/guardian-invitations/inspect",
		Summary:     "Lihat undangan wali",
		Description: "Shows which school an invitation link belongs to, without a session or before the signed-in person has an account. The token travels in the X-Invitation-Token header. Problems: invitation-not-found.",
		Security:    []map[string][]string{{invitationTokenScheme: {}}},
		Metadata:    map[string]any{app.Public: true, app.AllowUnlinked: true}, Errors: bodyErrors,
	}, h.inspect)
	registerGuardian(h, c, globalScope, "auth.invitation.accept", huma.Operation{
		OperationID: "acceptGuardianInvitation", Method: nethttp.MethodPost, Path: "/guardian-invitations/accept",
		Summary:     "Terima undangan wali",
		Description: "Links the signed-in identity to the guardian after checking the invited address and the desk PIN. An existing staff account of the same foundation keeps its roles. Problems: invitation-not-found, invitation-expired, invitation-revoked, invitation-used, invitation-email-mismatch, pin-incorrect, pin-locked, pin-not-set, guardian-has-no-visible-child, account-in-other-foundation, account-linked-to-other-guardian, account-is-a-student, account-deactivated, identity-provider-unavailable.",
		RequestBody: &huma.RequestBody{Description: "The token from the link and the desk PIN."},
		Metadata:    map[string]any{app.AllowUnlinked: true}, Errors: append([]int{nethttp.StatusConflict}, bodyErrors...),
	}, h.accept)
}

func registerGuardian[I, O any](h guardianHandlers, c app.Contracts, scope, permission string, op huma.Operation, fn func(context.Context, *I) (*O, error)) {
	if h.uc == nil {
		app.Stub[I, O](c, scope, permission, op)
		return
	}
	app.Handle(c, scope, permission, op, func(ctx context.Context, in *I) (*O, error) {
		out, err := fn(ctx, in)
		if err != nil {
			return nil, guardianProblem(err)
		}
		return out, nil
	})
}

func guardianProblem(err error) error {
	var wrong *people.ErrPINIncorrect
	var locked *people.ErrPINLocked
	switch {
	case errors.As(err, &wrong) && wrong.AttemptsLeft > 0:
		return problem(422, "pin-incorrect", fmt.Sprintf("PIN salah. Sisa %d percobaan.", wrong.AttemptsLeft))
	case errors.As(err, &wrong), errors.As(err, &locked):
		return problem(422, "pin-locked", "PIN terkunci sementara karena terlalu banyak percobaan. Coba lagi nanti atau datang ke loket sekolah.")
	case errors.Is(err, people.ErrPINRateLimited):
		return problem(429, "rate-limited", limitTitle)
	case errors.Is(err, people.ErrPINNotSet), errors.Is(err, domain.ErrGuardianPINMissing):
		return problem(422, domain.ErrGuardianPINMissing.Error(), "PIN wali belum dibuat. Buat PIN di loket sekolah dulu.")
	}
	for _, p := range []struct {
		err    error
		status int
		title  string
	}{
		{domain.ErrNoVisibleChild, 422, "Belum ada anak yang boleh dilihat wali ini. Periksa hak wali dan persetujuannya."},
		{domain.ErrGuardianLinked, 409, "Wali ini sudah punya akses"},
		{domain.ErrAccountTaken, 409, "Akun ini sudah dipakai wali lain di sekolah ini. Gunakan akun email yang berbeda."},
		{domain.ErrOtherFoundation, 409, "Akun ini terdaftar di yayasan lain. Gunakan akun email yang berbeda."},
		{domain.ErrStudentAccount, 409, "Akun ini milik siswa. Gunakan akun email Anda sendiri."},
		{domain.ErrAccountInactive, 403, "Akun Anda dinonaktifkan"},
	} {
		if errors.Is(err, p.err) {
			return problem(p.status, p.err.Error(), p.title)
		}
	}
	return lifecycleProblem(err)
}

func toGuardianInvitation(i domain.PersonInvitation) GuardianInvitation {
	return GuardianInvitation{ID: i.ID, GuardianID: i.PersonID, MaskedEmail: i.EmailHint, Status: i.Status, ExpiresAt: i.ExpiresAt, CreatedAt: i.CreatedAt}
}

func (h guardianHandlers) status(ctx context.Context, in *guardianPath) (*result[GuardianAccess], error) {
	s, err := h.uc.Status(ctx, in.GuardianID)
	if err != nil {
		return nil, err
	}
	out := GuardianAccess{GuardianID: in.GuardianID, PINSet: s.PINSet, Children: make([]GuardianChild, 0, len(s.Children))}
	for _, c := range s.Children {
		out.Children = append(out.Children, GuardianChild{ID: c.ID, FullName: c.Name})
	}
	if s.Link != nil {
		out.Link = &GuardianAccountLink{ID: s.Link.ID, GuardianID: s.Link.PersonID, LinkedAt: s.Link.LinkedAt}
	}
	if s.Invitation != nil {
		i := toGuardianInvitation(*s.Invitation)
		out.Invitation = &i
	}
	return &result[GuardianAccess]{Body: out}, nil
}

func (h guardianHandlers) invite(ctx context.Context, in *inviteGuardianInput) (*keyed[GuardianInvitation], error) {
	i, replay, err := h.uc.Invite(ctx, in.IdempotencyKey, in.Body.GuardianID, in.Body.Email)
	if err != nil {
		return nil, err
	}
	return &keyed[GuardianInvitation]{IdempotentReplayed: replayed(replay), Body: toGuardianInvitation(i)}, nil
}

func (h guardianHandlers) revokeInvitation(ctx context.Context, in *InvitationPath) (*result[GuardianInvitation], error) {
	i, err := h.uc.Store.RevokeInvitation(ctx, in.InvitationID)
	if err != nil {
		return nil, err
	}
	return &result[GuardianInvitation]{Body: toGuardianInvitation(i)}, nil
}

func (h guardianHandlers) revokeLink(ctx context.Context, in *guardianLinkPath) (*result[GuardianAccountLink], error) {
	l, err := h.uc.Store.RevokeLink(ctx, in.LinkID)
	if err != nil {
		return nil, err
	}
	return &result[GuardianAccountLink]{Body: GuardianAccountLink{ID: l.ID, GuardianID: l.PersonID, LinkedAt: l.LinkedAt}}, nil
}

func (h guardianHandlers) inspect(ctx context.Context, in *inspectInvitationInput) (*result[GuardianInvitationPreview], error) {
	p, err := h.uc.Preview(ctx, in.Token)
	if err != nil {
		return nil, err
	}
	return &result[GuardianInvitationPreview]{Body: GuardianInvitationPreview{Status: p.Invitation.Status, UnitName: p.UnitName, MaskedEmail: p.Invitation.EmailHint, ExpiresAt: p.Invitation.ExpiresAt}}, nil
}

func (h guardianHandlers) accept(ctx context.Context, in *acceptGuardianInput) (*result[AcceptedInvitation], error) {
	user, _ := ctx.Value(clerkUserKey{}).(string)
	a, unit, _, err := h.uc.Accept(ctx, in.Body.Token, in.Body.PIN, user)
	if err != nil {
		return nil, err
	}
	return &result[AcceptedInvitation]{Body: AcceptedInvitation{UnitID: &unit, Account: Account{ID: a.ID, Kind: a.Kind, StaffID: a.StaffID,
		FoundationID: a.FoundationID, Status: a.Status, CreatedAt: a.CreatedAt, Version: a.Version}}}, nil
}
