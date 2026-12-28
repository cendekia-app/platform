package http

import (
	"context"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/org/internal/domain"
)

// FeeAuthorityRequest is what a signed decree lets the unit collect.
type FeeAuthorityRequest struct {
	Ownership       string     `json:"ownership" enum:"public,private" doc:"Who runs the unit."`
	EducationStream string     `json:"educationStream" enum:"sekolah,madrasah" doc:"Which ministry's rules apply."`
	AllowedFeeKinds []string   `json:"allowedFeeKinds" enum:"spp,admission,reenrolment,activity" minItems:"0" maxItems:"4" uniqueItems:"true" nullable:"false" doc:"Compulsory fees the decree allows; always empty for a public unit."`
	AcceptVoluntary bool       `json:"acceptVoluntary" doc:"The unit may receive voluntary contributions."`
	ReliefApproved  bool       `json:"reliefApproved" doc:"The decree sets a relief scheme."`
	CustodyApproved bool       `json:"custodyApproved" doc:"The split between fee cash and other cash is approved."`
	OpeningApproved bool       `json:"openingApproved" doc:"Arrears from the old book may be brought in."`
	ValidFrom       value.Date `json:"validFrom" format:"date" maxLength:"10" example:"2026-07-01"`
	ValidThrough    value.Date `json:"validThrough" format:"date" maxLength:"10" example:"2027-06-30"`
	Issuer          string     `json:"issuer" minLength:"3" maxLength:"160" pattern:"^[^\\x00-\\x1f]*$" doc:"Who signed the decree." example:"Pengurus yayasan"`
	DecreeNumber    string     `json:"decreeNumber" minLength:"1" maxLength:"100" pattern:"^[^\\x00-\\x1f]*$" example:"012/SK/VI/2026"`
	DecreedOn       value.Date `json:"decreedOn" format:"date" maxLength:"10" example:"2026-06-20"`
	Jurisdiction    string     `json:"jurisdiction" minLength:"3" maxLength:"160" pattern:"^[^\\x00-\\x1f]*$" doc:"The local rule or office the decree was checked against." example:"Dinas Pendidikan Kota Bandung"`
}

// SchemaDescription describes the type in the OpenAPI document.
func (FeeAuthorityRequest) SchemaDescription() string {
	return "What a signed decree lets one unit collect."
}

// FeeAuthorityDecision approves, rejects or stops a rule.
type FeeAuthorityDecision struct {
	Decision string `json:"decision" enum:"approve,reject,revoke" doc:"Revoke stops an approved rule at once."`
	Note     string `json:"note" minLength:"3" maxLength:"500" pattern:"^[^\\x00-\\x1f]*$" doc:"Why, for the audit trail."`
}

// SchemaDescription describes the type in the OpenAPI document.
func (FeeAuthorityDecision) SchemaDescription() string {
	return "One member of staff's decision on a fee rule."
}

// FeeAuthority is one revision of a unit's fee rule.
type FeeAuthority struct {
	ID       value.ID `json:"id" format:"uuid" maxLength:"36"`
	UnitID   value.ID `json:"unitId" format:"uuid" maxLength:"36"`
	Revision int32    `json:"revision" minimum:"1" maximum:"2147483647"`
	FeeAuthorityRequest
	Status       string     `json:"status" enum:"proposed,approved,rejected,revoked"`
	ProposedAt   time.Time  `json:"proposedAt" format:"date-time" maxLength:"40"`
	ProposedByMe bool       `json:"proposedByMe" doc:"The caller proposed it, so another member of staff approves it."`
	DecidedAt    *time.Time `json:"decidedAt,omitempty" format:"date-time" maxLength:"40" nullable:"false"`
	Note         *string    `json:"note,omitempty" minLength:"1" maxLength:"500" pattern:"^[^\\x00-\\x1f]*$" nullable:"false"`
	Version      int32      `json:"version" minimum:"1" maximum:"2147483647"`
}

// SchemaDescription describes the type in the OpenAPI document.
func (FeeAuthority) SchemaDescription() string {
	return "One revision of the rule that lets a unit collect fees."
}

// FeeAuthorityList is a unit's rules, newest first.
type FeeAuthorityList struct {
	Items []FeeAuthority `json:"items" minItems:"0" maxItems:"50" nullable:"false"`
}

// SchemaDescription describes the type in the OpenAPI document.
func (FeeAuthorityList) SchemaDescription() string {
	return "A unit's fee rules, newest first."
}

type listFeeAuthoritiesInput struct {
	UnitID value.ID `path:"unitId" format:"uuid" maxLength:"36" doc:"Unit ID."`
}

type proposeFeeAuthorityInput struct {
	Source writeSource
	UnitID value.ID `path:"unitId" format:"uuid" maxLength:"36" doc:"Unit ID."`
	CreationHeaders
	Body FeeAuthorityRequest
}

type decideFeeAuthorityInput struct {
	Source      writeSource
	UnitID      value.ID `path:"unitId" format:"uuid" maxLength:"36" doc:"Unit ID."`
	AuthorityID value.ID `path:"authorityId" format:"uuid" maxLength:"36" doc:"Fee authority ID."`
	VersionHeaders
	Body FeeAuthorityDecision
}

