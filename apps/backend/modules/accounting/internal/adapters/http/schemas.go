package http

import (
	"cmp"
	"maps"
	"slices"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/accounting/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/accounting/internal/domain"
)

type BooksForm struct {
	FirstMonth int32      `json:"firstMonth" enum:"1,7" minimum:"1" maximum:"7" doc:"Month in which a year of the books starts."`
	Since      value.Date `json:"since" format:"date" maxLength:"10" doc:"First day of the first month."`
}

// BookCalendar tells which months take entries.
type BookCalendar struct {
	FirstMonth    int32       `json:"firstMonth" minimum:"1" maximum:"7"`
	Since         value.Date  `json:"since" format:"date" maxLength:"10"`
	ClosedThrough *value.Date `json:"closedThrough,omitempty" format:"date" maxLength:"10" doc:"Absent while no month is closed."`
	NextClose     value.Date  `json:"nextClose" format:"date" maxLength:"10" doc:"Last day of the month that closes next."`
	ReopenReason  string      `json:"reopenReason" maxLength:"500" pattern:"^[^\\x00-\\x08\\x0b\\x0c\\x0e-\\x1f]*$" doc:"Why the last month was opened again. Empty otherwise."`
	Version       int32       `json:"version" minimum:"1" maximum:"2147483647"`
}

type BookAccountForm struct {
	Code     string `json:"code" minLength:"3" maxLength:"8" pattern:"^[0-9]+$"`
	Name     string `json:"name" minLength:"1" maxLength:"100" pattern:"^[^\\x00-\\x1f]*$"`
	Line     string `json:"line" enum:"cash,receivable,short_investment,other_current,investment,fixed,payable,deferred,savings,long_payable,benefits,opening,release,donation,service,investment_income,other_income,from_units,salaries,professional,administrative,depreciation,interest,other_expense,to_units" doc:"Line of the statements on which the account stands."`
	Archived bool   `json:"archived"`
}

type BookAccount struct {
	ID value.ID `json:"id" format:"uuid" maxLength:"36"`
	BookAccountForm
	Kind        string `json:"kind" enum:"asset,liability,equity,income,expense"`
	FromFinance bool   `json:"fromFinance" doc:"Finance posts here, so the account cannot be archived."`
	Locked      bool   `json:"locked" doc:"Only finance posts here."`
	Version     int32  `json:"version" minimum:"1" maximum:"2147483647"`
}

type BookFundForm struct {
	Name       string `json:"name" minLength:"1" maxLength:"100" pattern:"^[^\\x00-\\x1f]*$"`
	Restricted bool   `json:"restricted" doc:"Its giver limits what it may pay for."`
}

type BookFundChange struct {
	Name     string `json:"name" minLength:"1" maxLength:"100" pattern:"^[^\\x00-\\x1f]*$"`
	Archived bool   `json:"archived"`
}

type BookFund struct {
	ID         value.ID `json:"id" format:"uuid" maxLength:"36"`
	Name       string   `json:"name" maxLength:"100" pattern:"^[^\\x00-\\x1f]*$"`
	Restricted bool     `json:"restricted"`
	General    bool     `json:"general" doc:"The fund of everything finance records."`
	Archived   bool     `json:"archived"`
	Version    int32    `json:"version" minimum:"1" maximum:"2147483647"`
}

// Books are the calendar, accounts and funds.
type Books struct {
	Calendar *BookCalendar `json:"calendar,omitempty" doc:"Absent before the books open."`
	Accounts []BookAccount `json:"accounts" maxItems:"1000" nullable:"false"`
	Funds    []BookFund    `json:"funds" maxItems:"200" nullable:"false"`
	Today    value.Date    `json:"today" format:"date" maxLength:"10"`
}

type BookEntryLine struct {
	AccountID value.ID     `json:"accountId" format:"uuid" maxLength:"36"`
	FundID    value.ID     `json:"fundId" format:"uuid" maxLength:"36"`
	Amount    value.Rupiah `json:"amount" format:"int64" minimum:"-100000000000000" maximum:"100000000000000" doc:"A debit is positive, a credit negative."`
}

