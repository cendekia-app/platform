package http

import (
	"context"

	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/admission/internal/application"
)

// SharedForm is the form of a wave that a school may start its own from. The text for families stays out: it names the costs and the
// contacts of the other school.
type SharedForm struct {
	ID         value.ID `json:"id" format:"uuid" maxLength:"36" doc:"The wave the form belongs to."`
	SchoolID   value.ID `json:"schoolId" format:"uuid" maxLength:"36"`
	SchoolName string   `json:"schoolName" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$"`
	Name       string   `json:"name" maxLength:"80" pattern:"^[^\\x00-\\x1f]*$"`
	SchoolYear string   `json:"schoolYear" maxLength:"9" pattern:"^[0-9]{4}/[0-9]{4}$"`
	GradeLevel string   `json:"gradeLevel" maxLength:"50" pattern:"^[^\\x00-\\x1f]*$"`
	Documents  []string `json:"documents" maxItems:"22" enum:"birth_certificate,family_card,guardian_identity,report_card,graduation_letter,photo,diploma,transfer_letter,achievement,aid_card,immunisation,health_letter,expert_letter,conduct_letter,baptism,passport,stay_permit,own_a,own_b,own_c,own_d,own_e" maxLength:"20"`
	WaveForm
	Shared bool `json:"shared" doc:"The schools of the foundation can choose it. Always true outside the office."`
}

type SharedForms struct {
	Items []SharedForm `json:"items" maxItems:"2000"`
}

type FormShare struct {
	SchoolID value.ID `json:"schoolId" format:"uuid" maxLength:"36" doc:"The school of the wave."`
	Shared   bool     `json:"shared"`
}

func (SharedForm) SchemaDescription() string {
	return "A form that the schools of a foundation can start from."
}
func (SharedForms) SchemaDescription() string { return "Forms by school." }
func (FormShare) SchemaDescription() string   { return "Whether the schools can choose the form." }

type shareFormInput struct {
	WavePath
	Body FormShare
}

func (h Handler) sharedFormContracts(c app.Contracts) {
	app.Handle[struct{}, result[SharedForms]](c, "unit", "admission.intake.read", huma.Operation{
		OperationID: "listSharedForms", Method: "GET", Path: "/shared-forms", Summary: "List the forms the foundation shares", Description: "Empty while the school takes no part in central admissions. In the office of the foundation it lists every form that can be shared. Problems: admission-unavailable.",
	}, h.listSharedForms)
	app.Handle[shareFormInput, result[SharedForms]](c, "unit", "admission.central_page.update", huma.Operation{
		OperationID: "shareForm", Method: "PUT", Path: "/shared-forms/{intakeId}", Summary: "Share the form of a wave, or stop sharing it", RequestBody: body("The school and whether its form is shared."),
		Description: "Only in the office of a foundation, for a wave that has opened. Forms that schools already made from it stay." + offProblem + ", admission-no-staff-record, not-the-office.", Errors: []int{409},
	}, h.shareForm)
}

func sharedForms(forms []application.SharedForm) SharedForms {
	out := SharedForms{Items: make([]SharedForm, len(forms))}
	for n, f := range forms {
		i, form := f.Intake, waveForm(f.Intake)
		form.Information = ""
		out.Items[n] = SharedForm{ID: i.ID, SchoolID: f.School.ID, SchoolName: f.School.Name, Name: i.Name, SchoolYear: i.Year.Name, GradeLevel: i.Year.GradeName, Documents: i.Documents, WaveForm: form, Shared: f.Shared}
	}
	return out
}

func (h Handler) listSharedForms(ctx context.Context, _ *struct{}) (*result[SharedForms], error) {
	return privately(answer(h, func(c *application.Central) ([]application.SharedForm, error) { return c.Forms(ctx) }, sharedForms))
}

func (h Handler) shareForm(ctx context.Context, in *shareFormInput) (*result[SharedForms], error) {
	return privately(answer(h, func(c *application.Central) ([]application.SharedForm, error) {
		return c.Share(ctx, in.Body.SchoolID, in.ID, in.Body.Shared)
	}, sharedForms))
}
