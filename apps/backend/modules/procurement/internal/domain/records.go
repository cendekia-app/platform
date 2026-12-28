// Package domain holds the evidence for purchases, custody and counts.
package domain

import "github.com/cendekia-app/platform/apps/backend/kernel/value"

type PurchaseRules struct {
	Reference       string        `json:"reference" minLength:"1" maxLength:"100" pattern:"^[^\\x00-\\x1f]+$"`
	FoundationAbove *value.Rupiah `json:"foundationAbove,omitempty" format:"int64" minimum:"1" maximum:"1000000000000" nullable:"false"`
	CompareAbove    *value.Rupiah `json:"compareAbove,omitempty" format:"int64" minimum:"1" maximum:"1000000000000" nullable:"false"`
}

type PurchaseLine struct {
	Item       string       `json:"item" minLength:"1" maxLength:"120" pattern:"^[^\\x00-\\x1f]+$"`
	Quantity   int32        `json:"quantity" minimum:"1" maximum:"100000"`
	UnitAmount value.Rupiah `json:"unitAmount" format:"int64" minimum:"1" maximum:"1000000000000"`
}

type PurchaseRequest struct {
	Budget string         `json:"budget" minLength:"1" maxLength:"100" pattern:"^[^\\x00-\\x1f]+$"`
	Reason string         `json:"reason" minLength:"1" maxLength:"300" pattern:"^[^\\x00-\\x1f]+$"`
	Lines  []PurchaseLine `json:"lines" minItems:"1" maxItems:"30" nullable:"false"`
}

type PurchaseDecision struct {
	Approve bool   `json:"approve"`
	Reason  string `json:"reason,omitempty" minLength:"1" maxLength:"300" pattern:"^[^\\x00-\\x1f]+$" nullable:"false"`
}

type FoundationDecision struct {
	Approve   bool   `json:"approve"`
	Reference string `json:"reference" minLength:"1" maxLength:"100" pattern:"^[^\\x00-\\x1f]+$"`
}

type PurchaseQuote struct {
	Supplier string       `json:"supplier" minLength:"1" maxLength:"120" pattern:"^[^\\x00-\\x1f]+$"`
	Amount   value.Rupiah `json:"amount" format:"int64" minimum:"1" maximum:"1000000000000"`
}

type PurchaseOrder struct {
	Reference string          `json:"reference" minLength:"1" maxLength:"100" pattern:"^[^\\x00-\\x1f]+$"`
	SIPLah    string          `json:"siplah,omitempty" minLength:"1" maxLength:"100" pattern:"^[^\\x00-\\x1f]+$" nullable:"false"`
	ARKAS     string          `json:"arkas,omitempty" minLength:"1" maxLength:"100" pattern:"^[^\\x00-\\x1f]+$" nullable:"false"`
	Quotes    []PurchaseQuote `json:"quotes" minItems:"1" maxItems:"6" nullable:"false"`
	Reason    string          `json:"reason" minLength:"1" maxLength:"300" pattern:"^[^\\x00-\\x1f]+$"`
}

type PurchaseDelivery struct {
	Line      int32  `json:"line" minimum:"1" maximum:"30"`
	Accepted  int32  `json:"accepted" minimum:"0" maximum:"100000"`
	Damaged   int32  `json:"damaged" minimum:"0" maximum:"100000"`
	Missing   int32  `json:"missing" minimum:"0" maximum:"100000"`
	Reference string `json:"reference" minLength:"1" maxLength:"100" pattern:"^[^\\x00-\\x1f]+$"`
}

type PurchaseInvoice struct {
	Reference string       `json:"reference" minLength:"1" maxLength:"100" pattern:"^[^\\x00-\\x1f]+$"`
	Amount    value.Rupiah `json:"amount" format:"int64" minimum:"1" maximum:"1000000000000"`
}

type PurchasePayment struct {
	Reference string     `json:"reference" minLength:"1" maxLength:"100" pattern:"^[^\\x00-\\x1f]+$"`
	PaidOn    value.Date `json:"paidOn" format:"date" maxLength:"10"`
}

type PurchaseCorrection struct {
	Reason string `json:"reason" minLength:"1" maxLength:"300" pattern:"^[^\\x00-\\x1f]+$"`
}

type GoodsLocation struct {
	Room        string   `json:"room" minLength:"1" maxLength:"100" pattern:"^[^\\x00-\\x1f]+$"`
	CustodianID value.ID `json:"custodianId" format:"uuid" maxLength:"36"`
}

type GoodsRegistration struct {
	Code        string    `json:"code" maxLength:"40" pattern:"^[A-Z0-9][A-Z0-9./_-]{0,39}$"`
	Item        string    `json:"item" minLength:"1" maxLength:"120" pattern:"^[^\\x00-\\x1f]+$"`
	Room        string    `json:"room" minLength:"1" maxLength:"100" pattern:"^[^\\x00-\\x1f]+$"`
	CustodianID value.ID  `json:"custodianId" format:"uuid" maxLength:"36"`
	Source      string    `json:"source" minLength:"1" maxLength:"100" pattern:"^[^\\x00-\\x1f]+$"`
	Year        int32     `json:"year" minimum:"1900" maximum:"2200"`
	Condition   string    `json:"condition" enum:"good,repair,broken" maxLength:"8"`
	Consumable  bool      `json:"consumable"`
	Quantity    int32     `json:"quantity" minimum:"0" maximum:"100000"`
	Minimum     int32     `json:"minimum" minimum:"0" maximum:"100000"`
	PurchaseID  *value.ID `json:"purchaseId,omitempty" format:"uuid" maxLength:"36" nullable:"false"`
	Line        *int32    `json:"line,omitempty" minimum:"1" maximum:"30" nullable:"false"`
}

