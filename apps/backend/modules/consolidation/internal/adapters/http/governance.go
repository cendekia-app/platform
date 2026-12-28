package http

import (
	"cmp"
	"context"
	"errors"
	"slices"

	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/consolidation/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/consolidation/internal/domain"
)

type FoundationPaper struct {
	Number string      `json:"number" maxLength:"100" pattern:"^[^\\x00-\\x1f]*$"`
	On     *value.Date `json:"on,omitempty" format:"date" maxLength:"10"`
}

type FoundationMember struct {
	Organ    string      `json:"organ" enum:"patrons,management,supervisors" doc:"Pembina, Pengurus or Pengawas."`
	Name     string      `json:"name" minLength:"1" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$"`
	Position string      `json:"position" minLength:"1" maxLength:"100" pattern:"^[^\\x00-\\x1f]*$"`
	From     *value.Date `json:"from,omitempty" format:"date" maxLength:"10"`
	Until    *value.Date `json:"until,omitempty" format:"date" maxLength:"10" doc:"Last day of the term."`
}

type FoundationProfileForm struct {
	Deed      FoundationPaper    `json:"deed"`
	Decree    FoundationPaper    `json:"decree" doc:"Decision of the ministry that made the foundation a legal entity."`
	TaxNumber string             `json:"taxNumber" maxLength:"16" pattern:"^([0-9]{15,16})?$" doc:"NPWP, digits only."`
	Address   string             `json:"address" maxLength:"500" pattern:"^[^\\x00-\\x08\\x0b\\x0c\\x0e-\\x1f]*$"`
	Phone     string             `json:"phone" maxLength:"30" pattern:"^[0-9+() -]*$"`
	Email     string             `json:"email" maxLength:"200" pattern:"^([^@\\s]+@[^@\\s]+)?$"`
	Website   string             `json:"website" maxLength:"200" pattern:"^[^\\x00-\\x20]*$"`
	Members   []FoundationMember `json:"members" maxItems:"50" nullable:"false"`
}

type FoundationProfile struct {
	FoundationProfileForm
	Today   value.Date `json:"today" format:"date" maxLength:"10"`
	Version int32      `json:"version" minimum:"1" maximum:"2147483647"`
}

// GovernedUnit is a school or the office.
type GovernedUnit struct {
	ID   value.ID `json:"id" format:"uuid" maxLength:"36"`
	Name string   `json:"name" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$"`
}

type PolicyForm struct {
	Title    string     `json:"title" minLength:"1" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$"`
	Number   string     `json:"number" maxLength:"100" pattern:"^[^\\x00-\\x1f]*$" doc:"Empty when it has none."`
	Body     string     `json:"body" minLength:"1" maxLength:"20000" pattern:"^[^\\x00-\\x08\\x0b\\x0c\\x0e-\\x1f]*$"`
	StartsOn value.Date `json:"startsOn" format:"date" maxLength:"10"`
}

type PolicyReceipt struct {
	School      GovernedUnit `json:"school"`
	ConfirmedOn *value.Date  `json:"confirmedOn,omitempty" format:"date" maxLength:"10" doc:"Absent until its principal has read it."`
}

type FoundationPolicy struct {
	PolicyForm
	ID       value.ID        `json:"id" format:"uuid" maxLength:"36"`
	State    string          `json:"state" enum:"draft,issued,withdrawn"`
	IssuedOn *value.Date     `json:"issuedOn,omitempty" format:"date" maxLength:"10"`
	Reason   string          `json:"reason" maxLength:"500" pattern:"^[^\\x00-\\x08\\x0b\\x0c\\x0e-\\x1f]*$" doc:"Why it was withdrawn. Empty otherwise."`
	Receipts []PolicyReceipt `json:"receipts" maxItems:"500" nullable:"false" doc:"Every unit it went to for the office, only itself for a school."`
	Version  int32           `json:"version" minimum:"1" maximum:"2147483647"`
}

type FoundationPolicyList struct {
	Items   []FoundationPolicy `json:"items" maxItems:"200" nullable:"false" doc:"Newest first."`
	Schools []GovernedUnit     `json:"schools" maxItems:"500" nullable:"false" doc:"Whom this unit may send a policy to. Empty when it is not the office."`
	Office  bool               `json:"office" doc:"This unit is the office of the foundation."`
	Today   value.Date         `json:"today" format:"date" maxLength:"10"`
}

type PolicyIssue struct {
	SchoolIDs []value.ID `json:"schoolIds" format:"uuid" maxLength:"36" minItems:"1" maxItems:"500" nullable:"false"`
}

