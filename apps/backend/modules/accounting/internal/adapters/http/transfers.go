package http

import (
	"cmp"
	"context"
	"slices"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/accounting/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/accounting/internal/domain"
)

// UnitOfFoundation is a school or the office.
type UnitOfFoundation struct {
	ID   value.ID `json:"id" format:"uuid" maxLength:"36"`
	Name string   `json:"name" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$"`
}

type PaidMonth struct {
	ContributionID value.ID   `json:"contributionId" format:"uuid" maxLength:"36"`
	Month          value.Date `json:"month" format:"date" maxLength:"10" doc:"First day of the month."`
}

type UnitTransferForm struct {
	ToUnitID  value.ID     `json:"toUnitId" format:"uuid" maxLength:"36"`
	Day       value.Date   `json:"day" format:"date" maxLength:"10"`
	Amount    value.Rupiah `json:"amount" format:"int64" minimum:"1" maximum:"1000000000000"`
	Memo      string       `json:"memo" minLength:"1" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$"`
	Proof     string       `json:"proof" maxLength:"100" pattern:"^[^\\x00-\\x1f]*$" doc:"Reference of the bank or number of the receipt."`
	AccountID value.ID     `json:"accountId" format:"uuid" maxLength:"36" doc:"Cash or bank account the money left."`
	FundID    value.ID     `json:"fundId" format:"uuid" maxLength:"36"`
	Pays      *PaidMonth   `json:"pays,omitempty" doc:"The contribution it pays."`
}

type UnitTransferReceipt struct {
	Day       value.Date `json:"day" format:"date" maxLength:"10"`
	AccountID value.ID   `json:"accountId" format:"uuid" maxLength:"36" doc:"Cash or bank account the money came to."`
	FundID    value.ID   `json:"fundId" format:"uuid" maxLength:"36"`
}

// UnitTransfer is a transfer as one of its two units sees it.
type UnitTransfer struct {
	ID         value.ID         `json:"id" format:"uuid" maxLength:"36"`
	Out        bool             `json:"out" doc:"This unit sent it."`
	Other      UnitOfFoundation `json:"other"`
	Day        value.Date       `json:"day" format:"date" maxLength:"10"`
	Amount     value.Rupiah     `json:"amount" format:"int64" minimum:"1" maximum:"1000000000000"`
	Memo       string           `json:"memo" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$"`
	Proof      string           `json:"proof" maxLength:"100" pattern:"^[^\\x00-\\x1f]*$"`
	Pays       *PaidMonth       `json:"pays,omitempty"`
	PaysName   string           `json:"paysName" maxLength:"100" pattern:"^[^\\x00-\\x1f]*$" doc:"Name of the contribution. Empty when it pays none."`
	State      string           `json:"state" enum:"sent,received,refused,cancelled"`
	Waiting    bool             `json:"waiting" doc:"This unit has to act."`
	ReceivedOn *value.Date      `json:"receivedOn,omitempty" format:"date" maxLength:"10"`
	Reason     string           `json:"reason" maxLength:"500" pattern:"^[^\\x00-\\x08\\x0b\\x0c\\x0e-\\x1f]*$" doc:"Why it was refused. Empty otherwise."`
	Version    int32            `json:"version" minimum:"1" maximum:"2147483647"`
}

type UnitTransferList struct {
	Items      []UnitTransfer     `json:"items" maxItems:"100" nullable:"false"`
	Units      []UnitOfFoundation `json:"units" maxItems:"500" nullable:"false" doc:"Units that money can go to."`
	NextCursor *string            `json:"nextCursor,omitempty" format:"uuid" maxLength:"36"`
}

