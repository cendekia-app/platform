package domain_test

import (
	"errors"
	"testing"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/setting/internal/domain"
)

func ptr[T any](v T) *T { return &v }

func date(t *testing.T, s string) value.Date {
	t.Helper()
	d, err := value.ParseDate(s)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func TestCheck(t *testing.T) {
	channels := domain.PolicyDef{Key: "finance.c", Type: domain.TypeChoices, Options: []string{"collective", "teller"}, MinItems: 1, MaxItems: 2}
	line := domain.PolicyDef{Key: "finance.l", Type: domain.TypeAmountLimit, MinAmount: 1, MaxAmount: 100_000_000}
	open := line
	open.NoLimitOK = true
	clock := domain.PolicyDef{Key: "finance.t", Type: domain.TypeTimeOfDay, Earliest: "06:00", Latest: "20:00"}
	cash := domain.PolicyDef{Key: "finance.d", Type: domain.TypeDenominations, MinItems: 1, MaxItems: 50, MinAmount: 1, MaxAmount: 100_000_000}
	for name, c := range map[string]struct {
		def  domain.PolicyDef
		v    domain.Value
		fine bool
	}{
		"choices":            {channels, domain.Value{Choices: &[]string{"teller"}}, true},
		"unknown option":     {channels, domain.Value{Choices: &[]string{"cash"}}, false},
		"empty set":          {channels, domain.Value{Choices: &[]string{}}, false},
		"wrong member":       {channels, domain.Value{Amount: ptr(value.Rupiah(5))}, false},
		"two members":        {line, domain.Value{Amount: ptr(value.Rupiah(5)), Boolean: ptr(true)}, false},
		"over the cap":       {line, domain.Value{Amount: ptr(value.Rupiah(100_000_001))}, false},
		"no limit refused":   {line, domain.Value{NoLimit: ptr(true)}, false},
		"no limit allowed":   {open, domain.Value{NoLimit: ptr(true)}, true},
		"time in range":      {clock, domain.Value{TimeOfDay: ptr("13:05")}, true},
		"time off step":      {clock, domain.Value{TimeOfDay: ptr("13:02")}, false},
		"time too early":     {clock, domain.Value{TimeOfDay: ptr("05:55")}, false},
		"note and coin 1000": {cash, domain.Value{Denominations: &[]domain.Denomination{{Value: 1000, Form: "note"}, {Value: 1000, Form: "coin"}}}, true},
		"duplicate pair":     {cash, domain.Value{Denominations: &[]domain.Denomination{{Value: 1000, Form: "note"}, {Value: 1000, Form: "note"}}}, false},
	} {
		if err := c.def.Check(c.v); (err == nil) != c.fine || err != nil && !errors.Is(err, domain.ErrInvalidValue) {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func TestDecide(t *testing.T) {
	now := time.Date(2027, 1, 12, 3, 0, 0, 0, time.UTC)
	pending := domain.Change{Status: domain.Proposed, ProposedBy: "maker", EffectiveFrom: date(t, "2027-01-11"), Version: 1}
	for name, c := range map[string]struct {
		change domain.Change
		d      domain.Decision
		by     string
		today  string
		status domain.Status
		err    error
	}{
		"approve":          {pending, domain.Approve, "checker", "2027-01-11", domain.Approved, nil},
		"own approval":     {pending, domain.Approve, "maker", "2027-01-11", domain.Proposed, domain.ErrSamePerson},
		"date passed":      {pending, domain.Approve, "checker", "2027-01-12", domain.Proposed, domain.ErrDatePassed},
		"reject late":      {pending, domain.Reject, "checker", "2027-01-12", domain.Rejected, nil},
		"withdraw":         {pending, domain.Withdraw, "maker", "2027-01-11", domain.Withdrawn, nil},
		"withdraw another": {pending, domain.Withdraw, "checker", "2027-01-11", domain.Proposed, domain.ErrNotProposer},
		"decided":          {domain.Change{Status: domain.Rejected}, domain.Approve, "checker", "2027-01-11", domain.Rejected, domain.ErrDecided},
	} {
		got, err := c.change.Decide(c.d, c.by, nil, now, date(t, c.today))
		if !errors.Is(err, c.err) || got.Status != c.status {
			t.Errorf("%s: status %s, err %v", name, got.Status, err)
		}
	}
}
