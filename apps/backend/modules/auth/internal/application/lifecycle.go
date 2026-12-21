package application

import (
	"context"
	"errors"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/auth/internal/domain"
)

var (
	ErrMissing         = errors.New("not-found")
	ErrSelf            = errors.New("self-account-action")
	ErrResetEmail      = errors.New("invalid-reset-email")
	ErrLast            = errors.New("last-operator")
	ErrInactive        = errors.New("account-deactivated-target")
	ErrAlreadyInactive = errors.New("account-already-deactivated")
	ErrAlreadyActive   = errors.New("account-not-deactivated")
	ErrNotPending      = errors.New("invitation-not-pending")
	ErrNotResendable   = errors.New("invitation-not-resendable")
	ErrCursor          = errors.New("invalid-cursor")
)

type Page struct {
	Limit                 int32
	Status, Cursor, Staff string
	Board                 *value.ID
}

type Lifecycle interface {
	List(context.Context, Page) ([]domain.Invitation, *string, error)
	Resend(context.Context, value.ID, string) (domain.Invitation, bool, error)
	Revoke(context.Context, value.ID, bool) (domain.Invitation, error)
	Board(context.Context, value.ID, string, string) (domain.Invitation, bool, error)
	Accounts(context.Context, Page) ([]Account, *string, error)
	Get(context.Context, value.ID) (Account, error)
	Change(context.Context, value.ID, bool) (Account, error)
	Reset(context.Context, value.ID, string, *string) (Account, *domain.Invitation, bool, error)
}
