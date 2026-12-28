// Package http serves school gate records.
package http

import (
	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/security/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/security/internal/domain"
)

type creation[T any] struct {
	app.OnceKey
	Body T
}
type change[T any] struct {
	app.OnceKey
	app.ReadVersion
	ID   value.ID `path:"id" format:"uuid" maxLength:"36" doc:"School record ID."`
	Body T
}

func (h Handler) Routes() app.Routes {
	return app.Routes{Module: "security", Title: "Cendekia security API", Description: "Manage school gate records.", WriteConventions: true, Tags: []*huma.Tag{{Name: "security", Description: "Manage school gate records."}}, Contracts: h.contracts}
}

func (h Handler) contracts(c app.Contracts) {
	app.Handle[struct{}, app.PrivateBody[domain.GateBook]](c, "unit", application.ReadGateBook, huma.Operation{
		OperationID: "readGateBook", Method: "GET", Path: "/book", Summary: "Buka buku gerbang",
		Description: "Manage school gate records. The read is audited.",
		Errors:      []int{409},
	}, read(h, (*application.Service).ReadGateBook))
	app.Handle[creation[domain.GateDuty], app.CreatedBody[domain.GateSaved]](c, "unit", application.PlanGateDuty, huma.Operation{
		OperationID: "planGateDuty", Method: "POST", Path: "/duties", Summary: "Jadwalkan piket",
		Description:   "Manage school gate records. Records a versioned change with a submission key.",
		DefaultStatus: 201, RequestBody: &huma.RequestBody{Description: "Jadwalkan piket."}, Errors: []int{404, 409, 412, 428},
	}, create[domain.GateDuty](h, application.PlanGateDuty))
	app.Handle[change[domain.GateConfirm], app.CreatedBody[domain.GateSaved]](c, "unit", application.CancelGateDuty, huma.Operation{
		OperationID: "cancelGateDuty", Method: "POST", Path: "/duties/{id}/cancel", Summary: "Batalkan piket",
		Description:   "Manage school gate records. Records a versioned change with a submission key.",
		DefaultStatus: 201, RequestBody: &huma.RequestBody{Description: "Batalkan piket."}, Errors: []int{404, 409, 412, 428},
	}, revise[domain.GateConfirm](h, application.CancelGateDuty))
	app.Handle[creation[domain.GateVisit], app.CreatedBody[domain.GateSaved]](c, "unit", application.AdmitVisitor, huma.Operation{
		OperationID: "admitVisitor", Method: "POST", Path: "/visits", Summary: "Catat tamu masuk",
		Description:   "Manage school gate records. Records a versioned change with a submission key.",
		DefaultStatus: 201, RequestBody: &huma.RequestBody{Description: "Catat tamu masuk."}, Errors: []int{404, 409, 412, 428},
	}, create[domain.GateVisit](h, application.AdmitVisitor))
	app.Handle[change[domain.GateConfirm], app.CreatedBody[domain.GateSaved]](c, "unit", application.SignOutVisitor, huma.Operation{
		OperationID: "signOutVisitor", Method: "POST", Path: "/visits/{id}/finish", Summary: "Catat tamu keluar",
		Description:   "Manage school gate records. Records a versioned change with a submission key.",
		DefaultStatus: 201, RequestBody: &huma.RequestBody{Description: "Catat tamu keluar."}, Errors: []int{404, 409, 412, 428},
	}, revise[domain.GateConfirm](h, application.SignOutVisitor))
	app.Handle[creation[domain.GateIncident], app.CreatedBody[domain.GateSaved]](c, "unit", application.LogGateIncident, huma.Operation{
		OperationID: "logGateIncident", Method: "POST", Path: "/incidents", Summary: "Catat kejadian",
		Description:   "Manage school gate records. Records a versioned change with a submission key.",
		DefaultStatus: 201, RequestBody: &huma.RequestBody{Description: "Catat kejadian."}, Errors: []int{404, 409, 412, 428},
	}, create[domain.GateIncident](h, application.LogGateIncident))
	app.Handle[change[domain.GateResponse], app.CreatedBody[domain.GateSaved]](c, "unit", application.ResolveGateIncident, huma.Operation{
		OperationID: "resolveGateIncident", Method: "POST", Path: "/incidents/{id}/resolve", Summary: "Catat tindak lanjut",
		Description:   "Manage school gate records. Records a versioned change with a submission key.",
		DefaultStatus: 201, RequestBody: &huma.RequestBody{Description: "Catat tindak lanjut."}, Errors: []int{404, 409, 412, 428},
	}, revise[domain.GateResponse](h, application.ResolveGateIncident))
	app.Handle[creation[domain.GateLeave], app.CreatedBody[domain.GateSaved]](c, "unit", application.PermitEarlyLeave, huma.Operation{
		OperationID: "permitEarlyLeave", Method: "POST", Path: "/leaves", Summary: "Catat izin pulang awal",
		Description:   "Manage school gate records. Records a versioned change with a submission key.",
		DefaultStatus: 201, RequestBody: &huma.RequestBody{Description: "Catat izin pulang awal."}, Errors: []int{404, 409, 412, 428},
	}, create[domain.GateLeave](h, application.PermitEarlyLeave))
	app.Handle[change[domain.GateConfirm], app.CreatedBody[domain.GateSaved]](c, "unit", application.RevokeEarlyLeave, huma.Operation{
		OperationID: "revokeEarlyLeave", Method: "POST", Path: "/leaves/{id}/cancel", Summary: "Batalkan izin pulang",
		Description:   "Manage school gate records. Records a versioned change with a submission key.",
		DefaultStatus: 201, RequestBody: &huma.RequestBody{Description: "Batalkan izin pulang."}, Errors: []int{404, 409, 412, 428},
	}, revise[domain.GateConfirm](h, application.RevokeEarlyLeave))
	app.Handle[change[domain.GateCheck], app.CreatedBody[domain.GateSaved]](c, "unit", application.ConfirmEarlyLeave, huma.Operation{
		OperationID: "confirmEarlyLeave", Method: "POST", Path: "/leaves/{id}/finish", Summary: "Catat penjemputan",
		Description:   "Manage school gate records. Records a versioned change with a submission key.",
		DefaultStatus: 201, RequestBody: &huma.RequestBody{Description: "Catat penjemputan."}, Errors: []int{404, 409, 412, 428},
	}, revise[domain.GateCheck](h, application.ConfirmEarlyLeave))
}
