package http

import (
	"context"

	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/consolidation/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/consolidation/internal/domain"
)

type AuditForm struct {
	SchoolID    value.ID   `json:"schoolId" format:"uuid" maxLength:"36" doc:"Stays as it is when an audit changes."`
	Subject     string     `json:"subject" minLength:"1" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$"`
	CheckedFrom value.Date `json:"checkedFrom" format:"date" maxLength:"10" doc:"First day of the period that is checked."`
	CheckedTo   value.Date `json:"checkedTo" format:"date" maxLength:"10"`
	StartsOn    value.Date `json:"startsOn" format:"date" maxLength:"10" doc:"First day of the work. The school sees the audit from this day."`
	EndsOn      value.Date `json:"endsOn" format:"date" maxLength:"10"`
	Lead        string     `json:"lead" minLength:"1" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$" doc:"Who leads the audit."`
}

type FindingForm struct {
	Title          string     `json:"title" minLength:"1" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$"`
	Condition      string     `json:"condition" minLength:"1" maxLength:"3000" pattern:"^[^\\x00-\\x08\\x0b\\x0c\\x0e-\\x1f]*$" doc:"What was found."`
	Criterion      string     `json:"criterion" minLength:"1" maxLength:"3000" pattern:"^[^\\x00-\\x08\\x0b\\x0c\\x0e-\\x1f]*$" doc:"What should have been."`
	Cause          string     `json:"cause" maxLength:"3000" pattern:"^[^\\x00-\\x08\\x0b\\x0c\\x0e-\\x1f]*$"`
	Effect         string     `json:"effect" maxLength:"3000" pattern:"^[^\\x00-\\x08\\x0b\\x0c\\x0e-\\x1f]*$"`
	Recommendation string     `json:"recommendation" minLength:"1" maxLength:"3000" pattern:"^[^\\x00-\\x08\\x0b\\x0c\\x0e-\\x1f]*$"`
	Weight         string     `json:"weight" enum:"low,medium,high"`
	DueOn          value.Date `json:"dueOn" format:"date" maxLength:"10" doc:"Last day to fix it."`
}

type AuditFinding struct {
	FindingForm
	ID         value.ID    `json:"id" format:"uuid" maxLength:"36"`
	State      string      `json:"state" enum:"draft,sent,answered,accepted,withdrawn"`
	SentOn     *value.Date `json:"sentOn,omitempty" format:"date" maxLength:"10" doc:"Absent while the school does not know about it."`
	Answer     string      `json:"answer" maxLength:"3000" pattern:"^[^\\x00-\\x08\\x0b\\x0c\\x0e-\\x1f]*$" doc:"What the school did. Empty before it answers."`
	AnsweredOn *value.Date `json:"answeredOn,omitempty" format:"date" maxLength:"10"`
	Reason     string      `json:"reason" maxLength:"500" pattern:"^[^\\x00-\\x08\\x0b\\x0c\\x0e-\\x1f]*$" doc:"Why the answer came back, or why the finding was withdrawn."`
	Late       bool        `json:"late" doc:"The last day has passed and it is not settled."`
	Version    int32       `json:"version" minimum:"1" maximum:"2147483647"`
}

type FoundationAudit struct {
	AuditForm
	ID         value.ID       `json:"id" format:"uuid" maxLength:"36"`
	SchoolName string         `json:"schoolName" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$"`
	ClosedOn   *value.Date    `json:"closedOn,omitempty" format:"date" maxLength:"10"`
	Conclusion string         `json:"conclusion" maxLength:"5000" pattern:"^[^\\x00-\\x08\\x0b\\x0c\\x0e-\\x1f]*$" doc:"Empty until it is closed."`
	Findings   []AuditFinding `json:"findings" maxItems:"5000" nullable:"false"`
	Version    int32          `json:"version" minimum:"1" maximum:"2147483647"`
}