type ContributionForm struct {
	SchoolID   value.ID     `json:"schoolId" format:"uuid" maxLength:"36"`
	Name       string       `json:"name" minLength:"1" maxLength:"100" pattern:"^[^\\x00-\\x1f]*$"`
	Amount     value.Rupiah `json:"amount" format:"int64" minimum:"0" maximum:"1000000000000" doc:"Fixed amount for each month. Zero when a share is asked."`
	Share      int32        `json:"share" minimum:"0" maximum:"10000" doc:"Share of fees received in the month, in hundredths of a percent. Zero when the amount is fixed."`
	FirstMonth value.Date   `json:"firstMonth" format:"date" maxLength:"10" doc:"First day of the first month."`
}

type ContributionEnd struct {
	LastMonth value.Date `json:"lastMonth" format:"date" maxLength:"10" doc:"First day of the last month."`
}

type ContributionMonth struct {
	Month    value.Date    `json:"month" format:"date" maxLength:"10"`
	Due      *value.Rupiah `json:"due,omitempty" format:"int64" minimum:"0" maximum:"9007199254740991" doc:"Absent for the office when a share is asked: only the school reads its fees."`
	Sent     value.Rupiah  `json:"sent" format:"int64" minimum:"0" maximum:"9007199254740991" doc:"What the school sent, received or not yet."`
	Received value.Rupiah  `json:"received" format:"int64" minimum:"0" maximum:"9007199254740991"`
}

// Contribution is a monthly request of the office to one school.
type Contribution struct {
	ID         value.ID            `json:"id" format:"uuid" maxLength:"36"`
	Out        bool                `json:"out" doc:"This unit pays it."`
	Other      UnitOfFoundation    `json:"other"`
	Name       string              `json:"name" maxLength:"100" pattern:"^[^\\x00-\\x1f]*$"`
	Amount     value.Rupiah        `json:"amount" format:"int64" minimum:"0" maximum:"1000000000000"`
	Share      int32               `json:"share" minimum:"0" maximum:"10000"`
	FirstMonth value.Date          `json:"firstMonth" format:"date" maxLength:"10"`
	LastMonth  *value.Date         `json:"lastMonth,omitempty" format:"date" maxLength:"10"`
	Months     []ContributionMonth `json:"months" maxItems:"12" nullable:"false" doc:"Newest first."`
	Version    int32               `json:"version" minimum:"1" maximum:"2147483647"`
}

type ContributionList struct {
	Items   []Contribution     `json:"items" maxItems:"500" nullable:"false"`
	Schools []UnitOfFoundation `json:"schools" maxItems:"500" nullable:"false" doc:"Whom this unit may ask. Empty when it is not the office."`
	Today   value.Date         `json:"today" format:"date" maxLength:"10"`
}

func unitBody(u application.Unit) UnitOfFoundation { return UnitOfFoundation{ID: u.ID, Name: u.Name} }

func unitBodies(units []application.Unit) []UnitOfFoundation {
	out := make([]UnitOfFoundation, len(units))
	for i, u := range units {
		out[i] = unitBody(u)
	}
	slices.SortFunc(out, func(a, b UnitOfFoundation) int { return cmp.Compare(a.Name, b.Name) })
	return out
}

func paidMonth(p *domain.ContributionMonth) *PaidMonth {
	if p == nil {
		return nil
	}
	return &PaidMonth{ContributionID: p.Contribution, Month: p.Month}
}

func transferBody(v application.TransferView) UnitTransfer {
	return UnitTransfer{ID: v.ID, Out: v.Out, Other: unitBody(v.Other), Day: v.Day, Amount: v.Amount, Memo: v.Memo, Proof: v.Proof, Pays: paidMonth(v.Transfer.Pays), PaysName: v.Pays,
		State: string(v.State), Waiting: v.Waiting, ReceivedOn: v.ReceivedOn, Reason: v.Reason, Version: v.Version}
}

func transferList(p application.TransferPage) UnitTransferList {
	out := UnitTransferList{Items: make([]UnitTransfer, len(p.Items)), Units: unitBodies(p.Units)}
	for i, v := range p.Items {
		out.Items[i] = transferBody(v)
	}
	if p.More {
		out.NextCursor = new(p.Items[len(p.Items)-1].ID.String())
	}
	return out
}

