// Package application coordinates events with the school.
package application

const (
	ListEventPlans    = "events.plan.read"
	ReadProgramme     = "events.plan.view"
	PlanProgramme     = "events.plan.create"
	ChangeProgramme   = "events.plan.update"
	OpenProgramme     = "events.plan.approve"
	CancelProgramme   = "events.plan.cancel"
	SetProgrammeTask  = "events.task.update"
	BookProgramme     = "events.seat.create"
	WithdrawProgramme = "events.seat.cancel"
	MarkProgramme     = "events.roll.update"
	ReportProgramme   = "events.report.create"
)