type BookEntryForm struct {
	Day     value.Date      `json:"day" format:"date" maxLength:"10" doc:"Ignored for the opening balance, which stands on the day before the books."`
	Memo    string          `json:"memo" minLength:"1" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$"`
	Proof   string          `json:"proof" maxLength:"100" pattern:"^[^\\x00-\\x1f]*$" doc:"Number of the receipt or invoice."`
	Opening bool            `json:"opening" doc:"Records what the school had. The difference goes to opening net assets."`
	Lines   []BookEntryLine `json:"lines" minItems:"1" maxItems:"100" nullable:"false"`
}

type BookEntry struct {
	ID         value.ID        `json:"id" format:"uuid" maxLength:"36"`
	Number     string          `json:"number" maxLength:"100" pattern:"^[^\\x00-\\x1f]*$"`
	Day        value.Date      `json:"day" format:"date" maxLength:"10"`
	Memo       string          `json:"memo" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$"`
	Proof      string          `json:"proof" maxLength:"100" pattern:"^[^\\x00-\\x1f]*$"`
	Opening    bool            `json:"opening"`
	Lines      []BookEntryLine `json:"lines" maxItems:"200" nullable:"false"`
	Reverses   *value.ID       `json:"reverses,omitempty" format:"uuid" maxLength:"36" doc:"The entry this one cancels."`
	ReversedBy *value.ID       `json:"reversedBy,omitempty" format:"uuid" maxLength:"36" doc:"The entry that cancels this one."`
	Reason     string          `json:"reason" maxLength:"500" pattern:"^[^\\x00-\\x08\\x0b\\x0c\\x0e-\\x1f]*$" doc:"Why it was cancelled. Empty on other entries."`
}

type BookEntryList struct {
	Items      []BookEntry `json:"items" maxItems:"100" nullable:"false"`
	NextCursor *string     `json:"nextCursor,omitempty" format:"uuid" maxLength:"36"`
}

type BookReason struct {
	Reason string `json:"reason" minLength:"1" maxLength:"500" pattern:"^[^\\x00-\\x08\\x0b\\x0c\\x0e-\\x1f]*$"`
}

type MonthToClose struct {
	Through value.Date `json:"through" format:"date" maxLength:"10" doc:"Last day of the month."`
}

// FinanceJournalEntry is one day of one kind of transaction in finance.
type FinanceJournalEntry struct {
	Day    value.Date      `json:"day" format:"date" maxLength:"10"`
	Source string          `json:"source" maxLength:"64" pattern:"^[a-z]+\\.[a-z_]+$" doc:"What finance did, for example finance.fee_payment."`
	Lines  []BookEntryLine `json:"lines" maxItems:"20" nullable:"false"`
}

type FinanceJournal struct {
	Items []FinanceJournalEntry `json:"items" maxItems:"10000" nullable:"false"`
}

type LedgerRow struct {
	Day     value.Date   `json:"day" format:"date" maxLength:"10"`
	EntryID *value.ID    `json:"entryId,omitempty" format:"uuid" maxLength:"36" doc:"Absent for what finance posted."`
	Number  string       `json:"number" maxLength:"100" pattern:"^[^\\x00-\\x1f]*$"`
	Memo    string       `json:"memo" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$"`
	Source  string       `json:"source" maxLength:"64" pattern:"^[a-z_.]*$" doc:"What finance did. Empty for entries of the school."`
	Amount  value.Rupiah `json:"amount" format:"int64" minimum:"-9007199254740991" maximum:"9007199254740991" doc:"A debit is positive, a credit negative."`
	Balance value.Rupiah `json:"balance" format:"int64" minimum:"-9007199254740991" maximum:"9007199254740991" doc:"After this row, on the normal side of the account."`
}

type AccountLedger struct {
	Account BookAccount  `json:"account"`
	From    value.Date   `json:"from" format:"date" maxLength:"10"`
	To      value.Date   `json:"to" format:"date" maxLength:"10"`
	Start   value.Rupiah `json:"start" format:"int64" minimum:"-9007199254740991" maximum:"9007199254740991"`
	End     value.Rupiah `json:"end" format:"int64" minimum:"-9007199254740991" maximum:"9007199254740991"`
	Rows    []LedgerRow  `json:"rows" maxItems:"100000" nullable:"false"`
}

