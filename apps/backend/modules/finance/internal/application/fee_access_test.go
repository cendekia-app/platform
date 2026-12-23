package application

import (
	"errors"
	"testing"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/org"
)

func TestFeeAuthority(t *testing.T) {
	day := value.Today(value.SystemClock{})
	rule := org.FeeAuthority{Ownership: "private", EducationStream: "sekolah", AuthorityRecordID: value.NewID(), Revision: 1, ValidFrom: day, ValidThrough: day, AllowedFeeKinds: []string{"spp"}, ReliefApproved: true, AcceptVoluntary: true}
	if CheckFeeRule(rule, day, "spp", false, false) != nil || !errors.Is(CheckFeeRule(rule, day, "spp", true, false), FeeCustodyUnavailable) || !errors.Is(CheckFeeRule(rule, day, "spp", false, true), FeeCustodyUnavailable) {
		t.Fatal("custody approval must be independent")
	}
	rule.CustodyApproved = true
	if !errors.Is(CheckFeeRule(rule, day, "spp", true, true), FeeCustodyUnavailable) || !errors.Is(CheckFeeRule(rule, day.AddDays(1), "spp", false, false), FeeUnauthorised) {
		t.Fatal("missing books or expired rule")
	}
	for _, stream := range []string{"sekolah", "madrasah"} {
		rule.EducationStream = stream
		rule.Ownership = "public"
		if !errors.Is(CheckFeeRule(rule, day, "spp", false, false), FeeUnauthorised) || CheckFeeRule(rule, day, "contribution", true, false) != nil {
			t.Fatal("public unit")
		}
		rule.Ownership = "unknown"
		if !errors.Is(CheckFeeRule(rule, day, "contribution", true, false), FeeUnauthorised) {
			t.Fatal("unknown ownership")
		}
	}
}
