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
)

// StudentInvitation is the latest invitation of a student. The address is only shown masked.
type StudentInvitation struct {
	ID          value.ID  `json:"id" format:"uuid" maxLength:"36"`
	StudentID   value.ID  `json:"studentId" format:"uuid" maxLength:"36"`
	MaskedEmail string    `json:"maskedEmail" maxLength:"260" pattern:"^[^\\x00-\\x1f\\x7f]*$" example:"s***@sd.belajar.id"`
	Status      string    `json:"status" enum:"pending,accepted,revoked,expired"`
	ExpiresAt   time.Time `json:"expiresAt"`
	CreatedAt   time.Time `json:"createdAt"`
}

// SchemaDescription documents the schema.
func (StudentInvitation) SchemaDescription() string { return "An invitation for a student to sign in." }

// StudentAccountLink is a student's sign-in in this unit.
type StudentAccountLink struct {
	ID        value.ID  `json:"id" format:"uuid" maxLength:"36"`
	StudentID value.ID  `json:"studentId" format:"uuid" maxLength:"36"`
	LinkedAt  time.Time `json:"linkedAt"`
}

// SchemaDescription documents the schema.
func (StudentAccountLink) SchemaDescription() string {
	return "The account a student uses to see their own record in this unit."
}

// StudentAccess is what an operator needs to give or end a student's access.
type StudentAccess struct {
	StudentID  value.ID            `json:"studentId" format:"uuid" maxLength:"36"`
	Standing   string              `json:"standing" enum:"ready,off,left,consent_missing" doc:"Whether the student may have an account now. off: the school does not offer them. left: the student is not active. consent_missing: the student is under 18 and no guardian with verified authority has given the consent student_account."`
	Link       *StudentAccountLink `json:"link,omitempty" nullable:"false" doc:"Present while the account is linked. It opens nothing unless standing is ready."`
	Invitation *StudentInvitation  `json:"invitation,omitempty" nullable:"false" doc:"The latest invitation, whatever its state."`
}

// SchemaDescription documents the schema.
func (StudentAccess) SchemaDescription() string {
	return "One student's access to their own record in this unit."
}

// InviteStudentRequest names the student and the address to send the link to.
type InviteStudentRequest struct {
	StudentID value.ID `json:"studentId" format:"uuid" maxLength:"36"`
	Email     string   `json:"email" format:"email" minLength:"3" maxLength:"254" doc:"The student's own address, such as the one the school manages. It is used for this email and stored only as a masked hint."`
}

// SchemaDescription documents the schema.
func (InviteStudentRequest) SchemaDescription() string { return "Whom to invite and where." }

// StudentInvitationPreview is what the holder of a link may see.
type StudentInvitationPreview struct {
	Status      string    `json:"status" enum:"pending,accepted,revoked,expired"`
	UnitName    string    `json:"unitName" maxLength:"150" pattern:"^[^\\x00-\\x1f\\x7f]*$"`
	MaskedEmail string    `json:"maskedEmail" maxLength:"260" pattern:"^[^\\x00-\\x1f\\x7f]*$"`
	ExpiresAt   time.Time `json:"expiresAt"`
}

// SchemaDescription documents the schema.
func (StudentInvitationPreview) SchemaDescription() string {
	return "The school behind a student invitation. It names no student."
}

// AcceptStudentInvitationRequest proves the link and the person.
type AcceptStudentInvitationRequest struct {
	Token     string     `json:"token" minLength:"43" maxLength:"43" pattern:"^[A-Za-z0-9_-]{43}$" doc:"The token from the invitation link."`
	BirthDate value.Date `json:"birthDate" format:"date" maxLength:"10" doc:"The student's date of birth. Five wrong dates end the invitation."`
}

// SchemaDescription documents the schema.
func (AcceptStudentInvitationRequest) SchemaDescription() string {
	return "The invitation token and the student's date of birth."
}

type studentPath struct {
	StudentID value.ID `path:"studentId" format:"uuid" maxLength:"36" doc:"Student that is meant."`
}

type inviteStudentInput struct {
	KeyHeaders
	Body InviteStudentRequest
}

type studentLinkPath struct {
	LinkID value.ID `path:"linkId" format:"uuid" maxLength:"36" doc:"Student access that is meant."`
}