// FundColumns are amounts without and with a restriction from the giver.
type FundColumns struct {
	Free       value.Rupiah `json:"free" format:"int64" minimum:"-9007199254740991" maximum:"9007199254740991"`
	Restricted value.Rupiah `json:"restricted" format:"int64" minimum:"-9007199254740991" maximum:"9007199254740991"`
}

type PositionLine struct {
	Line   string       `json:"line" maxLength:"30" pattern:"^[a-z_]+$"`
	Kind   string       `json:"kind" enum:"asset,liability"`
	Amount value.Rupiah `json:"amount" format:"int64" minimum:"-9007199254740991" maximum:"9007199254740991"`
}

type ActivityLine struct {
	Line string `json:"line" maxLength:"30" pattern:"^[a-z_]+$"`
	Kind string `json:"kind" enum:"income,expense"`
	FundColumns
}

type CashFlowLine struct {
	Flow   string       `json:"flow" enum:"pupils,donors,returns,other,staff,suppliers,interest,savings,assets,investments,loans,units"`
	Amount value.Rupiah `json:"amount" format:"int64" minimum:"-9007199254740991" maximum:"9007199254740991" doc:"Money in is positive."`
}

type AccountBalance struct {
	AccountID value.ID     `json:"accountId" format:"uuid" maxLength:"36"`
	Start     value.Rupiah `json:"start" format:"int64" minimum:"-9007199254740991" maximum:"9007199254740991"`
	End       value.Rupiah `json:"end" format:"int64" minimum:"-9007199254740991" maximum:"9007199254740991"`
}

// FinancialStatement holds the four statements of one period. Lines without an amount are left out.
type FinancialStatement struct {
	From       value.Date       `json:"from" format:"date" maxLength:"10"`
	To         value.Date       `json:"to" format:"date" maxLength:"10"`
	Position   []PositionLine   `json:"position" maxItems:"30" nullable:"false" doc:"Assets and liabilities at the end."`
	Activities []ActivityLine   `json:"activities" maxItems:"30" nullable:"false" doc:"Income and expenses of the period."`
	NetStart   FundColumns      `json:"netStart" doc:"Net assets at the start."`
	NetEnd     FundColumns      `json:"netEnd" doc:"Net assets at the end."`
	Released   value.Rupiah     `json:"released" format:"int64" minimum:"-9007199254740991" maximum:"9007199254740991" doc:"Moved from restricted to free net assets."`
	Adjusted   FundColumns      `json:"adjusted" doc:"Changes of the opening net assets during the period."`
	CashFlows  []CashFlowLine   `json:"cashFlows" maxItems:"20" nullable:"false"`
	CashStart  value.Rupiah     `json:"cashStart" format:"int64" minimum:"-9007199254740991" maximum:"9007199254740991"`
	CashEnd    value.Rupiah     `json:"cashEnd" format:"int64" minimum:"-9007199254740991" maximum:"9007199254740991"`
	Accounts   []AccountBalance `json:"accounts" maxItems:"1000" nullable:"false" doc:"Each account on its normal side."`
}

type FinancialStatements struct {
	Current  FinancialStatement  `json:"current"`
	Previous *FinancialStatement `json:"previous,omitempty" doc:"The same period a year earlier, when the books were open."`
}

type PlannedAmount struct {
	AccountID value.ID     `json:"accountId" format:"uuid" maxLength:"36"`
	Amount    value.Rupiah `json:"amount" format:"int64" minimum:"1" maximum:"1000000000000"`
}

type BudgetForm struct {
	Lines []PlannedAmount `json:"lines" maxItems:"500" nullable:"false" doc:"Accounts without an amount are left out."`
}

type RecordedAmount struct {
	AccountID value.ID     `json:"accountId" format:"uuid" maxLength:"36"`
	Amount    value.Rupiah `json:"amount" format:"int64" minimum:"-9007199254740991" maximum:"9007199254740991"`
}

