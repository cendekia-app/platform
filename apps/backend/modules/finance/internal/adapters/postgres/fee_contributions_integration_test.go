//go:build integration

package postgres_test

import (
	"testing"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	a "github.com/cendekia-app/platform/apps/backend/modules/finance/internal/application"
)

func TestFeeVoluntaryOnly(t *testing.T) {
	f := newFees(t)
	f.repo.Desk = testCounter{}
	basis := f.repo.Basis.(feeBasis)
	basis.rule.Ownership = "public"
	basis.rule.AcceptVoluntary = true
	f.repo.Basis = basis
	in := a.FeeContributionCreate{Channel: "cash", Amount: 20000, ReceivedOn: "2026-12-10"}
	var r a.FeeReceipt
	f.call(t, f.maker, "recordFeeContribution", value.ID{}, 0, in, &r, nil)
	if r.StudentID != nil || r.StudentDisplay != nil || r.Amount != 20000 || r.Number != "F-1" {
		t.Fatal("contribution receipt")
	}
	var aging a.FeeAging
	c := f.maker
	c.Read = true
	f.call(t, c, "getFeeAging", value.ID{}, 0, a.FeeAgingQuery{}, &aging, nil)
	if aging.Total != 0 {
		t.Fatal("obligation")
	}
	basis.rule.AcceptVoluntary = false
	f.repo.Basis = basis
	f.call(t, f.maker, "recordFeeContribution", value.ID{}, 0, in, nil, a.FeeUnauthorised)
}
