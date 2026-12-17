package setting

import "github.com/cendekia-app/platform/apps/backend/kernel/value"

// PolicyChangeProposed is published when a change to a money policy is proposed (FR-011).
const PolicyChangeProposed = "setting.policy_change_proposed"

// PolicyChanged is published when a policy change is approved (FR-011).
const PolicyChanged = "setting.policy_changed"

// PolicyChangeProposedV1 is the payload of PolicyChangeProposed. Consumers: notify (the unit's principal).
type PolicyChangeProposedV1 struct {
	ProposedBy    value.ID   `json:"proposed_by"`
	UnitID        value.ID   `json:"unit_id"`
	ChangeID      value.ID   `json:"change_id"`
	Key           string     `json:"key" maxLength:"80"`
	EffectiveFrom value.Date `json:"effective_from" format:"date"`
}

// PolicyChangedV1 is the payload of PolicyChanged. Consumers: notify (the proposer); owner modules may drop
// cached values.
type PolicyChangedV1 struct {
	ProposedBy    value.ID   `json:"proposed_by"`
	UnitID        value.ID   `json:"unit_id"`
	ChangeID      value.ID   `json:"change_id"`
	Key           string     `json:"key" maxLength:"80"`
	EffectiveFrom value.Date `json:"effective_from" format:"date"`
}
