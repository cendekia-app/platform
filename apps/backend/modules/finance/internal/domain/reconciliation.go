package domain

import (
	"errors"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// ErrLedgerDifference prevents locking a day until a clean reconciliation.
var ErrLedgerDifference = errors.New("ledger-difference")

// Reconciliation is the common summary. Only a console read loads the evidence.
type Reconciliation struct {
	ID, UnitID, RunID                   value.ID
	StartedAt                           time.Time
	FinishedAt                          *time.Time
	Status                              string
	Journals, Accounts, Postings, Count int32
	Failure                             *string
	Differences                         []LedgerDifference
}

// LedgerDifference uses the evidence format persisted by the nightly ledger job.
type LedgerDifference struct {
	Check            string       `json:"check"`
	Journal          *value.ID    `json:"journalId"`
	Account          *value.ID    `json:"accountId"`
	Posting          *value.ID    `json:"postingId"`
	Expected         value.Rupiah `json:"expected"`
	Actual           value.Rupiah `json:"actual"`
	AmountOutOfRange bool         `json:"-"`
}