type BookBudget struct {
	Year    int32            `json:"year" minimum:"2000" maximum:"9998"`
	From    value.Date       `json:"from" format:"date" maxLength:"10"`
	To      value.Date       `json:"to" format:"date" maxLength:"10"`
	State   string           `json:"state" enum:"draft,approved"`
	Planned []PlannedAmount  `json:"planned" maxItems:"500" nullable:"false"`
	Actual  []RecordedAmount `json:"actual" maxItems:"1000" nullable:"false" doc:"What was recorded so far."`
	Version int32            `json:"version" minimum:"1" maximum:"2147483647"`
}

type UnitStatement struct {
	UnitID        value.ID            `json:"unitId" format:"uuid" maxLength:"36"`
	Name          string              `json:"name" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$"`
	Level         string              `json:"level" maxLength:"20" pattern:"^[a-z_]+$"`
	ClosedThrough *value.Date         `json:"closedThrough,omitempty" format:"date" maxLength:"10" doc:"Last day that can no longer change."`
	Statement     *FinancialStatement `json:"statement,omitempty" doc:"Absent when the unit kept no books in the period."`
}

type FoundationStatements struct {
	Total     FinancialStatement `json:"total" doc:"Without what the units paid each other."`
	Unmatched value.Rupiah       `json:"unmatched" format:"int64" minimum:"-9007199254740991" maximum:"9007199254740991" doc:"Sent to other units and not recorded there, or the other way round when negative."`
	Units     []UnitStatement    `json:"units" maxItems:"200" nullable:"false"`
}

func each[A, B any](in []A, fn func(A) B) []B {
	out := make([]B, len(in))
	for i, x := range in {
		out[i] = fn(x)
	}
	return out
}

func calendar(b domain.Book) BookCalendar {
	return BookCalendar{FirstMonth: b.FirstMonth, Since: b.Since, ClosedThrough: b.ClosedThrough, NextClose: b.NextClose(), ReopenReason: b.Reason, Version: b.Version}
}

func account(a domain.Account) BookAccount {
	return BookAccount{
		ID: a.ID, BookAccountForm: BookAccountForm{Code: a.Code, Name: a.Name, Line: string(a.Line), Archived: a.Archived},
		Kind: string(a.Line.Kind()), FromFinance: len(a.Filled) > 0, Locked: a.Locked, Version: a.Version,
	}
}

func accountText(f BookAccountForm) domain.AccountText {
	return domain.AccountText{Code: f.Code, Name: f.Name, Line: domain.Line(f.Line), Archived: f.Archived}
}

func fund(f domain.Fund) BookFund {
	return BookFund{ID: f.ID, Name: f.Name, Restricted: f.Restricted, General: f.General, Archived: f.Archived, Version: f.Version}
}

func booksBody(o application.Overview) Books {
	out := Books{Accounts: each(o.Accounts, account), Funds: each(o.Funds, fund), Today: o.Today}
	if o.Book != nil {
		out.Calendar = new(calendar(*o.Book))
	}
	return out
}

func lines(in []domain.EntryLine) []BookEntryLine {
	return each(in, func(l domain.EntryLine) BookEntryLine {
		return BookEntryLine{AccountID: l.Account, FundID: l.Fund, Amount: l.Amount}
	})
}

func entryText(f BookEntryForm) domain.EntryText {
	return domain.EntryText{Day: f.Day, Memo: f.Memo, Proof: f.Proof, Opening: f.Opening, Lines: each(f.Lines, func(l BookEntryLine) domain.EntryLine {
		return domain.EntryLine{Account: l.AccountID, Fund: l.FundID, Amount: l.Amount}
	})}
}

func entryBody(e domain.Entry) BookEntry {
	return BookEntry{
		ID: e.ID, Number: e.Number, Day: e.Day, Memo: e.Memo, Proof: e.Proof, Opening: e.Opening, Lines: lines(e.Lines),
		Reverses: e.Reverses, ReversedBy: e.ReversedBy, Reason: e.Reason,
	}
}

func entryList(p application.EntryPage) BookEntryList {
	out := BookEntryList{Items: each(p.Items, entryBody)}
	if p.More {
		out.NextCursor = new(p.Items[len(p.Items)-1].ID.String())
	}
	return out
}