func registerFeeAuthorities(c app.Contracts, h structureHandlers) {
	app.Handle[listFeeAuthoritiesInput, result[FeeAuthorityList]](c, "console", "org.fee_authority.read", huma.Operation{
		OperationID: "listFeeAuthorities", Method: "GET", Path: "/console/units/{unitId}/fee-authorities",
		Summary: "List fee authorities", Description: "The unit's fee rules, newest first.",
	}, h.listFeeAuthorities)
	app.Handle[proposeFeeAuthorityInput, created[FeeAuthority]](c, "console", "org.fee_authority.propose", huma.Operation{
		OperationID: "proposeFeeAuthority", Method: "POST", Path: "/console/units/{unitId}/fee-authorities",
		Summary: "Propose fee authority", Description: "Record a signed decree. It takes effect after another member of staff approves it. Problems: fee-authority-pending.",
		Errors: []int{409}, DefaultStatus: 201,
		RequestBody: &huma.RequestBody{Description: "What the decree allows."},
	}, h.proposeFeeAuthority)
	app.Handle[decideFeeAuthorityInput, result[FeeAuthority]](c, "console", "org.fee_authority.decide", huma.Operation{
		OperationID: "decideFeeAuthority", Method: "POST", Path: "/console/units/{unitId}/fee-authorities/{authorityId}/decide",
		Summary: "Decide fee authority", Description: "Approve, reject or stop a rule. Problems: same-person-refused, fee-authority-decided, fee-authority-approval-off.",
		Errors:      []int{409, 412, 428},
		RequestBody: &huma.RequestBody{Description: "The decision and its reason."},
	}, h.decideFeeAuthority)
}

func feeAuthority(r domain.FeeAuthorityRecord, me value.ID) FeeAuthority {
	return FeeAuthority{
		ID: r.ID, UnitID: r.UnitID, Revision: r.Revision, Status: r.Status, ProposedAt: r.ProposedAt, ProposedByMe: r.ProposedBy == me,
		DecidedAt: r.DecidedAt, Note: r.Note, Version: r.Version,
		FeeAuthorityRequest: FeeAuthorityRequest{
			Ownership: r.Ownership, EducationStream: r.Stream, AllowedFeeKinds: r.Kinds, AcceptVoluntary: r.Voluntary, ReliefApproved: r.Relief,
			CustodyApproved: r.Custody, OpeningApproved: r.Opening, ValidFrom: r.From, ValidThrough: r.Through, Issuer: r.Issuer,
			DecreeNumber: r.DecreeNumber, DecreedOn: r.DecreedOn, Jurisdiction: r.Jurisdiction,
		},
	}
}

func (h structureHandlers) listFeeAuthorities(ctx context.Context, in *listFeeAuthoritiesInput) (*result[FeeAuthorityList], error) {
	ctx, me, err := h.caller(ctx, writeSource{})
	if err != nil {
		return nil, err
	}
	rows, err := h.store.FeeAuthorities(ctx, in.UnitID)
	if err != nil {
		return nil, structureProblem(err)
	}
	list := FeeAuthorityList{Items: make([]FeeAuthority, len(rows))}
	for i, r := range rows {
		list.Items[i] = feeAuthority(r, me)
	}
	return &result[FeeAuthorityList]{Body: list}, nil
}

func (h structureHandlers) proposeFeeAuthority(ctx context.Context, in *proposeFeeAuthorityInput) (*created[FeeAuthority], error) {
	ctx, me, err := h.caller(ctx, in.Source)
	if err != nil {
		return nil, err
	}
	b := in.Body
	r, replayed, err := h.store.ProposeFeeAuthority(ctx, me, in.Key, in.UnitID, domain.FeeRule{
		Ownership: b.Ownership, Stream: b.EducationStream, Kinds: b.AllowedFeeKinds, Voluntary: b.AcceptVoluntary, Relief: b.ReliefApproved,
		Custody: b.CustodyApproved, Opening: b.OpeningApproved, From: b.ValidFrom, Through: b.ValidThrough, Issuer: strings.TrimSpace(b.Issuer),
		DecreeNumber: strings.TrimSpace(b.DecreeNumber), Jurisdiction: strings.TrimSpace(b.Jurisdiction), DecreedOn: b.DecreedOn,
	})
	return first(r, replayed, err, func(r domain.FeeAuthorityRecord) FeeAuthority { return feeAuthority(r, me) })
}

func (h structureHandlers) decideFeeAuthority(ctx context.Context, in *decideFeeAuthorityInput) (*result[FeeAuthority], error) {
	ctx, me, err := h.caller(ctx, in.Source)
	if err != nil {
		return nil, err
	}
	r, err := h.store.DecideFeeAuthority(ctx, me, in.UnitID, in.AuthorityID, in.version(), in.Body.Decision, strings.TrimSpace(in.Body.Note))
	return answer(r, err, func(r domain.FeeAuthorityRecord) FeeAuthority { return feeAuthority(r, me) })
}
