package domain

import (
	"errors"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// ErrReceiptNotFound hides a receipt of another class or unit exactly like one that does not exist.
var ErrReceiptNotFound = errors.New("bukti setoran tidak ditemukan")

// ErrAuditUnavailable means a read could not be logged, so nothing is returned (FR-017).
var ErrAuditUnavailable = errors.New("pencatatan aktivitas belum tersedia")

// ReceiptSlip is the slip issued with a deposit line (FR-016). Everything on it is the snapshot taken when the line was
// recorded, so a later class change or correction never rewrites it. The names are read from people when it is shown.
type ReceiptSlip struct {
	Position                             byte
	ID, Deposit, Account, Student, Class value.ID
	Number, Channel, Status              string
	Amount, BalanceAfter, Pending        value.Rupiah
	On                                   value.Date
	Staff                                value.ID
	StudentName, StaffName               string
}
