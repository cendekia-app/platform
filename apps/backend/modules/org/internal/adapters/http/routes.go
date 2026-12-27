package http

import (
	"context"
	"net/url"

	"github.com/cendekia-app/platform/apps/backend/modules/access"

	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

type PageParams struct {
	Limit  int32  `query:"limit" minimum:"1" maximum:"200" default:"50" doc:"Maximum records per page."`
	Cursor string `query:"cursor" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$" doc:"Opaque token returned by the previous page."`
}

type VersionHeaders struct {
	IfMatch string `header:"If-Match" required:"true" maxLength:"12" pattern:"^\"([1-9][0-9]{0,8}|1[0-9]{9}|20[0-9]{8}|21[0-3][0-9]{7}|214[0-6][0-9]{6}|2147[0-3][0-9]{5}|21474[0-7][0-9]{4}|214748[0-2][0-9]{3}|2147483[0-5][0-9]{2}|21474836[0-3][0-9]|214748364[0-7])\"$" doc:"Quoted record version, 1 to 2147483647."`
}

// Resolve distinguishes an absent version from an invalid version.
func (v *VersionHeaders) Resolve(_ huma.Context) []error {
	if v.IfMatch == "" {
		return []error{huma.Error428PreconditionRequired("Versi data diperlukan")}
	}
	return nil
}

type letterheadInput struct {
	Accept string `header:"Accept" required:"true" enum:"application/pdf" doc:"The preview is only available as a PDF."`
}

type previewOutput struct {
	Body func(huma.Context)
}

type CreationHeaders struct {
	Key string `header:"Idempotency-Key" required:"true" minLength:"1" maxLength:"64" pattern:"^[A-Za-z0-9_-]+$" doc:"One unique key per submission. Reuse it for retries."`
}
type result[T any] struct{ Body T }

type listMyUnitsInput struct {
	Limit  int32  `query:"limit" minimum:"1" maximum:"200" default:"200" doc:"Maximum records per page."`
	Cursor string `query:"cursor" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$" doc:"Opaque token returned by the previous page."`
}

type updateUnitProfileInput struct {
	Source writeSource
	VersionHeaders
	Body UpdateUnitProfileRequest
}

type listOfficialAppointmentsInput struct {
	PageParams
	Position         string `query:"position" enum:"principal,treasurer" doc:"Only appointments for this position."`
	On               string `query:"on" format:"date" maxLength:"10" doc:"Appointments in effect on this school date."`
	IncludeCancelled bool   `query:"includeCancelled" default:"false" doc:"Include cancelled appointments."`
}

type createOfficialAppointmentInput struct {
	Source writeSource
	CreationHeaders
	Body CreateOfficialAppointmentRequest
}

type updateOfficialAppointmentInput struct {
	Source        writeSource
	AppointmentID value.ID `path:"appointmentId" format:"uuid" maxLength:"36" doc:"Appointment to change."`
	VersionHeaders
	Body UpdateOfficialAppointmentRequest
}

type cancelOfficialAppointmentInput struct {
	Source        writeSource
	AppointmentID value.ID `path:"appointmentId" format:"uuid" maxLength:"36" doc:"Appointment to change."`
	VersionHeaders
}

type listFoundationUnitsInput struct {
	PageParams
	FoundationID string `header:"X-Foundation-ID" format:"uuid" required:"true" maxLength:"36" doc:"Foundation whose member units are listed."`
}

type listFoundationsInput struct {
	PageParams
	Q string `query:"q" minLength:"2" maxLength:"100" pattern:"^[^\\x00-\\x1f]*$" doc:"Search for a foundation by name."`
}

// Resolve checks the URL because Huma skips ?q=, reads bare ?q as "true" and
// drops a malformed pair such as ?q=%ZZ.
func (*listFoundationsInput) Resolve(ctx huma.Context) []error {
	u := ctx.URL()
	query, err := url.ParseQuery(u.RawQuery)
	if err != nil {
		return []error{&huma.ErrorDetail{Location: "query.q", Message: "Kata kunci pencarian tidak valid"}}
	}
	if query.Has("q") && query.Get("q") == "" {
		return []error{&huma.ErrorDetail{Location: "query.q", Message: "Masukkan minimal dua karakter"}}
	}
	return nil
}

type createFoundationInput struct {
	Source writeSource
	CreationHeaders
	Body CreateFoundationRequest
}

type getFoundationInput struct {
	FoundationID value.ID `path:"foundationId" format:"uuid" maxLength:"36" doc:"Foundation ID."`
}

type updateFoundationInput struct {
	Source       writeSource
	FoundationID value.ID `path:"foundationId" format:"uuid" maxLength:"36" doc:"Foundation ID."`
	VersionHeaders
	Body UpdateNameRequest
}

type listInstitutionsInput struct {
	PageParams
	FoundationID string `query:"foundationId" required:"true" format:"uuid" maxLength:"36" doc:"Foundation ID."`
}

type createInstitutionInput struct {
	Source writeSource
	CreationHeaders
	Body CreateInstitutionRequest
}

type updateInstitutionInput struct {
	Source        writeSource
	InstitutionID value.ID `path:"institutionId" format:"uuid" maxLength:"36" doc:"Institution ID."`
	VersionHeaders
	Body UpdateNameRequest
}

type listConsoleUnitsInput struct {
	PageParams
	FoundationID  string `query:"foundationId" required:"true" format:"uuid" maxLength:"36" doc:"Foundation ID."`
	InstitutionID string `query:"institutionId" format:"uuid" maxLength:"36" doc:"Institution ID."`
}

type createUnitInput struct {
	Source writeSource
	CreationHeaders
	Body CreateUnitRequest
}

type updateUnitIdentityInput struct {
	Source writeSource
	UnitID value.ID `path:"unitId" format:"uuid" maxLength:"36" doc:"Unit ID."`
	VersionHeaders
	Body UpdateUnitIdentityRequest
}

type moveUnitInput struct {
	Source writeSource
	UnitID value.ID `path:"unitId" format:"uuid" maxLength:"36" doc:"Unit ID."`
	VersionHeaders
	Body MoveUnitRequest
}

// RegisterContracts registers the organisation operations.
func RegisterContracts(c app.Contracts, d Directory, roles access.Service, preview func(context.Context) ([]byte, error), profiles ProfileStore, store OfficialStore, structure StructureStore) {
	officials := officialHandlers{store}
	op := huma.Operation{
		OperationID: "listMyUnits", Method: "GET", Path: "/me/units",
		Summary: "List my units", Description: "Ordered by foundation name, level order, unit name and ID.",
	}
	if roles == nil {
		app.Stub[listMyUnitsInput, result[MyUnitPage]](c, "account", "org.me.read", op)
	} else {
		app.Handle(c, "account", "org.me.read", op, myUnits(d, roles))
	}
	app.Handle[struct{}, result[UnitProfile]](c, "unit", "org.unit.read", huma.Operation{
		OperationID: "getUnitProfile", Method: "GET", Path: "/unit",
		Summary: "Get unit profile", Description: "Get unit profile.",
	}, profileHandlers{profiles}.get)
	app.Handle[updateUnitProfileInput, result[UnitProfile]](c, "unit", "org.unit.update", huma.Operation{
		OperationID: "updateUnitProfile", Method: "PATCH", Path: "/unit",
		Summary: "Update unit profile", Description: "Update unit profile. Problems: logo-invalid.",
		Errors:      []int{412, 428},
		RequestBody: &huma.RequestBody{Description: "Update unit profile."},
	}, profileHandlers{profiles}.update)
	app.Handle[letterheadInput, previewOutput](c, "unit", "org.unit.read", huma.Operation{
		OperationID: "getLetterheadPreview", Method: "GET", Path: "/unit/letterhead",
		Summary: "Get letterhead preview", Description: "Request a PDF with Accept: application/pdf.",
		Responses: map[string]*huma.Response{"200": {Description: "Letterhead preview", Content: map[string]*huma.MediaType{"application/pdf": {Schema: &huma.Schema{Type: "string", Format: "binary"}}}}},
	}, func(ctx context.Context, _ *letterheadInput) (*previewOutput, error) {
		body, err := preview(ctx)
		if err != nil {
			return nil, &app.ProblemDetails{Type: "https://cendekia.app/problems/unavailable", Status: 503, Title: "Layanan belum tersedia."}
		}
		return &previewOutput{Body: func(c huma.Context) {
			c.SetHeader("Content-Type", "application/pdf")
			c.SetHeader("Cache-Control", "private, no-store")
			_, _ = c.BodyWriter().Write(body)
		}}, nil
	})
	app.Handle[listOfficialAppointmentsInput, result[OfficialAppointmentPage]](c, "unit", "org.official.read", huma.Operation{
		OperationID: "listOfficialAppointments", Method: "GET", Path: "/officials",
		Summary: "List official appointments", Description: "Ordered by position, newest effective date first, then ID.",
	}, officials.list)
	app.Handle[createOfficialAppointmentInput, result[OfficialAppointment]](c, "unit", "org.official.create", huma.Operation{
		OperationID: "createOfficialAppointment", Method: "POST", Path: "/officials",
		Summary: "Create official appointment", Description: "Create official appointment. Problems: appointment-out-of-order.",
		DefaultStatus: 201,
		RequestBody:   &huma.RequestBody{Description: "Create official appointment."},
	}, officials.create)
	app.Handle[updateOfficialAppointmentInput, result[OfficialAppointment]](c, "unit", "org.official.update", huma.Operation{
		OperationID: "updateOfficialAppointment", Method: "PATCH", Path: "/officials/{appointmentId}",
		Summary: "Update official appointment", Description: "Update official appointment. Problems: appointment-in-effect, appointment-cancelled.",
		Errors:      []int{412, 428, 409},
		RequestBody: &huma.RequestBody{Description: "Update official appointment."},
	}, officials.update)
	app.Handle[cancelOfficialAppointmentInput, result[OfficialAppointment]](c, "unit", "org.official.cancel", huma.Operation{
		OperationID: "cancelOfficialAppointment", Method: "POST", Path: "/officials/{appointmentId}/cancel",
		Summary: "Cancel official appointment", Description: "Cancel official appointment. Problems: appointment-in-effect, appointment-cancelled.",
		Errors: []int{412, 428, 409},
	}, officials.cancel)
	app.Handle[listFoundationUnitsInput, result[UnitSummaryPage]](c, "foundation", "org.foundation_unit.read", huma.Operation{
		OperationID: "listFoundationUnits", Method: "GET", Path: "/foundation/units",
		Summary: "List foundation units", Description: "Read-only member units by level order, name and ID.",
	}, listFoundationUnits(d))
	registerConsole(c, structureHandlers{structure})
}

func registerConsole(c app.Contracts, h structureHandlers) {
	app.Handle[listFoundationsInput, result[FoundationPage]](c, "console", "org.foundation.read", huma.Operation{
		OperationID: "listFoundations", Method: "GET", Path: "/console/foundations",
		Summary: "List foundations", Description: "Ordered by name and ID.",
	}, h.listFoundations)
	app.Handle[createFoundationInput, created[Foundation]](c, "console", "org.foundation.create", huma.Operation{
		OperationID: "createFoundation", Method: "POST", Path: "/console/foundations",
		Summary: "Create foundation", Description: "Create foundation.",
		DefaultStatus: 201,
		RequestBody:   &huma.RequestBody{Description: "Create foundation."},
	}, h.createFoundation)
	app.Handle[getFoundationInput, result[Foundation]](c, "console", "org.foundation.read", huma.Operation{
		OperationID: "getFoundation", Method: "GET", Path: "/console/foundations/{foundationId}",
		Summary: "Get foundation", Description: "Get foundation.",
	}, h.getFoundation)
	app.Handle[updateFoundationInput, result[Foundation]](c, "console", "org.foundation.update", huma.Operation{
		OperationID: "updateFoundation", Method: "PATCH", Path: "/console/foundations/{foundationId}",
		Summary: "Update foundation", Description: "Update foundation.",
		Errors:      []int{412, 428},
		RequestBody: &huma.RequestBody{Description: "Update foundation."},
	}, h.updateFoundation)
	app.Handle[listInstitutionsInput, result[InstitutionPage]](c, "console", "org.institution.read", huma.Operation{
		OperationID: "listInstitutions", Method: "GET", Path: "/console/institutions",
		Summary: "List institutions", Description: "Ordered by name and ID.",
	}, h.listInstitutions)
	app.Handle[createInstitutionInput, created[Institution]](c, "console", "org.institution.create", huma.Operation{
		OperationID: "createInstitution", Method: "POST", Path: "/console/institutions",
		Summary: "Create institution", Description: "Create institution.",
		DefaultStatus: 201,
		RequestBody:   &huma.RequestBody{Description: "Create institution."},
	}, h.createInstitution)
	app.Handle[updateInstitutionInput, result[Institution]](c, "console", "org.institution.update", huma.Operation{
		OperationID: "updateInstitution", Method: "PATCH", Path: "/console/institutions/{institutionId}",
		Summary: "Update institution", Description: "Update institution.",
		Errors:      []int{412, 428},
		RequestBody: &huma.RequestBody{Description: "Update institution."},
	}, h.updateInstitution)
	app.Handle[listConsoleUnitsInput, result[UnitSummaryPage]](c, "console", "org.unit.list", huma.Operation{
		OperationID: "listConsoleUnits", Method: "GET", Path: "/console/units",
		Summary: "List console units", Description: "Ordered by level order, name and ID.",
	}, h.listUnits)
	app.Handle[createUnitInput, created[UnitSummary]](c, "console", "org.unit.create", huma.Operation{
		OperationID: "createUnit", Method: "POST", Path: "/console/units",
		Summary: "Create unit", Description: "Create unit. Problems: school-number-taken.",
		Errors:        []int{409},
		DefaultStatus: 201,
		RequestBody:   &huma.RequestBody{Description: "Create unit."},
	}, h.createUnit)
	app.Handle[updateUnitIdentityInput, result[UnitSummary]](c, "console", "org.unit_identity.update", huma.Operation{
		OperationID: "updateUnitIdentity", Method: "PATCH", Path: "/console/units/{unitId}",
		Summary: "Update unit identity", Description: "Update unit identity. Problems: school-number-taken.",
		Errors:      []int{412, 428, 409},
		RequestBody: &huma.RequestBody{Description: "Update unit identity."},
	}, h.updateUnit)
	app.Handle[moveUnitInput, result[UnitSummary]](c, "console", "org.unit.move", huma.Operation{
		OperationID: "moveUnit", Method: "POST", Path: "/console/units/{unitId}/move",
		Summary: "Move unit", Description: "Move unit. Problems: unit-move-across-foundation.",
		Errors:      []int{412, 428},
		RequestBody: &huma.RequestBody{Description: "Move unit."},
	}, h.moveUnit)
	registerFeeAuthorities(c, h)
}
