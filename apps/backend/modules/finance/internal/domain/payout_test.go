package domain

import (
	"errors"
	"testing"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

func TestPayoutPlan(t *testing.T) {
	t.Parallel()
	today := date(t, "2027-03-01")
	treasurer := CashActor{Staff: value.NewID(), Treasurer: true}
	a, b := value.NewID(), value.NewID()
	for name, tt := range map[string]struct {
		actor CashActor
		plan  PayoutPlan
		want  error
	}{
		"today":       {treasurer, PayoutPlan{PayOn: today, Classes: []value.ID{a, b, a}}, nil},
		"past":        {treasurer, PayoutPlan{PayOn: today.AddDays(-1), Classes: []value.ID{a}}, ErrPayoutDatePast},
		"no class":    {treasurer, PayoutPlan{PayOn: today}, ErrInvalidStatus},
		"blank class": {treasurer, PayoutPlan{PayOn: today, Classes: []value.ID{{}}}, ErrInvalidStatus},
		"teller":      {CashActor{Teller: true}, PayoutPlan{PayOn: today, Classes: []value.ID{a}}, ErrForbidden},
	} {
		got, err := tt.plan.Validate(tt.actor, today)
		if !errors.Is(err, tt.want) {
			t.Errorf("%s: %v", name, err)
		}
		if tt.want == nil && len(got.Classes) != 2 {
			t.Errorf("%s: a class is planned once, got %d", name, len(got.Classes))
		}
	}
}

func TestPayoutDecisions(t *testing.T) {
	t.Parallel()
	maker, principal := value.NewID(), CashActor{Staff: value.NewID(), Principal: true}
	treasurer := CashActor{Staff: maker, Treasurer: true}
	both := CashActor{Staff: maker, Treasurer: true, Principal: true}
	paid := []PayoutClass{{Paid: 1}}
	for name, tt := range map[string]struct {
		status  string
		classes []PayoutClass
		actor   CashActor
		action  string
		reason  string
		version int32
		want    error
		next    string
	}{
		"approve":                 {"waiting", nil, principal, "approve", "", 1, nil, "open"},
		"maker approves":          {"waiting", nil, both, "approve", "", 1, ErrPayoutMaker, ""},
		"maker rejects":           {"waiting", nil, both, "reject", "Salah hari", 1, ErrPayoutMaker, ""},
		"treasurer approves":      {"waiting", nil, treasurer, "approve", "", 1, ErrForbidden, ""},
		"approve twice":           {"open", nil, principal, "approve", "", 1, ErrPayoutState, ""},
		"old version":             {"waiting", nil, principal, "approve", "", 2, ErrStaleVersion, ""},
		"send back":               {"waiting", nil, principal, "reject", "Ganti hari", 1, nil, "rejected"},
		"send back without words": {"waiting", nil, principal, "reject", "  ", 1, ErrInvalidStatus, ""},
		"cancel waiting":          {"waiting", nil, treasurer, "cancel", "Batal dulu", 1, nil, "cancelled"},
		"cancel open":             {"open", nil, treasurer, "cancel", "Batal dulu", 1, nil, "cancelled"},
		"cancel after a payment":  {"open", paid, treasurer, "cancel", "Batal dulu", 1, ErrPayoutPaid, ""},
		"end":                     {"open", paid, both, "close", "", 1, nil, "closed"},
		"end waiting":             {"waiting", nil, treasurer, "close", "", 1, ErrPayoutState, ""},
		"principal ends":          {"open", nil, principal, "close", "", 1, ErrForbidden, ""},
		"unknown":                 {"open", nil, treasurer, "reopen", "", 1, ErrInvalidStatus, ""},
	} {
		b := PayoutBatch{Status: tt.status, Classes: tt.classes, RequestedBy: maker, Version: 1}
		got, err := b.Decide(tt.actor, PayoutDecision{Version: tt.version, Action: tt.action, Reason: tt.reason}, time.Now())
		if !errors.Is(err, tt.want) {
			t.Errorf("%s: %v", name, err)
			continue
		}
		if tt.want == nil && (got.Status != tt.next || got.Version != 2) {
			t.Errorf("%s: became %s version %d", name, got.Status, got.Version)
		}
	}
}

func TestDuePayoutBlocked(t *testing.T) {
	t.Parallel()
	left := date(t, "2027-06-20")
	for name, tt := range map[string]struct {
		due  DuePayout
		want error
	}{
		"ready":                          {DuePayout{Balance: 1}, nil},
		"empty":                          {DuePayout{}, ErrNothingToPay},
		"frozen":                         {DuePayout{Balance: 1, Frozen: true}, ErrAccountFrozen},
		"debit waits":                    {DuePayout{Balance: 1, DebitPending: true}, ErrDebitPending},
		"deposit waits, pupil stays":     {DuePayout{Balance: 1, DepositPending: true}, nil},
		"deposit waits, pupil has left":  {DuePayout{Balance: 1, DepositPending: true, LeftOn: &left}, ErrPayoutUncounted},
		"nothing waits, pupil has left ": {DuePayout{Balance: 1, LeftOn: &left}, nil},
	} {
		if err := tt.due.Blocked(); !errors.Is(err, tt.want) {
			t.Errorf("%s: %v", name, err)
		}
	}
}
