package domain_test

import (
	"testing"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
)

func TestRegionalEligibility(t *testing.T) {
	today := value.Today(value.SystemClock{})
	current := domain.RegionalCheck{ID: value.NewID(), CheckedOn: today, ReviewBy: today.AddDays(1), Authority: "Dinas Pendidikan", Region: "Kabupaten Cirebon", Scope: domain.VoluntarySavings, Outcome: "no_ban_found"}
	for name, change := range map[string]func(*domain.RegionalCheck){
		"missing":              func(c *domain.RegionalCheck) { *c = domain.RegionalCheck{} },
		"prohibited":           func(c *domain.RegionalCheck) { c.Outcome = "ban_found" },
		"rules pending":        func(c *domain.RegionalCheck) { c.Outcome = "unresolved" },
		"authority unknown":    func(c *domain.RegionalCheck) { c.Authority = " " },
		"jurisdiction changed": func(c *domain.RegionalCheck) { c.Region = "Kota Cirebon" },
		"activity changed":     func(c *domain.RegionalCheck) { c.Scope = "loan" },
		"review due":           func(c *domain.RegionalCheck) { c.ReviewBy = today },
		"overdue":              func(c *domain.RegionalCheck) { c.ReviewBy = today.AddDays(-1) },
		"future":               func(c *domain.RegionalCheck) { c.CheckedOn = today.AddDays(1) },
		"current":              func(*domain.RegionalCheck) {},
	} {
		t.Run(name, func(t *testing.T) {
			c := current
			change(&c)
			if c.Covers(today, current.Region) != (name == "current") {
				t.Fatal("unexpected clearance")
			}
		})
	}
}
