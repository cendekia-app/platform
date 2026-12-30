package http

import (
	"context"

	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/grading/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/grading/internal/domain"
)

// RubricForm is the wording a teacher writes.
type RubricForm struct {
	Title    string             `json:"title" minLength:"1" maxLength:"80" pattern:"^[^\\x00-\\x1f]*$"`
	Criteria []domain.Criterion `json:"criteria" minItems:"1" maxItems:"10"`
}

type RubricUpdate struct {
	RubricForm
	Retired bool `json:"retired" doc:"A retired rubric cannot be put on new work."`
}

type Rubric struct {
	ID value.ID `json:"id" format:"uuid" maxLength:"36"`
	RubricForm
	Retired    bool    `json:"retired"`
	Most       int32   `json:"most" minimum:"1" maximum:"100" doc:"The highest total of the criteria."`
	Mine       bool    `json:"mine" doc:"The caller wrote it and may change it."`
	AuthorName *string `json:"authorName,omitempty" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$"`
	Version    int32   `json:"version" minimum:"1" maximum:"2147483647"`
}

func (Rubric) SchemaDescription() string { return "Criteria with levels and points, written once." }

type RubricList struct {
	Items      []Rubric `json:"items" maxItems:"200"`
	NextCursor *string  `json:"nextCursor,omitempty" maxLength:"36" pattern:"^[0-9a-f-]*$" nullable:"false"`
}

type AssessmentRubric struct {
	RubricID *value.ID `json:"rubricId,omitempty" format:"uuid" maxLength:"36" doc:"Absent takes the rubric off."`
}

// ChildRubricResult is the levels of one grade book column, as published with the report cards.
type ChildRubricResult struct {
	AssessmentID value.ID `json:"assessmentId" format:"uuid" maxLength:"36"`
	domain.PublishedLevels
}

type ChildRubricResults struct {
	Items      []ChildRubricResult `json:"items" maxItems:"200" doc:"Newest column first."`
	NextCursor *string             `json:"nextCursor,omitempty" maxLength:"36" pattern:"^[0-9a-f-]*$" nullable:"false"`
}

type (
	listRubricsInput struct {
		Limit  int      `query:"limit" minimum:"1" maximum:"200" default:"50" doc:"Maximum records per page."`
		Cursor value.ID `query:"cursor" format:"uuid" maxLength:"36" doc:"Token from the previous page."`
	}
	addRubricInput struct {
		app.OnceKey
		Body RubricForm
	}
	saveRubricInput struct {
		ID value.ID `path:"rubricId" format:"uuid" maxLength:"36" doc:"Rubric ID."`
		app.ReadVersion
		Body RubricUpdate
	}
	assessmentRubricInput struct {
		BookPath
		Assessment value.ID `path:"assessmentId" format:"uuid" maxLength:"36" doc:"Assessment ID: a column of the grade book."`
		app.StartVersion
		Body AssessmentRubric
	}
)

func (h Handler) rubricContracts(c app.Contracts) {
	app.Handle[listRubricsInput, result[RubricList]](c, "unit", "grading.gradebook.read", huma.Operation{
		OperationID: "listRubrics", Method: "GET", Path: "/rubrics", Summary: "Daftar rubrik", Description: "Every rubric of the unit, newest first." + always + ".", Errors: []int{409},
	}, h.listRubrics)
	app.Handle[addRubricInput, app.CreatedBody[Rubric]](c, "unit", "grading.gradebook.update", huma.Operation{
		OperationID: "createRubric", Method: "POST", Path: "/rubrics", Summary: "Tulis atau salin rubrik", DefaultStatus: 201, RequestBody: body("The criteria with their levels."),
		Description: "The highest total is at most 100." + always + ", idempotency-key-reused.", Errors: []int{409},
	}, h.addRubric)
	app.Handle[saveRubricInput, result[Rubric]](c, "unit", "grading.gradebook.update", huma.Operation{
		OperationID: "updateRubric", Method: "PATCH", Path: "/rubrics/{rubricId}", Summary: "Ubah atau pensiunkan rubrik", RequestBody: body("The whole rubric."),
		Description: "Only the caller's own. Work that already carries it keeps its copy." + always + changed + ".", Errors: []int{409, 412, 428},
	}, h.saveRubric)
	app.Handle[assessmentRubricInput, result[Gradebook]](c, "unit", "grading.gradebook.update", huma.Operation{
		OperationID: "setAssessmentRubric", Method: "PUT", Path: books + "/assessments/{assessmentId}/rubric", Summary: "Nilai kolom dengan rubrik", RequestBody: body("The rubric."),
		Description: "Before the first score of the column; its highest total is 100." + always + changed + ", rubric-points, rubric-scored, rubric-retired, rubric-sourced, gradebook-locked, report-locked.", Errors: []int{409, 412, 428},
	}, h.setAssessmentRubric)
}