func financeJournal(in []application.FinanceEntry) FinanceJournal {
	return FinanceJournal{Items: each(in, func(e application.FinanceEntry) FinanceJournalEntry {
		return FinanceJournalEntry{Day: e.Day, Source: e.Source, Lines: lines(e.Lines)}
	})}
}

func ledgerBody(l application.Ledger) AccountLedger {
	return AccountLedger{Account: account(l.Account), From: l.From, To: l.To, Start: l.Start, End: l.End, Rows: each(l.Rows, func(r application.LedgerRow) LedgerRow {
		return LedgerRow{Day: r.Day, EntryID: r.Entry, Number: r.Number, Memo: r.Memo, Source: r.Source, Amount: r.Amount, Balance: r.Balance}
	})}
}

func statement(s domain.Statement) FinancialStatement {
	out := FinancialStatement{
		From: s.From, To: s.To, Position: []PositionLine{}, Activities: []ActivityLine{}, NetStart: FundColumns(s.Start), NetEnd: FundColumns(s.End),
		Released: s.Released, Adjusted: FundColumns(s.Adjusted), CashFlows: []CashFlowLine{}, CashStart: s.CashStart, CashEnd: s.CashEnd,
	}
	flows := map[domain.Flow]bool{"": true}
	for _, l := range domain.ReportLines() {
		if amount := s.Position[l.Line]; amount != 0 {
			out.Position = append(out.Position, PositionLine{Line: string(l.Line), Kind: string(l.Kind), Amount: amount})
		}
		if c := s.Activities[l.Line]; c != (domain.Columns{}) {
			out.Activities = append(out.Activities, ActivityLine{Line: string(l.Line), Kind: string(l.Kind), FundColumns: FundColumns(c)})
		}
		if amount := s.Flows[l.Flow]; !flows[l.Flow] && amount != 0 {
			out.CashFlows = append(out.CashFlows, CashFlowLine{Flow: string(l.Flow), Amount: amount})
		}
		flows[l.Flow] = true
	}
	for _, id := range slices.SortedFunc(maps.Keys(s.Accounts), func(a, b value.ID) int { return cmp.Compare(a.String(), b.String()) }) {
		out.Accounts = append(out.Accounts, AccountBalance{AccountID: id, Start: s.Accounts[id].Start, End: s.Accounts[id].End})
	}
	if out.Accounts == nil {
		out.Accounts = []AccountBalance{}
	}
	return out
}

func statementsBody(s application.Statements) FinancialStatements {
	out := FinancialStatements{Current: statement(s.Now)}
	if s.Before != nil {
		out.Previous = new(statement(*s.Before))
	}
	return out
}

func foundationBody(g application.Group) FoundationStatements {
	return FoundationStatements{Total: statement(g.Total), Unmatched: g.Unmatched, Units: each(g.Units, func(u application.UnitBooks) UnitStatement {
		out := UnitStatement{UnitID: u.ID, Name: u.Name, Level: u.Level, ClosedThrough: u.ClosedThrough}
		if u.Statement != nil {
			out.Statement = new(statement(*u.Statement))
		}
		return out
	})}
}

func budgetBody(v application.BudgetView) BookBudget {
	out := BookBudget{Year: v.Year, From: v.From, To: v.To, State: string(v.State), Actual: []RecordedAmount{}, Version: v.Version, Planned: each(v.Lines, func(l domain.BudgetLine) PlannedAmount {
		return PlannedAmount{AccountID: l.Account, Amount: l.Amount}
	})}
	for _, id := range slices.SortedFunc(maps.Keys(v.Actual), func(a, b value.ID) int { return cmp.Compare(a.String(), b.String()) }) {
		out.Actual = append(out.Actual, RecordedAmount{AccountID: id, Amount: v.Actual[id]})
	}
	return out
}

func budgetLines(f BudgetForm) []domain.BudgetLine {
	return each(f.Lines, func(l PlannedAmount) domain.BudgetLine {
		return domain.BudgetLine{Account: l.AccountID, Amount: l.Amount}
	})
}
