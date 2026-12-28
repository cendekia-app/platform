package http

import (
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

type CoopStaff struct {
	ID   value.ID `json:"id" format:"uuid" maxLength:"36"`
	Name string   `json:"name" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$" doc:"Empty when the staff record is gone."`
}

type CoopStaffList struct {
	Items []CoopStaff `json:"items" maxItems:"10000" nullable:"false" doc:"Who works here now, by name."`
}

type CoopRulesForm struct {
	Entry         value.Rupiah `json:"entry" format:"int64" minimum:"0" maximum:"1000000000" doc:"The usual saving somebody joins with."`
	Regular       value.Rupiah `json:"regular" format:"int64" minimum:"0" maximum:"1000000000" doc:"The usual saving of a month."`
	OfficerIDs    []value.ID   `json:"officerIds" maxItems:"30" maxLength:"36" nullable:"false" format:"uuid" doc:"Who runs the cooperative and records everything."`
	SupervisorIDs []value.ID   `json:"supervisorIds" maxItems:"30" maxLength:"36" nullable:"false" format:"uuid" doc:"Who approves corrections and the division of the profit. Nobody is both."`
}

type CoopRules struct {
	Entry       value.Rupiah `json:"entry" format:"int64" minimum:"0" maximum:"1000000000"`
	Regular     value.Rupiah `json:"regular" format:"int64" minimum:"0" maximum:"1000000000"`
	Officers    []CoopStaff  `json:"officers" maxItems:"30" nullable:"false"`
	Supervisors []CoopStaff  `json:"supervisors" maxItems:"30" nullable:"false"`
	Version     int32        `json:"version" minimum:"0" maximum:"2147483647" doc:"0 until somebody saves the rules."`
}

type CoopSaved struct {
	Entry     value.Rupiah `json:"entry" format:"int64" minimum:"0" maximum:"1000000000000" doc:"Stays until the member leaves."`
	Regular   value.Rupiah `json:"regular" format:"int64" minimum:"0" maximum:"1000000000000" doc:"Stays until the member leaves."`
	Voluntary value.Rupiah `json:"voluntary" format:"int64" minimum:"0" maximum:"1000000000000" doc:"Can be taken out."`
}

type CoopMember struct {
	ID          value.ID     `json:"id" format:"uuid" maxLength:"36"`
	Number      int32        `json:"number" minimum:"1" maximum:"2147483647"`
	Name        string       `json:"name" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$"`
	ClassName   string       `json:"className" maxLength:"50" pattern:"^[^\\x00-\\x1f]*$" doc:"Empty for staff, and for a pupil without a class."`
	Pupil       bool         `json:"pupil"`
	JoinedOn    value.Date   `json:"joinedOn" format:"date" maxLength:"10"`
	LeftOn      *value.Date  `json:"leftOn,omitempty" format:"date" maxLength:"10" nullable:"false"`
	Savings     CoopSaved    `json:"savings"`
	Bought      value.Rupiah `json:"bought" format:"int64" minimum:"0" maximum:"1000000000000" doc:"In this year, less returns."`
	PaidRegular bool         `json:"paidRegular" doc:"Paid the regular saving this month."`
}

type CoopMembers struct {
	Items []CoopMember `json:"items" maxItems:"20000" nullable:"false" doc:"The members of now, by number."`
}

type CoopPerson struct {
	StaffID   *value.ID `json:"staffId,omitempty" format:"uuid" maxLength:"36" nullable:"false" doc:"Present for somebody who works here."`
	StudentID *value.ID `json:"studentId,omitempty" format:"uuid" maxLength:"36" nullable:"false" doc:"Present for a pupil."`
	Name      string    `json:"name" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$"`
	ClassName string    `json:"className" maxLength:"50" pattern:"^[^\\x00-\\x1f]*$" doc:"Empty for staff."`
	MemberID  *value.ID `json:"memberId,omitempty" format:"uuid" maxLength:"36" nullable:"false" doc:"Absent for somebody who is no member."`
	Number    int32     `json:"number" minimum:"0" maximum:"2147483647" doc:"0 for somebody who is no member."`
}

type CoopPeople struct {
	Items []CoopPerson `json:"items" maxItems:"20000" nullable:"false" doc:"Everybody who works here and every pupil with a class, by name."`
}

type CoopMemberForm struct {
	StaffID          *value.ID   `json:"staffId,omitempty" format:"uuid" maxLength:"36" nullable:"false" doc:"Either this or studentId."`
	StudentID        *value.ID   `json:"studentId,omitempty" format:"uuid" maxLength:"36" nullable:"false"`
	GuardianAgreedOn *value.Date `json:"guardianAgreedOn,omitempty" format:"date" maxLength:"10" nullable:"false" doc:"Needed for a pupil."`
}

type CoopJoined struct {
	ID     value.ID `json:"id" format:"uuid" maxLength:"36"`
	Number int32    `json:"number" minimum:"1" maximum:"2147483647"`
}

type CoopLeavingForm struct {
	Via string `json:"via" enum:"cash,bank" doc:"What the savings are paid back from."`
}

type CoopLine struct {
	VariantID value.ID     `json:"variantId" format:"uuid" maxLength:"36"`
	Name      string       `json:"name" maxLength:"120" pattern:"^[^\\x00-\\x1f]*$"`
	Price     value.Rupiah `json:"price" format:"int64" minimum:"0" maximum:"100000000" doc:"Of one piece. 0 for goods that came in or were counted."`
	Quantity  int32        `json:"quantity" minimum:"-100000" maximum:"100000" doc:"Below 0 when pieces were missing in a count."`
	Cost      value.Rupiah `json:"cost" format:"int64" minimum:"-1000000000000" maximum:"1000000000000" doc:"What all of them were bought for."`
	Left      int32        `json:"left" minimum:"0" maximum:"100000" doc:"How many of a sale can still come back."`
}

type CoopMovement struct {
	ID          value.ID     `json:"id" format:"uuid" maxLength:"36"`
	Kind        string       `json:"kind" enum:"entry,regular,voluntary,withdrawal,leaving,goods,count,sale,return,expense,income,fund_use,profit,handover,from_bank,to_bank"`
	Amount      value.Rupiah `json:"amount" format:"int64" minimum:"0" maximum:"1000000000000"`
	Via         *string      `json:"via,omitempty" enum:"cash,bank" nullable:"false" doc:"Present when cash or the bank account was used."`
	Note        string       `json:"note" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$"`
	Lines       []CoopLine   `json:"lines" maxItems:"100" nullable:"false"`
	FromStaff   string       `json:"fromStaff" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$" doc:"Who handed cash over."`
	StaffName   string       `json:"staffName" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$" doc:"Who recorded it."`
	RecordedAt  time.Time    `json:"recordedAt" format:"date-time" maxLength:"64"`
	Correction  *string      `json:"correction,omitempty" enum:"asked,approved,refused" nullable:"false" doc:"The last request to correct it."`
	Correctable bool         `json:"correctable" doc:"Somebody can ask for a correction now."`
}

type CoopYearShare struct {
	Year          int32        `json:"year" minimum:"2020" maximum:"2200"`
	FromSavings   value.Rupiah `json:"fromSavings" format:"int64" minimum:"0" maximum:"1000000000000"`
	FromPurchases value.Rupiah `json:"fromPurchases" format:"int64" minimum:"0" maximum:"1000000000000"`
	At            time.Time    `json:"at" format:"date-time" maxLength:"64"`
}

type CoopMemberAccount struct {
	CoopMember
	Movements []CoopMovement  `json:"movements" maxItems:"1000" nullable:"false" doc:"Of the last year, newest first."`
	Shares    []CoopYearShare `json:"shares" maxItems:"200" nullable:"false" doc:"What the member got of the profit, newest first."`
}

type CoopMine struct {
	UsualEntry   value.Rupiah       `json:"usualEntry" format:"int64" minimum:"0" maximum:"1000000000" doc:"The usual saving somebody joins with."`
	UsualRegular value.Rupiah       `json:"usualRegular" format:"int64" minimum:"0" maximum:"1000000000" doc:"The usual saving of a month."`
	Task         *string            `json:"task,omitempty" enum:"officer,supervisor,reader" nullable:"false" doc:"Absent for somebody without a task. The principal reads."`
	Account      *CoopMemberAccount `json:"account,omitempty" nullable:"false" doc:"Absent for somebody who is no member."`
}

type CoopSavingEntry struct {
	MemberID value.ID     `json:"memberId" format:"uuid" maxLength:"36"`
	Amount   value.Rupiah `json:"amount" format:"int64" minimum:"1" maximum:"1000000000"`
}

type CoopSavingsForm struct {
	Kind    string            `json:"kind" enum:"entry,regular,voluntary,withdrawal" doc:"withdrawal lowers the voluntary saving."`
	Via     string            `json:"via" enum:"cash,bank"`
	Note    string            `json:"note" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$" doc:"The member reads it."`
	Entries []CoopSavingEntry `json:"entries" minItems:"1" maxItems:"500" nullable:"false"`
}

type CoopRecorded struct {
	Count int32 `json:"count" minimum:"0" maximum:"500" doc:"How many entries the request held."`
}

type CoopMoneyForm struct {
	Kind        string       `json:"kind" enum:"expense,income,fund_use,handover,from_bank,to_bank"`
	Via         *string      `json:"via,omitempty" enum:"cash,bank" nullable:"false" doc:"Needed unless money moves between pots."`
	Amount      value.Rupiah `json:"amount" format:"int64" minimum:"1" maximum:"1000000000000"`
	Note        string       `json:"note" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$" doc:"What for. Needed unless money moves between pots."`
	FromStaffID *value.ID    `json:"fromStaffId,omitempty" format:"uuid" maxLength:"36" nullable:"false" doc:"Whose cash the caller takes over. Only with handover."`
	FundID      *value.ID    `json:"fundId,omitempty" format:"uuid" maxLength:"36" nullable:"false" doc:"Only with fund_use."`
}

type CoopPot struct {
	StaffID   value.ID     `json:"staffId" format:"uuid" maxLength:"36"`
	StaffName string       `json:"staffName" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$"`
	Mine      bool         `json:"mine"`
	Amount    value.Rupiah `json:"amount" format:"int64" minimum:"0" maximum:"1000000000000"`
}

type CoopFund struct {
	ID     value.ID     `json:"id" format:"uuid" maxLength:"36"`
	Name   string       `json:"name" maxLength:"60" pattern:"^[^\\x00-\\x1f]*$"`
	Amount value.Rupiah `json:"amount" format:"int64" minimum:"0" maximum:"1000000000000"`
}

type CoopCash struct {
	Pots      []CoopPot      `json:"pots" maxItems:"1000" nullable:"false" doc:"Cash by who has it."`
	Bank      value.Rupiah   `json:"bank" format:"int64" minimum:"0" maximum:"1000000000000"`
	Stock     value.Rupiah   `json:"stock" format:"int64" minimum:"0" maximum:"1000000000000" doc:"What the goods on the shelf were bought for."`
	Result    value.Rupiah   `json:"result" format:"int64" minimum:"-1000000000000" maximum:"1000000000000" doc:"Earned and not divided yet."`
	Funds     []CoopFund     `json:"funds" maxItems:"200" nullable:"false"`
	Movements []CoopMovement `json:"movements" maxItems:"1000" nullable:"false" doc:"Money and goods of the cooperative itself in the last 90 days."`
}

type CoopCorrectionForm struct {
	Reason string `json:"reason" minLength:"10" maxLength:"300" pattern:"^[^\\x00-\\x1f]*$"`
}

type CoopCorrectionDecision struct {
	Approve bool `json:"approve" doc:"True reverses the record."`
}

type CoopCorrection struct {
	ID          value.ID     `json:"id" format:"uuid" maxLength:"36"`
	Movement    CoopMovement `json:"movement"`
	MemberName  string       `json:"memberName" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$" doc:"Empty for money of the cooperative itself."`
	Reason      string       `json:"reason" maxLength:"300" pattern:"^[^\\x00-\\x1f]*$"`
	RequestedBy string       `json:"requestedBy" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$"`
	RequestedAt time.Time    `json:"requestedAt" format:"date-time" maxLength:"64"`
	Decidable   bool         `json:"decidable" doc:"The caller can decide it now."`
	Mine        bool         `json:"mine" doc:"Somebody else has to decide."`
	State       string       `json:"state" enum:"asked,approved,refused"`
	DecidedBy   string       `json:"decidedBy" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$" doc:"Empty while it waits."`
}

type CoopCorrections struct {
	Items []CoopCorrection `json:"items" maxItems:"500" nullable:"false" doc:"Those that wait first, then those of the last 90 days."`
}

type CoopVariantForm struct {
	ID    *value.ID    `json:"id,omitempty" format:"uuid" maxLength:"36" nullable:"false" doc:"Absent for a new size."`
	Label string       `json:"label" maxLength:"30" pattern:"^[^\\x00-\\x1f]*$" doc:"Empty for a product with one size."`
	Price value.Rupiah `json:"price" format:"int64" minimum:"1" maximum:"100000000"`
}

type CoopProductForm struct {
	Name     string            `json:"name" minLength:"1" maxLength:"80" pattern:"^[^\\x00-\\x1f]*$"`
	Kind     string            `json:"kind" enum:"general,uniform,textbook"`
	About    string            `json:"about" maxLength:"500" pattern:"^[^\\x00-\\x09\\x0b-\\x1f]*$" doc:"The size guide. Guardians read it."`
	Variants []CoopVariantForm `json:"variants" minItems:"1" maxItems:"30" nullable:"false" doc:"In the order they are shown."`
}

type CoopProductChange struct {
	CoopProductForm
	Archived bool `json:"archived" doc:"Only with an empty shelf. Cannot be undone."`
}

type CoopProductSaved struct {
	ID value.ID `json:"id" format:"uuid" maxLength:"36"`
}

type CoopVariant struct {
	ID       value.ID     `json:"id" format:"uuid" maxLength:"36"`
	Label    string       `json:"label" maxLength:"30" pattern:"^[^\\x00-\\x1f]*$"`
	Price    value.Rupiah `json:"price" format:"int64" minimum:"1" maximum:"100000000"`
	Quantity int32        `json:"quantity" minimum:"0" maximum:"2147483647" doc:"On the shelf."`
	Worth    value.Rupiah `json:"worth" format:"int64" minimum:"0" maximum:"1000000000000" doc:"What they were bought for."`
}

type CoopProduct struct {
	ID       value.ID      `json:"id" format:"uuid" maxLength:"36"`
	Name     string        `json:"name" maxLength:"80" pattern:"^[^\\x00-\\x1f]*$"`
	Kind     string        `json:"kind" enum:"general,uniform,textbook"`
	About    string        `json:"about" maxLength:"500" pattern:"^[^\\x00-\\x09\\x0b-\\x1f]*$"`
	Variants []CoopVariant `json:"variants" maxItems:"30" nullable:"false"`
	Version  int32         `json:"version" minimum:"1" maximum:"2147483647"`
}

type CoopProducts struct {
	Items           []CoopProduct `json:"items" maxItems:"2000" nullable:"false" doc:"By name."`
	SchoolGoodsOpen bool          `json:"schoolGoodsOpen" doc:"Uniforms and textbooks can be sold."`
}

type CoopPick struct {
	VariantID value.ID `json:"variantId" format:"uuid" maxLength:"36"`
	Quantity  int32    `json:"quantity" minimum:"1" maximum:"1000"`
}

type CoopDelivered struct {
	VariantID value.ID     `json:"variantId" format:"uuid" maxLength:"36"`
	Quantity  int32        `json:"quantity" minimum:"1" maximum:"100000"`
	Cost      value.Rupiah `json:"cost" format:"int64" minimum:"0" maximum:"1000000000" doc:"Of all of them together."`
}

type CoopGoodsForm struct {
	Via   string          `json:"via" enum:"cash,bank"`
	Note  string          `json:"note" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$" doc:"From whom, for example."`
	Items []CoopDelivered `json:"items" minItems:"1" maxItems:"100" nullable:"false"`
}

type CoopCounted struct {
	VariantID value.ID `json:"variantId" format:"uuid" maxLength:"36"`
	Quantity  int32    `json:"quantity" minimum:"0" maximum:"100000" doc:"How many lie there."`
}

type CoopCountForm struct {
	Reason string        `json:"reason" minLength:"3" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$"`
	Items  []CoopCounted `json:"items" minItems:"1" maxItems:"100" nullable:"false"`
}

type CoopSaleForm struct {
	MemberID  *value.ID    `json:"memberId,omitempty" format:"uuid" maxLength:"36" nullable:"false" doc:"A member who buys. A pupil who is a member needs studentId only."`
	StudentID *value.ID    `json:"studentId,omitempty" format:"uuid" maxLength:"36" nullable:"false" doc:"A pupil who buys. The guardian reads it."`
	OrderID   *value.ID    `json:"orderId,omitempty" format:"uuid" maxLength:"36" nullable:"false" doc:"The order this ends, at the prices of the order."`
	Via       string       `json:"via" enum:"cash,bank"`
	Items     []CoopPick   `json:"items" minItems:"1" maxItems:"50" nullable:"false"`
	Total     value.Rupiah `json:"total" format:"int64" minimum:"1" maximum:"1000000000000" doc:"What the screen showed. Refused when the prices changed since."`
}

type CoopReturnForm struct {
	Via           string       `json:"via" enum:"cash,bank"`
	Items         []CoopPick   `json:"items" minItems:"1" maxItems:"50" nullable:"false" doc:"What comes back."`
	Exchange      []CoopPick   `json:"exchange" maxItems:"50" nullable:"false" doc:"What goes out for it. Empty for a return."`
	ExchangeTotal value.Rupiah `json:"exchangeTotal" format:"int64" minimum:"0" maximum:"1000000000000" doc:"What the exchange costs on the screen."`
}

type CoopSale struct {
	CoopMovement
	BuyerName string `json:"buyerName" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$" doc:"Empty for a buyer nobody wrote down."`
}

type CoopSales struct {
	Items []CoopSale `json:"items" maxItems:"1000" nullable:"false" doc:"Sales and returns of the last 90 days, newest first."`
	Today value.Date `json:"today" format:"date" maxLength:"10"`
}

type CoopOrderLine struct {
	VariantID value.ID     `json:"variantId" format:"uuid" maxLength:"36"`
	Name      string       `json:"name" maxLength:"120" pattern:"^[^\\x00-\\x1f]*$"`
	Price     value.Rupiah `json:"price" format:"int64" minimum:"1" maximum:"100000000"`
	Quantity  int32        `json:"quantity" minimum:"1" maximum:"20"`
}

type CoopOrder struct {
	ID          value.ID        `json:"id" format:"uuid" maxLength:"36"`
	StudentID   value.ID        `json:"studentId" format:"uuid" maxLength:"36"`
	StudentName string          `json:"studentName" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$"`
	ClassName   string          `json:"className" maxLength:"50" pattern:"^[^\\x00-\\x1f]*$"`
	State       string          `json:"state" enum:"placed,ready,collected,cancelled"`
	Reason      string          `json:"reason" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$" doc:"Why the shop cancelled it."`
	OrderedAt   time.Time       `json:"orderedAt" format:"date-time" maxLength:"64"`
	Lines       []CoopOrderLine `json:"lines" maxItems:"20" nullable:"false"`
}

type CoopNeed struct {
	VariantID value.ID `json:"variantId" format:"uuid" maxLength:"36"`
	Name      string   `json:"name" maxLength:"120" pattern:"^[^\\x00-\\x1f]*$"`
	Ordered   int32    `json:"ordered" minimum:"1" maximum:"2147483647"`
	OnShelf   int32    `json:"onShelf" minimum:"0" maximum:"2147483647"`
}

type CoopOrders struct {
	Items []CoopOrder `json:"items" maxItems:"1000" nullable:"false" doc:"The open ones first, then those of the last 90 days."`
	Needs []CoopNeed  `json:"needs" maxItems:"20000" nullable:"false" doc:"What the open orders ask of each size."`
}

type CoopOrderChange struct {
	State  string `json:"state" enum:"ready,cancelled"`
	Reason string `json:"reason" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$" doc:"Needed to cancel. The guardian reads it."`
}

type CoopProfitPart struct {
	Kind     string       `json:"kind" enum:"savings,purchases,fund" doc:"To members by their savings, to members by their purchases, or to a fund."`
	Name     string       `json:"name" maxLength:"60" pattern:"^[^\\x00-\\x1f]*$"`
	Permille int32        `json:"permille" minimum:"1" maximum:"1000" doc:"In tenths of a percent."`
	Amount   value.Rupiah `json:"amount" format:"int64" minimum:"0" maximum:"1000000000000"`
}

type CoopProfitPartForm struct {
	Kind     string `json:"kind" enum:"savings,purchases,fund"`
	Name     string `json:"name" minLength:"1" maxLength:"60" pattern:"^[^\\x00-\\x1f]*$"`
	Permille int32  `json:"permille" minimum:"1" maximum:"1000" doc:"In tenths of a percent."`
}

type CoopProfitForm struct {
	Parts []CoopProfitPartForm `json:"parts" minItems:"1" maxItems:"12" nullable:"false" doc:"What the members' meeting decided. Together 1000."`
}

type CoopProfitApproval struct {
	Version   int32        `json:"version" minimum:"1" maximum:"2147483647"`
	MeetingOn value.Date   `json:"meetingOn" format:"date" maxLength:"10"`
	Amount    value.Rupiah `json:"amount" format:"int64" minimum:"1" maximum:"1000000000000" doc:"The profit on the screen of who approves."`
}

type CoopProfitShare struct {
	MemberID      value.ID     `json:"memberId" format:"uuid" maxLength:"36"`
	Number        int32        `json:"number" minimum:"1" maximum:"2147483647"`
	Name          string       `json:"name" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$"`
	ClassName     string       `json:"className" maxLength:"50" pattern:"^[^\\x00-\\x1f]*$"`
	FromSavings   value.Rupiah `json:"fromSavings" format:"int64" minimum:"0" maximum:"1000000000000"`
	FromPurchases value.Rupiah `json:"fromPurchases" format:"int64" minimum:"0" maximum:"1000000000000"`
}

type CoopProfit struct {
	Version    int32             `json:"version" minimum:"1" maximum:"2147483647"`
	Amount     value.Rupiah      `json:"amount" format:"int64" minimum:"0" maximum:"1000000000000"`
	Parts      []CoopProfitPart  `json:"parts" maxItems:"12" nullable:"false"`
	Shares     []CoopProfitShare `json:"shares" maxItems:"20000" nullable:"false" doc:"By member number."`
	PreparedBy string            `json:"preparedBy" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$"`
	MeetingOn  *value.Date       `json:"meetingOn,omitempty" format:"date" maxLength:"10" nullable:"false" doc:"Absent until it is approved."`
	ApprovedBy string            `json:"approvedBy" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$" doc:"Empty until it is approved."`
	Approvable bool              `json:"approvable" doc:"The caller can approve it now."`
}

type CoopYear struct {
	Opening     value.Rupiah `json:"opening" format:"int64" minimum:"-1000000000000" maximum:"1000000000000" doc:"Not divided from before this year."`
	Sales       value.Rupiah `json:"sales" format:"int64" minimum:"0" maximum:"1000000000000"`
	Returned    value.Rupiah `json:"returned" format:"int64" minimum:"0" maximum:"1000000000000"`
	Cost        value.Rupiah `json:"cost" format:"int64" minimum:"-1000000000000" maximum:"1000000000000" doc:"What the sold goods were bought for."`
	Differences value.Rupiah `json:"differences" format:"int64" minimum:"-1000000000000" maximum:"1000000000000" doc:"What counting the shelf found, below 0 for a loss."`
	Income      value.Rupiah `json:"income" format:"int64" minimum:"0" maximum:"1000000000000"`
	Expenses    value.Rupiah `json:"expenses" format:"int64" minimum:"0" maximum:"1000000000000"`
	Corrected   value.Rupiah `json:"corrected" format:"int64" minimum:"-1000000000000" maximum:"1000000000000" doc:"Expenses and income that were reversed."`
	Divided     value.Rupiah `json:"divided" format:"int64" minimum:"0" maximum:"1000000000000" doc:"The profit of the year before, given out in this one."`
	Result      value.Rupiah `json:"result" format:"int64" minimum:"-1000000000000" maximum:"1000000000000" doc:"Not divided at the end of the year, or now."`
	Cash        value.Rupiah `json:"cash" format:"int64" minimum:"0" maximum:"1000000000000"`
	Bank        value.Rupiah `json:"bank" format:"int64" minimum:"0" maximum:"1000000000000"`
	Stock       value.Rupiah `json:"stock" format:"int64" minimum:"0" maximum:"1000000000000"`
	Savings     CoopSaved    `json:"savings" doc:"Of all members together."`
	Funds       []CoopFund   `json:"funds" maxItems:"200" nullable:"false"`
	Divisible   bool         `json:"divisible" doc:"The profit can be divided now."`
	Profit      *CoopProfit  `json:"profit,omitempty" nullable:"false" doc:"Absent until somebody prepares the division."`
}

type ChildCoopMember struct {
	Number   int32      `json:"number" minimum:"1" maximum:"2147483647"`
	JoinedOn value.Date `json:"joinedOn" format:"date" maxLength:"10"`
	Savings  CoopSaved  `json:"savings"`
}

type ChildCoopLine struct {
	Name     string       `json:"name" maxLength:"120" pattern:"^[^\\x00-\\x1f]*$"`
	Price    value.Rupiah `json:"price" format:"int64" minimum:"0" maximum:"100000000"`
	Quantity int32        `json:"quantity" minimum:"1" maximum:"100000"`
}

type ChildCoopMovement struct {
	ID         value.ID        `json:"id" format:"uuid" maxLength:"36"`
	Kind       string          `json:"kind" enum:"entry,regular,voluntary,withdrawal,leaving,sale,return,profit"`
	Amount     value.Rupiah    `json:"amount" format:"int64" minimum:"0" maximum:"1000000000000"`
	Note       string          `json:"note" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$" doc:"The year for a share of the profit."`
	RecordedAt time.Time       `json:"recordedAt" format:"date-time" maxLength:"64"`
	Corrected  bool            `json:"corrected" doc:"The cooperative reversed it."`
	Lines      []ChildCoopLine `json:"lines" maxItems:"100" nullable:"false"`
}

type ChildCoopVariant struct {
	ID      value.ID     `json:"id" format:"uuid" maxLength:"36"`
	Label   string       `json:"label" maxLength:"30" pattern:"^[^\\x00-\\x1f]*$"`
	Price   value.Rupiah `json:"price" format:"int64" minimum:"1" maximum:"100000000"`
	InStock bool         `json:"inStock"`
}

type ChildCoopProduct struct {
	ID       value.ID           `json:"id" format:"uuid" maxLength:"36"`
	Name     string             `json:"name" maxLength:"80" pattern:"^[^\\x00-\\x1f]*$"`
	Kind     string             `json:"kind" enum:"general,uniform,textbook"`
	About    string             `json:"about" maxLength:"500" pattern:"^[^\\x00-\\x09\\x0b-\\x1f]*$"`
	Variants []ChildCoopVariant `json:"variants" maxItems:"30" nullable:"false"`
}

type ChildCoopOrder struct {
	ID        value.ID        `json:"id" format:"uuid" maxLength:"36"`
	State     string          `json:"state" enum:"placed,ready,collected,cancelled"`
	Reason    string          `json:"reason" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$"`
	OrderedAt time.Time       `json:"orderedAt" format:"date-time" maxLength:"64"`
	Lines     []ChildCoopLine `json:"lines" maxItems:"20" nullable:"false"`
}

type ChildCoop struct {
	Member    *ChildCoopMember    `json:"member,omitempty" nullable:"false" doc:"Absent for a child who is no member."`
	Movements []ChildCoopMovement `json:"movements" maxItems:"500" nullable:"false" doc:"Of the last 90 days, newest first."`
	Products  []ChildCoopProduct  `json:"products" maxItems:"2000" nullable:"false" doc:"What can be ordered."`
	Orders    []ChildCoopOrder    `json:"orders" maxItems:"50" nullable:"false" doc:"Newest first."`
}

type ChildOrderForm struct {
	Items []ChildOrderItem `json:"items" minItems:"1" maxItems:"20" nullable:"false"`
}

type ChildOrderItem struct {
	VariantID value.ID `json:"variantId" format:"uuid" maxLength:"36"`
	Quantity  int32    `json:"quantity" minimum:"1" maximum:"20"`
}

type ChildOrderPlaced struct {
	ID value.ID `json:"id" format:"uuid" maxLength:"36"`
}
