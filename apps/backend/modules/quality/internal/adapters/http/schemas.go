package http

import (
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/quality/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/quality/internal/domain"
)

type EvaluationYear struct {
	Year       int32       `json:"year" minimum:"2000" maximum:"9998"`
	FinishedOn *value.Date `json:"finishedOn,omitempty" format:"date" maxLength:"10" doc:"Absent while the evaluation is open."`
	Judged     int32       `json:"judged" minimum:"0" maximum:"50" doc:"Items with a level."`
	Open       int32       `json:"open" minimum:"0" maximum:"1000000" doc:"Improvements that are not done."`
	Done       int32       `json:"done" minimum:"0" maximum:"1000000"`
}

type EvaluationYearList struct {
	Items []EvaluationYear `json:"items" maxItems:"200" nullable:"false"`
	Total int32            `json:"total" minimum:"1" maximum:"50" doc:"How many items an evaluation of this school has."`
	Today value.Date       `json:"today" format:"date" maxLength:"10"`
}

type EvaluationItemForm struct {
	Level    int32  `json:"level" minimum:"0" maximum:"4" doc:"1 kurang, 2 cukup baik, 3 baik, 4 sangat baik. 0 while nobody chose."`
	Evidence string `json:"evidence" maxLength:"2000" pattern:"^[^\\x00-\\x08\\x0b\\x0c\\x0e-\\x1f]*$" doc:"What shows it."`
}

type EvaluationItem struct {
	Number int32 `json:"number" minimum:"1" maximum:"50"`
	EvaluationItemForm
	Version int32 `json:"version" minimum:"1" maximum:"2147483647"`
}

type EvaluationTopic struct {
	EvaluationItem
	Component string `json:"component" maxLength:"100" pattern:"^[^\\x00-\\x1f]*$"`
	Text      string `json:"text" maxLength:"1000" pattern:"^[^\\x00-\\x1f]*$" doc:"The item as the decree says it."`
}

type ImprovementForm struct {
	Item      int32       `json:"item" minimum:"1" maximum:"50"`
	Plan      string      `json:"plan" minLength:"1" maxLength:"500" pattern:"^[^\\x00-\\x08\\x0b\\x0c\\x0e-\\x1f]*$"`
	Lead      string      `json:"lead" minLength:"1" maxLength:"100" pattern:"^[^\\x00-\\x1f]*$" doc:"Who sees to it."`
	DueOn     value.Date  `json:"dueOn" format:"date" maxLength:"10"`
	DoneOn    *value.Date `json:"doneOn,omitempty" format:"date" maxLength:"10"`
	DoneNote  string      `json:"doneNote,omitempty" maxLength:"500" pattern:"^[^\\x00-\\x08\\x0b\\x0c\\x0e-\\x1f]*$" doc:"Kept only once it is done."`
	Cancelled bool        `json:"cancelled,omitempty"`
}

type Improvement struct {
	ID   value.ID `json:"id" format:"uuid" maxLength:"36"`
	Year int32    `json:"year" minimum:"2000" maximum:"9998"`
	ImprovementForm
	Version int32 `json:"version" minimum:"1" maximum:"2147483647"`
}

type Evaluation struct {
	Year         int32             `json:"year" minimum:"2000" maximum:"9998"`
	FinishedOn   *value.Date       `json:"finishedOn,omitempty" format:"date" maxLength:"10" doc:"Absent while the evaluation is open."`
	Source       string            `json:"source" maxLength:"100" pattern:"^[^\\x00-\\x1f]*$" doc:"The decree that lists the items."`
	Items        []EvaluationTopic `json:"items" maxItems:"50" nullable:"false"`
	Improvements []Improvement     `json:"improvements" maxItems:"1000000" nullable:"false"`
	Version      int32             `json:"version" minimum:"1" maximum:"2147483647"`
}

