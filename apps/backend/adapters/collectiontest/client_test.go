package collectiontest

import (
	"bytes"
	"context"
	"image/png"
	"testing"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/finance"
)

func TestSyntheticProvider(t *testing.T) {
	c := New()
	ctx := context.Background()
	now := time.Date(2026, 12, 26, 7, 0, 0, 0, time.UTC)
	unit := value.NewID()
	m := c.Register(unit, value.NewID(), value.NewID())
	if current, ok := c.Merchant(unit); !ok || m != current {
		t.Fatal("merchant")
	}
	other := c.Register(value.NewID(), value.NewID(), value.NewID())
	for _, channel := range []string{"va", "qris"} {
		t.Run(channel, func(t *testing.T) {
			order := finance.GatewayOrder{ID: value.NewID(), Binding: m.ID, Amount: 123456, Channel: channel, ExpiresAt: now.Add(m.Lifetime)}
			first, err := c.Issue(ctx, order)
			if err != nil {
				t.Fatal(err)
			}
			if channel == "va" {
				if len(first.Account) != 36 || first.Account[:4] != "UJI-" || first.QRCode != nil {
					t.Fatal("expected trial VA")
				}
			} else if _, err := png.Decode(bytes.NewReader(first.QRCode)); err != nil || first.Account != "" {
				t.Fatal("expected QR PNG")
			}
			same, err := c.Issue(ctx, order)
			if err != nil || same.Account != first.Account || !bytes.Equal(first.QRCode, same.QRCode) {
				t.Fatal("lost response changed the instruction")
			}
			order.Amount++
			if _, err := c.Issue(ctx, order); err == nil {
				t.Fatal("repriced an existing order")
			}
			event, payment := value.NewID(), value.NewID()
			id, raw, sig, err := c.Credit(order.ID, event, payment, 50000, now, now)
			if err != nil {
				t.Fatal(err)
			}
			credit, err := c.Verify(id, raw, sig, now)
			if err != nil || credit.Merchant != m || credit.Amount != 50000 || credit.Quoted != 123456 || credit.Event != event || credit.Payment != payment || credit.Order != order.ID {
				t.Fatal("wrong terms")
			}
			for _, tc := range []struct {
				binding   value.ID
				body      []byte
				signature string
				at        time.Time
			}{
				{id, raw, "", now}, {id, raw, sig, now.Add(6 * time.Minute)}, {id, raw, sig, now.Add(-6 * time.Minute)},
				{other.ID, raw, sig, now}, {id, append(bytes.Clone(raw), ' '), sig, now},
			} {
				if _, err := c.Verify(tc.binding, tc.body, tc.signature, tc.at); err == nil {
					t.Fatal("accepted invalid proof")
				}
			}
		})
	}
}
