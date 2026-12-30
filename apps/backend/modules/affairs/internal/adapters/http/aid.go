package http

import (
	"context"

	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

type AidProgress struct {
	Ground     string        `json:"ground" minLength:"1" maxLength:"160" pattern:"^[^\\x00-\\x1f]*$"`
	ProposedOn value.Date    `json:"proposedOn" format:"date" maxLength:"10"`
	Decision   string        `json:"decision" enum:"pending,awarded,declined"`
	DecidedOn  *value.Date   `json:"decidedOn,omitempty" nullable:"false" format:"date" maxLength:"10"`
	Amount     *value.Rupiah `json:"amount,omitempty" nullable:"false" format:"int64" minimum:"1" maximum:"9007199254740991"`
	ActiveOn   *value.Date   `json:"activeOn,omitempty" nullable:"false" format:"date" maxLength:"10"`
	ReceivedOn *value.Date   `json:"receivedOn,omitempty" nullable:"false" format:"date" maxLength:"10"`
}
type AidProposal struct {
	StudentID value.ID `json:"studentId" format:"uuid" maxLength:"36"`
	Source    string   `json:"source" enum:"kemendikdasmen,kemenag"`
	Period    string   `json:"period" minLength:"1" maxLength:"50" pattern:"^[^\\x00-\\x1f]*$"`
	AidProgress
}
type AidRecord struct {
	AidProposal
	ID      value.ID `json:"id" format:"uuid" maxLength:"36"`
	Name    string   `json:"name" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$"`
	NISN    string   `json:"nisn" maxLength:"10" pattern:"^([0-9]{10})?$"`
	Version int32    `json:"version" minimum:"1" maximum:"2147483647"`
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
		OperationID: "updateAidRecord", Method: "PUT", Path: "/aid/{aidId}", Summary: "Record reported aid milestones", RequestBody: form("All known dates and the official decision."), Description: changes + ".", Errors: []int{409, 412, 428},
	}, h.saveAid)
}

func (h Handler) listAid(context.Context, *Page) (*app.PrivateBody[AidList], error) {
	return nil, errNoDatabase
}
func (h Handler) addAid(context.Context, *addAidInput) (*app.CreatedBody[AidRecord], error) {
	return nil, errNoDatabase
}
func (h Handler) saveAid(context.Context, *saveAidInput) (*app.PrivateBody[AidRecord], error) {
	return nil, errNoDatabase
}