type FoundationAuditList struct {
	Items   []FoundationAudit `json:"items" maxItems:"200" nullable:"false" doc:"Newest first."`
	Schools []GovernedUnit    `json:"schools" maxItems:"500" nullable:"false" doc:"Whom this unit may audit. Empty when it is not the office."`
	Office  bool              `json:"office" doc:"This unit is the office of the foundation."`
	Today   value.Date        `json:"today" format:"date" maxLength:"10"`
}

type AuditConclusion struct {
	Conclusion string `json:"conclusion" minLength:"1" maxLength:"5000" pattern:"^[^\\x00-\\x08\\x0b\\x0c\\x0e-\\x1f]*$"`
}

type FindingAnswer struct {
	Answer string `json:"answer" minLength:"1" maxLength:"3000" pattern:"^[^\\x00-\\x08\\x0b\\x0c\\x0e-\\x1f]*$" doc:"What the school did."`
}

type FindingDecision struct {
	Accept bool   `json:"accept"`
	Reason string `json:"reason" maxLength:"500" pattern:"^[^\\x00-\\x08\\x0b\\x0c\\x0e-\\x1f]*$" doc:"Required to return an answer."`
}

type AuditPath struct {
	ID value.ID `path:"auditId" format:"uuid" maxLength:"36" doc:"Audit ID."`
}
type FindingPath struct {
	ID value.ID `path:"findingId" format:"uuid" maxLength:"36" doc:"Finding ID."`
}

type (
	planAuditInput struct {
		app.OnceKey
		Body AuditForm
	}
	saveAuditInput struct {
		AuditPath
		app.ReadVersion
		Body AuditForm
	}
	closeAuditInput struct {
		AuditPath
		app.ReadVersion
		Body AuditConclusion
	}
	addFindingInput struct {
		AuditPath
		app.OnceKey
		Body FindingForm
	}
	saveFindingInput struct {
		FindingPath
		app.ReadVersion
		Body FindingForm
	}
	sendFindingInput struct {
		FindingPath
		app.ReadVersion
	}
	answerFindingInput struct {
		FindingPath
		app.ReadVersion
		Body FindingAnswer
	}
	decideFindingInput struct {
		FindingPath
		app.ReadVersion
		Body FindingDecision
	}
	withdrawFindingInput struct {
		FindingPath
		app.ReadVersion
		Body GovernanceReason
	}
)

const (
	readAudits  = "consolidation.audit.read"
	runAudit    = "consolidation.audit.create"
	answerAudit = "consolidation.audit.answer"

	findingMoved = ", finding-moved."
)

