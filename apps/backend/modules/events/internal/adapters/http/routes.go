// Package http serves school events.
package http

import (
	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/events/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/events/internal/domain"
)

type programmePath struct {
	ID value.ID `path:"id" format:"uuid" maxLength:"36" doc:"Programme ID."`
}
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
	return app.Routes{Module: "events", Title: "Cendekia events API", Description: "Manage school events.", WriteConventions: true, Tags: []*huma.Tag{{Name: "events", Description: "Manage school events."}}, Contracts: h.contracts}
}

func (h Handler) contracts(c app.Contracts) {
	app.Handle[struct{}, app.PrivateBody[domain.ProgrammeList]](c, "unit", application.ListEventPlans, huma.Operation{
		OperationID: "listEventPlans", Method: "GET", Path: "/plans", Summary: "Buka daftar acara",
		Description: "Manage school events. The read is audited.",
		Errors:      []int{409},
	}, read(h, (*application.Service).ListEventPlans))
	app.Handle[programmePath, app.PrivateBody[domain.ProgrammeDesk]](c, "unit", application.ReadProgramme, huma.Operation{
		OperationID: "readProgramme", Method: "GET", Path: "/plans/{id}", Summary: "Buka acara",
		Description: "Manage school events. The read is audited.",
		Errors:      []int{409},
	}, h.detail)
	app.Handle[creation[domain.ProgrammeDraft], app.CreatedBody[domain.ProgrammeSaved]](c, "unit", application.PlanProgramme, huma.Operation{
		OperationID: "planProgramme", Method: "POST", Path: "/plans", Summary: "Susun acara",
		Description:   "Manage school events. Records a versioned change with a submission key.",
		DefaultStatus: 201, RequestBody: &huma.RequestBody{Description: "Susun acara."}, Errors: []int{404, 409, 412, 428},
	}, create[domain.ProgrammeDraft](h, application.PlanProgramme))
	app.Handle[change[domain.ProgrammeDraft], app.CreatedBody[domain.ProgrammeSaved]](c, "unit", application.ChangeProgramme, huma.Operation{
		OperationID: "changeProgramme", Method: "POST", Path: "/plans/{id}/change", Summary: "Ubah rencana",
		Description:   "Manage school events. Records a versioned change with a submission key.",
		DefaultStatus: 201, RequestBody: &huma.RequestBody{Description: "Ubah rencana."}, Errors: []int{404, 409, 412, 428},
	}, revise[domain.ProgrammeDraft](h, application.ChangeProgramme))
	app.Handle[change[domain.ProgrammeCheck], app.CreatedBody[domain.ProgrammeSaved]](c, "unit", application.OpenProgramme, huma.Operation{
		OperationID: "openProgramme", Method: "POST", Path: "/plans/{id}/open", Summary: "Buka pendaftaran",
		Description:   "Manage school events. Records a versioned change with a submission key.",
		DefaultStatus: 201, RequestBody: &huma.RequestBody{Description: "Buka pendaftaran."}, Errors: []int{404, 409, 412, 428},
	}, revise[domain.ProgrammeCheck](h, application.OpenProgramme))
	app.Handle[change[domain.ProgrammeReason], app.CreatedBody[domain.ProgrammeSaved]](c, "unit", application.CancelProgramme, huma.Operation{
		OperationID: "cancelProgramme", Method: "POST", Path: "/plans/{id}/cancel", Summary: "Batalkan acara",
		Description:   "Manage school events. Records a versioned change with a submission key.",
		DefaultStatus: 201, RequestBody: &huma.RequestBody{Description: "Batalkan acara."}, Errors: []int{404, 409, 412, 428},
	}, revise[domain.ProgrammeReason](h, application.CancelProgramme))
	app.Handle[change[domain.TaskProgress], app.CreatedBody[domain.ProgrammeSaved]](c, "unit", application.SetProgrammeTask, huma.Operation{
		OperationID: "setProgrammeTask", Method: "POST", Path: "/plans/{id}/tasks", Summary: "Perbarui tugas",
		Description:   "Manage school events. Records a versioned change with a submission key.",
		DefaultStatus: 201, RequestBody: &huma.RequestBody{Description: "Perbarui tugas."}, Errors: []int{404, 409, 412, 428},
	}, revise[domain.TaskProgress](h, application.SetProgrammeTask))
	app.Handle[change[domain.SeatRequest], app.CreatedBody[domain.ProgrammeSaved]](c, "unit", application.BookProgramme, huma.Operation{
		OperationID: "bookProgramme", Method: "POST", Path: "/plans/{id}/book", Summary: "Daftarkan peserta",
		Description:   "Manage school events. Records a versioned change with a submission key.",
		DefaultStatus: 201, RequestBody: &huma.RequestBody{Description: "Daftarkan peserta."}, Errors: []int{404, 409, 412, 428},
	}, revise[domain.SeatRequest](h, application.BookProgramme))
	app.Handle[change[domain.SeatChange], app.CreatedBody[domain.ProgrammeSaved]](c, "unit", application.WithdrawProgramme, huma.Operation{
		OperationID: "withdrawProgramme", Method: "POST", Path: "/plans/{id}/withdraw", Summary: "Batalkan pendaftaran",
		Description:   "Manage school events. Records a versioned change with a submission key.",
		DefaultStatus: 201, RequestBody: &huma.RequestBody{Description: "Batalkan pendaftaran."}, Errors: []int{404, 409, 412, 428},
	}, revise[domain.SeatChange](h, application.WithdrawProgramme))
	app.Handle[change[domain.SeatMark], app.CreatedBody[domain.ProgrammeSaved]](c, "unit", application.MarkProgramme, huma.Operation{
		OperationID: "markProgramme", Method: "POST", Path: "/plans/{id}/roll", Summary: "Catat kehadiran",
		Description:   "Manage school events. Records a versioned change with a submission key.",
		DefaultStatus: 201, RequestBody: &huma.RequestBody{Description: "Catat kehadiran."}, Errors: []int{404, 409, 412, 428},
	}, revise[domain.SeatMark](h, application.MarkProgramme))
	app.Handle[change[domain.ProgrammeReport], app.CreatedBody[domain.ProgrammeSaved]](c, "unit", application.ReportProgramme, huma.Operation{
		OperationID: "reportProgramme", Method: "POST", Path: "/plans/{id}/report", Summary: "Simpan LPJ",
		Description:   "Manage school events. Records a versioned change with a submission key.",
		DefaultStatus: 201, RequestBody: &huma.RequestBody{Description: "Simpan LPJ."}, Errors: []int{404, 409, 412, 428},
	}, revise[domain.ProgrammeReport](h, application.ReportProgramme))
}
