package http

import (
	"context"

	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/affairs/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/affairs/internal/domain"
)

type AidMilestones struct {
	Ground     string        `json:"ground" minLength:"1" maxLength:"160" pattern:"^[^\\x00-\\x1f]*$"`
	ProposedOn value.Date    `json:"proposedOn" format:"date" maxLength:"10"`
	Decision   string        `json:"decision" enum:"pending,awarded,declined"`
	DecidedOn  *value.Date   `json:"decidedOn,omitempty" nullable:"true" format:"date" maxLength:"10"`
	Amount     *value.Rupiah `json:"amount,omitempty" nullable:"true" format:"int64" minimum:"1" maximum:"9007199254740991"`
	ActiveOn   *value.Date   `json:"activeOn,omitempty" nullable:"true" format:"date" maxLength:"10"`
	ReceivedOn *value.Date   `json:"receivedOn,omitempty" nullable:"true" format:"date" maxLength:"10"`
}
type AidProgress struct {
	AidMilestones
	ExpectedNISN *string `json:"expectedNisn,omitempty" nullable:"true" minLength:"10" maxLength:"10" pattern:"^[0-9]{10}$" doc:"Checked identity from the official-result preview. Required for imports; omitted for manual edits."`
}
type AidProposal struct {
	StudentID value.ID `json:"studentId" format:"uuid" maxLength:"36"`
	Source    string   `json:"source" enum:"kemendikdasmen,kemenag"`
	Period    string   `json:"period" minLength:"1" maxLength:"50" pattern:"^[^\\x00-\\x1f]*$"`
	AidMilestones
}
type AidRecord struct {
	AidProposal
	ID      value.ID `json:"id" format:"uuid" maxLength:"36"`
	Name    string   `json:"name" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$"`
	NISN    string   `json:"nisn" maxLength:"10" pattern:"^([0-9]{10})?$"`
	Version int32    `json:"version" minimum:"1" maximum:"2147483647"`
}

func (*AidRecord) TransformSchema(_ huma.Registry, schema *huma.Schema) *huma.Schema {
	for _, field := range []string{"decidedOn", "amount", "activeOn", "receivedOn"} {
		property := *schema.Properties[field]
		property.Nullable = false
		schema.Properties[field] = &property
	}
	return schema
}

type AidList struct {
	Items      []AidRecord `json:"items" maxItems:"100"`
	NextCursor *string     `json:"nextCursor,omitempty" maxLength:"36" pattern:"^[0-9a-f-]*$" nullable:"false"`
}
type addAidInput struct {
	app.OnceKey
	Body AidProposal
}
type saveAidInput struct {
	ID value.ID `path:"aidId" format:"uuid" maxLength:"36" doc:"Aid record ID."`
	app.ReadVersion
	Body AidProgress
}

func (h Handler) aidContracts(c app.Contracts) {
	app.Handle[Page, app.PrivateBody[AidList]](c, "unit", "affairs.aid.read", huma.Operation{
		OperationID: "listAidRecords", Method: "GET", Path: "/aid", Summary: "List confidential aid records", Description: "Operators and principals only. " + reads + ".",
	}, h.listAid)
	app.Handle[addAidInput, app.CreatedBody[AidRecord]](c, "unit", "affairs.aid.update", huma.Operation{
		OperationID: "createAidRecord", Method: "POST", Path: "/aid", Summary: "Record an aid proposal", DefaultStatus: 201, RequestBody: form("Proposal and any reported milestones."), Description: writes + ", idempotency-key-reused.", Errors: []int{409},
	}, h.addAid)
	app.Handle[saveAidInput, app.PrivateBody[AidRecord]](c, "unit", "affairs.aid.update", huma.Operation{
		OperationID: "updateAidRecord", Method: "PUT", Path: "/aid/{aidId}", Summary: "Record reported aid milestones", RequestBody: form("All known dates and the official decision."), Description: changes + ", aid-identity-changed.", Errors: []int{409, 412, 428},
	}, h.saveAid)
}

func aidProgress(a domain.AidRecord) AidMilestones {
	return AidMilestones{Ground: a.Ground, ProposedOn: a.ProposedOn, Decision: a.Decision, DecidedOn: a.DecidedOn, Amount: a.Amount, ActiveOn: a.ActiveOn, ReceivedOn: a.Receipt}
}

func aid(f AidMilestones) domain.AidRecord {
	return domain.AidRecord{Ground: f.Ground, ProposedOn: f.ProposedOn, Decision: f.Decision, DecidedOn: f.DecidedOn, Amount: f.Amount, ActiveOn: f.ActiveOn, Receipt: f.ReceivedOn}
}

func aidBody(a application.Aided) AidRecord {
	return AidRecord{AidProposal: AidProposal{StudentID: a.Student, Source: a.Source, Period: a.Period, AidMilestones: aidProgress(a.AidRecord)},
		ID: a.ID, Name: a.Pupil.Name, NISN: a.Pupil.NISN, Version: a.Version}
}

func (h Handler) listAid(ctx context.Context, in *Page) (*app.PrivateBody[AidList], error) {
	return private(ctx, h, func() (application.AidPage, error) { return h.service.AidRecords(ctx, in.Cursor, in.Limit) }, nobody, unnamed(func(p application.AidPage) AidList {
		out := AidList{Items: each(p.Items, aidBody)}
		if p.More {
			out.NextCursor = new(p.Items[len(p.Items)-1].ID.String())
		}
		return out
	}))
}

func (h Handler) addAid(ctx context.Context, in *addAidInput) (*app.CreatedBody[AidRecord], error) {
	next := aid(in.Body.AidMilestones)
	next.Student, next.Source, next.Period = in.Body.StudentID, in.Body.Source, in.Body.Period
	return created(ctx, h, in.Key, in.Body, func(once value.Submission) (application.Aided, bool, error) {
		return h.service.AddAidRecord(ctx, once, next)
	}, nobody, unnamed(aidBody))
}

func (h Handler) saveAid(ctx context.Context, in *saveAidInput) (*app.PrivateBody[AidRecord], error) {
	next := aid(in.Body.AidMilestones)
	next.ID = in.ID
	return private(ctx, h, func() (application.Aided, error) {
		return h.service.SaveAidRecord(ctx, in.Version(), next, in.Body.ExpectedNISN)
	}, nobody, unnamed(aidBody))
}
