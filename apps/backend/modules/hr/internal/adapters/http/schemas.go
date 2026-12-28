package http

import (
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/hr/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/hr/internal/domain"
)

type EmploymentForm struct {
	Status    string      `json:"status" enum:"permanent,contract,honorary,civil_servant"`
	JoinedOn  *value.Date `json:"joinedOn,omitempty" format:"date" maxLength:"10" doc:"First day of work. Absent when unknown."`
	Education *string     `json:"education,omitempty" enum:"sma,diploma,s1,s2,s3" doc:"Last education. Absent when unknown."`
	Certified bool        `json:"certified" doc:"Holds an educator certificate."`
}

type StaffContractForm struct {
	Kind     string      `json:"kind" enum:"contract,decree" doc:"A fixed-term contract, or an appointment by the foundation."`
	Number   string      `json:"number" maxLength:"100" pattern:"^[^\\x00-\\x1f]*$"`
	Duty     string      `json:"duty" maxLength:"150" pattern:"^[^\\x00-\\x1f]*$" doc:"What the person does under this paper."`
	StartsOn value.Date  `json:"startsOn" format:"date" maxLength:"10"`
	EndsOn   *value.Date `json:"endsOn,omitempty" format:"date" maxLength:"10" doc:"Last day. Absent for a decree that runs on."`
}

type NewStaffContract struct {
	StaffID value.ID `json:"staffId" format:"uuid" maxLength:"36"`
	StaffContractForm
}

type StaffContractEnd struct {
	EndedOn value.Date `json:"endedOn" format:"date" maxLength:"10" doc:"The last day of work under this paper."`
	Reason  string     `json:"reason" minLength:"1" maxLength:"300" pattern:"^[^\\x00-\\x1f]*$"`
}

type StaffContract struct {
	ID value.ID `json:"id" format:"uuid" maxLength:"36"`
	StaffContractForm
	EndedOn   *value.Date `json:"endedOn,omitempty" format:"date" maxLength:"10" doc:"Present when it ended early."`
	EndReason *string     `json:"endReason,omitempty" maxLength:"300" pattern:"^[^\\x00-\\x1f]*$"`
	Version   int32       `json:"version" minimum:"1" maximum:"2147483647"`
}

type EmployeeSummary struct {
	StaffID    value.ID        `json:"staffId" format:"uuid" maxLength:"36"`
	Name       string          `json:"name" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$"`
	Positions  []string        `json:"positions" maxItems:"50" maxLength:"100" pattern:"^[^\\x00-\\x1f]*$" doc:"Position codes of today."`
	Employment *EmploymentForm `json:"employment,omitempty" doc:"Absent until somebody fills it in."`
	Contract   *StaffContract  `json:"contract,omitempty" doc:"The paper in force today."`
	Alert      *string         `json:"alert,omitempty" enum:"ends-soon,lapsed" doc:"The paper ends within 60 days or ended, and nothing follows."`
}

type EmployeeList struct {
	Items []EmployeeSummary `json:"items" maxItems:"2000"`
}

type Employee struct {
	EmployeeSummary
	Contracts []StaffContract `json:"contracts" maxItems:"500" doc:"The latest first."`
	OverLimit bool            `json:"overLimit" doc:"All contracts together last longer than one may by law."`
	Version   int32           `json:"version" minimum:"1" maximum:"2147483647" doc:"Version of the employment record."`
}

type StaffLeaveForm struct {
	StaffID    *value.ID  `json:"staffId,omitempty" format:"uuid" maxLength:"36" doc:"Absent for the caller. Only the office names somebody else."`
	Kind       string     `json:"kind" enum:"annual,sick,birth,family,pilgrimage,unpaid,other"`
	StartsOn   value.Date `json:"startsOn" format:"date" maxLength:"10"`
	EndsOn     value.Date `json:"endsOn" format:"date" maxLength:"10"`
	Reason     string     `json:"reason" minLength:"1" maxLength:"500" pattern:"^[^\\x00-\\x09\\x0b-\\x1f]*$"`
	Substitute string     `json:"substitute" maxLength:"150" pattern:"^[^\\x00-\\x1f]*$" doc:"Who takes over."`
}

