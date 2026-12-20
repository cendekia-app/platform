//go:build integration

package postgres_test

import (
	"context"
	"errors"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
	"github.com/cendekia-app/platform/apps/backend/modules/people"
	"sync"
	"testing"
	"time"
)

type guardianDesk struct {
	people.Service
	guardian, person value.ID
	failure          error
	calls            int
}

func (g *guardianDesk) Staff(_ context.Context, id value.ID, _ value.Date) (people.StaffInfo, error) {
	return people.StaffInfo{ID: id, PersonID: id}, nil
}
func (g *guardianDesk) GuardiansOf(context.Context, value.ID) ([]people.GuardianInfo, error) {
	return []people.GuardianInfo{{ID: g.guardian, PersonID: g.person}}, nil
}
func (g *guardianDesk) VerifyGuardianPINFor(context.Context, value.ID, string, people.Purpose) error {
	g.calls++
	return g.failure
}
func TestGuardianDecision(t *testing.T) {
	x := cashSetup(t)
	p := purpose(t, x)
	s := debitStore(x)
	g := &guardianDesk{guardian: value.NewID(), person: value.NewID()}
	s.People = g
	d := request(t, x, s, p.ID, 5000)
	c := domain.DeskDecision{Kind: "deduction", ID: d.ID, Version: 1, Key: "approve", Approve: true, Guardian: g.guardian}
	if _, _, err := s.Decide(x.ctx, x.counter, c, ""); !errors.Is(err, domain.Refusal("same-person-refused")) {
		t.Fatal(err)
	}
	g.person = x.counter.Staff
	if _, _, err := s.Decide(x.ctx, x.holder, c, ""); !errors.Is(err, domain.Refusal("same-person-refused")) {
		t.Fatal(err)
	}
	g.person = value.NewID()
	c.Guardian = value.NewID()
	if _, _, err := s.Decide(x.ctx, x.holder, c, ""); !errors.Is(err, domain.Refusal("guardian-not-linked")) || g.calls != 0 {
		t.Fatal(err)
	}
	c.Guardian = g.guardian
	for _, err := range []error{people.ErrPINNotSet, &people.ErrPINIncorrect{AttemptsLeft: 4}, &people.ErrPINLocked{Until: time.Now().Add(time.Minute)}} {
		g.failure = err
		if _, _, got := s.Decide(x.ctx, x.holder, c, ""); !errors.Is(got, err) {
			t.Fatal(got)
		}
	}
	assertCashIsolation(t, x, "pin_failure")
	g.failure = nil
	if _, _, err := s.Decide(x.ctx, x.holder, c, ""); !errors.Is(err, domain.Refusal("insufficient-balance")) {
		t.Fatal(err)
	}
	c.Approve = false
	row, _, err := s.Decide(x.ctx, x.holder, c, "")
	if err != nil || row.Status != "declined" || row.PostingDate != nil {
		t.Fatal(row, err)
	}
	assertCashIsolation(t, x, "debit_approval")
	other := tenancy.With(x.ctx, tenancy.Scope{Unit: value.NewID(), Write: true})
	if _, err = s.Requests(other, domain.DebitFilter{Kind: "deduction", ID: d.ID, Limit: 1}); !errors.Is(err, domain.ErrCashMissing) {
		t.Fatal(err)
	}
}
func TestConcurrentApproval(t *testing.T) {
	x := cashSetup(t)
	p := purpose(t, x)
	s := debitStore(x)
	h := x.submit(t)
	if _, _, err := x.store.ChangeHandover(x.ctx, x.counter, domain.HandoverCommand{Action: "count", ID: h.ID, Key: "credit", Version: 1, Amount: 15000}); err != nil {
		t.Fatal(err)
	}
	g := &guardianDesk{guardian: value.NewID(), person: value.NewID()}
	s.People = g
	d := request(t, x, s, p.ID, 5000)
	var wg sync.WaitGroup
	var cmds [2]domain.DeskDecision
	var results [2]error
	for i := range 2 {
		cmds[i] = domain.DeskDecision{Kind: "deduction", ID: d.ID, Guardian: g.guardian, Version: 1, Key: value.NewID().String(), Approve: true}
		wg.Go(func() { _, _, results[i] = s.Decide(x.ctx, x.holder, cmds[i], "") })
	}
	wg.Wait()
	wins := 0
	for i, err := range results {
		if err != nil {
			if !errors.Is(err, domain.ErrStaleVersion) {
				t.Fatal(err)
			}
			continue
		}
		wins++
		row, replay, err := s.Decide(x.ctx, x.holder, cmds[i], "")
		if err != nil || !replay || row.Approval.GuardianID != g.guardian || row.Status != "approved" {
			t.Fatal(row, replay, err)
		}
	}
	page, err := s.Purposes(x.ctx, x.counter, nil, 20, "")
	if wins != 1 || err != nil || *page.Items[0].PayableBalance != 5000 {
		t.Fatal(results, page, err)
	}
}
