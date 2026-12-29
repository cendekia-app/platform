package http

import (
	"context"
	"errors"

	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/modules/access"
	"github.com/cendekia-app/platform/apps/backend/modules/auth/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/auth/internal/domain"
)

func lifecycleProblem(err error) error {
	for _, p := range []struct {
		err    error
		status int
		title  string
	}{
		{application.ErrSelf, 422, "Anda tidak bisa mengubah akun sendiri"},
		{application.ErrResetEmail, 422, "Gunakan alamat email baru yang valid"},
		{application.ErrLast, 422, "Unit harus punya setidaknya satu operator"},
		{application.ErrMissing, 404, "Data tidak ditemukan"},
		{application.ErrAlreadyActive, 409, "Akun ini masih aktif"},
		{application.ErrAlreadyInactive, 409, "Akun ini sudah dinonaktifkan"},
		{application.ErrInactive, 422, "Aktifkan akun ini terlebih dahulu"},
		{application.ErrNotPending, 409, "Undangan ini sudah tidak berlaku"},
		{application.ErrNotResendable, 409, "Undangan ini tidak bisa dikirim ulang"},
		{application.ErrCursor, 422, "Penanda halaman tidak valid"},
	} {
		if errors.Is(err, p.err) {
			return problem(p.status, p.err.Error(), p.title)
		}
	}
	return invitationProblem(err)
}

func toAccount(a application.Account) Account {
	return Account{ID: a.ID, Kind: a.Kind, StaffID: a.StaffID, FoundationID: a.FoundationID, Status: a.Status, CreatedAt: a.CreatedAt, Version: a.Version, DeactivatedAt: a.DeactivatedAt, MFAEnrolled: a.MFAEnrolled}
}

func toBoard(i domain.Invitation) BoardInvitation {
	return BoardInvitation{ID: i.ID, FoundationID: *i.Board, MaskedEmail: i.MaskedEmail(), Status: i.Status, AccountID: i.AccountID, ExpiresAt: i.ExpiresAt, InvitedBy: i.InvitedBy, CreatedAt: i.CreatedAt, Version: i.Version}
}

func (h invitationHandlers) listInvitations(ctx context.Context, in *listInvitationsInput) (*result[InvitationPage], error) {
	if h.uc == nil || h.uc.Lifecycle == nil {
		return nil, errNotImplemented
	}
	list, next, err := h.uc.Lifecycle.List(ctx, application.Page{Limit: in.Limit, Cursor: in.Cursor, Status: in.Status, Staff: in.StaffID})
	if err != nil {
		return nil, lifecycleProblem(err)
	}
	items := make([]Invitation, len(list))
	for j, i := range list {
		items[j] = toInvitation(i)
	}
	return &result[InvitationPage]{Body: InvitationPage{Items: items, NextCursor: next}}, nil
}

func (h invitationHandlers) resendInvitation(ctx context.Context, in *resendInvitationInput) (*keyed[Invitation], error) {
	if h.uc == nil || h.uc.Lifecycle == nil {
		return nil, errNotImplemented
	}
	i, replay, err := h.uc.Lifecycle.Resend(ctx, in.InvitationID, in.IdempotencyKey)
	if err != nil {
		return nil, lifecycleProblem(err)
	}
	return &keyed[Invitation]{Body: toInvitation(i), IdempotentReplayed: replayed(replay)}, nil
}

func (h invitationHandlers) revokeInvitation(ctx context.Context, in *InvitationPath) (*result[Invitation], error) {
	if h.uc == nil || h.uc.Lifecycle == nil {
		return nil, errNotImplemented
	}
	i, err := h.uc.Lifecycle.Revoke(ctx, in.InvitationID, false)
	if err != nil {
		return nil, lifecycleProblem(err)
	}
	return &result[Invitation]{Body: toInvitation(i)}, nil
}

func (h invitationHandlers) listBoardInvitations(ctx context.Context, in *listBoardInvitationsInput) (*result[BoardInvitationPage], error) {
	if h.uc == nil || h.uc.Lifecycle == nil {
		return nil, errNotImplemented
	}
	list, next, err := h.uc.Lifecycle.List(tenancy.WithConsole(ctx), application.Page{Limit: in.Limit, Cursor: in.Cursor, Status: in.Status, Board: &in.FoundationID})
	if err != nil {
		return nil, lifecycleProblem(err)
	}
	items := make([]BoardInvitation, len(list))
	for j, i := range list {
		items[j] = toBoard(i)
	}
	return &result[BoardInvitationPage]{Body: BoardInvitationPage{Items: items, NextCursor: next}}, nil
}