type GrantAmounts struct {
	StateSchool bool         `json:"stateSchool" doc:"The government runs the school. It lowers the limit for honor."`
	Granted     value.Rupiah `json:"granted" format:"int64" minimum:"1" maximum:"1000000000000" doc:"The grant of the whole year."`
	Carried     value.Rupiah `json:"carried" format:"int64" minimum:"0" maximum:"1000000000000" doc:"What was left of the year before."`
}

type GrantForm struct {
	Year      int32  `json:"year" minimum:"2000" maximum:"9998"`
	Programme string `json:"programme" enum:"regular,performance,affirmation,regional,other"`
	GrantAmounts
}

type GrantTotals struct {
	Planned  value.Rupiah `json:"planned" format:"int64" minimum:"0" maximum:"9007199254740991"`
	Received value.Rupiah `json:"received" format:"int64" minimum:"0" maximum:"9007199254740991" doc:"Without what was left of the year before."`
	Spent    value.Rupiah `json:"spent" format:"int64" minimum:"0" maximum:"9007199254740991"`
	Left     value.Rupiah `json:"left" format:"int64" minimum:"0" maximum:"9007199254740991" doc:"Money the grant still holds."`
}

type GrantReport struct {
	Stage   string       `json:"stage" enum:"half,year" doc:"The report about the first payment, or about the whole year."`
	DueOn   value.Date   `json:"dueOn" format:"date" maxLength:"10"`
	SentOn  *value.Date  `json:"sentOn,omitempty" format:"date" maxLength:"10" doc:"Absent until the school says that it sent the report."`
	Cut     int64        `json:"cut" minimum:"0" maximum:"100" doc:"Percent the next payment loses, for the day of sending or for today."`
	Lost    bool         `json:"lost" doc:"It is too late for the next payment."`
	ToSpend value.Rupiah `json:"toSpend" format:"int64" minimum:"0" maximum:"9007199254740991" doc:"What has to be spent before the second payment comes."`
}

type GrantHead struct {
	ID value.ID `json:"id" format:"uuid" maxLength:"36"`
	GrantForm
	Title    string        `json:"title" maxLength:"100" pattern:"^[^\\x00-\\x1f]*$" doc:"What schools of this kind call the grant."`
	Approved bool          `json:"approved"`
	Totals   GrantTotals   `json:"totals"`
	Reports  []GrantReport `json:"reports" maxItems:"2" nullable:"false" doc:"Empty when the dates of the grant are not known here."`
	Version  int32         `json:"version" minimum:"1" maximum:"2147483647"`
}

type GrantProgramme struct {
	Programme string `json:"programme" enum:"regular,performance,affirmation,regional,other"`
	Title     string `json:"title" maxLength:"100" pattern:"^[^\\x00-\\x1f]*$"`
}

type GrantList struct {
	Items      []GrantHead      `json:"items" maxItems:"1000" nullable:"false"`
	Programmes []GrantProgramme `json:"programmes" maxItems:"5" nullable:"false"`
	Today      value.Date       `json:"today" format:"date" maxLength:"10"`
}

type GrantItemForm struct {
	ID            *value.ID    `json:"id,omitempty" format:"uuid" maxLength:"36" doc:"Absent for a new item."`
	Component     string       `json:"component" minLength:"1" maxLength:"30" pattern:"^[a-z_]+$"`
	Name          string       `json:"name" minLength:"1" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$"`
	Books         bool         `json:"books" doc:"Buys books. Only for the component library."`
	Quantity      int64        `json:"quantity" minimum:"1" maximum:"100000" doc:"For each month."`
	Unit          string       `json:"unit" minLength:"1" maxLength:"30" pattern:"^[^\\x00-\\x1f]*$"`
	Price         value.Rupiah `json:"price" format:"int64" minimum:"1" maximum:"10000000000"`
	FirstMonth    int32        `json:"firstMonth" minimum:"1" maximum:"12"`
	LastMonth     int32        `json:"lastMonth" minimum:"1" maximum:"12"`
	ImprovementID *value.ID    `json:"improvementId,omitempty" format:"uuid" maxLength:"36" doc:"The improvement that asked for it."`
}

