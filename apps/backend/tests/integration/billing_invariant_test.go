//go:build integration

package integration

import (
	"errors"
	"fmt"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"pgregory.net/rapid"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/billing"
)

// AC-006: replay the immutable history independently of the trigger after
// each operation. Failed attempts must leave the entry count unchanged.
func TestCreditBalanceEqualsEntries(t *testing.T) {
	t.Parallel()
	f := newCredits(t)
	root := t.Context()
	rapid.Check(t, func(t *rapid.T) {
		foundation, wallet := value.NewID(), value.NewID()
		ctx := creditScope(root, foundation)
		if err := f.fund(ctx, wallet, 10000); err != nil {
			t.Fatal(err)
		}
		entries := 1
		available := value.Rupiah(10000)
		var open []billing.Reservation
		for i, action := range rapid.SliceOfN(rapid.SampledFrom([]string{"topup", "adjust", "reserve", "consume", "release"}), 4, 20).Draw(t, "actions") {
			ref := fmt.Sprint(i)
			if len(open) == 0 && (action == "consume" || action == "release") {
				action = "reserve"
			}
			switch action {
			case "topup":
				amount := value.Rupiah(rapid.Int64Range(1, 10000).Draw(t, "fund"))
				if err := f.fund(ctx, wallet, amount); err != nil {
					t.Fatal(err)
				}
				available += amount
				entries++
			case "adjust":
				amount := value.Rupiah(rapid.Int64Range(-12000, 12000).Draw(t, "adjust"))
				if amount == 0 {
					amount = 1
				}
				err := db.InConsoleBatch(tenancy.WithConsole(ctx), f.console, func(b *pgx.Batch) {
					b.Queue(`INSERT INTO credit_entry(id,foundation_id,wallet_id,kind,amount,source,source_ref,created_by,reason)
 VALUES ($1,$2,$3,'adjustment',$4,'console.adjust',$5,'console','correction entry')`, value.NewID(), foundation, wallet, amount, ref)
				})
				if available+amount < 0 {
					var pe *pgconn.PgError
					if !errors.As(err, &pe) || pe.ConstraintName != "wallet_available" {
						t.Fatalf("adjustment should fail: %v", err)
					}
				} else {
					if err != nil {
						t.Fatal(err)
					}
					available += amount
					entries++
				}
			case "reserve":
				q := rapid.Int32Range(1, 12).Draw(t, "quantity")
				r, err := f.credits.Reserve(ctx, billing.FeatureSMS, "notify.sms", ref, q)
				cost := value.Rupiah(q) * 1000
				if cost > available {
					if !errors.Is(err, billing.ErrInsufficientCredit) {
						t.Fatalf("overspend: %v", err)
					}
				} else {
					if err != nil || r.Amount != cost {
						t.Fatalf("reserve: %v, %v", r, err)
					}
					available -= cost
					open = append(open, r)
					entries++
				}
			case "consume", "release":
				r := open[0]
				open = open[1:]
				var used int32
				var err error
				if action == "consume" {
					used = rapid.Int32Range(0, r.Quantity).Draw(t, "used")
					_, err = f.credits.Consume(ctx, r.ID, used, ref)
				} else {
					_, err = f.credits.Release(ctx, r.ID, ref)
				}
				if err != nil {
					t.Fatal(err)
				}
				available += r.Amount - value.Rupiah(used)*1000
				entries++
			}
			var valid bool
			err := f.owner.QueryRow(ctx, `
 WITH history AS (SELECT * FROM billing.credit_entry WHERE wallet_id=$1)
 SELECT balance = (SELECT sum(amount) FROM history WHERE kind IN ('topup','adjustment'))
                  - coalesce((SELECT sum(amount) FROM history WHERE kind='consume'),0)
    AND reserved = coalesce((SELECT sum(amount) FROM history r WHERE kind='reserve'
        AND NOT EXISTS (SELECT FROM history s WHERE s.reservation_id=r.id)),0)
    AND balance >= reserved AND reserved >= 0 AND balance-reserved=$2
    AND (SELECT count(*) FROM history)=$3
 FROM billing.credit_wallet WHERE id=$1`, wallet, available, entries).Scan(&valid)
			if err != nil || !valid {
				t.Fatalf("invariant after %s, step %d: %v", action, i, err)
			}
		}
	})
}
