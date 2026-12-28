// Package http serves school transport.
package http

import (
	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/transport/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/transport/internal/domain"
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
	return app.Routes{Module: "transport", Title: "Cendekia transport API", Description: "Manage school transport.", WriteConventions: true, Tags: []*huma.Tag{{Name: "transport", Description: "Manage school transport."}}, Contracts: h.contracts}
}

func (h Handler) contracts(c app.Contracts) {
	app.Handle[struct{}, app.PrivateBody[domain.ShuttleList]](c, "unit", application.ListShuttles, huma.Operation{
		OperationID: "listShuttles", Method: "GET", Path: "/routes", Summary: "Daftar antar jemput",
		Description: "Manage school transport. The read is audited.",
		Errors:      []int{409},
	}, read(h, (*application.Service).ListShuttles))
	app.Handle[struct{}, app.PrivateBody[domain.RiderList]](c, "unit", application.ListRiders, huma.Operation{
		OperationID: "listRiders", Method: "GET", Path: "/riders", Summary: "Peserta antar jemput",
		Description: "Manage school transport. The read is audited.",
		Errors:      []int{409},
	}, read(h, (*application.Service).ListRiders))
	app.Handle[struct{}, app.PrivateBody[domain.ChildJourneys]](c, "child", application.ChildRides, huma.Operation{
		OperationID: "childRides", Method: "GET", Path: "/child", Summary: "Perjalanan anak",
		Description: "Manage school transport. The read is audited.",
		Errors:      []int{409},
	}, read(h, (*application.Service).ChildRides))
	app.Handle[creation[domain.ShuttlePlan], app.CreatedBody[domain.ShuttleSaved]](c, "unit", application.AddShuttle, huma.Operation{
		OperationID: "addShuttle", Method: "POST", Path: "/routes", Summary: "Tambah rute",
		Description:   "Manage school transport. Records a versioned change with a submission key.",
		DefaultStatus: 201, RequestBody: &huma.RequestBody{Description: "Tambah rute."}, Errors: []int{404, 409, 412, 428},
	}, create[domain.ShuttlePlan](h, application.AddShuttle))
	app.Handle[change[domain.ShuttlePlan], app.CreatedBody[domain.ShuttleSaved]](c, "unit", application.ChangeShuttle, huma.Operation{
		OperationID: "changeShuttle", Method: "POST", Path: "/routes/{id}", Summary: "Ubah rute",
		Description:   "Manage school transport. Records a versioned change with a submission key.",
		DefaultStatus: 201, RequestBody: &huma.RequestBody{Description: "Ubah rute."}, Errors: []int{404, 409, 412, 428},
	}, revise[domain.ShuttlePlan](h, application.ChangeShuttle))
	app.Handle[change[domain.ShuttleDeparture], app.CreatedBody[domain.ShuttleSaved]](c, "unit", application.DepartShuttle, huma.Operation{
		OperationID: "departShuttle", Method: "POST", Path: "/routes/{id}/departures", Summary: "Mulai perjalanan",
		Description:   "Manage school transport. Records a versioned change with a submission key.",
		DefaultStatus: 201, RequestBody: &huma.RequestBody{Description: "Mulai perjalanan."}, Errors: []int{404, 409, 412, 428},
	}, revise[domain.ShuttleDeparture](h, application.DepartShuttle))
	app.Handle[change[domain.RiderMark], app.CreatedBody[domain.ShuttleSaved]](c, "unit", application.MarkRider, huma.Operation{
		OperationID: "markRider", Method: "POST", Path: "/routes/{id}/marks", Summary: "Catat penumpang",
		Description:   "Manage school transport. Records a versioned change with a submission key.",
		DefaultStatus: 201, RequestBody: &huma.RequestBody{Description: "Catat penumpang."}, Errors: []int{404, 409, 412, 428},
	}, revise[domain.RiderMark](h, application.MarkRider))
	app.Handle[change[domain.ShuttleCheck], app.CreatedBody[domain.ShuttleSaved]](c, "unit", application.FinishShuttle, huma.Operation{
		OperationID: "finishShuttle", Method: "POST", Path: "/routes/{id}/checks", Summary: "Akhiri perjalanan",
		Description:   "Manage school transport. Records a versioned change with a submission key.",
		DefaultStatus: 201, RequestBody: &huma.RequestBody{Description: "Akhiri perjalanan."}, Errors: []int{404, 409, 412, 428},
	}, revise[domain.ShuttleCheck](h, application.FinishShuttle))
}