type StaffLeaveDecision struct {
	State string `json:"state" enum:"approved,declined,revoked" doc:"Revoked takes back an approval."`
	Note  string `json:"note" maxLength:"300" pattern:"^[^\\x00-\\x1f]*$" doc:"Needed unless the principal approves."`
}

type StaffLeave struct {
	ID          value.ID   `json:"id" format:"uuid" maxLength:"36"`
	StaffID     value.ID   `json:"staffId" format:"uuid" maxLength:"36"`
	Name        string     `json:"name" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$" doc:"Empty in the caller's own list."`
	Kind        string     `json:"kind" enum:"annual,sick,birth,family,pilgrimage,unpaid,other"`
	StartsOn    value.Date `json:"startsOn" format:"date" maxLength:"10"`
	EndsOn      value.Date `json:"endsOn" format:"date" maxLength:"10"`
	Days        int32      `json:"days" minimum:"1" maximum:"190" doc:"On which the school is open."`
	Reason      string     `json:"reason" maxLength:"500" pattern:"^[^\\x00-\\x09\\x0b-\\x1f]*$"`
	Substitute  string     `json:"substitute" maxLength:"150" pattern:"^[^\\x00-\\x1f]*$"`
	State       string     `json:"state" enum:"requested,approved,declined,revoked,withdrawn"`
	Note        string     `json:"note" maxLength:"300" pattern:"^[^\\x00-\\x1f]*$" doc:"What was written at the decision."`
	CanDecide   bool       `json:"canDecide" doc:"The caller may decide, or revoke the approval."`
	CanWithdraw bool       `json:"canWithdraw"`
	Version     int32      `json:"version" minimum:"1" maximum:"2147483647"`
}

type StaffLeavePage struct {
	Items      []StaffLeave `json:"items" maxItems:"100"`
	NextCursor *string      `json:"nextCursor,omitempty" maxLength:"36" pattern:"^[0-9a-f-]*$" nullable:"false"`
}

type LeaveAllowance struct {
	Year int32       `json:"year" minimum:"2000" maximum:"2200"`
	Days int32       `json:"days" minimum:"0" maximum:"60" doc:"Annual leave of the year."`
	Used int32       `json:"used" minimum:"0" maximum:"366" doc:"Requested and approved."`
	Left int32       `json:"left" minimum:"0" maximum:"60"`
	From *value.Date `json:"from,omitempty" format:"date" maxLength:"10" doc:"The first day it may be taken. Absent without a first day of work on record."`
}

type OwnStaffLeave struct {
	StaffID   value.ID       `json:"staffId" format:"uuid" maxLength:"36"`
	Allowance LeaveAllowance `json:"allowance"`
	Items     []StaffLeave   `json:"items" maxItems:"500" doc:"The latest first."`
}

type StaffLeaveDays struct {
	Days          int32 `json:"days" minimum:"0" maximum:"190"`
	CalendarKnown bool  `json:"calendarKnown" doc:"False when the school has no confirmed calendar: Monday to Saturday count."`
}

type StaffLeaveRulesForm struct {
	AnnualDays  int32 `json:"annualDays" minimum:"12" maximum:"60"`
	AfterMonths int32 `json:"afterMonths" minimum:"0" maximum:"12" doc:"Months of work before annual leave begins."`
}

type StaffLeaveRules struct {
	StaffLeaveRulesForm
	Version int32 `json:"version" minimum:"1" maximum:"2147483647"`
}

func each[A, B any](in []A, turn func(A) B) []B {
	out := make([]B, len(in))
	for i, a := range in {
		out[i] = turn(a)
	}
	return out
}

