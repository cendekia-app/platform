package http

import (
	"context"

	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

type StaffChartRow struct {
	StaffID    value.ID  `json:"staffId" format:"uuid" maxLength:"36"`
	Name       string    `json:"name" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$"`
	Positions  []string  `json:"positions" maxItems:"50" maxLength:"100" pattern:"^[^\\x00-\\x1f]*$"`
	SuperiorID *value.ID `json:"superiorId,omitempty" format:"uuid" maxLength:"36"`
}
type StaffChart struct {
	Items []StaffChartRow `json:"items" maxItems:"2000"`
}
type CredentialPeriod struct {
	Kind       string      `json:"kind" enum:"superior,health,employment"`
	StartsOn   value.Date  `json:"startsOn" format:"date" maxLength:"10"`
	EndsOn     *value.Date `json:"endsOn,omitempty" format:"date" maxLength:"10"`
	SuperiorID *value.ID   `json:"superiorId,omitempty" format:"uuid" maxLength:"36"`
}
type StaffCredentialForm struct {
	CredentialPeriod
	Number *string `json:"number,omitempty" minLength:"5" maxLength:"32" pattern:"^[A-Za-z0-9]+$" doc:"Membership number. Omit to preserve the existing number."`
}
type StaffCredential struct {
	CredentialPeriod
	ID           value.ID `json:"id" format:"uuid" maxLength:"36"`
	SuperiorName *string  `json:"superiorName,omitempty" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$"`
	Masked       *string  `json:"masked,omitempty" maxLength:"8" pattern:"^[*]{4}[A-Za-z0-9]{4}$"`
	Version      int32    `json:"version" minimum:"1" maximum:"2147483647"`
}
type StaffCredentials struct {
	Items     []StaffCredential `json:"items" maxItems:"2000"`
	Education *string           `json:"education,omitempty" enum:"sma,diploma,s1,s2,s3"`
	Certified *bool             `json:"certified,omitempty" doc:"Absent without an employment record."`
}
type StaffNumber struct {
	Number string `json:"number" maxLength:"32" pattern:"^[A-Za-z0-9]+$"`
}
type chartInput struct {
	On value.Date `query:"on" required:"true" format:"date" maxLength:"10"`
}
type credentialsInput struct {
	StaffID value.ID `query:"staffId" format:"uuid" maxLength:"36" doc:"Defaults to the caller."`
}
type numberInput struct {
	ID value.ID `path:"recordId" format:"uuid" maxLength:"36"`
}
type credentialInput struct {
	StaffPath
	app.ReadVersion
	Body StaffCredentialForm
}

func (h Handler) credentialContracts(c app.Contracts) {
	app.Handle[chartInput, app.PrivateBody[StaffChart]](c, "unit", "hr.employee.read", huma.Operation{
		OperationID: "getStaffChart", Method: "GET", Path: "/chart", Summary: "List reporting lines on one day", Description: "The read is audited. " + reads + ".", Errors: []int{404, 409},
	}, func(context.Context, *chartInput) (*app.PrivateBody[StaffChart], error) { return nil, errNoDatabase })
	app.Handle[credentialsInput, app.PrivateBody[StaffCredentials]](c, "unit", "hr.credential.read", huma.Operation{
		OperationID: "getStaffCredentials", Method: "GET", Path: "/credentials", Summary: "Read dated reporting lines and masked BPJS memberships", Description: "The read is audited. " + reads + ".", Errors: []int{404, 409},
	}, func(context.Context, *credentialsInput) (*app.PrivateBody[StaffCredentials], error) {
		return nil, errNoDatabase
	})
	app.Handle[numberInput, app.PrivateBody[StaffNumber]](c, "unit", "hr.credential.read", huma.Operation{
		OperationID: "readStaffNumber", Method: "GET", Path: "/credentials/{recordId}", Summary: "Reveal one BPJS membership number", Description: "The read is audited. " + reads + ".", Errors: []int{404, 409},
	}, func(context.Context, *numberInput) (*app.PrivateBody[StaffNumber], error) { return nil, errNoDatabase })
	app.Handle[credentialInput, app.PrivateBody[StaffCredential]](c, "unit", "hr.employee.update", huma.Operation{
		OperationID: "saveStaffCredential", Method: "PUT", Path: "/employees/{staffId}/credentials", Summary: "Save a dated reporting line or BPJS membership", Description: "Use version 1 for a new period. " + changes + ", hr-period-conflict, hr-circle.", RequestBody: form("Period with a superior or a membership number."), Errors: []int{404, 409, 412, 428},
	}, func(context.Context, *credentialInput) (*app.PrivateBody[StaffCredential], error) {
		return nil, errNoDatabase
	})
}