func contributionBody(v application.ContributionView) Contribution {
	out := Contribution{ID: v.ID, Out: v.Out, Other: unitBody(v.Other), Name: v.Name, Amount: v.Fixed, Share: v.Share, FirstMonth: v.First, LastMonth: v.Last, Version: v.Version, Months: make([]ContributionMonth, len(v.Months))}
	for i, m := range v.Months {
		out.Months[i] = ContributionMonth(m)
	}
	return out
}

func contributionList(p application.ContributionPage) ContributionList {
	out := ContributionList{Items: make([]Contribution, len(p.Items)), Schools: unitBodies(p.Schools), Today: p.Today}
	for i, v := range p.Items {
		out.Items[i] = contributionBody(v)
	}
	return out
}

func (h Handler) transfers(ctx context.Context, in *listTransfersInput) (*app.PrivateBody[UnitTransferList], error) {
	return private(h, func() (application.TransferPage, error) {
		return h.service.Transfers(ctx, application.TransferFilter{Waiting: in.Waiting, Before: in.Cursor, Limit: in.Limit})
	}, transferList)
}

func (h Handler) sendTransfer(ctx context.Context, in *sendTransferInput) (*app.CreatedBody[UnitTransfer], error) {
	b := in.Body
	text := domain.TransferText{To: b.ToUnitID, Day: b.Day, Amount: b.Amount, Memo: b.Memo, Proof: b.Proof}
	if b.Pays != nil {
		text.Pays = &domain.ContributionMonth{Contribution: b.Pays.ContributionID, Month: b.Pays.Month}
	}
	return created(h, func() (application.TransferView, bool, error) {
		return h.service.SendTransfer(ctx, in.Key, text, domain.Purse{Account: b.AccountID, Fund: b.FundID})
	}, transferBody)
}

func (h Handler) receiveTransfer(ctx context.Context, in *receiveTransferInput) (*app.PrivateBody[UnitTransfer], error) {
	return private(h, func() (application.TransferView, error) {
		return h.service.ReceiveTransfer(ctx, in.ID, in.Version(), domain.Purse{Account: in.Body.AccountID, Fund: in.Body.FundID}, in.Body.Day)
	}, transferBody)
}

func (h Handler) refuseTransfer(ctx context.Context, in *answerTransferInput) (*app.PrivateBody[UnitTransfer], error) {
	return private(h, func() (application.TransferView, error) {
		return h.service.RefuseTransfer(ctx, in.ID, in.Version(), in.Body.Reason)
	}, transferBody)
}

func (h Handler) takeBackTransfer(ctx context.Context, in *answerTransferInput) (*app.PrivateBody[UnitTransfer], error) {
	return private(h, func() (application.TransferView, error) {
		return h.service.TakeBackTransfer(ctx, in.ID, in.Version(), in.Body.Reason)
	}, transferBody)
}

func (h Handler) contributions(ctx context.Context, _ *struct{}) (*app.PrivateBody[ContributionList], error) {
	return private(h, func() (application.ContributionPage, error) { return h.service.Contributions(ctx) }, contributionList)
}

func (h Handler) addContribution(ctx context.Context, in *addContributionInput) (*app.CreatedBody[Contribution], error) {
	b := in.Body
	return created(h, func() (application.ContributionView, bool, error) {
		return h.service.AddContribution(ctx, in.Key, domain.ContributionText{School: b.SchoolID, Name: b.Name, Fixed: b.Amount, Share: b.Share, First: b.FirstMonth})
	}, contributionBody)
}

func (h Handler) endContribution(ctx context.Context, in *endContributionInput) (*app.PrivateBody[Contribution], error) {
	return private(h, func() (application.ContributionView, error) {
		return h.service.EndContribution(ctx, in.ID, in.Version(), in.Body.LastMonth)
	}, contributionBody)
}
