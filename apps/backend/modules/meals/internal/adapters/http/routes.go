// Package http serves school meals.
package http

import (
	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/meals/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/meals/internal/domain"
)

type weekQuery struct {
	Day string `query:"day" maxLength:"10" pattern:"^[0-9]{4}-[0-9]{2}-[0-9]{2}$" doc:"A date in the requested week."`
}
type healthPath struct {
	Group value.ID `path:"group" format:"uuid" maxLength:"36" doc:"Class group ID."`
	ID    value.ID `path:"id" format:"uuid" maxLength:"36" doc:"Meal ID."`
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
	return app.Routes{Module: "meals", Title: "Cendekia meals API", Description: "Manage school meals.", WriteConventions: true, Tags: []*huma.Tag{{Name: "meals", Description: "Manage school meals."}}, Contracts: h.contracts}
}

func (h Handler) contracts(c app.Contracts) {
	app.Handle[weekQuery, app.PrivateBody[domain.MealWeek]](c, "unit", application.ListMealWeek, huma.Operation{
		OperationID: "listMealWeek", Method: "GET", Path: "/servings", Summary: "Buka menu sepekan",
		Description: "Manage school meals. The read is audited.",
		Errors:      []int{404, 409},
	}, h.week)
	app.Handle[healthPath, app.PrivateBody[domain.AllergyCheck]](c, "unit", application.ReadMealAllergies, huma.Operation{
		OperationID: "readMealAllergies", Method: "GET", Path: "/servings/{id}/classes/{group}/allergies", Summary: "Periksa alergi makanan",
		Description: "Manage school meals. The read is audited.",
		Errors:      []int{404, 409},
	}, h.allergies)
	app.Handle[creation[domain.MealPlan], app.CreatedBody[domain.MealSaved]](c, "unit", application.PlanMeal, huma.Operation{
		OperationID: "planMeal", Method: "POST", Path: "/servings", Summary: "Susun menu",
		Description:   "Manage school meals. Records a versioned change with a submission key.",
		DefaultStatus: 201, RequestBody: &huma.RequestBody{Description: "Susun menu."}, Errors: []int{404, 409, 412, 428},
	}, create[domain.MealPlan](h, application.PlanMeal))
	app.Handle[change[domain.MealPlan], app.CreatedBody[domain.MealSaved]](c, "unit", application.ReviseMeal, huma.Operation{
		OperationID: "reviseMeal", Method: "POST", Path: "/servings/{id}/revise", Summary: "Ubah menu",
		Description:   "Manage school meals. Records a versioned change with a submission key.",
		DefaultStatus: 201, RequestBody: &huma.RequestBody{Description: "Ubah menu."}, Errors: []int{404, 409, 412, 428},
	}, revise[domain.MealPlan](h, application.ReviseMeal))
	app.Handle[change[domain.MealCancellation], app.CreatedBody[domain.MealSaved]](c, "unit", application.CancelMeal, huma.Operation{
		OperationID: "cancelMeal", Method: "POST", Path: "/servings/{id}/cancel", Summary: "Batalkan menu",
		Description:   "Manage school meals. Records a versioned change with a submission key.",
		DefaultStatus: 201, RequestBody: &huma.RequestBody{Description: "Batalkan menu."}, Errors: []int{404, 409, 412, 428},
	}, revise[domain.MealCancellation](h, application.CancelMeal))
	app.Handle[change[domain.MealReceipt], app.CreatedBody[domain.MealSaved]](c, "unit", application.ReceiveMeal, huma.Operation{
		OperationID: "receiveMeal", Method: "POST", Path: "/servings/{id}/receive", Summary: "Catat pemeriksaan",
		Description:   "Manage school meals. Records a versioned change with a submission key.",
		DefaultStatus: 201, RequestBody: &huma.RequestBody{Description: "Catat pemeriksaan."}, Errors: []int{404, 409, 412, 428},
	}, revise[domain.MealReceipt](h, application.ReceiveMeal))
	app.Handle[change[domain.MealHandoff], app.CreatedBody[domain.MealSaved]](c, "unit", application.DistributeMeal, huma.Operation{
		OperationID: "distributeMeal", Method: "POST", Path: "/servings/{id}/distribute", Summary: "Catat pembagian",
		Description:   "Manage school meals. Records a versioned change with a submission key.",
		DefaultStatus: 201, RequestBody: &huma.RequestBody{Description: "Catat pembagian."}, Errors: []int{404, 409, 412, 428},
	}, revise[domain.MealHandoff](h, application.DistributeMeal))
	app.Handle[change[domain.MealReturn], app.CreatedBody[domain.MealSaved]](c, "unit", application.FinishMeal, huma.Operation{
		OperationID: "finishMeal", Method: "POST", Path: "/servings/{id}/finish", Summary: "Tutup pembagian",
		Description:   "Manage school meals. Records a versioned change with a submission key.",
		DefaultStatus: 201, RequestBody: &huma.RequestBody{Description: "Tutup pembagian."}, Errors: []int{404, 409, 412, 428},
	}, revise[domain.MealReturn](h, application.FinishMeal))
}
