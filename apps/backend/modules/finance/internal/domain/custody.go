package domain

import (
	"errors"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

var (
	ErrTransferPair  = errors.New("transfer-pair-not-allowed")
	ErrCustodyClosed = errors.New("custody-account-closed")
	lastFour         = regexp.MustCompile(`^[0-9]{4}$`)
)

type CustodyAccount struct {
	ID                  value.ID
	Kind, Label, Status string
	Holder              *value.ID
	HolderName          string
	Bank, Last4         *string
	Balance             *value.Rupiah
	Created             time.Time
	CanPayWithdrawal    bool
}

// PayableForWithdrawal matches the withdrawal write rule: treasurer from the safe, teller from their own drawer.
func (a CustodyAccount) PayableForWithdrawal(actor CashActor) bool {
	if a.Status != "active" {
		return false
	}
	if a.Kind == "safe" {
		return actor.Treasurer
	}
	return a.Kind == "staff" && actor.Teller && a.Holder != nil && *a.Holder == actor.Staff
}

type BankCommand struct{ Key, Label, Bank, Last4 string }

func (c BankCommand) Valid() bool {
	label, bank := utf8.RuneCountInString(strings.TrimSpace(c.Label)), utf8.RuneCountInString(strings.TrimSpace(c.Bank))
	return label >= 1 && label <= 60 && bank >= 2 && bank <= 60 && lastFour.MatchString(c.Last4)
}

type TransferCommand struct {
	From, To       value.ID
	Amount         value.Rupiah
	Key, Reference string
}

type CashTransfer struct {
	ID, From, To, Actor value.ID
	Amount              value.Rupiah
	Reference, Kind     string
	On                  value.Date
	Created             time.Time
}

func (c TransferCommand) Check(from, to CustodyAccount) (string, error) {
	if from.Status != "active" || to.Status != "active" {
		return "", ErrCustodyClosed
	}
	if c.Amount < 1 || c.Amount > 1_000_000_000_000 || strings.TrimSpace(c.Reference) == "" || utf8.RuneCountInString(c.Reference) > 40 {
		return "", ErrCashInvalid
	}
	if from.Kind == "safe" && to.Kind == "bank" {
		return "safe_to_bank", nil
	}
	if from.Kind == "bank" && to.Kind == "safe" {
		return "bank_to_safe", nil
	}
	return "", ErrTransferPair
}