type GoodsLoan struct {
	BorrowerID value.ID   `json:"borrowerId" format:"uuid" maxLength:"36"`
	DueOn      value.Date `json:"dueOn" format:"date" maxLength:"10"`
}

type GoodsReturn struct {
	Condition string `json:"condition" enum:"good,repair,broken" maxLength:"8"`
}

type GoodsCount struct {
	Quantity  int32  `json:"quantity" minimum:"0" maximum:"100000"`
	Condition string `json:"condition" enum:"good,repair,broken" maxLength:"8"`
	Reason    string `json:"reason,omitempty" minLength:"1" maxLength:"300" pattern:"^[^\\x00-\\x1f]+$" nullable:"false"`
}

type GoodsAdjustment struct {
	Incoming bool   `json:"incoming"`
	Quantity int32  `json:"quantity" minimum:"1" maximum:"100000"`
	Reason   string `json:"reason" minLength:"1" maxLength:"300" pattern:"^[^\\x00-\\x1f]+$"`
}

type GoodsRetirement struct {
	Reference string `json:"reference" minLength:"1" maxLength:"100" pattern:"^[^\\x00-\\x1f]+$"`
	Reason    string `json:"reason" minLength:"1" maxLength:"300" pattern:"^[^\\x00-\\x1f]+$"`
}

type ProcurementSaved struct {
	ID      value.ID `json:"id" format:"uuid" maxLength:"36"`
	Version int32    `json:"version" minimum:"1" maximum:"2147483647"`
}

type ProcurementStaff struct {
	ID   value.ID `json:"id" format:"uuid" maxLength:"36"`
	Name string   `json:"name" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$"`
}

type PurchaseRegister struct {
	Today        value.Date       `json:"today" format:"date" maxLength:"10"`
	StaffID      value.ID         `json:"staffId" format:"uuid" maxLength:"36"`
	Rules        *PurchaseRules   `json:"rules,omitempty" nullable:"false"`
	RulesVersion int32            `json:"rulesVersion" minimum:"0" maximum:"2147483647"`
	Items        []SchoolPurchase `json:"items" nullable:"false" maxItems:"50"`
	NextCursor   *value.ID        `json:"nextCursor,omitempty" format:"uuid" maxLength:"36" nullable:"false"`
}

type SchoolPurchase struct {
	ProcurementSaved
	Request         PurchaseRequest     `json:"request"`
	Requester       ProcurementStaff    `json:"requester"`
	SubmittedOn     value.Date          `json:"submittedOn" format:"date" maxLength:"10"`
	Total           value.Rupiah        `json:"total" format:"int64" minimum:"1" maximum:"1000000000000"`
	State           string              `json:"state" enum:"pending,foundation,approved,rejected,ordered,received,invoiced,paid,correcting" maxLength:"10"`
	Policy          PurchaseRules       `json:"policy"`
	NeedsFoundation bool                `json:"needsFoundation"`
	NeedsComparison bool                `json:"needsComparison"`
	Decision        *PurchaseDecision   `json:"decision,omitempty" nullable:"false"`
	PrincipalID     *value.ID           `json:"principalId,omitempty" format:"uuid" maxLength:"36" nullable:"false"`
	Foundation      *FoundationDecision `json:"foundation,omitempty" nullable:"false"`
	Order           *PurchaseOrder      `json:"order,omitempty" nullable:"false"`
	Deliveries      []PurchaseDelivery  `json:"deliveries" maxItems:"10000" nullable:"false"`
	Invoice         *PurchaseInvoice    `json:"invoice,omitempty" nullable:"false"`
	Payment         *PurchasePayment    `json:"payment,omitempty" nullable:"false"`
	Corrections     []PurchaseReview    `json:"corrections" maxItems:"10000" nullable:"false"`
}

type PurchaseReview struct {
	Payment  PurchasePayment   `json:"payment"`
	Reason   string            `json:"reason" maxLength:"300" pattern:"^[^\\x00-\\x1f]+$"`
	MakerID  value.ID          `json:"makerId" format:"uuid" maxLength:"36"`
	Decision *PurchaseDecision `json:"decision,omitempty" nullable:"false"`
}

type GoodsRegister struct {
	Today      value.Date         `json:"today" format:"date" maxLength:"10"`
	Staff      []ProcurementStaff `json:"staff" maxItems:"10000" nullable:"false"`
	Items      []SchoolGoods      `json:"items" maxItems:"50" nullable:"false"`
	NextCursor *value.ID          `json:"nextCursor,omitempty" format:"uuid" maxLength:"36" nullable:"false"`
}

type SchoolGoods struct {
	ProcurementSaved
	Registration GoodsRegistration `json:"registration"`
	Loan         *GoodsLoan        `json:"loan,omitempty" nullable:"false"`
	LentOn       *value.Date       `json:"lentOn,omitempty" format:"date" maxLength:"10" nullable:"false"`
	CountedOn    *value.Date       `json:"countedOn,omitempty" format:"date" maxLength:"10" nullable:"false"`
	Note         string            `json:"note,omitempty" maxLength:"300" pattern:"^[^\\x00-\\x1f]+$"`
	Retirement   *GoodsRetirement  `json:"retirement,omitempty" nullable:"false"`
	RetiredOn    *value.Date       `json:"retiredOn,omitempty" format:"date" maxLength:"10" nullable:"false"`
}
