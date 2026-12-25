package http

import (
	"context"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/admission/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/admission/internal/domain"
)

type AdmissionPortal struct {
	Address   string `json:"address" maxLength:"40" pattern:"^[a-z0-9-]*$" doc:"The last part of the page's web address. Empty until somebody chose one."`
	Published bool   `json:"published" doc:"Families can open the page."`
}

type OnlineFormRow struct {
	ID            value.ID    `json:"id" format:"uuid" maxLength:"36"`
	State         string      `json:"state" enum:"waiting,returned,taken,refused,withdrawn" maxLength:"9"`
	Name          string      `json:"name" maxLength:"150" pattern:"^[^\\x00-\\x1f]*$"`
	BirthDate     *value.Date `json:"birthDate,omitempty" format:"date" maxLength:"10"`
	SentAt        time.Time   `json:"sentAt" format:"date-time"`
	FromSchool    string      `json:"fromSchool,omitempty" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$" doc:"The school of the foundation the child attends, when the form came from there."`
	Photos        []string    `json:"photos" maxItems:"22" enum:"birth_certificate,family_card,guardian_identity,report_card,graduation_letter,photo,diploma,transfer_letter,achievement,aid_card,immunisation,health_letter,expert_letter,conduct_letter,baptism,passport,stay_permit,own_a,own_b,own_c,own_d,own_e" maxLength:"20" doc:"Documents with a photo."`
	Reason        string      `json:"reason,omitempty" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$" doc:"What the school wrote to the family."`
	ApplicationID *value.ID   `json:"applicationId,omitempty" format:"uuid" maxLength:"36"`
	Erased        bool        `json:"erased"`
	Version       int32       `json:"version" minimum:"1" maximum:"2147483647"`
}

type OnlineForms struct {
	Items []OnlineFormRow `json:"items" maxItems:"500"`
}

type OnlineFormPhoto struct {
	Document string `json:"document" enum:"birth_certificate,family_card,guardian_identity,report_card,graduation_letter,photo,diploma,transfer_letter,achievement,aid_card,immunisation,health_letter,expert_letter,conduct_letter,baptism,passport,stay_permit,own_a,own_b,own_c,own_d,own_e" maxLength:"20"`
	URL      string `json:"url" format:"uri-reference" maxLength:"2048" pattern:"^[^\\x00-\\x1f]*$" doc:"Opens the photo for a few minutes."`
}

type OnlineForm struct {
	OnlineFormRow
	IntakeID  value.ID           `json:"intakeId" format:"uuid" maxLength:"36"`
	Asked     []string           `json:"asked" maxItems:"22" enum:"birth_certificate,family_card,guardian_identity,report_card,graduation_letter,photo,diploma,transfer_letter,achievement,aid_card,immunisation,health_letter,expert_letter,conduct_letter,baptism,passport,stay_permit,own_a,own_b,own_c,own_d,own_e" maxLength:"20" doc:"Documents the wave asks for."`
	OwnPapers []string           `json:"ownPapers" maxItems:"5" maxLength:"120" pattern:"^[^\\x00-\\x1f]*$" doc:"Names of own_a, own_b and so on."`
	Child     *ApplicantChild    `json:"child,omitempty"`
	Guardian  *ApplicantGuardian `json:"guardian,omitempty"`
	Links     []OnlineFormPhoto  `json:"links" maxItems:"22"`
	Double    bool               `json:"possibleDouble" doc:"Another application or form of the school names the same child for this year."`
}

type TakeFormIn struct {
	DocumentsSeen []string `json:"documentsSeen" maxItems:"22" enum:"birth_certificate,family_card,guardian_identity,report_card,graduation_letter,photo,diploma,transfer_letter,achievement,aid_card,immunisation,health_letter,expert_letter,conduct_letter,baptism,passport,stay_permit,own_a,own_b,own_c,own_d,own_e" maxLength:"20" doc:"Originals the office saw."`
}

type RenewedCode struct {
	Code string `json:"code" maxLength:"19" pattern:"^[0-9A-Z]{4}(-[0-9A-Z]{4}){3}$" doc:"Shown once. The old code stopped working."`
}