type acceptStudentInput struct {
	Body AcceptStudentInvitationRequest
}

type studentHandlers struct{ uc *application.StudentAccess }

func (h studentHandlers) register(c app.Contracts) {
	registerStudent(h, c, unitScope, "auth.student_account_link.read", huma.Operation{
		OperationID: "getStudentAccess", Method: nethttp.MethodGet, Path: "/student-access/{studentId}",
		Summary:     "Akses siswa",
		Description: "Shows whether a student can sign in, whether they are ready to be invited, and the latest invitation.",
	}, h.status)
	registerStudent(h, c, unitScope, "auth.student_account_link.create", huma.Operation{
		OperationID: "inviteStudent", Method: nethttp.MethodPost, Path: "/student-invitations",
		Summary: "Undang siswa", DefaultStatus: nethttp.StatusCreated,
		Description: "Emails a student a single-use link valid for seven days and replaces an earlier open one. The student must be active and, under 18, have a guardian's consent. Problems: student-account-not-ready, student-has-account, identity-provider-unavailable.",
		RequestBody: &huma.RequestBody{Description: "The student and their email address."},
		Errors:      append([]int{nethttp.StatusConflict}, bodyErrors...),
	}, h.invite)
	registerStudent(h, c, unitScope, "auth.student_account_link.create", huma.Operation{
		OperationID: "revokeStudentInvitation", Method: nethttp.MethodPost, Path: "/student-invitations/{invitationId}/revoke",
		Summary: "Batalkan undangan siswa", Errors: []int{nethttp.StatusConflict},
		Description: "Cancels an open invitation; its link stops working. Problems: invitation-not-pending.",
	}, h.revokeInvitation)
	registerStudent(h, c, unitScope, "auth.student_account_link.revoke", huma.Operation{
		OperationID: "revokeStudentAccess", Method: nethttp.MethodPost, Path: "/student-access/{linkId}/revoke",
		Summary:     "Akhiri akses siswa",
		Description: "Ends the student's access in this unit from the next request on.",
	}, h.revokeLink)
	registerStudent(h, c, globalScope, "auth.invitation.inspect", huma.Operation{
		OperationID: "inspectStudentInvitation", Method: nethttp.MethodPost, Path: "/student-invitations/inspect",
		Summary:     "Lihat undangan siswa",
		Description: "Shows which school an invitation link belongs to, without a session or before the signed-in person has an account. The token travels in the X-Invitation-Token header. Problems: invitation-not-found.",
		Security:    []map[string][]string{{invitationTokenScheme: {}}},
		Metadata:    map[string]any{app.Public: true, app.AllowUnlinked: true}, Errors: bodyErrors,
	}, h.inspect)
	registerStudent(h, c, globalScope, "auth.invitation.accept", huma.Operation{
		OperationID: "acceptStudentInvitation", Method: nethttp.MethodPost, Path: "/student-invitations/accept",
		Summary:     "Terima undangan siswa",
		Description: "Links the signed-in identity to the student after checking the invited address and the date of birth. An account of staff or of a guardian is refused. Problems: invitation-not-found, invitation-expired, invitation-revoked, invitation-used, invitation-email-mismatch, birth-date-incorrect, student-account-not-ready, account-not-a-student, account-in-other-foundation, account-linked-to-other-student, account-deactivated, identity-provider-unavailable.",
		RequestBody: &huma.RequestBody{Description: "The token from the link and the date of birth."},
		Metadata:    map[string]any{app.AllowUnlinked: true}, Errors: append([]int{nethttp.StatusConflict}, bodyErrors...),
	}, h.accept)
}

func registerStudent[I, O any](h studentHandlers, c app.Contracts, scope, permission string, op huma.Operation, fn func(context.Context, *I) (*O, error)) {
	if h.uc == nil {
		app.Stub[I, O](c, scope, permission, op)
		return
	}
	app.Handle(c, scope, permission, op, func(ctx context.Context, in *I) (*O, error) {
		out, err := fn(ctx, in)
		if err != nil {
			return nil, studentProblem(err)
		}
		return out, nil
	})
}

