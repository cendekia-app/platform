package http

import (
	"context"

	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	a "github.com/cendekia-app/platform/apps/backend/modules/tahfizh/internal/application"
)

type Syahadah struct {
	ID          *value.ID  `json:"id,omitempty" format:"uuid" maxLength:"36" nullable:"false"`
	Number      string     `json:"number,omitempty" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$"`
	Pupil       string     `json:"pupil" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$"`
	School      string     `json:"school" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$"`
	Principal   string     `json:"principal" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$"`
	StaffNumber string     `json:"staffNumber" maxLength:"100" pattern:"^[^\\x00-\\x1f]*$"`
	Subject     string     `json:"subject" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$"`
	Mark        int32      `json:"mark" minimum:"0" maximum:"100"`
	HeldOn      value.Date `json:"heldOn" format:"date" maxLength:"10"`
	IssuedOn    value.Date `json:"issuedOn" format:"date" maxLength:"10"`
	Cancelled   bool       `json:"cancelled"`
	Reason      string     `json:"reason,omitempty" maxLength:"300" pattern:"^[^\\x00-\\x08\\x0b\\x0c\\x0e-\\x1f]*$"`
	Review      string     `json:"review,omitempty" maxLength:"64" pattern:"^[a-f0-9]{64}$"`
	Replacement bool       `json:"replacement"`
}

func (Syahadah) SchemaDescription() string {
	return "A reviewed draft or the original numbered certificate."
}
func (SyahadahForm) SchemaDescription() string {
	return "The token for exactly the facts and edition reviewed."
}

type ExamPath struct {
	ID value.ID `path:"examId" format:"uuid" maxLength:"36" doc:"Exam ID."`
}
type SyahadahForm struct {
	Review string `json:"review" minLength:"64" maxLength:"64" pattern:"^[a-f0-9]{64}$"`
}
type issueInput struct {
	ExamPath
	app.OnceKey
	Body SyahadahForm
}
type findInput struct {
	Number string `query:"number" required:"true" minLength:"1" maxLength:"200" pattern:"^[^\\x00-\\x1f]+$" doc:"Full certificate number, including any period."`
}
type cancelInput struct {
	ID   value.ID `path:"certificateId" format:"uuid" maxLength:"36" doc:"Certificate ID."`
	Body TahfizhVoidForm
}

func (h Handler) syahadahContracts(c app.Contracts) {
	const path = "/exams/{examId}/syahadah"
	app.Handle[ExamPath, app.PrivateBody[Syahadah]](c, "unit", a.ReadProgress, huma.Operation{
		OperationID: "reviewSyahadah", Method: "GET", Path: path, Summary: "Review a passing exam or open its valid certificate", Description: "Principal only. A draft has a review token instead of a number." + always + ", syahadah-ineligible, syahadah-signer.", Errors: []int{409},
	}, h.review)
	app.Handle[issueInput, app.CreatedBody[Syahadah]](c, "unit", a.UpdateProgress, huma.Operation{
		OperationID: "issueSyahadah", Method: "POST", Path: path, DefaultStatus: 201, RequestBody: body("The reviewed snapshot token."), Summary: "Sign and number a reviewed certificate", Description: "Principal only. A replacement requires a new review." + always + ", syahadah-changed, syahadah-ineligible, syahadah-signer, idempotency-key-reused.", Errors: []int{409},
	}, h.issue)
	app.Handle[findInput, app.PrivateBody[Syahadah]](c, "unit", a.ReadProgress, huma.Operation{
		OperationID: "findSyahadah", Method: "GET", Path: "/syahadah", Summary: "Find one exact certificate number", Description: "Principal only, including cancelled papers from previous periods." + always + ".",
	}, h.find)
	app.Handle[cancelInput, noContent](c, "unit", a.UpdateProgress, huma.Operation{
		OperationID: "cancelSyahadah", Method: "POST", Path: "/syahadah/{certificateId}/cancel", DefaultStatus: 204, RequestBody: body("Reason for cancellation."), Summary: "Cancel a numbered certificate", Description: "Principal only. The number cannot be reused." + always + ", tahfizh-voided.", Errors: []int{409},
	}, h.cancel)
	app.Handle[ExamPath, app.PrivateBody[Syahadah]](c, app.ChildScope, a.ReadProgress, huma.Operation{
		OperationID: "getChildSyahadah", Method: "GET", Path: "/family" + path, Summary: "Open the child's valid certificate", Description: "Only for the child of the current request. Problems: child-not-found, tahfizh-off.",
	}, h.childPaper)
}

func paper(p a.Paper) Syahadah {
	out := Syahadah{Number: p.Number, Pupil: p.Pupil, School: p.School, Principal: p.Principal, StaffNumber: p.StaffNumber, Subject: p.Subject, Mark: p.Mark, HeldOn: p.HeldOn, IssuedOn: p.IssuedOn, Cancelled: p.Reason != "", Reason: p.Reason, Replacement: p.Edition > 1}
	if p.ID != (value.ID{}) {
		out.ID = &p.ID
	}
	if p.Number == "" {
		out.Review = p.Review
	}
	return out
}

func (h Handler) review(ctx context.Context, in *ExamPath) (*app.PrivateBody[Syahadah], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	p, err := h.service.Review(ctx, in.ID)
	return answer(paper(p), err)
}
func (h Handler) issue(ctx context.Context, in *issueInput) (*app.CreatedBody[Syahadah], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	p, replay, err := h.service.Issue(ctx, in.ID, in.Body.Review, in.Key)
	if err != nil {
		return nil, problem(err)
	}
	return app.Created(paper(p), replay), nil
}
func (h Handler) find(ctx context.Context, in *findInput) (*app.PrivateBody[Syahadah], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	p, err := h.service.Find(ctx, in.Number)
	return answer(paper(p), err)
}
func (h Handler) cancel(ctx context.Context, in *cancelInput) (*noContent, error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	return done(h.service.Cancel(ctx, in.ID, in.Body.Reason))
}
func (h Handler) childPaper(ctx context.Context, in *ExamPath) (*app.PrivateBody[Syahadah], error) {
	if h.family == nil {
		return nil, errNoDatabase
	}
	p, err := h.family.Paper(ctx, in.ID)
	return answer(paper(p), err)
}