type GovernanceReason struct {
	Reason string `json:"reason" minLength:"1" maxLength:"500" pattern:"^[^\\x00-\\x08\\x0b\\x0c\\x0e-\\x1f]*$"`
}

type FoundationGovernance struct {
	Profile  *FoundationProfile `json:"profile,omitempty" doc:"Absent until the office wrote one."`
	Policies []FoundationPolicy `json:"policies" maxItems:"200" nullable:"false" doc:"Policies that were issued."`
	Audits   []FoundationAudit  `json:"audits" maxItems:"200" nullable:"false" doc:"Without findings that the school has not received."`
	Today    value.Date         `json:"today" format:"date" maxLength:"10"`
}

type PolicyPath struct {
	ID value.ID `path:"policyId" format:"uuid" maxLength:"36" doc:"Policy ID."`
}

type (
	saveProfileInput struct {
		app.ReadVersion
		Body FoundationProfileForm
	}
	addPolicyInput struct {
		app.OnceKey
		Body PolicyForm
	}
	savePolicyInput struct {
		PolicyPath
		app.ReadVersion
		Body PolicyForm
	}
	issuePolicyInput struct {
		PolicyPath
		app.ReadVersion
		Body PolicyIssue
	}
	withdrawPolicyInput struct {
		PolicyPath
		app.ReadVersion
		Body GovernanceReason
	}
	confirmPolicyInput struct {
		PolicyPath
		app.ReadVersion
	}
)

const (
	off     = "Problems: governance-off, governance-unavailable"
	creates = off + ", office-only, idempotency-key-reused"
	changes = off + ", office-only, version-conflict"

	readBoard     = "consolidation.governance.read"
	readProfile   = "consolidation.profile.read"
	writeProfile  = "consolidation.profile.update"
	readPolicies  = "consolidation.policies.read"
	writePolicy   = "consolidation.policies.create"
	publishPolicy = "consolidation.policies.publish"
	confirmPolicy = "consolidation.policies.confirm"
)

var (
	conflict  = []int{409}
	conflicts = []int{409, 412, 428}
)

func form(what string) *huma.RequestBody { return &huma.RequestBody{Description: what} }

func (h Handler) governanceContracts(c app.Contracts) {
	app.Handle[foundationInput, app.PrivateBody[FoundationGovernance]](c, "foundation", readBoard, huma.Operation{
		OperationID: "getFoundationGovernance", Method: "GET", Path: "/foundation/governance", Summary: "Read the profile, policies and audits of a foundation", Description: "Problems: governance-unavailable.",
	}, h.board)
	app.Handle[struct{}, app.PrivateBody[FoundationProfile]](c, "unit", readProfile, huma.Operation{
		OperationID: "getFoundationProfile", Method: "GET", Path: "/profile", Summary: "Read the profile in the office", Description: "A profile nobody wrote is empty at version 1. " + off + ", office-only.", Errors: conflict,
	}, h.profile)
	app.Handle[saveProfileInput, app.PrivateBody[FoundationProfile]](c, "unit", writeProfile, huma.Operation{
		OperationID: "saveFoundationProfile", Method: "PUT", Path: "/profile", Summary: "Write the profile of the foundation", RequestBody: form("The whole profile."), Errors: conflicts, Description: changes + ".",
	}, h.saveProfile)
	app.Handle[struct{}, app.PrivateBody[FoundationPolicyList]](c, "unit", readPolicies, huma.Operation{
		OperationID: "listFoundationPolicies", Method: "GET", Path: "/policies", Summary: "List policies of the foundation", Description: "The office reads all of them, a school those it received. " + off + ".",
	}, h.policies)
	app.Handle[addPolicyInput, app.CreatedBody[FoundationPolicy]](c, "unit", writePolicy, huma.Operation{
		OperationID: "createFoundationPolicy", Method: "POST", Path: "/policies", Summary: "Write a policy", DefaultStatus: 201, RequestBody: form("The whole policy."), Errors: conflict, Description: "It is a draft that no school sees. " + creates + ".",
	}, h.addPolicy)
	app.Handle[savePolicyInput, app.PrivateBody[FoundationPolicy]](c, "unit", writePolicy, huma.Operation{
		OperationID: "updateFoundationPolicy", Method: "PUT", Path: "/policies/{policyId}", Summary: "Change a draft", RequestBody: form("The whole policy."), Errors: conflicts, Description: changes + ", policy-issued.",
	}, h.savePolicy)
	app.Handle[issuePolicyInput, app.PrivateBody[FoundationPolicy]](c, "unit", publishPolicy, huma.Operation{
		OperationID: "issueFoundationPolicy", Method: "POST", Path: "/policies/{policyId}/issue", Summary: "Send a policy to schools", DefaultStatus: 200, RequestBody: form("The schools that follow it."), Errors: conflicts, Description: "Its text never changes after this. " + changes + ", policy-issued.",
	}, h.issuePolicy)
	app.Handle[withdrawPolicyInput, app.PrivateBody[FoundationPolicy]](c, "unit", publishPolicy, huma.Operation{
		OperationID: "withdrawFoundationPolicy", Method: "POST", Path: "/policies/{policyId}/withdraw", Summary: "Withdraw a policy or drop a draft", DefaultStatus: 200, RequestBody: form("Why."), Errors: conflicts, Description: changes + ", policy-closed.",
	}, h.withdrawPolicy)
	app.Handle[confirmPolicyInput, app.PrivateBody[FoundationPolicy]](c, "unit", confirmPolicy, huma.Operation{
		OperationID: "confirmFoundationPolicy", Method: "POST", Path: "/policies/{policyId}/confirm", Summary: "Say that the school has read a policy", DefaultStatus: 200, Errors: conflicts, Description: "Doing it again changes nothing. " + off + ", version-conflict, policy-closed.",
	}, h.confirmPolicy)
}