func studentProblem(err error) error {
	var wrong domain.BirthDateWrongError
	if errors.As(err, &wrong) {
		return problem(422, "birth-date-incorrect", fmt.Sprintf("Tanggal lahir tidak cocok. Sisa %d percobaan.", wrong.AttemptsLeft))
	}
	for _, p := range []struct {
		err    error
		status int
		title  string
	}{
		{domain.ErrStudentNotReady, 422, "Siswa ini belum bisa punya akun. Hubungi sekolah."},
		{domain.ErrStudentLinked, 409, "Siswa ini sudah punya akun"},
		{domain.ErrStudentAccountTaken, 409, "Akun ini sudah dipakai siswa lain di sekolah ini. Gunakan akun email yang berbeda."},
		{domain.ErrAccountNotStudent, 409, "Akun ini milik wali atau pegawai. Masuk dengan akun email siswa."},
		{domain.ErrOtherFoundation, 409, "Akun ini terdaftar di yayasan lain. Gunakan akun email yang berbeda."},
		{domain.ErrAccountInactive, 403, "Akun Anda dinonaktifkan"},
	} {
		if errors.Is(err, p.err) {
			return problem(p.status, p.err.Error(), p.title)
		}
	}
	return lifecycleProblem(err)
}

func toStudentInvitation(i domain.PersonInvitation) StudentInvitation {
	return StudentInvitation{ID: i.ID, StudentID: i.PersonID, MaskedEmail: i.EmailHint, Status: i.Status, ExpiresAt: i.ExpiresAt, CreatedAt: i.CreatedAt}
}

func toStudentLink(l domain.PersonLink) StudentAccountLink {
	return StudentAccountLink{ID: l.ID, StudentID: l.PersonID, LinkedAt: l.LinkedAt}
}

func (h studentHandlers) status(ctx context.Context, in *studentPath) (*result[StudentAccess], error) {
	s, err := h.uc.Status(ctx, in.StudentID)
	if err != nil {
		return nil, err
	}
	out := StudentAccess{StudentID: in.StudentID, Standing: s.Standing}
	if s.Link != nil {
		out.Link = new(toStudentLink(*s.Link))
	}
	if s.Invitation != nil {
		out.Invitation = new(toStudentInvitation(*s.Invitation))
	}
	return &result[StudentAccess]{Body: out}, nil
}

func (h studentHandlers) invite(ctx context.Context, in *inviteStudentInput) (*keyed[StudentInvitation], error) {
	i, replay, err := h.uc.Invite(ctx, in.IdempotencyKey, in.Body.StudentID, in.Body.Email)
	if err != nil {
		return nil, err
	}
	return &keyed[StudentInvitation]{IdempotentReplayed: replayed(replay), Body: toStudentInvitation(i)}, nil
}

func (h studentHandlers) revokeInvitation(ctx context.Context, in *InvitationPath) (*result[StudentInvitation], error) {
	i, err := h.uc.Store.RevokeInvitation(ctx, in.InvitationID)
	if err != nil {
		return nil, err
	}
	return &result[StudentInvitation]{Body: toStudentInvitation(i)}, nil
}

func (h studentHandlers) revokeLink(ctx context.Context, in *studentLinkPath) (*result[StudentAccountLink], error) {
	l, err := h.uc.Store.RevokeLink(ctx, in.LinkID)
	if err != nil {
		return nil, err
	}
	return &result[StudentAccountLink]{Body: toStudentLink(l)}, nil
}

func (h studentHandlers) inspect(ctx context.Context, in *inspectInvitationInput) (*result[StudentInvitationPreview], error) {
	p, err := h.uc.Preview(ctx, in.Token)
	if err != nil {
		return nil, err
	}
	return &result[StudentInvitationPreview]{Body: StudentInvitationPreview{Status: p.Invitation.Status, UnitName: p.UnitName, MaskedEmail: p.Invitation.EmailHint, ExpiresAt: p.Invitation.ExpiresAt}}, nil
}

func (h studentHandlers) accept(ctx context.Context, in *acceptStudentInput) (*result[AcceptedInvitation], error) {
	user, _ := ctx.Value(clerkUserKey{}).(string)
	a, unit, _, err := h.uc.Accept(ctx, in.Body.Token, in.Body.BirthDate.String(), user)
	if err != nil {
		return nil, err
	}
	return &result[AcceptedInvitation]{Body: AcceptedInvitation{UnitID: &unit, Account: toAccount(a)}}, nil
}