func (h invitationHandlers) createBoardInvitation(ctx context.Context, in *createBoardInvitationInput) (*keyed[BoardInvitation], error) {
	if h.uc == nil || h.uc.Lifecycle == nil {
		return nil, errNotImplemented
	}
	i, replay, err := h.uc.Lifecycle.Board(tenancy.WithConsole(ctx), in.Body.FoundationID, in.Body.Email, in.IdempotencyKey)
	if err != nil {
		return nil, lifecycleProblem(err)
	}
	return &keyed[BoardInvitation]{Body: toBoard(i), IdempotentReplayed: replayed(replay)}, nil
}

func (h invitationHandlers) revokeBoardInvitation(ctx context.Context, in *InvitationPath) (*result[BoardInvitation], error) {
	if h.uc == nil || h.uc.Lifecycle == nil {
		return nil, errNotImplemented
	}
	i, err := h.uc.Lifecycle.Revoke(tenancy.WithConsole(ctx), in.InvitationID, true)
	if err != nil {
		return nil, lifecycleProblem(err)
	}
	return &result[BoardInvitation]{Body: toBoard(i)}, nil
}

func (h invitationHandlers) listAccounts(ctx context.Context, in *listAccountsInput) (*result[AccountPage], error) {
	if h.uc == nil || h.uc.Lifecycle == nil {
		return nil, errNotImplemented
	}
	list, next, err := h.uc.Lifecycle.Accounts(ctx, application.Page{Limit: in.Limit, Cursor: in.Cursor, Status: in.Status})
	if err != nil {
		return nil, lifecycleProblem(err)
	}
	items := make([]Account, len(list))
	for j, a := range list {
		items[j] = toAccount(a)
	}
	return &result[AccountPage]{Body: AccountPage{Items: items, NextCursor: next}}, nil
}

func accountResponse(a application.Account, err error) (*result[Account], error) {
	if err != nil {
		return nil, lifecycleProblem(err)
	}
	return &result[Account]{Body: toAccount(a)}, nil
}

func (h invitationHandlers) getAccount(ctx context.Context, in *AccountPath) (*result[Account], error) {
	if h.uc == nil || h.uc.Lifecycle == nil {
		return nil, errNotImplemented
	}
	return accountResponse(h.uc.Lifecycle.Get(ctx, in.AccountID))
}

func (h invitationHandlers) deactivateAccount(ctx context.Context, in *AccountPath) (*result[Account], error) {
	if h.uc == nil || h.uc.Lifecycle == nil {
		return nil, errNotImplemented
	}
	return accountResponse(h.uc.Lifecycle.Change(ctx, in.AccountID, false))
}

func (h invitationHandlers) reactivateAccount(ctx context.Context, in *AccountPath) (*result[Account], error) {
	if h.uc == nil || h.uc.Lifecycle == nil {
		return nil, errNotImplemented
	}
	return accountResponse(h.uc.Lifecycle.Change(ctx, in.AccountID, true))
}

func (h invitationHandlers) resetAccountSignIn(ctx context.Context, in *resetAccountSignInInput) (*keyed[ResetSignInResult], error) {
	if h.uc == nil || h.uc.Lifecycle == nil {
		return nil, errNotImplemented
	}
	a, link, replay, err := h.uc.Lifecycle.Reset(ctx, in.AccountID, in.IdempotencyKey, in.Body.NewEmail)
	if errors.Is(err, access.ErrRoleNotGrantable) {
		return nil, problem(422, "role-not-grantable", "Anda tidak bisa mengganti email untuk orang ini. Minta kepala sekolah atau tim Cendekia.")
	}
	if err != nil {
		return nil, lifecycleProblem(err)
	}
	out := ResetSignInResult{Account: toAccount(a)}
	if link != nil {
		i := toInvitation(*link)
		out.RelinkInvitation = &i
	}
	return &keyed[ResetSignInResult]{Body: out, IdempotentReplayed: replayed(replay)}, nil
}
