package application

import (
	"errors"
	"time"

	"github.com/cendekia-app/platform/apps/backend/engines/ledger"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/roster"
)

var (
	ErrReportPeriod  = errors.New("periode laporan tidak valid")
	ErrReportMissing = errors.New("laporan tidak ditemukan")
	ErrReportDenied  = errors.New("laporan tidak dapat dibuka")
)

type ReportPeriod struct{ From, To value.Date }

func (p ReportPeriod) Validate(today value.Date) error {
	if p.From.IsZero() || p.To.IsZero() || p.From.After(p.To) || p.To.After(today) || p.To.After(p.From.AddDays(365)) {
		return ErrReportPeriod
	}
	return nil
}

type ReportAmounts struct {
	Opening, Deposits, Deductions, Withdrawals, Corrections, Payouts, Closing value.Rupiah
}

func (a *ReportAmounts) Add(b ReportAmounts) error {
	for _, pair := range []struct {
		dst   *value.Rupiah
		delta value.Rupiah
	}{
		{&a.Opening, b.Opening}, {&a.Deposits, b.Deposits}, {&a.Deductions, b.Deductions},
		{&a.Withdrawals, b.Withdrawals}, {&a.Corrections, b.Corrections}, {&a.Payouts, b.Payouts}, {&a.Closing, b.Closing},
	} {
		next, err := ledger.ExactSum(*pair.dst, pair.delta)
		if err != nil {
			return err
		}
		*pair.dst = next
	}
	return nil
}

type ReportPosting struct {
	ID, Recorder    value.ID
	On              value.Date
	At              time.Time
	Source          ledger.Source
	Change, Balance value.Rupiah
	Channel         string
}

func (p ReportPosting) Kind() string {
	switch string(p.Source) {
	case string(ledger.SourceCollectiveDeposit), string(ledger.SourceTellerDeposit), string(ledger.SourceDepositCredit), string(ledger.SourceMigration):
		return "deposit"
	case string(ledger.SourceReversal):
		return "reversal"
	case "finance.deduction":
		return "deduction"
	case "finance.withdrawal":
		return "withdrawal"
	case "finance.savings_payout":
		return "payout"
	default:
		return "deposit_correction"
	}
}

func (p ReportPosting) amounts() ReportAmounts {
	a := ReportAmounts{Closing: p.Change}
	switch p.Kind() {
	case "deposit":
		a.Deposits = p.Change
	case "deduction":
		a.Deductions = -p.Change
	case "withdrawal":
		a.Withdrawals = -p.Change
	case "payout":
		a.Payouts = -p.Change
	default:
		a.Corrections = p.Change
	}
	return a
}

type ReportAccount struct {
	ID, Student value.ID
	Name        string
	Active      bool
	Last        *value.Date
	Totals      ReportAmounts
	Postings    []ReportPosting
}

// Split assigns opening once and each movement to the class on its posting date.
func (a ReportAccount) Split(spans []roster.ReportSpan) (map[value.ID]ReportAmounts, error) {
	rows := make(map[value.ID]ReportAmounts, len(spans))
	for _, s := range spans {
		rows[s.Class] = ReportAmounts{}
	}
	if len(spans) > 0 {
		first := spans[0]
		for _, s := range spans {
			if s.From.Before(first.From) {
				first = s
			}
		}
		rows[first.Class] = ReportAmounts{Opening: a.Totals.Opening, Closing: a.Totals.Opening}
	}
	for _, p := range a.Postings {
		var class value.ID
		for _, s := range spans {
			if !p.On.Before(s.From) && !p.On.After(s.To) {
				class = s.Class
				break
			}
		}
		row := rows[class]
		if err := row.Add(p.amounts()); err != nil {
			return nil, err
		}
		rows[class] = row
	}
	if len(spans) == 0 {
		rows[value.ID{}] = a.Totals
	}
	return rows, nil
}

// AddMovements adds the sum of the postings of one source.
func (a *ReportAmounts) AddMovements(source ledger.Source, change value.Rupiah) error {
	return a.Add(ReportPosting{Source: source, Change: change}.amounts())
}

func (a *ReportAccount) Append(p ReportPosting) error {
	if err := a.Totals.Add(p.amounts()); err != nil {
		return err
	}
	p.Balance = a.Totals.Closing
	a.Postings = append(a.Postings, p)
	return nil
}
