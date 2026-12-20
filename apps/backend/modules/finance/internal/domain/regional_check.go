package domain

import (
	"strings"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// VoluntarySavings is the only activity covered by this review.
const VoluntarySavings = "school_held_voluntary_savings"

// RegionalCheck is an immutable decision on the rules for one unit.
type RegionalCheck struct {
	ID, UnitID                                 value.ID
	CheckedOn, ReviewBy                        value.Date
	Authority, Scope, Region, Outcome, Sources string
	EvidenceUploadID                           *value.ID
	RecordedBy                                 value.ID
	RecordedAt                                 time.Time
}

// Covers tests the latest decision only. An unresolved recheck supersedes any prior approval.
func (c RegionalCheck) Covers(on value.Date, region string) bool {
	return c.ID != (value.ID{}) && c.Outcome == "no_ban_found" && c.Scope == VoluntarySavings &&
		strings.TrimSpace(c.Authority) != "" && strings.TrimSpace(region) != "" && region == c.Region &&
		!c.CheckedOn.IsZero() && !on.Before(c.CheckedOn) && on.Before(c.ReviewBy)
}
