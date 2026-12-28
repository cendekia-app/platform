// Package application coordinates security with the school.
package application

const (
	ReadGateBook        = "security.book.read"
	PlanGateDuty        = "security.duty.create"
	CancelGateDuty      = "security.duty.cancel"
	AdmitVisitor        = "security.visit.create"
	SignOutVisitor      = "security.visit.finish"
	LogGateIncident     = "security.incident.create"
	ResolveGateIncident = "security.incident.resolve"
	PermitEarlyLeave    = "security.leave.create"
	RevokeEarlyLeave    = "security.leave.cancel"
	ConfirmEarlyLeave   = "security.leave.finish"
)
