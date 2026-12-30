package http

import (
	"context"

	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/grading"
	"github.com/cendekia-app/platform/apps/backend/modules/learning/internal/application"
)

type ChildAssignment struct {
	ID value.ID `json:"id" format:"uuid" maxLength:"36"`
	AssignmentText
	SubjectName string           `json:"subjectName" maxLength:"100" pattern:"^[^\\x00-\\x1f]*$"`
	State       *string          `json:"state,omitempty" enum:"handed_in,late,missing,excused" maxLength:"9" doc:"Absent while nothing came in and nothing is recorded."`
	Score       *int32           `json:"score,omitempty" minimum:"0" maximum:"100"`
	Note        string           `json:"note,omitempty" required:"false" maxLength:"500" pattern:"^[^\\x00-\\x08\\x0b\\x0c\\x0e-\\x1f]*$" doc:"From the teacher."`
	Sent        *HandedIn        `json:"sent,omitempty" doc:"What the pupil handed in on screen."`
	Rubric      []grading.Judged `json:"rubric,omitempty" maxItems:"10" doc:"The level reached per criterion, for a score given with a rubric."`
	Open        bool             `json:"open" doc:"The pupil may hand in on screen, or hand in again."`
}

type ChildAssignments struct {
	Items []ChildAssignment `json:"items" maxItems:"500" doc:"The next one due first, until 90 days after the due day."`
}

type HandInForm struct {
	Text string `json:"text" minLength:"1" maxLength:"10000" pattern:"^[^\\x00-\\x08\\x0b\\x0c\\x0e-\\x1f]*$" doc:"Replaces the text before it."`
}

type handInInput struct {
	AssignmentPath
	Body HandInForm
}

func (h Handler) familyContracts(c app.Contracts) {
	const child = " Problems: child-not-found, learning-off"
	app.Handle[struct{}, app.PrivateBody[ChildAssignments]](c, app.ChildScope, "learning.child_work.read", huma.Operation{
		OperationID: "listChildAssignments", Method: "GET", Path: "/family/assignments", Summary: "Read the assignments of one's own child", Description: "Those of the class of today with the record of the child. The read is audited." + child + ".",
	}, h.childAssignments)
	app.Handle[handInInput, app.PrivateBody[ChildAssignment]](c, app.ChildScope, "learning.child_work.submit", huma.Operation{
		OperationID: "handInAssignment", Method: "PUT", Path: "/family/assignments/{assignmentId}/answer", Summary: "Hand in one's own work on screen", RequestBody: body("The whole text."),
		Description: "Only the pupil's own account, and until the teacher recorded something." + child + ", learning-closed.", Errors: []int{409},
	}, h.handIn)
}

func childAssignment(t application.Task) ChildAssignment {
	out := ChildAssignment{ID: t.ID, AssignmentText: AssignmentText{Title: t.Title, Topic: t.Topic, Instructions: t.Instructions, GivenOn: t.GivenOn, DueOn: t.DueOn, Scored: t.Scored, OnScreen: t.OnScreen},
		SubjectName: t.Subject, Score: t.Work.Score, Note: t.Work.Note, Sent: handedIn(t.Answer), Open: t.Open, Rubric: t.Rubric}
	if t.Work.State != "" {
		out.State = &t.Work.State
	}
	return out
}

func (h Handler) childAssignments(ctx context.Context, _ *struct{}) (*app.PrivateBody[ChildAssignments], error) {
	if h.family == nil {
		return nil, errNoDatabase
	}
	rows, err := h.family.Tasks(ctx)
	if err != nil {
		return nil, problem(err)
	}
	out := ChildAssignments{Items: make([]ChildAssignment, len(rows))}
	for i, t := range rows {
		out.Items[i] = childAssignment(t)
	}
	return app.Private(out), nil
}

func (h Handler) handIn(ctx context.Context, in *handInInput) (*app.PrivateBody[ChildAssignment], error) {
	if h.family == nil {
		return nil, errNoDatabase
	}
	t, err := h.family.HandIn(ctx, in.ID, in.Body.Text)
	if err != nil {
		return nil, problem(err)
	}
	return app.Private(childAssignment(t)), nil
}