func (AdmissionPortal) SchemaDescription() string { return "The unit's public page for families." }
func (OnlineFormRow) SchemaDescription() string   { return "One form a family sent online." }
func (OnlineForms) SchemaDescription() string {
	return "Forms of a wave, waiting ones first, oldest first."
}
func (OnlineFormPhoto) SchemaDescription() string { return "A photo the family added." }
func (OnlineForm) SchemaDescription() string      { return "A form with its details and photos." }
func (TakeFormIn) SchemaDescription() string      { return "What the office saw when it took a form in." }
func (RenewedCode) SchemaDescription() string     { return "The new code of a family." }

type (
	portalInput     struct{}
	savePortalInput struct{ Body AdmissionPortal }
	SubmissionPath  struct {
		ID value.ID `path:"submissionId" format:"uuid" maxLength:"36" doc:"Form ID."`
	}
	takeSubmissionInput struct {
		SubmissionPath
		IfMatch
		Body TakeFormIn
	}
	answerSubmissionInput struct {
		SubmissionPath
		IfMatch
		Body AdmissionReason
	}
	moveSubmissionInput struct {
		SubmissionPath
		IfMatch
	}
)

func (h Handler) submissionContracts(c app.Contracts) {
	app.Handle[portalInput, result[AdmissionPortal]](c, "unit", "admission.intake.read", huma.Operation{
		OperationID: "getAdmissionPortal", Method: "GET", Path: "/portal", Summary: "Read the unit's public page", Description: "Its address and whether families can open it." + always + ".", Errors: []int{409},
	}, h.getPortal)
	app.Handle[savePortalInput, result[AdmissionPortal]](c, "unit", "admission.portal.update", huma.Operation{
		OperationID: "saveAdmissionPortal", Method: "PUT", Path: "/portal", Summary: "Open or close the unit's public page", RequestBody: body("The address, and whether families can open it."),
		Description: "The page shows the open waves." + always + ", address-taken.", Errors: []int{409},
	}, h.savePortal)
	app.Handle[WavePath, result[OnlineForms]](c, "unit", "admission.application.read", huma.Operation{
		OperationID: "listSubmissions", Method: "GET", Path: "/intakes/{intakeId}/submissions", Summary: "List the online forms of a wave", Description: "Waiting ones first. The read is audited." + always + ".", Errors: []int{409},
	}, h.listSubmissions)
	app.Handle[SubmissionPath, result[OnlineForm]](c, "unit", "admission.application.read", huma.Operation{
		OperationID: "getSubmission", Method: "GET", Path: "/submissions/{submissionId}", Summary: "Read one online form", Description: "With the guardian's phone and links to the photos. The read is audited." + always + ".", Errors: []int{409},
	}, h.getSubmission)
	app.Handle[takeSubmissionInput, result[OnlineForm]](c, "unit", "admission.application.review", huma.Operation{
		OperationID: "takeSubmission", Method: "POST", Path: "/submissions/{submissionId}/take", Summary: "Make an application of an online form", RequestBody: body("The originals the office saw."),
		Description: "Gives the next number of the wave and keeps the time the family applied." + always + changed + ", submission-state, application-duplicate.", Errors: []int{409, 412, 428},
	}, h.takeSubmission)
	app.Handle[answerSubmissionInput, result[OnlineForm]](c, "unit", "admission.application.review", huma.Operation{
		OperationID: "returnSubmission", Method: "POST", Path: "/submissions/{submissionId}/return", Summary: "Send an online form back to the family", RequestBody: body("What the family has to correct."),
		Description: "The family reads the reason with their code." + always + changed + ", submission-state.", Errors: []int{409, 412, 428},
	}, func(ctx context.Context, in *answerSubmissionInput) (*result[OnlineForm], error) {
		return h.answerSubmission(ctx, in, domain.SubmissionReturned)
	})
	app.Handle[answerSubmissionInput, result[OnlineForm]](c, "unit", "admission.application.review", huma.Operation{
		OperationID: "refuseSubmission", Method: "POST", Path: "/submissions/{submissionId}/refuse", Summary: "Refuse an online form", RequestBody: body("Why. The family reads it."),
		Description: "Ends the form without an application." + always + changed + ", submission-state.", Errors: []int{409, 412, 428},
	}, func(ctx context.Context, in *answerSubmissionInput) (*result[OnlineForm], error) {
		return h.answerSubmission(ctx, in, domain.SubmissionRefused)
	})
	app.Handle[moveSubmissionInput, result[RenewedCode]](c, "unit", "admission.application.review", huma.Operation{
		OperationID: "renewSubmissionCode", Method: "POST", Path: "/submissions/{submissionId}/code", Summary: "Give a family a new code",
		Description: "For a family that lost it and is known to the office. The old code stops working." + always + changed + ", submission-state.", Errors: []int{409, 412, 428},
	}, h.renewCode)
}

