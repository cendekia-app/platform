package http

import (
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/server"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// UnitEntitlement is one module's state for the caller's unit today.
type UnitEntitlement struct {
	Module       string      `json:"module" maxLength:"31" pattern:"^[a-z][a-z0-9]{1,30}$" example:"finance" doc:"Entitlement key: a module's manifest name, or core for the foundation-kind modules."`
	Title        string      `json:"title" maxLength:"100" pattern:"^[^\\x00-\\x1f]*$" example:"Keuangan Siswa"`
	State        string      `json:"state" enum:"active,read_only,not_active"`
	ActivationID *value.ID   `json:"activationId,omitempty" nullable:"false" format:"uuid" maxLength:"36"`
	StartsOn     *value.Date `json:"startsOn,omitempty" nullable:"false" format:"date" maxLength:"10" doc:"Current activation, else the next, else the last."`
	EndsOn       *value.Date `json:"endsOn,omitempty" nullable:"false" format:"date" maxLength:"10"`
}

func (UnitEntitlement) SchemaDescription() string {
	return "A module's entitlement state for the unit today."
}

type UnitEntitlementList struct {
	Items      []UnitEntitlement `json:"items" maxItems:"200"`
	NextCursor *string           `json:"nextCursor,omitempty" maxLength:"200" nullable:"false" pattern:"^[A-Za-z0-9_-]+$"`
}

func (UnitEntitlementList) SchemaDescription() string {
	return "Every catalogue module with its state, by module."
}

// StudentQuota is the foundation's student quota as the unit sees it.
type StudentQuota struct {
	AgreementID     value.ID   `json:"agreementId" format:"uuid" maxLength:"36"`
	Limit           int32      `json:"limit" minimum:"1" maximum:"1000000"`
	ActiveCount     *int32     `json:"activeCount,omitempty" nullable:"false" minimum:"0" maximum:"1000000" doc:"Foundation-wide active students at the unit's most recent quota check; absent before the first."`
	CountedAt       *time.Time `json:"countedAt,omitempty" nullable:"false" format:"date-time" maxLength:"35"`
	AgreementEndsOn value.Date `json:"agreementEndsOn" format:"date" maxLength:"10"`
}

func (StudentQuota) SchemaDescription() string {
	return "The foundation's student quota under its agreement."
}

// CurrentAgreement is the agreement covering today as the unit sees it (spec 0032, Settings > Langganan).
type CurrentAgreement struct {
	Reference    string     `json:"reference" minLength:"1" maxLength:"100" pattern:"^[^\\x00-\\x1f]*$" example:"PKS/CDK/2026/001"`
	PlanCode     string     `json:"planCode" minLength:"2" maxLength:"40" pattern:"^[a-z0-9_]{2,40}$" example:"pilot" doc:"Plan.code; read the plan with billing's lookupPlan."`
	StartsOn     value.Date `json:"startsOn" format:"date" maxLength:"10"`
	EndsOn       value.Date `json:"endsOn" format:"date" maxLength:"10"`
	StudentQuota int32      `json:"studentQuota" minimum:"1" maximum:"1000000"`
	ActiveCount  int32      `json:"activeCount" minimum:"0" maximum:"1000000" doc:"Foundation-wide active students at the unit's most recent quota check; 0 with no countedAt before the first."`
	CountedAt    *time.Time `json:"countedAt,omitempty" nullable:"false" format:"date-time" maxLength:"35"`
}

func (CurrentAgreement) SchemaDescription() string {
	return "The foundation's agreement covering today, with its quota and latest active count."
}

type UnitFlag struct {
	Key     string `json:"key" maxLength:"80" pattern:"^[a-z][a-z0-9]*\\.[a-z][a-z0-9_]*$" example:"finance.teller_deposit"`
	Enabled bool   `json:"enabled"`
}

func (UnitFlag) SchemaDescription() string { return "A client feature flag's value for the unit." }

type UnitFlagList struct {
	Items      []UnitFlag `json:"items" maxItems:"200"`
	NextCursor *string    `json:"nextCursor,omitempty" maxLength:"200" nullable:"false" pattern:"^[A-Za-z0-9_-]+$"`
}

func (UnitFlagList) SchemaDescription() string { return "Client feature flags by key." }

type ModuleCatalogueItem struct {
	Key   string `json:"key" maxLength:"31" pattern:"^[a-z][a-z0-9]{1,30}$"`
	Kind  string `json:"kind" enum:"core,daily,pack"`
	Title string `json:"title" maxLength:"100" pattern:"^[^\\x00-\\x1f]*$"`
}

func (ModuleCatalogueItem) SchemaDescription() string { return "A module a unit can be given." }

type ModuleCatalogueList struct {
	Items      []ModuleCatalogueItem `json:"items" maxItems:"200"`
	NextCursor *string               `json:"nextCursor,omitempty" maxLength:"200" nullable:"false" pattern:"^[A-Za-z0-9_-]+$"`
}

func (ModuleCatalogueList) SchemaDescription() string { return "The module catalogue by key." }

// Agreement is a foundation's service agreement.
type Agreement struct {
	ID           value.ID   `json:"id" format:"uuid" maxLength:"36"`
	FoundationID value.ID   `json:"foundationId" format:"uuid" maxLength:"36"`
	Reference    string     `json:"reference" minLength:"1" maxLength:"100" pattern:"^[^\\x00-\\x1f]*$" example:"PKS/CDK/2026/001"`
	PlanCode     string     `json:"planCode" minLength:"2" maxLength:"40" pattern:"^[a-z0-9_]{2,40}$" example:"pilot" doc:"Plan.code in billing (0032); unknown codes answer 422 unknown-plan."`
	StudentQuota int32      `json:"studentQuota" minimum:"1" maximum:"1000000"`
	StartsOn     value.Date `json:"startsOn" format:"date" maxLength:"10"`
	EndsOn       value.Date `json:"endsOn" format:"date" maxLength:"10"`
	Note         *string    `json:"note,omitempty" nullable:"false" maxLength:"500" pattern:"^[^\\x00-\\x1f]*$"`
	Version      int32      `json:"version" minimum:"1" maximum:"1000000"`
	CreatedAt    time.Time  `json:"createdAt" format:"date-time" maxLength:"35"`
	UpdatedAt    time.Time  `json:"updatedAt" format:"date-time" maxLength:"35"`
}

func (Agreement) SchemaDescription() string { return "A foundation's service agreement." }

type AgreementList struct {
	Items      []Agreement `json:"items" maxItems:"200"`
	NextCursor *string     `json:"nextCursor,omitempty" maxLength:"200" nullable:"false" pattern:"^[A-Za-z0-9_-]+$"`
}

func (AgreementList) SchemaDescription() string { return "Agreements, latest start first." }

type AgreementCreate struct {
	FoundationID value.ID                  `json:"foundationId" format:"uuid" maxLength:"36"`
	Reference    string                    `json:"reference" minLength:"1" maxLength:"100" pattern:"^[^\\x00-\\x1f]*$"`
	PlanCode     string                    `json:"planCode" minLength:"2" maxLength:"40" pattern:"^[a-z0-9_]{2,40}$" example:"pilot" doc:"Plan.code in billing (0032); unknown codes answer 422 unknown-plan."`
	StudentQuota int32                     `json:"studentQuota" minimum:"1" maximum:"1000000"`
	StartsOn     value.Date                `json:"startsOn" format:"date" maxLength:"10"`
	EndsOn       value.Date                `json:"endsOn" format:"date" maxLength:"10" doc:"Inclusive. Must be on or after startsOn."`
	Note         server.PatchValue[string] `json:"note,omitzero" maxLength:"500" pattern:"^[^\\x00-\\x1f]*$"`
}

func (AgreementCreate) SchemaDescription() string { return "A new service agreement." }

type AgreementUpdate struct {
	Reference    server.PatchValue[string]     `json:"reference,omitzero" minLength:"1" maxLength:"100" pattern:"^[^\\x00-\\x1f]*$"`
	PlanCode     server.PatchValue[string]     `json:"planCode,omitzero" minLength:"2" maxLength:"40" pattern:"^[a-z0-9_]{2,40}$"`
	StudentQuota server.PatchValue[int32]      `json:"studentQuota,omitzero" minimum:"1" maximum:"1000000"`
	StartsOn     server.PatchValue[value.Date] `json:"startsOn,omitzero" format:"date" maxLength:"10" doc:"Only while the current startsOn is in the future."`
	EndsOn       server.PatchValue[value.Date] `json:"endsOn,omitzero" format:"date" maxLength:"10"`
	Note         server.PatchValue[string]     `json:"note,omitzero" maxLength:"500" pattern:"^[^\\x00-\\x1f]*$"`
}

func (AgreementUpdate) SchemaDescription() string {
	return "Changes to an agreement; at least one field."
}

func (AgreementUpdate) TransformSchema(_ huma.Registry, s *huma.Schema) *huma.Schema {
	one := 1
	s.MinProperties = &one
	return s
}

// Activation gives one unit one module between two dates.
type Activation struct {
	ID          value.ID   `json:"id" format:"uuid" maxLength:"36"`
	AgreementID value.ID   `json:"agreementId" format:"uuid" maxLength:"36"`
	UnitID      value.ID   `json:"unitId" format:"uuid" maxLength:"36"`
	Module      string     `json:"module" maxLength:"31" pattern:"^[a-z][a-z0-9]{1,30}$"`
	StartsOn    value.Date `json:"startsOn" format:"date" maxLength:"10"`
	EndsOn      value.Date `json:"endsOn" format:"date" maxLength:"10"`
	State       string     `json:"state" enum:"active,read_only,not_active" doc:"This activation's own state today."`
	Version     int32      `json:"version" minimum:"1" maximum:"1000000"`
	CreatedAt   time.Time  `json:"createdAt" format:"date-time" maxLength:"35"`
}

func (Activation) SchemaDescription() string { return "A module given to a unit between two dates." }

type ActivationList struct {
	Items      []Activation `json:"items" maxItems:"200"`
	NextCursor *string      `json:"nextCursor,omitempty" maxLength:"200" nullable:"false" pattern:"^[A-Za-z0-9_-]+$"`
}

func (ActivationList) SchemaDescription() string { return "Activations by unit, module and start." }

type ActivationCreate struct {
	UnitID   value.ID   `json:"unitId" format:"uuid" maxLength:"36"`
	Module   string     `json:"module" maxLength:"31" pattern:"^[a-z][a-z0-9]{1,30}$"`
	StartsOn value.Date `json:"startsOn" format:"date" maxLength:"10"`
	EndsOn   value.Date `json:"endsOn" format:"date" maxLength:"10"`
}

func (ActivationCreate) SchemaDescription() string { return "A new module activation for a unit." }

type ActivationUpdate struct {
	StartsOn server.PatchValue[value.Date] `json:"startsOn,omitzero" format:"date" maxLength:"10"`
	EndsOn   server.PatchValue[value.Date] `json:"endsOn,omitzero" format:"date" maxLength:"10"`
}

func (ActivationUpdate) SchemaDescription() string {
	return "Changes to an activation's dates; at least one."
}

func (ActivationUpdate) TransformSchema(_ huma.Registry, s *huma.Schema) *huma.Schema {
	one := 1
	s.MinProperties = &one
	return s
}

// QuotaCheck is one recorded student quota decision.
type QuotaCheck struct {
	ID          value.ID  `json:"id" format:"uuid" maxLength:"36"`
	UnitID      value.ID  `json:"unitId" format:"uuid" maxLength:"36"`
	ActiveCount int32     `json:"activeCount" minimum:"0" maximum:"1000000"`
	Adding      int32     `json:"adding" minimum:"1" maximum:"10000"`
	Allowed     bool      `json:"allowed"`
	CheckedAt   time.Time `json:"checkedAt" format:"date-time" maxLength:"35"`
}

func (QuotaCheck) SchemaDescription() string { return "A recorded student quota decision." }

type QuotaCheckList struct {
	Items      []QuotaCheck `json:"items" maxItems:"200"`
	NextCursor *string      `json:"nextCursor,omitempty" maxLength:"200" nullable:"false" pattern:"^[A-Za-z0-9_-]+$"`
}

func (QuotaCheckList) SchemaDescription() string { return "Quota checks, newest first." }

// FeatureFlag is one declared flag with its default and global value.
type FeatureFlag struct {
	Key            string `json:"key" maxLength:"80" pattern:"^[a-z][a-z0-9]*\\.[a-z][a-z0-9_]*$"`
	Module         string `json:"module" maxLength:"31" pattern:"^[a-z][a-z0-9]{1,30}$"`
	Description    string `json:"description" maxLength:"300" pattern:"^[^\\x00-\\x1f]*$"`
	DefaultEnabled bool   `json:"defaultEnabled"`
	Client         bool   `json:"client" doc:"True when the web app reads it through listUnitFlags."`
	RemoveBy       string `json:"removeBy" maxLength:"20" pattern:"^v[0-9]+\\.[0-9]+\\.[0-9]+$" example:"v0.3.0"`
	GlobalEnabled  *bool  `json:"globalEnabled,omitempty" nullable:"false" doc:"Absent when there is no global row."`
}

func (FeatureFlag) SchemaDescription() string { return "A declared feature flag." }

type FeatureFlagList struct {
	Items      []FeatureFlag `json:"items" maxItems:"200"`
	NextCursor *string       `json:"nextCursor,omitempty" maxLength:"200" nullable:"false" pattern:"^[A-Za-z0-9_-]+$"`
}

func (FeatureFlagList) SchemaDescription() string { return "Declared feature flags by key." }

// FeatureFlagValue is a flag's value, global or for one unit.
type FeatureFlagValue struct {
	ID        value.ID  `json:"id" format:"uuid" maxLength:"36"`
	Key       string    `json:"key" maxLength:"80" pattern:"^[a-z][a-z0-9]*\\.[a-z][a-z0-9_]*$"`
	UnitID    *value.ID `json:"unitId,omitempty" nullable:"false" format:"uuid" maxLength:"36" doc:"Absent for the global value."`
	Enabled   bool      `json:"enabled"`
	Version   int32     `json:"version" minimum:"1" maximum:"1000000"`
	UpdatedAt time.Time `json:"updatedAt" format:"date-time" maxLength:"35"`
	UpdatedBy string    `json:"updatedBy" maxLength:"100" pattern:"^[^\\x00-\\x1f]*$" doc:"Subject ID or sql:role."`
}

func (FeatureFlagValue) SchemaDescription() string { return "A feature flag's global or unit value." }

type FeatureFlagValueList struct {
	Items      []FeatureFlagValue `json:"items" maxItems:"200"`
	NextCursor *string            `json:"nextCursor,omitempty" maxLength:"200" nullable:"false" pattern:"^[A-Za-z0-9_-]+$"`
}

func (FeatureFlagValueList) SchemaDescription() string { return "Flag values by key, global first." }

type FeatureFlagValueCreate struct {
	Key     string                      `json:"key" maxLength:"80" pattern:"^[a-z][a-z0-9]*\\.[a-z][a-z0-9_]*$"`
	UnitID  server.PatchValue[value.ID] `json:"unitId,omitzero" format:"uuid" maxLength:"36" doc:"Omit for the global value."`
	Enabled bool                        `json:"enabled"`
	Reason  string                      `json:"reason" minLength:"3" maxLength:"500" pattern:"^[^\\x00-\\x1f]*$"`
}

func (FeatureFlagValueCreate) SchemaDescription() string { return "A new global or unit flag value." }

type FeatureFlagValueUpdate struct {
	Enabled bool   `json:"enabled"`
	Reason  string `json:"reason" minLength:"3" maxLength:"500" pattern:"^[^\\x00-\\x1f]*$"`
}

func (FeatureFlagValueUpdate) SchemaDescription() string {
	return "A flag value's new setting and why."
}

type FeatureFlagValueRemove struct {
	Reason string `json:"reason" minLength:"3" maxLength:"500" pattern:"^[^\\x00-\\x1f]*$"`
}

func (FeatureFlagValueRemove) SchemaDescription() string { return "Why a flag value is removed." }

// FeatureFlagChange is one history row of a flag value.
type FeatureFlagChange struct {
	ID         value.ID  `json:"id" format:"uuid" maxLength:"36"`
	Key        string    `json:"key" maxLength:"80" pattern:"^[a-z][a-z0-9]*\\.[a-z][a-z0-9_]*$"`
	UnitID     *value.ID `json:"unitId,omitempty" nullable:"false" format:"uuid" maxLength:"36"`
	OldEnabled *bool     `json:"oldEnabled,omitempty" nullable:"false" doc:"Absent when the row was created."`
	NewEnabled *bool     `json:"newEnabled,omitempty" nullable:"false" doc:"Absent when the row was removed."`
	Actor      string    `json:"actor" maxLength:"100" pattern:"^[^\\x00-\\x1f]*$"`
	Reason     string    `json:"reason" maxLength:"500" pattern:"^[^\\x00-\\x1f]*$"`
	ChangedAt  time.Time `json:"changedAt" format:"date-time" maxLength:"35"`
}

func (FeatureFlagChange) SchemaDescription() string { return "A change to a flag value." }

type FeatureFlagChangeList struct {
	Items      []FeatureFlagChange `json:"items" maxItems:"200"`
	NextCursor *string             `json:"nextCursor,omitempty" maxLength:"200" nullable:"false" pattern:"^[A-Za-z0-9_-]+$"`
}

func (FeatureFlagChangeList) SchemaDescription() string { return "Flag changes, newest first." }
