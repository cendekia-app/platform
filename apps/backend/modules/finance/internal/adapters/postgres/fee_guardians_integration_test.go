//go:build integration

package postgres_test

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	a "github.com/cendekia-app/platform/apps/backend/modules/finance/internal/application"
)

type verifiedFamily map[value.ID]map[value.ID]string

func (v verifiedFamily) GuardianFeeStudents(_ context.Context, _ pgx.Tx, subject value.ID, _ value.Date) (map[value.ID]string, error) {
	return v[subject], nil
}
func TestFeeGuardianWithdrawal(t *testing.T) {
	f := newFees(t)
	f.repo.Desk = testCounter{}
	id := f.bill(t).InvoiceIDs[0]
	var p a.FeePayment
	f.call(t, f.maker, "recordFeePayment", value.ID{}, 0, cashPayment(id, 70000), &p, nil)
	parent := value.NewID()
	c := a.FeeCommand{Operation: "listGuardianFeeInvoices", Permission: "finance.guardian_fee_invoice.read", Subject: parent, Read: true, Input: a.GuardianFeeQuery{Limit: 20}}
	if _, e := f.repo.ExecuteFee(f.ctx, c); !errors.Is(e, a.FeeForbidden) {
		t.Fatal("missing verification", e)
	}
	links := verifiedFamily{parent: {f.student: "Murid Uji"}}
	f.repo.Links = links
	raw, e := f.repo.ExecuteFee(f.ctx, c)
	var list a.GuardianInvoicePage
	if e != nil || json.Unmarshal(raw, &list) != nil || len(list.Items) != 1 || list.Items[0].Balance != 80003 {
		t.Fatal("linked invoices", e)
	}
	receipt := a.FeeCommand{Operation: "getGuardianFeeReceipt", Permission: "finance.guardian_fee_receipt.read", Read: true, Subject: parent, Target: p.ReceiptID}
	if _, e = f.repo.ExecuteFee(f.ctx, receipt); e != nil {
		t.Fatal(e)
	}
	links[parent] = map[value.ID]string{value.NewID(): "Murid Lain"}
	if _, e = f.repo.ExecuteFee(f.ctx, receipt); !errors.Is(e, a.FeeNotFound) {
		t.Fatal("guessed receipt", e)
	}
	delete(links, parent)
	for _, q := range []a.FeeCommand{c, receipt} {
		if _, e = f.repo.ExecuteFee(f.ctx, q); !errors.Is(e, a.FeeForbidden) {
			t.Fatal("withdrawn", e)
		}
	}
}
