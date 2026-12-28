package http

import (
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/server"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// Denomination is one cash note or coin a unit accepts.
type Denomination struct {
	Value value.Rupiah `json:"value" format:"int64" minimum:"1" maximum:"100000000"`
	Form  string       `json:"form" enum:"note,coin"`
}

func (Denomination) SchemaDescription() string { return "One cash note or coin value." }

// PolicyValue carries exactly one member, matching the key's type. Members
// refuse null so an explicit null cannot pass for an absent member.
type PolicyValue struct {
	Choice        server.PatchValue[string]         `json:"choice,omitzero" maxLength:"40" pattern:"^[a-z][a-z0-9_]*$"`
	Choices       server.PatchValue[[]string]       `json:"choices,omitzero" minItems:"1" maxItems:"20" uniqueItems:"true" maxLength:"40" pattern:"^[a-z][a-z0-9_]*$"`
	Amount        server.PatchValue[value.Rupiah]   `json:"amount,omitzero" format:"int64" minimum:"1" maximum:"100000000"`
	NoLimit       server.PatchValue[bool]           `json:"noLimit,omitzero" enum:"true"`
	TimeOfDay     server.PatchValue[string]         `json:"timeOfDay,omitzero" maxLength:"5" pattern:"^([01][0-9]|2[0-3]):[0-5][05]$" doc:"Asia/Jakarta."`
	Dates         server.PatchValue[[]value.Date]   `json:"dates,omitzero" maxItems:"50" uniqueItems:"true" format:"date" maxLength:"10"`
	Denominations server.PatchValue[[]Denomination] `json:"denominations,omitzero" minItems:"1" maxItems:"50" uniqueItems:"true"`
	Weekdays      server.PatchValue[[]int32]        `json:"weekdays,omitzero" minItems:"1" maxItems:"7" uniqueItems:"true" minimum:"1" maximum:"7"`
	Integer       server.PatchValue[int32]          `json:"integer,omitzero" minimum:"1" maximum:"730"`
	Boolean       server.PatchValue[bool]           `json:"boolean,omitzero"`
}

func (PolicyValue) SchemaDescription() string {
	return "Exactly one member, matching the key's type: choice; choices; amount or noLimit (amount_limit); " +
		"timeOfDay; dates; denominations; weekdays; integer; boolean."
}

func (PolicyValue) TransformSchema(_ huma.Registry, s *huma.Schema) *huma.Schema {
	one := 1
	s.MinProperties, s.MaxProperties = &one, &one
	return s
}

// PolicyConstraints are the registry's bounds for a key's value.
type PolicyConstraints struct {
	Options        []string      `json:"options,omitempty" maxItems:"20" maxLength:"40" pattern:"^[a-z][a-z0-9_]*$"`
	MinItems       *int32        `json:"minItems,omitempty" nullable:"false" minimum:"0" maximum:"20"`
	MaxItems       *int32        `json:"maxItems,omitempty" nullable:"false" minimum:"0" maximum:"20"`
	MinInteger     *int32        `json:"minInteger,omitempty" nullable:"false" minimum:"1" maximum:"730"`
	MaxInteger     *int32        `json:"maxInteger,omitempty" nullable:"false" minimum:"1" maximum:"730"`
	MinAmount      *value.Rupiah `json:"minAmount,omitempty" nullable:"false" format:"int64" minimum:"1" maximum:"100000000"`
	MaxAmount      *value.Rupiah `json:"maxAmount,omitempty" nullable:"false" format:"int64" minimum:"1" maximum:"100000000"`
	NoLimitAllowed *bool         `json:"noLimitAllowed,omitempty" nullable:"false"`
	Earliest       *string       `json:"earliest,omitempty" nullable:"false" maxLength:"5" pattern:"^([01][0-9]|2[0-3]):[0-5][05]$"`
	Latest         *string       `json:"latest,omitempty" nullable:"false" maxLength:"5" pattern:"^([01][0-9]|2[0-3]):[0-5][05]$"`
}

func (PolicyConstraints) SchemaDescription() string { return "Bounds a key's value must meet." }

// Policy is one registered key with the value in force today.
type Policy struct {
	Key             string            `json:"key" maxLength:"80" pattern:"^[a-z][a-z0-9]*\\.[a-z][a-z0-9_]*$" example:"finance.collection_channels"`
	Module          string            `json:"module" maxLength:"31" pattern:"^[a-z][a-z0-9]{1,30}$"`
	Type            string            `json:"type" enum:"choice,choices,amount_limit,time_of_day,dates,denominations,weekdays,integer,boolean"`
	Money           bool              `json:"money" doc:"Changes need a second person's approval."`
	Constraints     PolicyConstraints `json:"constraints"`
	Value           PolicyValue       `json:"value" doc:"In force today."`
	IsDefault       bool              `json:"isDefault"`
	EffectiveFrom   *value.Date       `json:"effectiveFrom,omitempty" nullable:"false" format:"date" maxLength:"10" doc:"Absent when isDefault."`
	Upcoming        *PolicyChange     `json:"upcoming,omitempty" doc:"Approved change with a later effective date."`
	PendingChangeID *value.ID         `json:"pendingChangeId,omitempty" nullable:"false" format:"uuid" maxLength:"36"`
}

func (Policy) SchemaDescription() string { return "A unit policy with the value in force today." }

type PolicyList struct {
	Items      []Policy `json:"items" maxItems:"200"`
	NextCursor *string  `json:"nextCursor,omitempty" maxLength:"200" nullable:"false" pattern:"^[A-Za-z0-9_-]+$"`
}

func (PolicyList) SchemaDescription() string { return "Policies by key." }

// PolicyChange is a proposed change to a policy and its decision.
type PolicyChange struct {
	ID            value.ID     `json:"id" format:"uuid" maxLength:"36"`
	Key           string       `json:"key" maxLength:"80" pattern:"^[a-z][a-z0-9]*\\.[a-z][a-z0-9_]*$"`
	Value         PolicyValue  `json:"value"`
	PreviousValue *PolicyValue `json:"previousValue,omitempty" doc:"In force on effectiveFrom when proposed."`
	EffectiveFrom value.Date   `json:"effectiveFrom" format:"date" maxLength:"10"`
	Status        string       `json:"status" enum:"proposed,approved,rejected,withdrawn,superseded"`
	Reason        string       `json:"reason" minLength:"3" maxLength:"500" pattern:"^[^\\x00-\\x1f]*$"`
	ProposedBy    string       `json:"proposedBy" maxLength:"100" pattern:"^[^\\x00-\\x1f]*$"`
	DecidedBy     *string      `json:"decidedBy,omitempty" nullable:"false" maxLength:"100" pattern:"^[^\\x00-\\x1f]*$"`
	DecidedAt     *time.Time   `json:"decidedAt,omitempty" nullable:"false" format:"date-time" maxLength:"35"`
	DecisionNote  *string      `json:"decisionNote,omitempty" nullable:"false" maxLength:"500" pattern:"^[^\\x00-\\x1f]*$"`
	CreatedAt     time.Time    `json:"createdAt" format:"date-time" maxLength:"35"`
	Version       int32        `json:"version" minimum:"1" maximum:"1000000"`
}

func (PolicyChange) SchemaDescription() string { return "A proposed policy change and its decision." }

type PolicyChangeList struct {
	Items      []PolicyChange `json:"items" maxItems:"200"`
	NextCursor *string        `json:"nextCursor,omitempty" maxLength:"200" nullable:"false" pattern:"^[A-Za-z0-9_-]+$"`
}

func (PolicyChangeList) SchemaDescription() string { return "Policy changes, newest first." }

type PolicyChangeCreate struct {
	Key           string      `json:"key" maxLength:"80" pattern:"^[a-z][a-z0-9]*\\.[a-z][a-z0-9_]*$"`
	Value         PolicyValue `json:"value"`
	EffectiveFrom value.Date  `json:"effectiveFrom" format:"date" maxLength:"10" doc:"Today or later, Asia/Jakarta."`
	Reason        string      `json:"reason" minLength:"3" maxLength:"500" pattern:"^[^\\x00-\\x1f]*$"`
}

func (PolicyChangeCreate) SchemaDescription() string { return "A proposed change to one policy." }

type PolicyDecision struct {
	Note server.PatchValue[string] `json:"note,omitzero" minLength:"3" maxLength:"500" pattern:"^[^\\x00-\\x1f]*$"`
}

func (PolicyDecision) SchemaDescription() string { return "An approval, with an optional note." }

type PolicyRejection struct {
	Note string `json:"note" minLength:"3" maxLength:"500" pattern:"^[^\\x00-\\x1f]*$" doc:"Why it is rejected."`
}

func (PolicyRejection) SchemaDescription() string { return "A rejection and its reason." }

type CustomFieldOption struct {
	Value string `json:"value" maxLength:"40" pattern:"^[a-z0-9][a-z0-9_]*$"`
	Label string `json:"label" minLength:"1" maxLength:"100" pattern:"^[^\\x00-\\x1f]*$"`
}

func (CustomFieldOption) SchemaDescription() string { return "One choice of a choice field." }

// CustomField is a unit-defined field on student, guardian or staff records.
type CustomField struct {
	ID          value.ID            `json:"id" format:"uuid" maxLength:"36"`
	Entity      string              `json:"entity" enum:"student,guardian,staff"`
	Key         string              `json:"key" maxLength:"40" pattern:"^[a-z][a-z0-9_]{1,39}$"`
	Label       string              `json:"label" minLength:"1" maxLength:"100" pattern:"^[^\\x00-\\x1f]*$"`
	Description *string             `json:"description,omitempty" nullable:"false" maxLength:"300" pattern:"^[^\\x00-\\x1f]*$"`
	Type        string              `json:"type" enum:"text,integer,date,choice,boolean"`
	Required    bool                `json:"required"`
	MaxLength   *int32              `json:"maxLength,omitempty" nullable:"false" minimum:"1" maximum:"500" doc:"text only."`
	Options     []CustomFieldOption `json:"options,omitempty" maxItems:"50" doc:"choice only."`
	Position    int32               `json:"position" minimum:"0" maximum:"1000"`
	Active      bool                `json:"active"`
	Version     int32               `json:"version" minimum:"1" maximum:"1000000"`
}

func (CustomField) SchemaDescription() string { return "A unit-defined field on a record." }

type CustomFieldList struct {
	Items      []CustomField `json:"items" maxItems:"200"`
	NextCursor *string       `json:"nextCursor,omitempty" maxLength:"200" nullable:"false" pattern:"^[A-Za-z0-9_-]+$"`
}

func (CustomFieldList) SchemaDescription() string { return "Custom fields by position." }

type CustomFieldCreate struct {
	Entity      string                                 `json:"entity" enum:"student,guardian,staff"`
	Key         string                                 `json:"key" maxLength:"40" pattern:"^[a-z][a-z0-9_]{1,39}$"`
	Label       string                                 `json:"label" minLength:"1" maxLength:"100" pattern:"^[^\\x00-\\x1f]*$"`
	Description server.PatchValue[string]              `json:"description,omitzero" maxLength:"300" pattern:"^[^\\x00-\\x1f]*$"`
	Type        string                                 `json:"type" enum:"text,integer,date,choice,boolean"`
	Required    server.PatchValue[bool]                `json:"required,omitzero" doc:"Defaults to false."`
	MaxLength   server.PatchValue[int32]               `json:"maxLength,omitzero" minimum:"1" maximum:"500" doc:"Defaults to 100."`
	Options     server.PatchValue[[]CustomFieldOption] `json:"options,omitzero" minItems:"1" maxItems:"50"`
	Position    server.PatchValue[int32]               `json:"position,omitzero" minimum:"0" maximum:"1000"`
}

func (CustomFieldCreate) SchemaDescription() string { return "A new custom field." }

type CustomFieldUpdate struct {
	Label       server.PatchValue[string]              `json:"label,omitzero" minLength:"1" maxLength:"100" pattern:"^[^\\x00-\\x1f]*$"`
	Description server.PatchValue[string]              `json:"description,omitzero" maxLength:"300" pattern:"^[^\\x00-\\x1f]*$"`
	Required    server.PatchValue[bool]                `json:"required,omitzero"`
	Options     server.PatchValue[[]CustomFieldOption] `json:"options,omitzero" maxItems:"50" doc:"Every existing value must remain."`
	Position    server.PatchValue[int32]               `json:"position,omitzero" minimum:"0" maximum:"1000"`
}

func (CustomFieldUpdate) SchemaDescription() string {
	return "Changes to a custom field; at least one field."
}

func (CustomFieldUpdate) TransformSchema(_ huma.Registry, s *huma.Schema) *huma.Schema {
	one := 1
	s.MinProperties = &one
	return s
}

// NumberSeries is a unit's document number series.
type NumberSeries struct {
	ID          value.ID `json:"id" format:"uuid" maxLength:"36"`
	Code        string   `json:"code" maxLength:"60" pattern:"^[a-z][a-z0-9]*\\.[a-z][a-z0-9_]*$" example:"finance.receipt"`
	Title       string   `json:"title" maxLength:"100" pattern:"^[^\\x00-\\x1f]*$" example:"Kuitansi"`
	Format      string   `json:"format" minLength:"6" maxLength:"60" pattern:"^([A-Z0-9/.\\-]|\\{(YYYY|YY|MM|ROM|SEQ:[1-9])\\})+$"`
	ResetPeriod string   `json:"resetPeriod" enum:"yearly,monthly,never"`
	StartAt     int64    `json:"startAt" minimum:"1" maximum:"999999999" doc:"First sequence of a new period."`
	NextNumber  string   `json:"nextNumber" maxLength:"40" pattern:"^[^\\x00-\\x1f]*$" doc:"What the next caller would get today, for display."`
	Version     int32    `json:"version" minimum:"1" maximum:"1000000"`
}

func (NumberSeries) SchemaDescription() string { return "A unit's document number series." }

type NumberSeriesList struct {
	Items      []NumberSeries `json:"items" maxItems:"200"`
	NextCursor *string        `json:"nextCursor,omitempty" maxLength:"200" nullable:"false" pattern:"^[A-Za-z0-9_-]+$"`
}

func (NumberSeriesList) SchemaDescription() string { return "Number series by code." }

type NumberSeriesUpdate struct {
	Format      server.PatchValue[string] `json:"format,omitzero" minLength:"6" maxLength:"60" pattern:"^[^\\x00-\\x1f]*$" doc:"Capitals, digits, / . - and the parts {YYYY}, {YY}, {MM}, {ROM} and one {SEQ:n}. A format outside this grammar is refused with the rule it breaks."`
	ResetPeriod server.PatchValue[string] `json:"resetPeriod,omitzero" enum:"yearly,monthly,never"`
	StartAt     server.PatchValue[int64]  `json:"startAt,omitzero" minimum:"1" maximum:"999999999" doc:"Applies to the current period if it has issued nothing."`
}

func (NumberSeriesUpdate) SchemaDescription() string {
	return "Changes to a number series; at least one field."
}

func (NumberSeriesUpdate) TransformSchema(_ huma.Registry, s *huma.Schema) *huma.Schema {
	one := 1
	s.MinProperties = &one
	return s
}

// IssuedNumber is one number a series has issued.
type IssuedNumber struct {
	Seq      int64      `json:"seq" minimum:"1" maximum:"999999999999"`
	Number   string     `json:"number" maxLength:"40" pattern:"^[^\\x00-\\x1f]*$"`
	Period   string     `json:"period" maxLength:"7" pattern:"^([0-9]{4}(-[0-9]{2})?|all)$"`
	IssuedOn value.Date `json:"issuedOn" format:"date" maxLength:"10" doc:"The document's school day."`
	IssuedAt time.Time  `json:"issuedAt" format:"date-time" maxLength:"35"`
}

func (IssuedNumber) SchemaDescription() string { return "A number issued by a series." }

type IssuedNumberList struct {
	Items      []IssuedNumber `json:"items" maxItems:"200"`
	NextCursor *string        `json:"nextCursor,omitempty" maxLength:"200" nullable:"false" pattern:"^[A-Za-z0-9_-]+$"`
}

func (IssuedNumberList) SchemaDescription() string { return "Issued numbers by sequence." }
