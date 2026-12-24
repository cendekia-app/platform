package http

import (
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// Plan is a subscription plan. Agreements name it by code (spec 0006).
type Plan struct {
	ID                  value.ID `json:"id" format:"uuid" maxLength:"36"`
	Code                string   `json:"code" pattern:"^[a-z0-9_]{2,40}$" maxLength:"40" example:"tahunan_2027"`
	Name                string   `json:"name" minLength:"1" maxLength:"100" pattern:"^[^\\x00-\\x1f]*$" example:"Paket Tahunan 2027"`
	Term                string   `json:"term" enum:"pilot,semester,one_year,two_years"`
	RatePerStudentMonth int64    `json:"ratePerStudentMonth" minimum:"0" maximum:"100000000" doc:"Rupiah per student per month, per module."`
	TermMultiplierBP    int32    `json:"termMultiplierBp" minimum:"1" maximum:"100000" doc:"Basis points; 9000 is x0.9."`
	UnitFloorMonth      int64    `json:"unitFloorMonth" minimum:"0" maximum:"1000000000" doc:"Rupiah per unit per month at least."`
	OnboardingFee       int64    `json:"onboardingFee" minimum:"0" maximum:"1000000000" doc:"Rupiah, once."`
	Active              bool     `json:"active"`
	Published           bool     `json:"published" doc:"Shown on the public price page while active."`
	Version             int32    `json:"version" minimum:"1" maximum:"2147483647"`
}

func (Plan) SchemaDescription() string {
	return "A subscription plan: its price per student and month, term and fees, in rupiah."
}

type PlanPage struct {
	Items      []Plan  `json:"items" maxItems:"200"`
	NextCursor *string `json:"nextCursor,omitempty" maxLength:"200" nullable:"false" pattern:"^[A-Za-z0-9_-]+$"`
}

func (PlanPage) SchemaDescription() string { return "Plans ordered by code." }

// CreatePlan is a new plan at version 1 (FR-001).
type CreatePlan struct {
	Code                string `json:"code" pattern:"^[a-z0-9_]{2,40}$" maxLength:"40"`
	Name                string `json:"name" minLength:"1" maxLength:"100" pattern:"^[^\\x00-\\x1f]*$"`
	Term                string `json:"term" enum:"pilot,semester,one_year,two_years"`
	RatePerStudentMonth int64  `json:"ratePerStudentMonth" minimum:"0" maximum:"100000000"`
	TermMultiplierBP    int32  `json:"termMultiplierBp" minimum:"1" maximum:"100000"`
	UnitFloorMonth      int64  `json:"unitFloorMonth" minimum:"0" maximum:"1000000000"`
	OnboardingFee       int64  `json:"onboardingFee" minimum:"0" maximum:"1000000000"`
	Active              *bool  `json:"active,omitempty" nullable:"false" default:"true" doc:"Defaults to true; an explicit false creates an inactive plan."`
	Published           bool   `json:"published,omitempty" doc:"Shown on the public price page while active."`
}

func (CreatePlan) SchemaDescription() string {
	return "A new plan. Its code is unique and never changes."
}

// UpdatePlan changes a plan. Only name and active may change on a plan in use (FR-002).
type UpdatePlan struct {
	Name                *string `json:"name,omitempty" minLength:"1" maxLength:"100" pattern:"^[^\\x00-\\x1f]*$" nullable:"false"`
	Active              *bool   `json:"active,omitempty" nullable:"false"`
	Published           *bool   `json:"published,omitempty" nullable:"false"`
	Term                *string `json:"term,omitempty" enum:"pilot,semester,one_year,two_years" nullable:"false"`
	RatePerStudentMonth *int64  `json:"ratePerStudentMonth,omitempty" minimum:"0" maximum:"100000000" nullable:"false"`
	TermMultiplierBP    *int32  `json:"termMultiplierBp,omitempty" minimum:"1" maximum:"100000" nullable:"false"`
	UnitFloorMonth      *int64  `json:"unitFloorMonth,omitempty" minimum:"0" maximum:"1000000000" nullable:"false"`
	OnboardingFee       *int64  `json:"onboardingFee,omitempty" minimum:"0" maximum:"1000000000" nullable:"false"`
}

func (UpdatePlan) SchemaDescription() string {
	return "Plan changes only. A plan that an agreement names accepts only name and active."
}

func (*UpdatePlan) TransformSchema(_ huma.Registry, s *huma.Schema) *huma.Schema {
	s.MinProperties = new(1)
	return s
}

// CreditTariff is a service's unit price from a date (FR-003, FR-004).
type CreditTariff struct {
	ID            value.ID `json:"id" format:"uuid" maxLength:"36"`
	Feature       string   `json:"feature" enum:"ai,whatsapp,sms"`
	UnitLabel     string   `json:"unitLabel" enum:"message,segment,1k_tokens"`
	UnitPrice     int64    `json:"unitPrice" minimum:"1" maximum:"10000000" doc:"Rupiah per unit."`
	EffectiveFrom string   `json:"effectiveFrom" format:"date" maxLength:"10"`
}

func (CreditTariff) SchemaDescription() string {
	return "A service's price per unit in rupiah, in force from its date until the next tariff."
}

type CreditTariffPage struct {
	Items      []CreditTariff `json:"items" maxItems:"200"`
	NextCursor *string        `json:"nextCursor,omitempty" maxLength:"200" nullable:"false" pattern:"^[A-Za-z0-9_-]+$"`
}

func (CreditTariffPage) SchemaDescription() string {
	return "Tariffs by service, newest effective date first, then ID."
}

// ServiceTariff is one service's current tariff and the next dated one (FR-024).
type ServiceTariff struct {
	Feature string        `json:"feature" enum:"ai,whatsapp,sms"`
	Current *CreditTariff `json:"current,omitempty" nullable:"false" doc:"Absent when the service has no tariff today."`
	Next    *CreditTariff `json:"next,omitempty" nullable:"false" doc:"Absent when no later tariff is set."`
}

func (ServiceTariff) SchemaDescription() string {
	return "One service with its tariff today and the next one, if set."
}

type ServiceTariffList struct {
	Items []ServiceTariff `json:"items" maxItems:"3"`
}

func (ServiceTariffList) SchemaDescription() string { return "Each service once: ai, whatsapp, sms." }

// CreateCreditTariff is a new dated tariff. Its date is after today in Asia/Jakarta (FR-003).
type CreateCreditTariff struct {
	Feature       string `json:"feature" enum:"ai,whatsapp,sms"`
	UnitLabel     string `json:"unitLabel" enum:"message,segment,1k_tokens"`
	UnitPrice     int64  `json:"unitPrice" minimum:"1" maximum:"10000000"`
	EffectiveFrom string `json:"effectiveFrom" format:"date" maxLength:"10" doc:"After today in Asia/Jakarta."`
}

func (CreateCreditTariff) SchemaDescription() string { return "A service's next tariff and its date." }

// CreditBalance is a foundation's prepaid credit (FR-006, FR-021).
type CreditBalance struct {
	Balance         int64 `json:"balance" minimum:"0" maximum:"9007199254740991" doc:"Funded minus consumed, rupiah."`
	Reserved        int64 `json:"reserved" minimum:"0" maximum:"9007199254740991" doc:"Held by open reservations, rupiah."`
	Available       int64 `json:"available" minimum:"0" maximum:"9007199254740991" doc:"Balance minus reserved, rupiah."`
	LowBalanceAlert int64 `json:"lowBalanceAlert" minimum:"0" maximum:"1000000000"`
	Low             bool  `json:"low" doc:"True when available is below lowBalanceAlert."`
	Version         int32 `json:"version" minimum:"1" maximum:"2147483647"`
}

func (CreditBalance) SchemaDescription() string {
	return "The foundation's prepaid credit for AI, WhatsApp and SMS, shared by its units."
}

// UpdateCreditAlert sets the low-balance threshold (FR-020).
type UpdateCreditAlert struct {
	LowBalanceAlert int64 `json:"lowBalanceAlert" minimum:"0" maximum:"1000000000"`
}

func (UpdateCreditAlert) SchemaDescription() string { return "The new low-balance threshold, rupiah." }

// CreditEntry is one append-only entry of a foundation's credit (FR-007, FR-022).
type CreditEntry struct {
	ID            value.ID  `json:"id" format:"uuid" maxLength:"36"`
	Kind          string    `json:"kind" enum:"topup,adjustment,reserve,consume,release"`
	Feature       string    `json:"feature,omitempty" enum:"ai,whatsapp,sms" doc:"Spending entries only."`
	UnitID        *value.ID `json:"unitId,omitempty" format:"uuid" maxLength:"36" nullable:"false" doc:"Spending entries only."`
	Quantity      *int32    `json:"quantity,omitempty" minimum:"0" maximum:"1000000" nullable:"false"`
	Amount        int64     `json:"amount" minimum:"-9007199254740991" maximum:"9007199254740991" doc:"Rupiah; negative only for an adjustment."`
	ReservationID *value.ID `json:"reservationId,omitempty" format:"uuid" maxLength:"36" nullable:"false"`
	Source        string    `json:"source" maxLength:"40" pattern:"^[a-z][a-z0-9_]*\\.[a-z][a-z0-9_]*$" example:"console.topup"`
	SourceRef     string    `json:"sourceRef,omitempty" maxLength:"100" pattern:"^[^\\x00-\\x1f]*$"`
	Reason        string    `json:"reason,omitempty" maxLength:"500" pattern:"^[^\\x00-\\x1f]*$" doc:"Adjustments only."`
	CreatedAt     time.Time `json:"createdAt" format:"date-time"`
}

func (CreditEntry) SchemaDescription() string {
	return "One credit entry. Entries are never changed; a correction is a new adjustment."
}

type CreditEntryPage struct {
	Items      []CreditEntry `json:"items" maxItems:"200"`
	NextCursor *string       `json:"nextCursor,omitempty" maxLength:"200" nullable:"false" pattern:"^[A-Za-z0-9_-]+$"`
}

func (CreditEntryPage) SchemaDescription() string { return "Credit entries, newest first, then ID." }

// CreateCreditAdjustment corrects a balance (FR-019).
type CreateCreditAdjustment struct {
	Amount int64  `json:"amount" minimum:"-1000000000" maximum:"1000000000" doc:"Rupiah, positive or negative, never 0."`
	Reason string `json:"reason" minLength:"10" maxLength:"500" pattern:"^[^\\x00-\\x1f]*$"`
}

func (CreateCreditAdjustment) SchemaDescription() string {
	return "A correction of the balance with its reason."
}

func (*CreateCreditAdjustment) TransformSchema(_ huma.Registry, s *huma.Schema) *huma.Schema {
	// Two ranges rather than "not 0": generated client validators drop "not",
	// and a oneOf keeps zero out of both the server and the client check.
	if a := s.Properties["amount"]; a != nil {
		a.Type, a.Format, a.Minimum, a.Maximum = "", "", nil, nil
		a.OneOf = []*huma.Schema{
			{Type: "integer", Format: "int64", Minimum: bound(-1000000000), Maximum: bound(-1)},
			{Type: "integer", Format: "int64", Minimum: bound(1), Maximum: bound(1000000000)},
		}
	}
	return s
}

func bound(f float64) *float64 { return &f }

// UnitUsage is one unit's consumption of a service in a month.
type UnitUsage struct {
	UnitID   value.ID `json:"unitId" format:"uuid" maxLength:"36"`
	Quantity int64    `json:"quantity" minimum:"0" maximum:"9007199254740991"`
	Amount   int64    `json:"amount" minimum:"0" maximum:"9007199254740991"`
}

func (UnitUsage) SchemaDescription() string { return "What one unit consumed of a service." }

// ServiceUsage is one service's consumption in a month.
type ServiceUsage struct {
	Feature  string      `json:"feature" enum:"ai,whatsapp,sms"`
	Quantity int64       `json:"quantity" minimum:"0" maximum:"9007199254740991"`
	Amount   int64       `json:"amount" minimum:"0" maximum:"9007199254740991"`
	Units    []UnitUsage `json:"units" maxItems:"200"`
}

func (ServiceUsage) SchemaDescription() string {
	return "What a service consumed in the month, in total and per readable unit."
}

// CreditUsage is a month's consumption (FR-023).
type CreditUsage struct {
	Month    string         `json:"month" pattern:"^[0-9]{4}-(0[1-9]|1[0-2])$" maxLength:"7"`
	Services []ServiceUsage `json:"services" maxItems:"3"`
}

func (CreditUsage) SchemaDescription() string {
	return "Credit consumed in one month, per service and unit."
}

// TopUpRequest is a school's request to fund its credit by bank transfer (FR-013).
type TopUpRequest struct {
	ID             value.ID   `json:"id" format:"uuid" maxLength:"36"`
	Reference      string     `json:"reference" pattern:"^KRD-[0-9A-Z]{8}$" maxLength:"12" example:"KRD-7Q4M2X9A" doc:"Written in the transfer's note."`
	Amount         int64      `json:"amount" minimum:"10000" maximum:"50000000"`
	Status         string     `json:"status" enum:"pending,verified,rejected,cancelled"`
	RequestedAt    time.Time  `json:"requestedAt" format:"date-time"`
	DecidedAt      *time.Time `json:"decidedAt,omitempty" format:"date-time" nullable:"false"`
	ReceivedAmount *int64     `json:"receivedAmount,omitempty" minimum:"1" maximum:"1000000000" nullable:"false"`
	ReceivedOn     string     `json:"receivedOn,omitempty" format:"date" maxLength:"10"`
	RejectReason   string     `json:"rejectReason,omitempty" maxLength:"500" pattern:"^[^\\x00-\\x1f]*$"`
	Version        int32      `json:"version" minimum:"1" maximum:"2147483647"`
}

func (TopUpRequest) SchemaDescription() string {
	return "A request to add credit, paid by bank transfer and verified by Cendekia staff."
}

type TopUpRequestPage struct {
	Items      []TopUpRequest `json:"items" maxItems:"200"`
	NextCursor *string        `json:"nextCursor,omitempty" maxLength:"200" nullable:"false" pattern:"^[A-Za-z0-9_-]+$"`
}

func (TopUpRequestPage) SchemaDescription() string { return "Top-up requests in the list's order." }

// ConsoleTopUpRequest is a top-up request with the foundation it belongs to.
type ConsoleTopUpRequest struct {
	TopUpRequest
	FoundationID value.ID `json:"foundationId" format:"uuid" maxLength:"36"`
}

func (ConsoleTopUpRequest) SchemaDescription() string {
	return "A top-up request with its foundation, for console staff."
}

type ConsoleTopUpRequestPage struct {
	Items      []ConsoleTopUpRequest `json:"items" maxItems:"200"`
	NextCursor *string               `json:"nextCursor,omitempty" maxLength:"200" nullable:"false" pattern:"^[A-Za-z0-9_-]+$"`
}

func (ConsoleTopUpRequestPage) SchemaDescription() string {
	return "Top-up requests, oldest first, then ID."
}

// CreateTopUpRequest asks for a top-up of an amount (FR-013).
type CreateTopUpRequest struct {
	Amount int64 `json:"amount" minimum:"10000" maximum:"50000000" doc:"Rupiah, Rp 10.000 to Rp 50.000.000."`
}

func (CreateTopUpRequest) SchemaDescription() string { return "The amount the school will transfer." }

// VerifyTopUpRequest is the transfer that arrived (FR-016, FR-018).
type VerifyTopUpRequest struct {
	ReceivedAmount int64  `json:"receivedAmount" minimum:"1" maximum:"1000000000" doc:"Rupiah that arrived."`
	BankReference  string `json:"bankReference" minLength:"3" maxLength:"100" pattern:"^[A-Za-z0-9./_-]+( [A-Za-z0-9./_-]+)*$" doc:"Stored upper-cased and unique across every foundation. No leading, trailing or repeated spaces."`
	ReceivedOn     string `json:"receivedOn" format:"date" maxLength:"10" doc:"Not after today in Asia/Jakarta."`
}

func (VerifyTopUpRequest) SchemaDescription() string {
	return "The transfer that arrived in Cendekia's receiving account."
}

// RejectTopUpRequest gives the reason for a rejection (FR-017).
type RejectTopUpRequest struct {
	Reason string `json:"reason" minLength:"10" maxLength:"500" pattern:"^[^\\x00-\\x1f]*$"`
}

func (RejectTopUpRequest) SchemaDescription() string {
	return "Why the request is rejected, shown to the school."
}
