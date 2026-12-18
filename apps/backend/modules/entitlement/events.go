package entitlement

import "github.com/cendekia-app/platform/apps/backend/kernel/value"

// ModuleActivated is published when the daily job reaches an activation's startsOn, or at creation when it
// starts today (FR-016).
const ModuleActivated = "entitlement.module_activated"

// ModuleLapsed is published when the daily job reaches endsOn + 1 with no following activation (FR-016).
const ModuleLapsed = "entitlement.module_lapsed"

// ModuleActivatedV1 is the payload of ModuleActivated. Consumers: finance, notify, billing.
type ModuleActivatedV1 struct {
	UnitID       value.ID   `json:"unit_id"`
	FoundationID value.ID   `json:"foundation_id"`
	ActivationID value.ID   `json:"activation_id"`
	Module       string     `json:"module" maxLength:"31"`
	StartsOn     value.Date `json:"starts_on" format:"date"`
	EndsOn       value.Date `json:"ends_on" format:"date"`
}

// ModuleLapsedV1 is the payload of ModuleLapsed. Consumers: notify, billing.
type ModuleLapsedV1 struct {
	UnitID       value.ID   `json:"unit_id"`
	FoundationID value.ID   `json:"foundation_id"`
	ActivationID value.ID   `json:"activation_id"`
	Module       string     `json:"module" maxLength:"31"`
	EndedOn      value.Date `json:"ended_on" format:"date"`
}