// filled is absent for a value that nobody filled in.
func filled[T comparable](v T) *T {
	if v == *new(T) {
		return nil
	}
	return &v
}

func or[T any](v *T) T {
	if v == nil {
		return *new(T)
	}
	return *v
}

func (f EmploymentForm) employment(staff value.ID) domain.Employment {
	return domain.Employment{Staff: staff, Status: f.Status, JoinedOn: or(f.JoinedOn), Education: or(f.Education), Certified: f.Certified}
}

func (f StaffContractForm) paper() domain.Paper {
	return domain.Paper{Kind: f.Kind, Number: f.Number, Duty: f.Duty, StartsOn: f.StartsOn, EndsOn: or(f.EndsOn)}
}

func (f StaffLeaveForm) leave() domain.Leave {
	return domain.Leave{Staff: or(f.StaffID), Kind: f.Kind, StartsOn: f.StartsOn, EndsOn: f.EndsOn, Reason: f.Reason, Substitute: f.Substitute}
}

func contractBody(p domain.Paper) StaffContract {
	return StaffContract{ID: p.ID, StaffContractForm: StaffContractForm{Kind: p.Kind, Number: p.Number, Duty: p.Duty, StartsOn: p.StartsOn, EndsOn: filled(p.EndsOn)},
		EndedOn: filled(p.EndedOn), EndReason: filled(p.EndReason), Version: p.Version}
}

func employeeSummary(e application.Employee) EmployeeSummary {
	out := EmployeeSummary{StaffID: e.ID, Name: e.Name, Positions: e.Positions, Alert: filled(e.Alert)}
	if r := e.Employment; r.Version > 0 {
		out.Employment = &EmploymentForm{Status: r.Status, JoinedOn: filled(r.JoinedOn), Education: filled(r.Education), Certified: r.Certified}
	}
	if e.Paper.Version > 0 {
		out.Contract = new(contractBody(e.Paper))
	}
	return out
}

func employeeList(rows []application.Employee) EmployeeList {
	return EmployeeList{Items: each(rows, employeeSummary)}
}

func employeeBody(e application.EmployeeFile) Employee {
	return Employee{EmployeeSummary: employeeSummary(e.Employee), Contracts: each(e.Papers, contractBody), OverLimit: e.OverLimit, Version: max(e.Employment.Version, 1)}
}

func leaveBody(l application.LeaveView) StaffLeave {
	return StaffLeave{ID: l.ID, StaffID: l.Staff, Name: l.Name, Kind: l.Kind, StartsOn: l.StartsOn, EndsOn: l.EndsOn, Days: l.Days, Reason: l.Reason, Substitute: l.Substitute,
		State: l.State, Note: l.Note, CanDecide: l.CanDecide, CanWithdraw: l.CanWithdraw, Version: l.Version}
}

func leavePage(p application.LeavePage) StaffLeavePage {
	out := StaffLeavePage{Items: each(p.Items, leaveBody)}
	if p.More {
		out.NextCursor = new(p.Items[len(p.Items)-1].ID.String())
	}
	return out
}

func ownLeaveBody(o application.OwnLeave) OwnStaffLeave {
	a := o.Allowance
	return OwnStaffLeave{StaffID: o.Staff, Items: each(o.Leaves, leaveBody),
		Allowance: LeaveAllowance{Year: a.Year, Days: a.Days, Used: a.Used, Left: a.Left(), From: filled(a.From)}}
}

func leaveDaysBody(m application.Measured) StaffLeaveDays {
	return StaffLeaveDays{Days: m.Days, CalendarKnown: m.Known}
}

func leaveRulesBody(r domain.LeaveRules) StaffLeaveRules {
	return StaffLeaveRules{StaffLeaveRulesForm: StaffLeaveRulesForm{AnnualDays: r.AnnualDays, AfterMonths: r.AfterMonths}, Version: r.Version}
}