type GrantItemsForm struct {
	Items []GrantItemForm `json:"items" maxItems:"300" nullable:"false"`
}

type GrantItem struct {
	GrantItemForm
	Total value.Rupiah `json:"total" format:"int64" minimum:"0" maximum:"9007199254740991"`
	Spent value.Rupiah `json:"spent" format:"int64" minimum:"0" maximum:"9007199254740991"`
	Used  bool         `json:"used" doc:"Has a record, also a cancelled one, so it cannot leave the plan."`
}

type GrantComponent struct {
	Code    string `json:"code" maxLength:"30" pattern:"^[a-z_]+$"`
	Name    string `json:"name" maxLength:"100" pattern:"^[^\\x00-\\x1f]*$"`
	Example string `json:"example" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$"`
}

type GrantLimit struct {
	Use     string       `json:"use" enum:"books,upkeep,honor"`
	AtLeast bool         `json:"atLeast" doc:"The bound is the least, otherwise the most."`
	Percent int64        `json:"percent" minimum:"0" maximum:"100"`
	Bound   value.Rupiah `json:"bound" format:"int64" minimum:"0" maximum:"9007199254740991"`
	Planned value.Rupiah `json:"planned" format:"int64" minimum:"0" maximum:"9007199254740991"`
	Spent   value.Rupiah `json:"spent" format:"int64" minimum:"0" maximum:"9007199254740991"`
	Broken  bool         `json:"broken" doc:"The plan is outside the limit."`
}

type GrantRecordForm struct {
	Day    value.Date   `json:"day" format:"date" maxLength:"10"`
	Amount value.Rupiah `json:"amount" format:"int64" minimum:"1" maximum:"1000000000000"`
	ItemID *value.ID    `json:"itemId,omitempty" format:"uuid" maxLength:"36" doc:"What was bought. Absent when money came in."`
	Stage  int32        `json:"stage,omitempty" minimum:"0" maximum:"2" doc:"Which payment came in, or 0 when the grant comes at once."`
	Party  string       `json:"party,omitempty" maxLength:"150" pattern:"^[^\\x00-\\x1f]*$" doc:"The shop or person that was paid."`
	Proof  string       `json:"proof,omitempty" maxLength:"100" pattern:"^[^\\x00-\\x1f]*$" doc:"Number of the receipt. Required for spending."`
	Cash   bool         `json:"cash,omitempty" doc:"Paid from the cash box and not from the bank."`
}

type GrantRecord struct {
	ID         value.ID     `json:"id" format:"uuid" maxLength:"36"`
	Day        value.Date   `json:"day" format:"date" maxLength:"10"`
	Amount     value.Rupiah `json:"amount" format:"int64" minimum:"-1000000000000" maximum:"1000000000000" doc:"Negative when it cancels another record."`
	ItemID     *value.ID    `json:"itemId,omitempty" format:"uuid" maxLength:"36" doc:"Absent when money came in."`
	Stage      int32        `json:"stage" minimum:"0" maximum:"2"`
	Party      string       `json:"party" maxLength:"150" pattern:"^[^\\x00-\\x1f]*$"`
	Proof      string       `json:"proof" maxLength:"100" pattern:"^[^\\x00-\\x1f]*$"`
	Cash       bool         `json:"cash"`
	Reverses   *value.ID    `json:"reverses,omitempty" format:"uuid" maxLength:"36" doc:"The record this one cancels."`
	ReversedBy *value.ID    `json:"reversedBy,omitempty" format:"uuid" maxLength:"36" doc:"The record that cancels this one."`
	Reason     string       `json:"reason" maxLength:"500" pattern:"^[^\\x00-\\x08\\x0b\\x0c\\x0e-\\x1f]*$" doc:"Why it was cancelled. Empty on other records."`
	Balance    value.Rupiah `json:"balance" format:"int64" minimum:"-9007199254740991" maximum:"9007199254740991" doc:"After this record, in the order of days."`
}

