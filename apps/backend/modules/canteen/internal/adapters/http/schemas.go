package http

import (
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

type PocketStaff struct {
	ID   value.ID `json:"id" format:"uuid" maxLength:"36"`
	Name string   `json:"name" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$" doc:"Empty when the staff record is gone."`
}

type CanteenStaff struct {
	Items []PocketStaff `json:"items" maxItems:"10000" nullable:"false" doc:"Who works here now, by name."`
}

type PocketLimitForm struct {
	DailyLimit *value.Rupiah `json:"dailyLimit,omitempty" format:"int64" minimum:"0" maximum:"10000000" nullable:"false" doc:"What a pupil may use in a day. Absent for no limit, 0 to stop it."`
}

type PocketRulesForm struct {
	PocketLimitForm
	KeeperIDs []value.ID `json:"keeperIds" maxItems:"50" maxLength:"36" nullable:"false" format:"uuid" doc:"Who keeps pocket money besides the treasurer."`
}

type PocketRules struct {
	PocketLimitForm
	Keepers []PocketStaff `json:"keepers" maxItems:"50" nullable:"false"`
	Version int32         `json:"version" minimum:"0" maximum:"2147483647" doc:"0 until somebody saves the rules."`
}

type PocketPupil struct {
	StudentID  value.ID      `json:"studentId" format:"uuid" maxLength:"36"`
	Name       string        `json:"name" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$"`
	ClassName  string        `json:"className" maxLength:"50" pattern:"^[^\\x00-\\x1f]*$" doc:"Empty without a place in a class."`
	LeftSchool bool          `json:"leftSchool" doc:"The money that is left goes back to the guardian."`
	Balance    value.Rupiah  `json:"balance" format:"int64" minimum:"0" maximum:"1000000000"`
	SpentToday value.Rupiah  `json:"spentToday" format:"int64" minimum:"0" maximum:"1000000000" doc:"Only what counts for the limit."`
	Spendable  value.Rupiah  `json:"spendable" format:"int64" minimum:"0" maximum:"1000000000" doc:"What is left for today."`
	OwnLimit   *value.Rupiah `json:"ownLimit,omitempty" format:"int64" minimum:"0" maximum:"10000000" nullable:"false" doc:"The limit of this pupil. The lower of this and the school's counts."`
	OwnLimitBy *string       `json:"ownLimitBy,omitempty" enum:"guardian,school" nullable:"false" doc:"Who set ownLimit."`
}

type PocketPurchaseLine struct {
	Name     string       `json:"name" maxLength:"60" pattern:"^[^\\x00-\\x1f]*$" doc:"Empty for an amount that was not on the menu."`
	Price    value.Rupiah `json:"price" format:"int64" minimum:"1" maximum:"10000000"`
	Quantity int32        `json:"quantity" minimum:"1" maximum:"100"`
	Learning bool         `json:"learning" doc:"Does not count for the limit."`
}

type PocketMovement struct {
	ID          value.ID             `json:"id" format:"uuid" maxLength:"36"`
	Kind        string               `json:"kind" enum:"deposit,allowance,need,returned,sale,refund,stall_payment,handover,from_bank,to_bank"`
	Amount      value.Rupiah         `json:"amount" format:"int64" minimum:"1" maximum:"1000000000"`
	Via         *string              `json:"via,omitempty" enum:"cash,bank" nullable:"false" doc:"Present when cash or the bank account was used."`
	Note        string               `json:"note" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$"`
	StallName   string               `json:"stallName" maxLength:"100" pattern:"^[^\\x00-\\x1f]*$" doc:"Empty for anything but a stall."`
	FromStaff   string               `json:"fromStaff" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$" doc:"Who handed cash over."`
	StaffName   string               `json:"staffName" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$" doc:"Who recorded it."`
	Late        bool                 `json:"late" doc:"A purchase that was sent after the connection came back."`
	Day         value.Date           `json:"day" format:"date" maxLength:"10" doc:"The day whose limit it uses."`
	RecordedAt  time.Time            `json:"recordedAt" format:"date-time" maxLength:"64"`
	Correction  *string              `json:"correction,omitempty" enum:"asked,approved,refused" nullable:"false" doc:"The last request to correct it."`
	Returned    bool                 `json:"returned" doc:"A purchase that was taken back."`
	Correctable bool                 `json:"correctable" doc:"Somebody can ask for a correction now."`
	Lines       []PocketPurchaseLine `json:"lines" maxItems:"51" nullable:"false"`
}

type PocketPot struct {
	StaffID   value.ID      `json:"staffId" format:"uuid" maxLength:"36"`
	StaffName string        `json:"staffName" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$"`
	Mine      bool          `json:"mine"`
	Amount    *value.Rupiah `json:"amount,omitempty" format:"int64" minimum:"0" maximum:"1000000000000" nullable:"false" doc:"Absent for a colleague's cash that the caller may not see."`
}

type PocketMoney struct {
	PocketLimitForm
	CanUseBank bool             `json:"canUseBank" doc:"The caller records what goes through the bank account."`
	Pupils     []PocketPupil    `json:"pupils" maxItems:"10000" nullable:"false" doc:"By name."`
	Pots       []PocketPot      `json:"pots" maxItems:"1000" nullable:"false" doc:"Cash by who has it."`
	Transfers  []PocketMovement `json:"transfers" maxItems:"1000" nullable:"false" doc:"Moves between pots in the last 90 days, the caller's own for a keeper."`
	Bank       *value.Rupiah    `json:"bank,omitempty" format:"int64" minimum:"0" maximum:"1000000000000" nullable:"false" doc:"For the treasurer and the principal."`
	Owed       *value.Rupiah    `json:"owed,omitempty" format:"int64" minimum:"0" maximum:"1000000000000" nullable:"false" doc:"What the school owes all stalls. For the treasurer and the principal."`
}

type PupilPocketMoney struct {
	PocketPupil
	SchoolLimit *value.Rupiah    `json:"schoolLimit,omitempty" format:"int64" minimum:"0" maximum:"10000000" nullable:"false"`
	Movements   []PocketMovement `json:"movements" maxItems:"1000" nullable:"false" doc:"Of the last 90 days, newest first."`
}

type PocketEntryForm struct {
	StudentID value.ID     `json:"studentId" format:"uuid" maxLength:"36"`
	Amount    value.Rupiah `json:"amount" format:"int64" minimum:"1" maximum:"10000000"`
}

type PocketBatchForm struct {
	Kind    string            `json:"kind" enum:"deposit,allowance,need,returned" doc:"allowance counts for the limit. need and returned ask for a note."`
	Via     string            `json:"via" enum:"cash,bank" doc:"Only the treasurer records the bank account."`
	Note    string            `json:"note" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$" doc:"The guardians read it."`
	Entries []PocketEntryForm `json:"entries" minItems:"1" maxItems:"500" nullable:"false"`
}

type PocketTransferForm struct {
	Kind        string       `json:"kind" enum:"handover,from_bank,to_bank"`
	FromStaffID *value.ID    `json:"fromStaffId,omitempty" format:"uuid" maxLength:"36" nullable:"false" doc:"Whose cash the caller takes over. Only with handover."`
	Amount      value.Rupiah `json:"amount" format:"int64" minimum:"1" maximum:"1000000000"`
}

type PocketRecorded struct {
	Count int32 `json:"count" minimum:"1" maximum:"500" doc:"How many movements the request recorded."`
}

type PocketCorrectionForm struct {
	Reason string `json:"reason" minLength:"10" maxLength:"300" pattern:"^[^\\x00-\\x1f]*$"`
}

type PocketCorrectionDecision struct {
	Approve bool `json:"approve" doc:"True reverses the record."`
}

type PocketCorrection struct {
	ID          value.ID       `json:"id" format:"uuid" maxLength:"36"`
	Movement    PocketMovement `json:"movement"`
	StudentName string         `json:"studentName" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$" doc:"Empty for a move between pots or to a stall."`
	Reason      string         `json:"reason" maxLength:"300" pattern:"^[^\\x00-\\x1f]*$"`
	RequestedBy string         `json:"requestedBy" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$"`
	RequestedAt time.Time      `json:"requestedAt" format:"date-time" maxLength:"64"`
	Mine        bool           `json:"mine" doc:"Somebody else has to decide."`
	State       string         `json:"state" enum:"asked,approved,refused"`
	DecidedBy   string         `json:"decidedBy" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$" doc:"Empty while it waits."`
	DecidedAt   *time.Time     `json:"decidedAt,omitempty" format:"date-time" maxLength:"64" nullable:"false"`
}

type PocketCorrections struct {
	Items []PocketCorrection `json:"items" maxItems:"500" nullable:"false" doc:"Those that wait first, then those of the last 90 days."`
}

type PocketMonthKind struct {
	Kind   string       `json:"kind" enum:"deposit,allowance,need,returned,sale,refund,corrected"`
	Count  int32        `json:"count" minimum:"1" maximum:"2147483647"`
	Amount value.Rupiah `json:"amount" format:"int64" minimum:"-1000000000000" maximum:"1000000000000" doc:"How it changed the balances together."`
}

type PocketMonthStall struct {
	Name      string       `json:"name" maxLength:"100" pattern:"^[^\\x00-\\x1f]*$"`
	Opening   value.Rupiah `json:"opening" format:"int64" minimum:"0" maximum:"1000000000000"`
	Sold      value.Rupiah `json:"sold" format:"int64" minimum:"0" maximum:"1000000000000"`
	Refunded  value.Rupiah `json:"refunded" format:"int64" minimum:"0" maximum:"1000000000000"`
	Paid      value.Rupiah `json:"paid" format:"int64" minimum:"0" maximum:"1000000000000"`
	Corrected value.Rupiah `json:"corrected" format:"int64" minimum:"0" maximum:"1000000000000" doc:"Payments that were reversed."`
	Closing   value.Rupiah `json:"closing" format:"int64" minimum:"0" maximum:"1000000000000"`
}

type PocketMonth struct {
	Opening   value.Rupiah       `json:"opening" format:"int64" minimum:"0" maximum:"1000000000000"`
	Kinds     []PocketMonthKind  `json:"kinds" maxItems:"7" nullable:"false" doc:"What changed the balances. A kind that did not happen is left out."`
	Closing   value.Rupiah       `json:"closing" format:"int64" minimum:"0" maximum:"1000000000000"`
	LateSales int32              `json:"lateSales" minimum:"0" maximum:"2147483647" doc:"Purchases that were sent after the connection came back."`
	Stalls    []PocketMonthStall `json:"stalls" maxItems:"1000" nullable:"false"`
	Cash      value.Rupiah       `json:"cash" format:"int64" minimum:"0" maximum:"1000000000000" doc:"At the end of the month, or now."`
	Bank      value.Rupiah       `json:"bank" format:"int64" minimum:"0" maximum:"1000000000000" doc:"At the end of the month, or now."`
}

type StallForm struct {
	Name       string     `json:"name" minLength:"1" maxLength:"100" pattern:"^[^\\x00-\\x1f]*$"`
	Outside    bool       `json:"outside" doc:"Somebody other than the school runs it."`
	CashierIDs []value.ID `json:"cashierIds" maxItems:"50" maxLength:"36" nullable:"false" format:"uuid"`
}

type StallChange struct {
	StallForm
	Archived bool `json:"archived" doc:"Only when nothing is owed. Cannot be undone."`
}

type StallSaved struct {
	ID value.ID `json:"id" format:"uuid" maxLength:"36"`
}

type StallMenuItemForm struct {
	ID       *value.ID    `json:"id,omitempty" format:"uuid" maxLength:"36" nullable:"false" doc:"Absent for a new item."`
	Name     string       `json:"name" minLength:"1" maxLength:"60" pattern:"^[^\\x00-\\x1f]*$"`
	Price    value.Rupiah `json:"price" format:"int64" minimum:"1" maximum:"10000000"`
	Learning bool         `json:"learning" doc:"For learning, so it does not count for the limit."`
}

type StallMenuForm struct {
	Items []StallMenuItemForm `json:"items" maxItems:"200" nullable:"false" doc:"In the order they are shown."`
}

type StallMenuItem struct {
	ID       value.ID     `json:"id" format:"uuid" maxLength:"36"`
	Name     string       `json:"name" maxLength:"60" pattern:"^[^\\x00-\\x1f]*$"`
	Price    value.Rupiah `json:"price" format:"int64" minimum:"1" maximum:"10000000"`
	Learning bool         `json:"learning"`
}

type CanteenStall struct {
	ID       value.ID        `json:"id" format:"uuid" maxLength:"36"`
	Name     string          `json:"name" maxLength:"100" pattern:"^[^\\x00-\\x1f]*$"`
	Outside  bool            `json:"outside"`
	Cashiers []PocketStaff   `json:"cashiers" maxItems:"50" nullable:"false"`
	Menu     []StallMenuItem `json:"menu" maxItems:"200" nullable:"false"`
	Owed     value.Rupiah    `json:"owed" format:"int64" minimum:"0" maximum:"1000000000000" doc:"What the school still has to pay it."`
	Mine     bool            `json:"mine" doc:"The caller sells here."`
	Version  int32           `json:"version" minimum:"1" maximum:"2147483647"`
}

type CanteenStalls struct {
	Items []CanteenStall `json:"items" maxItems:"200" nullable:"false" doc:"All of them for the office, the treasurer and the principal, one's own for a cashier."`
}

type StallPaymentForm struct {
	Via    string       `json:"via" enum:"cash,bank"`
	Amount value.Rupiah `json:"amount" format:"int64" minimum:"1" maximum:"1000000000"`
}

type StallBuyer struct {
	StudentID value.ID     `json:"studentId" format:"uuid" maxLength:"36"`
	Name      string       `json:"name" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$"`
	ClassName string       `json:"className" maxLength:"50" pattern:"^[^\\x00-\\x1f]*$"`
	Spendable value.Rupiah `json:"spendable" format:"int64" minimum:"0" maximum:"1000000000" doc:"What is left for today. Not the balance."`
}

type StallBuyers struct {
	Items []StallBuyer `json:"items" maxItems:"10000" nullable:"false" doc:"Every pupil with a class, by name."`
}

type StallBuyerCard struct {
	Card string `json:"card" maxLength:"31" pattern:"^(CDK1:)?[A-Z2-7]{26}$" doc:"What a reader sees on a student card."`
}

type StallSalePick struct {
	ItemID   value.ID `json:"itemId" format:"uuid" maxLength:"36"`
	Quantity int32    `json:"quantity" minimum:"1" maximum:"100"`
}

type StallSaleForm struct {
	StudentID   value.ID        `json:"studentId" format:"uuid" maxLength:"36"`
	Items       []StallSalePick `json:"items" maxItems:"50" nullable:"false"`
	OtherAmount value.Rupiah    `json:"otherAmount" format:"int64" minimum:"0" maximum:"10000000" doc:"For something that is not on the menu. It counts for the limit."`
	Total       value.Rupiah    `json:"total" format:"int64" minimum:"1" maximum:"1000000000" doc:"What the cashier's screen showed. Refused when the menu says something else."`
	SoldAt      *time.Time      `json:"soldAt,omitempty" format:"date-time" maxLength:"64" nullable:"false" doc:"Only for a purchase that waited for a connection."`
}

type StallSale struct {
	ID     value.ID     `json:"id" format:"uuid" maxLength:"36"`
	Buyer  StallBuyer   `json:"buyer" doc:"With what is left after the purchase."`
	Amount value.Rupiah `json:"amount" format:"int64" minimum:"1" maximum:"10000000"`
	Late   bool         `json:"late"`
}

type StallSaleRecord struct {
	PocketMovement
	StudentName string `json:"studentName" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$" doc:"Empty for a payment to the stall."`
	Refundable  bool   `json:"refundable" doc:"Can be taken back today."`
}

type StallSales struct {
	Items []StallSaleRecord `json:"items" maxItems:"1000" nullable:"false" doc:"Purchases, returns and payments of the last 90 days, newest first."`
	Today value.Date        `json:"today" format:"date" maxLength:"10"`
}

type ChildPocketMovement struct {
	ID         value.ID             `json:"id" format:"uuid" maxLength:"36"`
	Kind       string               `json:"kind" enum:"deposit,allowance,need,returned,sale,refund"`
	StallName  string               `json:"stallName" maxLength:"100" pattern:"^[^\\x00-\\x1f]*$"`
	Amount     value.Rupiah         `json:"amount" format:"int64" minimum:"1" maximum:"10000000"`
	Note       string               `json:"note" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$"`
	Late       bool                 `json:"late" doc:"Bought while the school had no connection, so the limit was not checked."`
	Day        value.Date           `json:"day" format:"date" maxLength:"10"`
	RecordedAt time.Time            `json:"recordedAt" format:"date-time" maxLength:"64"`
	Corrected  bool                 `json:"corrected" doc:"The school reversed it."`
	Lines      []PocketPurchaseLine `json:"lines" maxItems:"51" nullable:"false"`
}

type ChildPocketMoney struct {
	Balance     value.Rupiah          `json:"balance" format:"int64" minimum:"0" maximum:"1000000000"`
	SpentToday  value.Rupiah          `json:"spentToday" format:"int64" minimum:"0" maximum:"1000000000" doc:"Only what counts for the limit."`
	SchoolLimit *value.Rupiah         `json:"schoolLimit,omitempty" format:"int64" minimum:"0" maximum:"10000000" nullable:"false"`
	OwnLimit    *value.Rupiah         `json:"ownLimit,omitempty" format:"int64" minimum:"0" maximum:"10000000" nullable:"false" doc:"The lower of the two counts."`
	OwnLimitBy  *string               `json:"ownLimitBy,omitempty" enum:"guardian,school" nullable:"false" doc:"Who set ownLimit."`
	Movements   []ChildPocketMovement `json:"movements" maxItems:"1000" nullable:"false" doc:"Of the last 90 days, newest first."`
}