// known maps what the rules refuse to what a person reads.
var known = map[error]*app.ProblemDetails{
	domain.ErrOff:          app.Refusal(403, "governance-off", "Tata kelola yayasan belum dibuka untuk lembaga ini"),
	domain.ErrNotFound:     app.Refusal(404, "not-found", "Data tidak ditemukan"),
	domain.ErrNotOffice:    app.Refusal(409, "office-only", "Hanya kantor yayasan yang bisa mengubah ini"),
	domain.ErrPolicyIssued: app.Refusal(409, "policy-issued", "Kebijakan ini sudah diterbitkan. Muat ulang halaman"),
	domain.ErrPolicyClosed: app.Refusal(409, "policy-closed", "Kebijakan ini sudah dicabut"),
	domain.ErrAuditClosed:  app.Refusal(409, "audit-closed", "Audit ini sudah ditutup"),
	domain.ErrFindingsOpen: app.Refusal(409, "findings-open", "Masih ada temuan yang belum selesai"),
	domain.ErrFindingMoved: app.Refusal(409, "finding-moved", "Status temuan sudah berubah. Muat ulang halaman"),
	domain.ErrKeyReused:    app.Refusal(422, "idempotency-key-reused", "Permintaan ini sudah dipakai untuk isian lain"),
	domain.ErrUnavailable:  app.Refusal(503, "governance-unavailable", "Data tata kelola belum bisa diperiksa"),
}

func problem(err error) error {
	var version *domain.VersionError
	var field *domain.FieldError
	switch {
	case errors.As(err, &version):
		return app.StaleVersion(version.Current)
	case errors.As(err, &field):
		return app.FieldProblem(field.Field, field.Message)
	}
	for reason, p := range known {
		if errors.Is(err, reason) {
			copied := *p
			return &copied
		}
	}
	return app.Failure(503, "Data tata kelola belum bisa diproses", err)
}

func private[D, T any](h Handler, run func() (D, error), show func(D) T) (*app.PrivateBody[T], error) {
	if h.governance == nil {
		return nil, errNoDatabase
	}
	out, err := run()
	if err != nil {
		return nil, problem(err)
	}
	return app.Private(show(out)), nil
}

func created[D, T any](h Handler, run func() (D, bool, error), show func(D) T) (*app.CreatedBody[T], error) {
	if h.governance == nil {
		return nil, errNoDatabase
	}
	out, replay, err := run()
	if err != nil {
		return nil, problem(err)
	}
	return app.Created(show(out), replay), nil
}

func each[D, T any](rows []D, show func(D) T) []T {
	out := make([]T, len(rows))
	for i, r := range rows {
		out[i] = show(r)
	}
	return out
}

func unitBody(u application.Unit) GovernedUnit { return GovernedUnit{ID: u.ID, Name: u.Name} }

func unitBodies(units []application.Unit) []GovernedUnit {
	out := each(units, unitBody)
	slices.SortFunc(out, func(a, b GovernedUnit) int { return cmp.Compare(a.Name, b.Name) })
	return out
}

func profileBody(v application.ProfileView) FoundationProfile {
	p := v.Profile
	return FoundationProfile{Today: v.Today, Version: max(1, p.Version), FoundationProfileForm: FoundationProfileForm{
		Deed: FoundationPaper(p.Deed), Decree: FoundationPaper(p.Decree), TaxNumber: p.TaxNumber, Address: p.Address, Phone: p.Phone, Email: p.Email, Website: p.Website,
		Members: each(p.Members, func(m domain.Member) FoundationMember {
			return FoundationMember{Organ: string(m.Organ), Name: m.Name, Position: m.Position, From: m.From, Until: m.Until}
		}),
	}}
}

