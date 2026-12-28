package domain

import "github.com/cendekia-app/platform/apps/backend/kernel/value"

// GatewayStatus needs complete evidence and matched entries, even when two
// discrepancies cancel each other out in the bank total.
func GatewayStatus(covered bool, issues int32, gross, cost, withheld, bank value.Rupiah) string {
	if !covered {
		return "incomplete"
	}
	if issues != 0 || cost < 0 || withheld < 0 || bank < 0 || gross < cost || gross-cost < withheld || gross-cost-withheld != bank {
		return "review"
	}
	return "matched"
}
