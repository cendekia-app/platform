package http

import (
	"context"

	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/hr/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/hr/internal/domain"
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
		OperationID: "getStaffChart", Method: "GET", Path: "/chart", Summary: "Lihat struktur organisasi pada satu tanggal", Description: "The read is audited. " + reads + ".", Errors: []int{404, 409},
	}, h.chart)
	app.Handle[credentialsInput, app.PrivateBody[StaffCredentials]](c, "unit", "hr.credential.read", huma.Operation{
		OperationID: "getStaffCredentials", Method: "GET", Path: "/credentials", Summary: "Lihat riwayat atasan dan nomor BPJS yang disamarkan", Description: "The read is audited. " + reads + ".", Errors: []int{404, 409},
	}, h.credentials)
	app.Handle[numberInput, app.PrivateBody[StaffNumber]](c, "unit", "hr.credential.read", huma.Operation{
		OperationID: "readStaffNumber", Method: "GET", Path: "/credentials/{recordId}", Summary: "Lihat satu nomor BPJS secara lengkap", Description: "The read is audited. " + reads + ".", Errors: []int{404, 409},
	}, h.number)
	app.Handle[credentialInput, app.PrivateBody[StaffCredential]](c, "unit", "hr.employee.update", huma.Operation{
		OperationID: "saveStaffCredential", Method: "PUT", Path: "/employees/{staffId}/credentials", Summary: "Simpan atasan atau kepesertaan BPJS", Description: "Use version 1 for a new period. " + changes + ", hr-period-conflict, hr-circle.", RequestBody: form("Period with a superior or a membership number."), Errors: []int{404, 409, 412, 428},
	}, h.saveCredential)
}

func (h Handler) chart(ctx context.Context, in *chartInput) (*app.PrivateBody[StaffChart], error) {
	return private(h, func() ([]application.ChartRow, error) { return h.service.Chart(ctx, in.On) }, func(rows []application.ChartRow) StaffChart {
		out := StaffChart{Items: make([]StaffChartRow, len(rows))}
		for i, r := range rows {
			out.Items[i] = StaffChartRow{StaffID: r.ID, Name: r.Name, Positions: r.Positions, SuperiorID: filled(r.SuperiorID)}
		}
		return out
	})
}

func credential(r domain.Credential) StaffCredential {
	out := StaffCredential{ID: r.ID, Version: r.Version, CredentialPeriod: CredentialPeriod{Kind: r.Kind, StartsOn: r.StartsOn, EndsOn: filled(r.EndsOn), SuperiorID: filled(r.SuperiorID)}}
	if r.LastFour != "" {
		out.Masked = filled("****" + r.LastFour)
	}
	return out
}

func (h Handler) credentials(ctx context.Context, in *credentialsInput) (*app.PrivateBody[StaffCredentials], error) {
	return private(h, func() (application.CredentialFile, error) { return h.service.Credentials(ctx, in.StaffID) }, func(f application.CredentialFile) StaffCredentials {
		out := StaffCredentials{Items: make([]StaffCredential, len(f.Items))}
		if f.Employment.Version > 0 {
			out.Education = filled(f.Employment.Education)
			out.Certified = &f.Employment.Certified
		}
		for i, r := range f.Items {
			out.Items[i] = credential(r)
			out.Items[i].SuperiorName = filled(f.Names[r.SuperiorID])
		}
		return out
	})
}

func (h Handler) number(ctx context.Context, in *numberInput) (*app.PrivateBody[StaffNumber], error) {
	return private(h, func() (string, error) { return h.service.Number(ctx, in.ID) }, func(n string) StaffNumber { return StaffNumber{Number: n} })
}

func (h Handler) saveCredential(ctx context.Context, in *credentialInput) (*app.PrivateBody[StaffCredential], error) {
	return private(h, func() (domain.Credential, error) {
		f := in.Body
		return h.service.SaveCredential(ctx, domain.Credential{Staff: in.ID, Kind: f.Kind, StartsOn: f.StartsOn, EndsOn: or(f.EndsOn), SuperiorID: or(f.SuperiorID), Version: in.Version()}, or(f.Number))
	}, credential)
}