func profileOf(b FoundationProfileForm) domain.Profile {
	return domain.Profile{
		Deed: domain.Paper(b.Deed), Decree: domain.Paper(b.Decree), TaxNumber: b.TaxNumber, Address: b.Address, Phone: b.Phone, Email: b.Email, Website: b.Website,
		Members: each(b.Members, func(m FoundationMember) domain.Member {
			return domain.Member{Organ: domain.Organ(m.Organ), Name: m.Name, Position: m.Position, From: m.From, Until: m.Until}
		}),
	}
}

func policyBody(v application.PolicyView) FoundationPolicy {
	out := FoundationPolicy{PolicyForm: PolicyForm(v.PolicyText), ID: v.ID, State: string(v.State), IssuedOn: v.IssuedOn, Reason: v.Reason, Version: v.Version,
		Receipts: each(v.Receipts, func(r domain.Receipt) PolicyReceipt {
			return PolicyReceipt{School: GovernedUnit{ID: r.School, Name: v.Schools[r.School].Name}, ConfirmedOn: r.ConfirmedOn}
		})}
	slices.SortFunc(out.Receipts, func(a, b PolicyReceipt) int { return cmp.Compare(a.School.Name, b.School.Name) })
	return out
}

func (h Handler) board(ctx context.Context, _ *foundationInput) (*app.PrivateBody[FoundationGovernance], error) {
	return private(h, func() (application.Board, error) { return h.governance.Board(ctx) }, func(b application.Board) FoundationGovernance {
		out := FoundationGovernance{Policies: each(b.Policies, policyBody), Audits: each(b.Audits, auditBody), Today: b.Today}
		if b.Profile != nil {
			out.Profile = new(profileBody(application.ProfileView{Profile: *b.Profile, Today: b.Today}))
		}
		return out
	})
}

func (h Handler) profile(ctx context.Context, _ *struct{}) (*app.PrivateBody[FoundationProfile], error) {
	return private(h, func() (application.ProfileView, error) { return h.governance.Profile(ctx) }, profileBody)
}

func (h Handler) saveProfile(ctx context.Context, in *saveProfileInput) (*app.PrivateBody[FoundationProfile], error) {
	return private(h, func() (application.ProfileView, error) {
		return h.governance.SaveProfile(ctx, in.Version(), profileOf(in.Body))
	}, profileBody)
}

func (h Handler) policies(ctx context.Context, _ *struct{}) (*app.PrivateBody[FoundationPolicyList], error) {
	return private(h, func() (application.PolicyPage, error) { return h.governance.Policies(ctx) }, func(p application.PolicyPage) FoundationPolicyList {
		return FoundationPolicyList{Items: each(p.Items, policyBody), Schools: unitBodies(p.Schools), Office: p.Me.Office, Today: p.Me.Today}
	})
}

func (h Handler) addPolicy(ctx context.Context, in *addPolicyInput) (*app.CreatedBody[FoundationPolicy], error) {
	return created(h, func() (application.PolicyView, bool, error) {
		return h.governance.AddPolicy(ctx, in.Key, domain.PolicyText(in.Body))
	}, policyBody)
}

func (h Handler) savePolicy(ctx context.Context, in *savePolicyInput) (*app.PrivateBody[FoundationPolicy], error) {
	return private(h, func() (application.PolicyView, error) {
		return h.governance.ChangePolicy(ctx, in.ID, in.Version(), domain.PolicyText(in.Body))
	}, policyBody)
}

func (h Handler) issuePolicy(ctx context.Context, in *issuePolicyInput) (*app.PrivateBody[FoundationPolicy], error) {
	return private(h, func() (application.PolicyView, error) {
		return h.governance.IssuePolicy(ctx, in.ID, in.Version(), in.Body.SchoolIDs)
	}, policyBody)
}

func (h Handler) withdrawPolicy(ctx context.Context, in *withdrawPolicyInput) (*app.PrivateBody[FoundationPolicy], error) {
	return private(h, func() (application.PolicyView, error) {
		return h.governance.WithdrawPolicy(ctx, in.ID, in.Version(), in.Body.Reason)
	}, policyBody)
}

func (h Handler) confirmPolicy(ctx context.Context, in *confirmPolicyInput) (*app.PrivateBody[FoundationPolicy], error) {
	return private(h, func() (application.PolicyView, error) {
		return h.governance.ConfirmPolicy(ctx, in.ID, in.Version())
	}, policyBody)
}
