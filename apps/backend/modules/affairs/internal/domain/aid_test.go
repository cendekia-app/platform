package domain

import (
	"errors"
	"testing"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// AC-009: every step keeps its own day, and only an award carries an amount.
func TestAidClean(t *testing.T) {
	day := func(text string) *value.Date {
		on, err := value.ParseDate(text)
		if err != nil {
			t.Fatal(err)
		}
		return &on
	}
	today, amount := *day("2027-02-12"), value.Rupiah(450000)
	proposal := AidRecord{Period: "  2027 ", Ground: "KIP", ProposedOn: *day("2027-01-10"), Decision: AidPending}
	awarded := proposal
	awarded.Decision, awarded.DecidedOn, awarded.Amount = AidAwarded, day("2027-02-01"), &amount

	for name, c := range map[string]struct {
		base   AidRecord
		change func(*AidRecord)
		field  string
	}{
		"proposal":                {proposal, func(*AidRecord) {}, ""},
		"account already active":  {proposal, func(a *AidRecord) { a.ActiveOn = day("2026-01-01") }, ""},
		"award":                   {awarded, func(*AidRecord) {}, ""},
		"received":                {awarded, func(a *AidRecord) { a.Receipt = day("2027-02-01") }, ""},
		"no period":               {proposal, func(a *AidRecord) { a.Period = " " }, "body.period"},
		"no ground":               {proposal, func(a *AidRecord) { a.Ground = "" }, "body.ground"},
		"future":                  {proposal, func(a *AidRecord) { a.ActiveOn = day("2027-02-13") }, "body.activeOn"},
		"pending with a day":      {proposal, func(a *AidRecord) { a.DecidedOn = day("2027-02-01") }, "body.decidedOn"},
		"pending with amount":     {proposal, func(a *AidRecord) { a.Amount = &amount }, "body.amount"},
		"decided without a day":   {awarded, func(a *AidRecord) { a.DecidedOn = nil }, "body.decidedOn"},
		"decided before proposed": {awarded, func(a *AidRecord) { a.DecidedOn = day("2027-01-09") }, "body.decidedOn"},
		"award without amount":    {awarded, func(a *AidRecord) { a.Amount = nil }, "body.amount"},
		"declined with amount":    {awarded, func(a *AidRecord) { a.Decision = AidDeclined }, "body.amount"},
		"receipt without award":   {proposal, func(a *AidRecord) { a.Receipt = day("2027-02-01") }, "body.receivedOn"},
		"receipt before decision": {awarded, func(a *AidRecord) { a.Receipt = day("2027-01-31") }, "body.receivedOn"},
	} {
		a := c.base
		c.change(&a)
		got, err := a.Clean(today)
		var refused *FieldError
		switch {
		case c.field == "" && (err != nil || got.Period != "2027"):
			t.Errorf("%s: period %q, %v", name, got.Period, err)
		case c.field != "" && (!errors.As(err, &refused) || refused.Field != c.field):
			t.Errorf("%s: %v, want %s", name, err, c.field)
		}
	}
}
