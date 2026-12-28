package http

import (
	"context"

	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/procurement/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/procurement/internal/domain"
)

type repairID struct {
	ID value.ID `path:"id" format:"uuid" maxLength:"36" doc:"Repair or maintenance job."`
}

func (h Handler) repairContracts(c app.Contracts) {
	app.Handle[page, app.PrivateBody[domain.RepairRegister]](c, "unit", application.ListRepairs, huma.Operation{
		OperationID: "listRepairs", Method: "GET", Path: "/repairs", Summary: "Perbaikan dan perawatan",
		Description: "Latest visible jobs with open safety hazards first.",
		Errors:      []int{404, 409},
	}, list(h, (*application.Service).Repairs))
	app.Handle[repairID, app.PrivateBody[domain.RepairPhotos]](c, "unit", application.RepairPhotos, huma.Operation{
		OperationID: "repairPhotos", Method: "GET", Path: "/repairs/{id}/photos", Summary: "Foto perbaikan",
		Description: "JPEG evidence available to the reporter, the current worker and school management.",
		Errors:      []int{404, 409},
	}, h.photos)
	app.Handle[creation[domain.RepairReport], app.CreatedBody[domain.ProcurementSaved]](c, "unit", application.ReportRepair, huma.Operation{
		OperationID: "reportRepair", Method: "POST", Path: "/repairs", Summary: "Laporkan kerusakan",
		Description:   "Save a school repair or maintenance revision once per submission.",
		DefaultStatus: 201, RequestBody: &huma.RequestBody{Description: "Laporkan kerusakan."}, Errors: []int{404, 409, 412, 428},
	}, create[domain.RepairReport](h, application.ReportRepair))
	app.Handle[creation[domain.MaintenancePlan], app.CreatedBody[domain.ProcurementSaved]](c, "unit", application.PlanMaintenance, huma.Operation{
		OperationID: "planMaintenance", Method: "POST", Path: "/maintenance", Summary: "Jadwalkan perawatan",
		Description:   "Save a school repair or maintenance revision once per submission.",
		DefaultStatus: 201, RequestBody: &huma.RequestBody{Description: "Jadwalkan perawatan."}, Errors: []int{404, 409, 412, 428},
	}, create[domain.MaintenancePlan](h, application.PlanMaintenance))
	app.Handle[change[domain.RepairAssignment], app.CreatedBody[domain.ProcurementSaved]](c, "unit", application.AssignRepair, huma.Operation{
		OperationID: "assignRepair", Method: "POST", Path: "/repairs/{id}/assign", Summary: "Tugaskan perbaikan",
		Description:   "Save a school repair or maintenance revision once per submission.",
		DefaultStatus: 201, RequestBody: &huma.RequestBody{Description: "Tugaskan perbaikan."}, Errors: []int{404, 409, 412, 428},
	}, revise[domain.RepairAssignment](h, application.AssignRepair))
	app.Handle[change[domain.PurchaseRequest], app.CreatedBody[domain.ProcurementSaved]](c, "unit", application.RequestRepairParts, huma.Operation{
		OperationID: "requestRepairParts", Method: "POST", Path: "/repairs/{id}/parts", Summary: "Ajukan pembelian suku cadang",
		Description:   "Save a school repair or maintenance revision once per submission.",
		DefaultStatus: 201, RequestBody: &huma.RequestBody{Description: "Ajukan pembelian suku cadang."}, Errors: []int{404, 409, 412, 428},
	}, revise[domain.PurchaseRequest](h, application.RequestRepairParts))
	app.Handle[change[domain.RepairCompletion], app.CreatedBody[domain.ProcurementSaved]](c, "unit", application.CloseRepair, huma.Operation{
		OperationID: "closeRepair", Method: "POST", Path: "/repairs/{id}/close", Summary: "Selesaikan perbaikan",
		Description:   "Save a school repair or maintenance revision once per submission.",
		DefaultStatus: 201, RequestBody: &huma.RequestBody{Description: "Selesaikan perbaikan."}, Errors: []int{404, 409, 412, 428},
	}, revise[domain.RepairCompletion](h, application.CloseRepair))
}
func (h Handler) photos(ctx context.Context, in *repairID) (*app.PrivateBody[domain.RepairPhotos], error) {
	if h.service == nil {
		return nil, noDatabase
	}
	out, err := h.service.Photos(ctx, in.ID)
	if err != nil {
		return nil, problem(err)
	}
	return app.Private(out), nil
}