func rubricBody(r domain.Rubric, me value.ID, names map[value.ID]string) Rubric {
	return Rubric{ID: r.ID, RubricForm: RubricForm{Title: r.Title, Criteria: r.Criteria}, Retired: r.Retired, Most: domain.Most(r.Criteria),
		Mine: r.Author == me && me != (value.ID{}), AuthorName: named(names, &r.Author), Version: r.Version}
}

func (h Handler) listRubrics(ctx context.Context, in *listRubricsInput) (*result[RubricList], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	page, err := h.service.Rubrics(ctx, in.Cursor, in.Limit)
	if err != nil {
		return nil, problem(err)
	}
	staff := make([]value.ID, len(page.Items))
	for i, r := range page.Items {
		staff[i] = r.Author
	}
	names, err := h.service.School.StaffNames(ctx, staff)
	if err != nil {
		return nil, problem(err)
	}
	out := RubricList{Items: make([]Rubric, len(page.Items))}
	for i, r := range page.Items {
		out.Items[i] = rubricBody(r, page.Me, names)
	}
	if page.More {
		out.NextCursor = new(page.Items[len(page.Items)-1].ID.String())
	}
	return private(out), nil
}

// wrote answers with a rubric the caller just wrote.
func (h Handler) wrote(ctx context.Context, r domain.Rubric) (Rubric, error) {
	names, err := h.service.School.StaffNames(ctx, []value.ID{r.Author})
	if err != nil {
		return Rubric{}, problem(err)
	}
	return rubricBody(r, r.Author, names), nil
}

func (h Handler) addRubric(ctx context.Context, in *addRubricInput) (*app.CreatedBody[Rubric], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	r, replay, err := h.service.AddRubric(ctx, in.Key, domain.Rubric{Title: in.Body.Title, Criteria: in.Body.Criteria})
	if err != nil {
		return nil, problem(err)
	}
	out, err := h.wrote(ctx, r)
	if err != nil {
		return nil, err
	}
	return app.Created(out, replay), nil
}

func (h Handler) saveRubric(ctx context.Context, in *saveRubricInput) (*result[Rubric], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	r, err := h.service.SaveRubric(ctx, in.Version(), domain.Rubric{ID: in.ID, Title: in.Body.Title, Criteria: in.Body.Criteria, Retired: in.Body.Retired})
	if err != nil {
		return nil, problem(err)
	}
	out, err := h.wrote(ctx, r)
	if err != nil {
		return nil, err
	}
	return private(out), nil
}

func (h Handler) setAssessmentRubric(ctx context.Context, in *assessmentRubricInput) (*result[Gradebook], error) {
	var rubric value.ID
	if in.Body.RubricID != nil {
		rubric = *in.Body.RubricID
	}
	return h.book(ctx, func() (application.Sheet, error) {
		return h.service.SetAssessmentRubric(ctx, in.Teaching, in.Semester, version(in.Match), in.Assessment, rubric)
	})
}

func (h Handler) childRubrics(ctx context.Context, in *listRubricsInput) (*result[ChildRubricResults], error) {
	if h.family == nil {
		return nil, errNoDatabase
	}
	rows, more, err := h.family.Rubrics(ctx, in.Cursor, in.Limit)
	if err != nil {
		return nil, problem(err)
	}
	out := ChildRubricResults{Items: make([]ChildRubricResult, len(rows))}
	for i, r := range rows {
		out.Items[i] = ChildRubricResult{AssessmentID: r.Work, PublishedLevels: r.Result}
	}
	if more {
		out.NextCursor = new(rows[len(rows)-1].Work.String())
	}
	return private(out), nil
}