func portalBody(p domain.Portal, err error) (*result[AdmissionPortal], error) {
	if err != nil {
		return nil, problem(err)
	}
	return private(AdmissionPortal{Address: p.Address, Published: p.Published}), nil
}

func (h Handler) getPortal(ctx context.Context, _ *portalInput) (*result[AdmissionPortal], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	return portalBody(h.service.Portal(ctx))
}

func (h Handler) savePortal(ctx context.Context, in *savePortalInput) (*result[AdmissionPortal], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	return portalBody(h.service.SavePortal(ctx, in.Body.Address, in.Body.Published))
}

func submissionRow(x domain.Submission) OnlineFormRow {
	out := OnlineFormRow{ID: x.ID, State: string(x.State), Name: x.Child.Name, SentAt: x.SentAt, Photos: x.Photos, Reason: x.Reason, ApplicationID: x.Application, Erased: x.Erased, Version: x.Version}
	if x.From != nil {
		out.FromSchool = x.From.Name
	}
	if !x.Child.BirthDate.IsZero() {
		out.BirthDate = &x.Child.BirthDate
	}
	return out
}

func submissionBody(x application.Sent, err error) (*result[OnlineForm], error) {
	if err != nil {
		return nil, problem(err)
	}
	out := OnlineForm{OnlineFormRow: submissionRow(x.Submission), IntakeID: x.Intake.ID, Asked: x.Intake.Documents, OwnPapers: ownPapers(x.Intake), Double: x.Double, Links: make([]OnlineFormPhoto, 0, len(x.Links))}
	if !x.Submission.Erased {
		out.Child, out.Guardian = childBody(x.Submission.Child), guardianBody(x.Submission.Guardian)
	}
	for _, document := range x.Submission.Photos {
		out.Links = append(out.Links, OnlineFormPhoto{Document: document, URL: x.Links[document]})
	}
	return private(out), nil
}

func (h Handler) listSubmissions(ctx context.Context, in *WavePath) (*result[OnlineForms], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	rows, err := h.service.Submissions(ctx, in.ID)
	if err != nil {
		return nil, problem(err)
	}
	out := OnlineForms{Items: make([]OnlineFormRow, len(rows))}
	for n, x := range rows {
		out.Items[n] = submissionRow(x)
	}
	return private(out), nil
}

func (h Handler) getSubmission(ctx context.Context, in *SubmissionPath) (*result[OnlineForm], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	return submissionBody(h.service.Submission(ctx, in.ID))
}

func (h Handler) takeSubmission(ctx context.Context, in *takeSubmissionInput) (*result[OnlineForm], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	return submissionBody(h.service.TakeIn(ctx, in.ID, version(in.Match), in.Body.DocumentsSeen))
}

func (h Handler) answerSubmission(ctx context.Context, in *answerSubmissionInput, to domain.SubmissionState) (*result[OnlineForm], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	return submissionBody(h.service.AnswerSubmission(ctx, in.ID, version(in.Match), to, in.Body.Reason))
}

func (h Handler) renewCode(ctx context.Context, in *moveSubmissionInput) (*result[RenewedCode], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	code, err := h.service.RenewCode(ctx, in.ID, version(in.Match))
	if err != nil {
		return nil, problem(err)
	}
	return private(RenewedCode{Code: code}), nil
}
