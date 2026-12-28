package domain

import (
	"errors"
	"testing"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

func field(t *testing.T, err error, want string) {
	t.Helper()
	var f *FieldError
	if !errors.As(err, &f) || f.Field != want {
		t.Errorf("err = %v, want field %s", err, want)
	}
}

func TestTransferPurse(t *testing.T) {
	c := DefaultChart()
	text := TransferText{Day: on(t, "2027-02-01"), Amount: 100, Memo: "Iuran"}
	fund := c.Funds[0].ID
	if e, err := text.Entry(c, Purse{c.code(t, "1130"), fund}); err != nil || len(e.Lines) != 2 || e.Lines[0].Amount != -100 || e.Lines[1].Account != c.code(t, "5810") {
		t.Errorf("entry = %v, %v", e, err)
	}
	_, err := text.Entry(c, Purse{c.code(t, "1150"), fund}) // savings of pupils
	field(t, err, "body.accountId")
	_, err = text.Entry(c, Purse{c.code(t, "5350"), fund}) // not money
	field(t, err, "body.accountId")
	_, err = text.Entry(c, Purse{c.code(t, "1130"), value.NewID()})
	field(t, err, "body.fundId")
	for _, amount := range []value.Rupiah{0, -5, maxAmount + 1} {
		text.Amount = amount
		_, err = text.Entry(c, Purse{c.code(t, "1130"), fund})
		field(t, err, "body.amount")
	}
	text.Amount = 100
	for i := range c.Accounts {
		c.Accounts[i].Archived = c.Accounts[i].Line == ToUnits
	}
	if _, err = text.Entry(c, Purse{c.code(t, "1130"), fund}); !errors.Is(err, ErrNoUnitAccount) {
		t.Errorf("without an account for units: %v", err)
	}
}

func TestContribution(t *testing.T) {
	ask := ContributionText{School: value.NewID(), Name: " Iuran  bulanan ", Fixed: 500, First: on(t, "2026-11-01")}
	clean, err := ask.Clean()
	if err != nil || clean.Name != "Iuran bulanan" {
		t.Fatalf("%v %v", clean, err)
	}
	for name, change := range map[string]func(*ContributionText){
		"body.name":       func(x *ContributionText) { x.Name = " " },
		"body.amount":     func(x *ContributionText) { x.Share = 100 },
		"body.share":      func(x *ContributionText) { x.Fixed, x.Share = 0, 10_001 },
		"body.firstMonth": func(x *ContributionText) { x.First = on(t, "2026-11-02") },
	} {
		bad := ask
		change(&bad)
		_, err := bad.Clean()
		field(t, err, name)
	}

	c, today := Contribution{ContributionText: clean, Version: 1}, on(t, "2027-02-12")
	if m := c.Months(today); len(m) != 4 || m[0] != on(t, "2027-02-01") || m[3] != on(t, "2026-11-01") {
		t.Errorf("months = %v", m)
	}
	paid := on(t, "2026-12-01")
	field(t, c.End(on(t, "2026-11-01"), &paid), "body.lastMonth")
	field(t, c.End(on(t, "2026-09-01"), nil), "body.lastMonth")
	if err := c.End(on(t, "2026-12-01"), &paid); err != nil || len(c.Months(today)) != 2 {
		t.Errorf("ended: %v, %v", err, c.Months(today))
	}
	if err := c.End(on(t, "2026-10-01"), nil); err != nil || len(c.Months(today)) != 0 {
		t.Errorf("taken back: %v, %v", err, c.Months(today))
	}

	share := Contribution{ContributionText: ContributionText{Share: 250}}
	if share.Due(1_000_039) != 25_000 || share.Due(-10) != 0 || c.Due(99) != 500 {
		t.Errorf("due = %d, %d, %d", share.Due(1_000_039), share.Due(-10), c.Due(99))
	}
}