func (h Handler) auditContracts(c app.Contracts) {
	app.Handle[struct{}, app.PrivateBody[FoundationAuditList]](c, "unit", readAudits, huma.Operation{
		OperationID: "listFoundationAudits", Method: "GET", Path: "/audits", Summary: "List internal audits with their findings", Description: "The office reads all of them, a school those about itself that have begun, without drafts. " + off + ".",
	}, h.audits)
	app.Handle[AuditPath, app.PrivateBody[FoundationAudit]](c, "unit", readAudits, huma.Operation{
		OperationID: "getFoundationAudit", Method: "GET", Path: "/audits/{auditId}", Summary: "Read an audit", Description: off + ".",
	}, h.audit)
	app.Handle[planAuditInput, app.CreatedBody[FoundationAudit]](c, "unit", runAudit, huma.Operation{
		OperationID: "createFoundationAudit", Method: "POST", Path: "/audits", Summary: "Plan an audit of a school", DefaultStatus: 201, RequestBody: form("The whole plan."), Errors: conflict, Description: creates + ".",
	}, h.planAudit)
	app.Handle[saveAuditInput, app.PrivateBody[FoundationAudit]](c, "unit", runAudit, huma.Operation{
		OperationID: "updateFoundationAudit", Method: "PUT", Path: "/audits/{auditId}", Summary: "Change the plan of an audit", RequestBody: form("The whole plan."), Errors: conflicts, Description: changes + ", audit-closed.",
	}, h.saveAudit)
	app.Handle[closeAuditInput, app.PrivateBody[FoundationAudit]](c, "unit", runAudit, huma.Operation{
		OperationID: "closeFoundationAudit", Method: "POST", Path: "/audits/{auditId}/close", Summary: "Close an audit", DefaultStatus: 200, RequestBody: form("The conclusion."), Errors: conflicts, Description: "Every finding has to be accepted or withdrawn. " + changes + ", audit-closed, findings-open.",
	}, h.closeAudit)
	app.Handle[addFindingInput, app.CreatedBody[AuditFinding]](c, "unit", runAudit, huma.Operation{
		OperationID: "createAuditFinding", Method: "POST", Path: "/audits/{auditId}/findings", Summary: "Write a finding", DefaultStatus: 201, RequestBody: form("The whole finding."), Errors: conflict, Description: "It is a draft that the school does not see. " + creates + ", audit-closed.",
	}, h.addFinding)
	app.Handle[saveFindingInput, app.PrivateBody[AuditFinding]](c, "unit", runAudit, huma.Operation{
		OperationID: "updateAuditFinding", Method: "PUT", Path: "/findings/{findingId}", Summary: "Change a draft finding", RequestBody: form("The whole finding."), Errors: conflicts, Description: changes + findingMoved,
	}, h.saveFinding)
	app.Handle[sendFindingInput, app.PrivateBody[AuditFinding]](c, "unit", runAudit, huma.Operation{
		OperationID: "sendAuditFinding", Method: "POST", Path: "/findings/{findingId}/send", Summary: "Send a finding to the school", DefaultStatus: 200, Errors: conflicts, Description: "Its text never changes after this. " + changes + findingMoved,
	}, h.sendFinding)
	app.Handle[answerFindingInput, app.PrivateBody[AuditFinding]](c, "unit", answerAudit, huma.Operation{
		OperationID: "answerAuditFinding", Method: "POST", Path: "/findings/{findingId}/answer", Summary: "Say what the school did about a finding", DefaultStatus: 200, RequestBody: form("The answer."), Errors: conflicts, Description: off + ", version-conflict" + findingMoved,
	}, h.answerFinding)
	app.Handle[decideFindingInput, app.PrivateBody[AuditFinding]](c, "unit", runAudit, huma.Operation{
		OperationID: "decideAuditFinding", Method: "POST", Path: "/findings/{findingId}/decide", Summary: "Accept an answer or return it", DefaultStatus: 200, RequestBody: form("The decision."), Errors: conflicts, Description: changes + findingMoved,
	}, h.decideFinding)
	app.Handle[withdrawFindingInput, app.PrivateBody[AuditFinding]](c, "unit", runAudit, huma.Operation{
		OperationID: "withdrawAuditFinding", Method: "POST", Path: "/findings/{findingId}/withdraw", Summary: "Take back a finding that was a mistake", DefaultStatus: 200, RequestBody: form("Why."), Errors: conflicts, Description: changes + findingMoved,
	}, h.withdrawFinding)
}

func auditText(b AuditForm) domain.AuditText {
	return domain.AuditText{School: b.SchoolID, Subject: b.Subject, CheckedFrom: b.CheckedFrom, CheckedTo: b.CheckedTo, StartsOn: b.StartsOn, EndsOn: b.EndsOn, Lead: b.Lead}
}

func findingBody(v application.FindingView) AuditFinding {
	return AuditFinding{FindingForm: FindingForm(v.FindingText), ID: v.ID, State: string(v.State), SentOn: v.SentOn, Answer: v.Answer, AnsweredOn: v.AnsweredOn, Reason: v.Reason, Late: v.Late(v.Today), Version: v.Version}
}