type Grant struct {
	GrantHead
	MetOn      *value.Date      `json:"metOn,omitempty" format:"date" maxLength:"10" doc:"When the school and its committee agreed on the plan."`
	Reason     string           `json:"reason" maxLength:"500" pattern:"^[^\\x00-\\x08\\x0b\\x0c\\x0e-\\x1f]*$" doc:"Why the plan is outside a limit. Empty otherwise."`
	Source     string           `json:"source" maxLength:"100" pattern:"^[^\\x00-\\x1f]*$" doc:"The regulation of the limits and dates. Empty when they are not known here."`
	Components []GrantComponent `json:"components" maxItems:"30" nullable:"false"`
	Items      []GrantItem      `json:"items" maxItems:"300" nullable:"false"`
	Limits     []GrantLimit     `json:"limits" maxItems:"3" nullable:"false"`
	Records    []GrantRecord    `json:"records" maxItems:"100000" nullable:"false" doc:"The oldest day first."`
	Today      value.Date       `json:"today" format:"date" maxLength:"10"`
}

type GrantApproval struct {
	MetOn  value.Date `json:"metOn" format:"date" maxLength:"10" doc:"When the school and its committee agreed on the plan."`
	Reason string     `json:"reason,omitempty" maxLength:"500" pattern:"^[^\\x00-\\x08\\x0b\\x0c\\x0e-\\x1f]*$" doc:"Required when the plan is outside a limit."`
}

type GrantReportForm struct {
	Stage  string      `json:"stage" enum:"half,year"`
	SentOn *value.Date `json:"sentOn,omitempty" format:"date" maxLength:"10" doc:"Absent to take the note back."`
}

type GrantReason struct {
	Reason string `json:"reason" minLength:"1" maxLength:"500" pattern:"^[^\\x00-\\x08\\x0b\\x0c\\x0e-\\x1f]*$"`
}

func each[A, B any](in []A, show func(A) B) []B {
	out := make([]B, len(in))
	for i, a := range in {
		out[i] = show(a)
	}
	return out
}

func yearList(y application.EvaluationYears) EvaluationYearList {
	return EvaluationYearList{Total: y.Items, Today: y.Today, Items: each(y.Years, func(s application.EvaluationSummary) EvaluationYear {
		return EvaluationYear{Year: s.Year, FinishedOn: s.FinishedOn, Judged: s.Judged, Open: s.Open, Done: s.Done}
	})}
}

func judgementBody(j domain.Judgement) EvaluationItem {
	return EvaluationItem{Number: j.Number, EvaluationItemForm: EvaluationItemForm{Level: j.Level, Evidence: j.Evidence}, Version: j.Version}
}

func evaluationBody(e application.EvaluationView) Evaluation {
	return Evaluation{Year: e.Year, FinishedOn: e.FinishedOn, Source: domain.InstrumentSource, Version: e.Version,
		Items: each(e.Items, func(i domain.Item) EvaluationTopic {
			return EvaluationTopic{EvaluationItem: judgementBody(e.Judged(i.Number)), Component: i.Component, Text: i.Text}
		}),
		Improvements: each(e.Improvements, improvementBody)}
}

func improvementBody(i domain.Improvement) Improvement {
	return Improvement{ID: i.ID, Year: i.Year, Version: i.Version, ImprovementForm: ImprovementForm(i.ImprovementText)}
}

