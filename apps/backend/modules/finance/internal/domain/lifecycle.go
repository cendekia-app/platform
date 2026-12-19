package domain

import (
	"errors"
	"strings"
	"unicode/utf8"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

var (
	// ErrStudentNotRegistered means the student is absent or outside the current enrolment.
	ErrStudentNotRegistered = errors.New("murid tidak terdaftar")
	ErrAccountExists        = errors.New("rekening sudah ada")
	ErrInvalidStatus        = errors.New("status rekening atau kartu tidak sesuai")
	ErrAccountNotEmpty      = errors.New("saldo rekening belum kosong")
	ErrAccountForbidden     = errors.New("akses ke rekening ini ditolak")
	ErrStaleVersion         = errors.New("data telah berubah")
	ErrPendingDeposit       = errors.New("masih ada setoran yang belum dihitung")
)

// ChangeStatus contains the verified staff roles and requested transition.
type ChangeStatus struct {
	AccountID, Actor     value.ID
	Principal, Treasurer bool
	Version              int32
	To, Reason           string
	On                   value.Date
}

// ValidateChange checks the current version, role, transition and balance.
func (a Account) ValidateChange(c ChangeStatus) error {
	if c.Actor == (value.ID{}) || c.On.IsZero() || (!c.Treasurer && !c.Principal) {
		return ErrAccountForbidden
	}
	if c.Version != a.Version {
		return ErrStaleVersion
	}
	if a.Status == "closed" {
		return ErrInvalidStatus
	}
	return a.validateTransition(c)
}

func (a Account) validateTransition(c ChangeStatus) error {
	switch c.To {
	case "frozen":
		n := utf8.RuneCountInString(strings.TrimSpace(c.Reason))
		if a.Status != "active" || n < 10 || n > 500 {
			return ErrInvalidStatus
		}
	case "active":
		if !c.Principal {
			return ErrAccountForbidden
		}
		if a.Status != "frozen" {
			return ErrInvalidStatus
		}
	case "closed":
		if !c.Treasurer {
			return ErrAccountForbidden
		}
		if a.Status != "active" && a.Status != "frozen" {
			return ErrInvalidStatus
		}
		if a.Balance != 0 {
			return ErrAccountNotEmpty
		}
	default:
		return ErrInvalidStatus
	}
	return nil
}