func auditBody(v application.AuditView) FoundationAudit {
	t := v.AuditText
	return FoundationAudit{
		AuditForm: AuditForm{SchoolID: t.School, Subject: t.Subject, CheckedFrom: t.CheckedFrom, CheckedTo: t.CheckedTo, StartsOn: t.StartsOn, EndsOn: t.EndsOn, Lead: t.Lead},
		ID:        v.ID, SchoolName: v.School.Name, ClosedOn: v.ClosedOn, Conclusion: v.Conclusion, Version: v.Version,
		Findings: each(v.Findings, func(f domain.Finding) AuditFinding {
			return findingBody(application.FindingView{Finding: f, Today: v.Today})
		}),
	}
}

func (h Handler) audits(ctx context.Context, _ *struct{}) (*app.PrivateBody[FoundationAuditList], error) {
	return private(h, func() (application.AuditPage, error) { return h.governance.Audits(ctx) }, func(p application.AuditPage) FoundationAuditList {
		return FoundationAuditList{Items: each(p.Items, auditBody), Schools: unitBodies(p.Schools), Office: p.Me.Office, Today: p.Me.Today}
	})
}

func (h Handler) audit(ctx context.Context, in *AuditPath) (*app.PrivateBody[FoundationAudit], error) {
	return private(h, func() (application.AuditView, error) { return h.governance.Audit(ctx, in.ID) }, auditBody)
}

func (h Handler) planAudit(ctx context.Context, in *planAuditInput) (*app.CreatedBody[FoundationAudit], error) {
	return created(h, func() (application.AuditView, bool, error) {
		return h.governance.PlanAudit(ctx, in.Key, auditText(in.Body))
	}, auditBody)
}

func (h Handler) saveAudit(ctx context.Context, in *saveAuditInput) (*app.PrivateBody[FoundationAudit], error) {
	return private(h, func() (application.AuditView, error) {
		return h.governance.ChangeAudit(ctx, in.ID, in.Version(), auditText(in.Body))
	}, auditBody)
}

func (h Handler) closeAudit(ctx context.Context, in *closeAuditInput) (*app.PrivateBody[FoundationAudit], error) {
	return private(h, func() (application.AuditView, error) {
		return h.governance.CloseAudit(ctx, in.ID, in.Version(), in.Body.Conclusion)
	}, auditBody)
}

func (h Handler) addFinding(ctx context.Context, in *addFindingInput) (*app.CreatedBody[AuditFinding], error) {
	return created(h, func() (application.FindingView, bool, error) {
		return h.governance.AddFinding(ctx, in.Key, in.ID, domain.FindingText(in.Body))
	}, findingBody)
}

func (h Handler) saveFinding(ctx context.Context, in *saveFindingInput) (*app.PrivateBody[AuditFinding], error) {
	return private(h, func() (application.FindingView, error) {
		return h.governance.ChangeFinding(ctx, in.ID, in.Version(), domain.FindingText(in.Body))
	}, findingBody)
}

func (h Handler) sendFinding(ctx context.Context, in *sendFindingInput) (*app.PrivateBody[AuditFinding], error) {
	return private(h, func() (application.FindingView, error) {
		return h.governance.SendFinding(ctx, in.ID, in.Version())
	}, findingBody)
}

func (h Handler) answerFinding(ctx context.Context, in *answerFindingInput) (*app.PrivateBody[AuditFinding], error) {
	return private(h, func() (application.FindingView, error) {
		return h.governance.AnswerFinding(ctx, in.ID, in.Version(), in.Body.Answer)
	}, findingBody)
}

func (h Handler) decideFinding(ctx context.Context, in *decideFindingInput) (*app.PrivateBody[AuditFinding], error) {
	return private(h, func() (application.FindingView, error) {
		return h.governance.DecideFinding(ctx, in.ID, in.Version(), in.Body.Accept, in.Body.Reason)
	}, findingBody)
}

func (h Handler) withdrawFinding(ctx context.Context, in *withdrawFindingInput) (*app.PrivateBody[AuditFinding], error) {
	return private(h, func() (application.FindingView, error) {
		return h.governance.WithdrawFinding(ctx, in.ID, in.Version(), in.Body.Reason)
	}, findingBody)
}