func headBody(k domain.Kind, g domain.Grant, planned value.Rupiah, sums domain.Sums, today value.Date) GrantHead {
	return GrantHead{ID: g.ID, Title: k.Title(g.Programme), Approved: g.Approved, Version: g.Version,
		GrantForm: GrantForm{Year: g.Year, Programme: string(g.Programme), GrantAmounts: GrantAmounts{StateSchool: g.State, Granted: g.Granted, Carried: g.Carried}},
		Totals:    GrantTotals{Planned: planned, Received: sums.Received, Spent: sums.Spent, Left: g.Carried + sums.Received - sums.Spent},
		Reports: each(g.Reports(k, sums, today), func(r domain.Report) GrantReport {
			return GrantReport{Stage: string(r.Stage), DueOn: r.DueOn, SentOn: r.SentOn, Cut: r.Cut, Lost: r.Lost, ToSpend: r.ToSpend}
		})}
}

func grantList(l application.GrantList) GrantList {
	return GrantList{Today: l.Today,
		Items: each(l.Items, func(g application.GrantSummary) GrantHead {
			return headBody(l.Kind, g.Grant, g.Planned, g.Sums, l.Today)
		}),
		Programmes: each(domain.Programmes, func(p domain.Programme) GrantProgramme {
			return GrantProgramme{Programme: string(p), Title: l.Kind.Title(p)}
		})}
}

func grantBody(v application.GrantView) Grant {
	out := Grant{GrantHead: headBody(v.Kind, v.Grant, v.Planned(), v.Book.Sums(), v.Today), MetOn: v.MetOn, Reason: v.Reason, Today: v.Today,
		Components: each(v.Kind.Components(v.Programme), func(c domain.Component) GrantComponent { return GrantComponent(c) }),
		Items: each(v.Items, func(i domain.GrantItem) GrantItem {
			return GrantItem{Total: i.Total(), Spent: v.Book.SpentOn(i.ID), Used: v.Book.Uses(i.ID), GrantItemForm: GrantItemForm{ID: &i.ID, Component: i.Component, Name: i.Name,
				Books: i.Books, Quantity: i.Quantity, Unit: i.Unit, Price: i.Price, FirstMonth: i.First, LastMonth: i.Last, ImprovementID: i.Serves}}
		}),
		Limits: each(v.Checks(v.Kind, v.Book), func(c domain.Check) GrantLimit {
			return GrantLimit{Use: c.Use, AtLeast: c.AtLeast, Percent: c.Percent, Bound: c.Bound, Planned: c.Planned, Spent: c.Spent, Broken: c.Broken}
		})}
	if v.Kind.HasReports(v.Programme) {
		out.Source = domain.GrantSource
	}
	balance := v.Carried
	out.Records = each(v.Book, func(r domain.Record) GrantRecord {
		if r.Item == nil {
			balance += r.Amount
		} else {
			balance -= r.Amount
		}
		return GrantRecord{ID: r.ID, Day: r.Day, Amount: r.Amount, ItemID: r.Item, Stage: r.Stage, Party: r.Party, Proof: r.Proof, Cash: r.Cash,
			Reverses: r.Reverses, ReversedBy: r.ReversedBy, Reason: r.Reason, Balance: balance}
	})
	return out
}

func grantText(f GrantForm) domain.GrantText {
	return domain.GrantText{Year: f.Year, Programme: domain.Programme(f.Programme), State: f.StateSchool, Granted: f.Granted, Carried: f.Carried}
}

func grantItems(f GrantItemsForm) []domain.GrantItem {
	return each(f.Items, func(i GrantItemForm) domain.GrantItem {
		out := domain.GrantItem{Component: i.Component, Name: i.Name, Books: i.Books, Quantity: i.Quantity, Unit: i.Unit, Price: i.Price,
			First: i.FirstMonth, Last: i.LastMonth, Serves: i.ImprovementID}
		if i.ID != nil {
			out.ID = *i.ID
		}
		return out
	})
}

func recordText(f GrantRecordForm) domain.RecordText {
	return domain.RecordText{Day: f.Day, Amount: f.Amount, Item: f.ItemID, Stage: f.Stage, Party: f.Party, Proof: f.Proof, Cash: f.Cash}
}
