package http

import (
	"context"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/admission/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/admission/internal/domain"
)

type SelectionStep struct {
	Kind   string `json:"kind" enum:"observation,written_test,child_interview,parent_interview,quran,health,placement" maxLength:"16"`
	Weight int32  `json:"weight,omitempty" minimum:"0" maximum:"100" doc:"Above 0 the step needs a mark, which counts towards the score. Only where the wave ranks by score."`
}

// SessionPlan is a day, a time and a place of a step.
type SessionPlan struct {
	Day         value.Date `json:"day" format:"date" maxLength:"10"`
	StartsAt    string     `json:"startsAt" minLength:"5" maxLength:"5" pattern:"^([01][0-9]|2[0-3]):[0-5][0-9]$"`
	EndsAt      string     `json:"endsAt" minLength:"5" maxLength:"5" pattern:"^([01][0-9]|2[0-3]):[0-5][0-9]$"`
	Place       string     `json:"place" minLength:"1" maxLength:"120" pattern:"^[^\\x00-\\x1f]*$"`
	Room        int32      `json:"room" minimum:"1" maximum:"1000" doc:"How many children fit."`
	FamilyPicks bool       `json:"familyPicks,omitempty" doc:"Families choose this session themselves, until the day before."`
	ExaminerID  *value.ID  `json:"examinerId,omitempty" format:"uuid" maxLength:"36" doc:"The staff member who holds it and records the results."`
}

type NewSession struct {
	SessionPlan
	Step string `json:"step" enum:"observation,written_test,child_interview,parent_interview,quran,health,placement" maxLength:"16"`
}

type StepResult struct {
	ID      value.ID `json:"id" format:"uuid" maxLength:"36"`
	Outcome string   `json:"outcome" enum:"done,absent,waived" maxLength:"6"`
	Mark    *float64 `json:"mark,omitempty" minimum:"0" maximum:"100"`
	Verdict string   `json:"verdict,omitempty" enum:"fits,talk,unfit" maxLength:"5" doc:"fits, needs talk, or does not fit."`
	Note    string   `json:"note,omitempty" maxLength:"1000" pattern:"^[^\\x00-\\x08\\x0b-\\x1f]*$" doc:"For staff. The reason when the step was waived."`
	By      Handled  `json:"by"`
}

type SessionChild struct {
	ApplicationID value.ID    `json:"applicationId" format:"uuid" maxLength:"36"`
	Number        int32       `json:"number" minimum:"1" maximum:"2147483647"`
	Name          string      `json:"name" maxLength:"150" pattern:"^[^\\x00-\\x1f]*$"`
	Result        *StepResult `json:"result,omitempty"`
}

type SelectionSession struct {
	ID value.ID `json:"id" format:"uuid" maxLength:"36"`
	SessionPlan
	Step         string         `json:"step" enum:"observation,written_test,child_interview,parent_interview,quran,health,placement" maxLength:"16"`
	Marked       bool           `json:"marked" doc:"A result of this step needs a mark."`
	IntakeID     value.ID       `json:"intakeId" format:"uuid" maxLength:"36"`
	IntakeName   string         `json:"intakeName" maxLength:"80" pattern:"^[^\\x00-\\x1f]*$"`
	ExaminerName string         `json:"examinerName,omitempty" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$"`
	Children     []SessionChild `json:"children" maxItems:"1000"`
	Version      int32          `json:"version" minimum:"1" maximum:"2147483647"`
}

type UnplacedStep struct {
	Step     string         `json:"step" enum:"observation,written_test,child_interview,parent_interview,quran,health,placement" maxLength:"16"`
	Children []SessionChild `json:"children" maxItems:"10000"`
}

type IntakeSessions struct {
	Items    []SelectionSession `json:"items" maxItems:"2000"`
	Unplaced []UnplacedStep     `json:"unplaced" maxItems:"7" doc:"Registered children who still need a session, by step."`
}

type MySessions struct {
	Items []SelectionSession `json:"items" maxItems:"2000"`
}

type SessionChildren struct {
	ApplicationIDs []value.ID `json:"applicationIds" maxItems:"1000" format:"uuid" maxLength:"36" doc:"Everybody in the session. One who is left out loses the place."`
}

type NewStepResult struct {
	Outcome  string    `json:"outcome" enum:"done,absent" maxLength:"6"`
	Mark     *float64  `json:"mark,omitempty" minimum:"0" maximum:"100" doc:"At most two decimals. Only where the step counts."`
	Verdict  string    `json:"verdict,omitempty" enum:"fits,talk,unfit" maxLength:"5" doc:"Required where the step has no mark."`
	Note     string    `json:"note,omitempty" maxLength:"1000" pattern:"^[^\\x00-\\x08\\x0b-\\x1f]*$"`
	Replaces *value.ID `json:"replaces,omitempty" format:"uuid" maxLength:"36" doc:"The result this one corrects."`
}

// StepProgress is where one child stands in one step.
type StepProgress struct {
	Kind    string        `json:"kind" enum:"observation,written_test,child_interview,parent_interview,quran,health,placement" maxLength:"16"`
	Marked  bool          `json:"marked" doc:"A result needs a mark."`
	Settled bool          `json:"settled" doc:"Done or waived."`
	Session *SessionBrief `json:"session,omitempty"`
	Result  *StepResult   `json:"result,omitempty"`
}

type SessionBrief struct {
	ID       value.ID   `json:"id" format:"uuid" maxLength:"36"`
	Day      value.Date `json:"day" format:"date" maxLength:"10"`
	StartsAt string     `json:"startsAt" maxLength:"5" pattern:"^([01][0-9]|2[0-3]):[0-5][0-9]$"`
	EndsAt   string     `json:"endsAt" maxLength:"5" pattern:"^([01][0-9]|2[0-3]):[0-5][0-9]$"`
	Place    string     `json:"place" maxLength:"120" pattern:"^[^\\x00-\\x1f]*$"`
}

// OwnStep is a step as the family sees it: when it is and whether it is over, never what came of it.
type OwnStep struct {
	Kind    string         `json:"kind" enum:"observation,written_test,child_interview,parent_interview,quran,health,placement" maxLength:"16"`
	Settled bool           `json:"settled"`
	Session *SessionBrief  `json:"session,omitempty"`
	Choices []SessionBrief `json:"choices" maxItems:"2000" doc:"Sessions with room that the family may choose now."`
}

type SessionChoice struct {
	SessionID value.ID `json:"sessionId" format:"uuid" maxLength:"36"`
}

func (SelectionStep) SchemaDescription() string    { return "A step of the selection of a wave." }
func (SessionPlan) SchemaDescription() string      { return "When and where a step is held." }
func (NewSession) SchemaDescription() string       { return "A session to plan." }
func (StepResult) SchemaDescription() string       { return "What was recorded about a child in a step." }
func (SessionChild) SchemaDescription() string     { return "A child in a session." }
func (SelectionSession) SchemaDescription() string { return "A session with its children." }
func (UnplacedStep) SchemaDescription() string     { return "Who still needs a session of a step." }
func (IntakeSessions) SchemaDescription() string   { return "The sessions of a wave by day." }
func (MySessions) SchemaDescription() string       { return "The sessions the caller holds." }
func (SessionChildren) SchemaDescription() string  { return "Who sits in a session." }
func (NewStepResult) SchemaDescription() string    { return "The result of a step." }
func (StepProgress) SchemaDescription() string     { return "Where a child stands in a step." }
func (SessionBrief) SchemaDescription() string     { return "The day, time and place of a session." }
func (OwnStep) SchemaDescription() string          { return "A step as the family sees it." }
func (SessionChoice) SchemaDescription() string    { return "The session a family chose." }

type (
	SessionPath struct {
		ID value.ID `path:"sessionId" format:"uuid" maxLength:"36" doc:"Session ID."`
	}
	StepPath struct {
		Step string `path:"step" enum:"observation,written_test,child_interview,parent_interview,quran,health,placement" maxLength:"16" doc:"Step of the wave."`
	}
	mySessionsInput    struct{}
	createSessionInput struct {
		WavePath
		Key
		Body NewSession
	}
	updateSessionInput struct {
		SessionPath
		IfMatch
		Body SessionPlan
	}
	deleteSessionInput struct {
		SessionPath
		IfMatch
	}
	placeInput struct {
		SessionPath
		IfMatch
		Body SessionChildren
	}
	recordResultInput struct {
		ApplicationPath
		StepPath
		Body NewStepResult
	}
	waiveInput struct {
		ApplicationPath
		StepPath
		IfMatch
		Body AdmissionReason
	}
	voidResultInput struct {
		ApplicationPath
		StepPath
		IfMatch
	}
	chooseSessionInput struct {
		Code
		StepPath
		Body SessionChoice
	}
)

const sessionProblems = always + ", intake-state, session-full"

func (h Handler) stepContracts(c app.Contracts) {
	app.Handle[WavePath, result[IntakeSessions]](c, "unit", "admission.application.read", huma.Operation{
		OperationID: "listSessions", Method: "GET", Path: "/intakes/{intakeId}/sessions", Summary: "List the sessions of a wave", Description: "By day, with their children and who has no session yet. The read is audited." + always + ".", Errors: []int{409},
	}, h.listSessions)
	app.Handle[createSessionInput, result[SelectionSession]](c, "unit", "admission.application.review", huma.Operation{
		OperationID: "createSession", Method: "POST", Path: "/intakes/{intakeId}/sessions", Summary: "Plan a session", DefaultStatus: 201, RequestBody: body("The step, the day and the place."),
		Description: "Of a step of an open or closed wave." + sessionProblems + ", idempotency-key-reused.", Errors: []int{409},
	}, h.createSession)
	app.Handle[updateSessionInput, result[SelectionSession]](c, "unit", "admission.application.review", huma.Operation{
		OperationID: "updateSession", Method: "PUT", Path: "/sessions/{sessionId}", Summary: "Move a session", RequestBody: body("The whole plan."),
		Description: "Its children stay in it." + sessionProblems + changed + ".", Errors: []int{409, 412, 428},
	}, h.updateSession)
	app.Handle[deleteSessionInput, struct{}](c, "unit", "admission.application.review", huma.Operation{
		OperationID: "deleteSession", Method: "DELETE", Path: "/sessions/{sessionId}", Summary: "Remove an empty session", DefaultStatus: 204,
		Description: "Only while nobody sits in it." + always + changed + ", session-used.", Errors: []int{409, 412, 428},
	}, h.deleteSession)
	app.Handle[placeInput, result[SelectionSession]](c, "unit", "admission.application.review", huma.Operation{
		OperationID: "placeApplicants", Method: "PUT", Path: "/sessions/{sessionId}/applicants", Summary: "Say who sits in a session", RequestBody: body("Everybody in the session."),
		Description: "A child who sat in another session of the step moves here." + sessionProblems + changed + ", application-state, step-has-result.", Errors: []int{409, 412, 428},
	}, h.placeApplicants)
	app.Handle[mySessionsInput, result[MySessions]](c, "unit", "admission.step_result.update", huma.Operation{
		OperationID: "listMySessions", Method: "GET", Path: "/my-sessions", Summary: "List the sessions the caller holds", Description: "From the last 30 days on. The read is audited." + always + ".", Errors: []int{409},
	}, h.listMySessions)
	app.Handle[recordResultInput, result[StepResult]](c, "unit", "admission.step_result.update", huma.Operation{
		OperationID: "recordStepResult", Method: "PUT", Path: "/applications/{applicationId}/results/{step}", Summary: "Record the result of a step", RequestBody: body("The result."),
		Description: "Whoever holds the session, or the office. A correction names the result it replaces, which stays on record as voided." + always + ", application-state, step-has-result.", Errors: []int{409},
	}, h.recordStepResult)
	app.Handle[waiveInput, result[Application]](c, "unit", "admission.application.review", huma.Operation{
		OperationID: "waiveStep", Method: "POST", Path: "/applications/{applicationId}/results/{step}/waive", Summary: "Let a child skip a step", RequestBody: body("Why."),
		Description: "At least one step that counts stays." + always + changed + ", application-state, step-has-result.", Errors: []int{409, 412, 428},
	}, func(ctx context.Context, in *waiveInput) (*result[Application], error) {
		if h.service == nil {
			return nil, errNoDatabase
		}
		a, i, err := h.service.Waive(ctx, in.ID, version(in.Match), domain.StepKind(in.Step), in.Body.Reason)
		return h.application(ctx, a, i, err)
	})
	app.Handle[voidResultInput, result[Application]](c, "unit", "admission.application.review", huma.Operation{
		OperationID: "voidStepResult", Method: "DELETE", Path: "/applications/{applicationId}/results/{step}", Summary: "Take the result of a step back", DefaultStatus: 200,
		Description: "The step can be planned again. The old result stays on record as voided." + always + changed + ", application-state.", Errors: []int{409, 412, 428},
	}, func(ctx context.Context, in *voidResultInput) (*result[Application], error) {
		if h.service == nil {
			return nil, errNoDatabase
		}
		a, i, err := h.service.Void(ctx, in.ID, version(in.Match), domain.StepKind(in.Step))
		return h.application(ctx, a, i, err)
	})
	public(c, h, "admission.own_application.update", h.limits.codes, huma.Operation{
		OperationID: "chooseOwnSession", Security: withCode, Method: "PUT", Path: "/own-application/sessions/{step}", Summary: "Choose a session", RequestBody: body("The session."),
		Description: "One of those the school lets families choose, until the day before it." + family + "own-application-not-found, submission-state, application-state, session-full, step-has-result.", Errors: []int{409},
	}, func(ctx context.Context, in *chooseSessionInput) (OwnApplication, error) {
		return h.own(h.families.Choose(ctx, in.Code.Code, domain.StepKind(in.Step), in.Body.SessionID))
	})
}

func (p SessionPlan) domain() domain.Sitting {
	return domain.Sitting{Day: p.Day, Starts: p.StartsAt, Ends: p.EndsAt, Place: p.Place, Room: p.Room, FamilyPicks: p.FamilyPicks, Examiner: p.ExaminerID}
}

func (h Handler) sessions(ctx context.Context, held ...application.Held) ([]SelectionSession, error) {
	people := []*domain.Person{}
	for _, x := range held {
		if x.Examiner != nil {
			people = append(people, &domain.Person{Staff: *x.Examiner})
		}
		for _, c := range x.Children {
			if c.Result != nil {
				people = append(people, &c.Result.By)
			}
		}
	}
	s, err := h.staff(ctx, people...)
	if err != nil {
		return nil, err
	}
	out := make([]SelectionSession, len(held))
	for n, x := range held {
		b := SelectionSession{
			ID: x.ID, Step: string(x.Step), Marked: x.Wave.Marks(x.Step), IntakeID: x.Intake, IntakeName: x.Wave.Name, Version: x.Version, Children: childrenBody(x.Children, s),
			SessionPlan: SessionPlan{Day: x.Day, StartsAt: x.Starts, EndsAt: x.Ends, Place: x.Place, Room: x.Room, FamilyPicks: x.FamilyPicks, ExaminerID: x.Examiner},
		}
		if x.Examiner != nil {
			b.ExaminerName = s.names[*x.Examiner]
		}
		out[n] = b
	}
	return out, nil
}

func childrenBody(rows []application.Placed, s staff) []SessionChild {
	out := make([]SessionChild, len(rows))
	for n, p := range rows {
		out[n] = SessionChild{ApplicationID: p.Application, Number: p.Number, Name: p.Name, Result: s.result(p.Result)}
	}
	return out
}

func (s staff) result(r *domain.Result) *StepResult {
	if r == nil {
		return nil
	}
	return &StepResult{ID: r.ID, Outcome: string(r.Outcome), Mark: points(r.Mark), Verdict: r.Verdict, Note: r.Note, By: s.did(r.By)}
}

func (h Handler) listSessions(ctx context.Context, in *WavePath) (*result[IntakeSessions], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	held, left, err := h.service.Sessions(ctx, in.ID)
	if err != nil {
		return nil, problem(err)
	}
	items, err := h.sessions(ctx, held...)
	if err != nil {
		return nil, problem(err)
	}
	out := IntakeSessions{Items: items, Unplaced: make([]UnplacedStep, len(left))}
	for n, x := range left {
		out.Unplaced[n] = UnplacedStep{Step: string(x.Step), Children: childrenBody(x.Children, staff{})}
	}
	return private(out), nil
}

func (h Handler) listMySessions(ctx context.Context, _ *mySessionsInput) (*result[MySessions], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	held, err := h.service.MySessions(ctx)
	if err != nil {
		return nil, problem(err)
	}
	items, err := h.sessions(ctx, held...)
	if err != nil {
		return nil, problem(err)
	}
	return private(MySessions{Items: items}), nil
}

func (h Handler) oneSession(ctx context.Context, x application.Held, err error) (*result[SelectionSession], error) {
	if err != nil {
		return nil, problem(err)
	}
	items, err := h.sessions(ctx, x)
	if err != nil {
		return nil, problem(err)
	}
	return private(items[0]), nil
}

func (h Handler) createSession(ctx context.Context, in *createSessionInput) (*result[SelectionSession], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	x := in.Body.domain()
	x.Intake, x.Step = in.ID, domain.StepKind(in.Body.Step)
	held, replayed, err := h.service.CreateSession(ctx, x, in.Key.Key)
	out, err := h.oneSession(ctx, held, err)
	return replay(out, replayed), err
}

func (h Handler) updateSession(ctx context.Context, in *updateSessionInput) (*result[SelectionSession], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	held, err := h.service.UpdateSession(ctx, in.ID, version(in.Match), in.Body.domain())
	return h.oneSession(ctx, held, err)
}

func (h Handler) deleteSession(ctx context.Context, in *deleteSessionInput) (*struct{}, error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	if err := h.service.DeleteSession(ctx, in.ID, version(in.Match)); err != nil {
		return nil, problem(err)
	}
	return &struct{}{}, nil
}

func (h Handler) placeApplicants(ctx context.Context, in *placeInput) (*result[SelectionSession], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	held, err := h.service.Place(ctx, in.ID, version(in.Match), in.Body.ApplicationIDs)
	return h.oneSession(ctx, held, err)
}

func (h Handler) recordStepResult(ctx context.Context, in *recordResultInput) (*result[StepResult], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	mark, err := hundredths(in.Body.Mark)
	if err != nil {
		return nil, err
	}
	r, err := h.service.Record(ctx, domain.Result{
		Application: in.ID, Step: domain.StepKind(in.Step), Outcome: domain.StepOutcome(in.Body.Outcome), Mark: mark, Verdict: in.Body.Verdict, Note: in.Body.Note,
	}, in.Body.Replaces)
	if err != nil {
		return nil, problem(err)
	}
	s, err := h.staff(ctx, &r.By)
	if err != nil {
		return nil, problem(err)
	}
	return private(*s.result(&r)), nil
}

func stepBodies(steps []domain.Step) []SelectionStep {
	out := make([]SelectionStep, len(steps))
	for n, s := range steps {
		out[n] = SelectionStep{Kind: string(s.Kind), Weight: s.Weight}
	}
	return out
}

func stepNames(steps []domain.Step) []string {
	out := make([]string, len(steps))
	for n, s := range steps {
		out[n] = string(s.Kind)
	}
	return out
}

func stepsOf(steps []SelectionStep) []domain.Step {
	out := make([]domain.Step, len(steps))
	for n, s := range steps {
		out[n] = domain.Step{Kind: domain.StepKind(s.Kind), Weight: s.Weight}
	}
	return out
}

func brief(s domain.Sitting) SessionBrief {
	return SessionBrief{ID: s.ID, Day: s.Day, StartsAt: s.Starts, EndsAt: s.Ends, Place: s.Place}
}

func progressBody(a domain.Application, i domain.Intake, s staff) []StepProgress {
	out := make([]StepProgress, len(i.Steps))
	for n, step := range i.Steps {
		out[n] = StepProgress{Kind: string(step.Kind), Marked: i.Marks(step.Kind), Settled: a.IsSettled(step.Kind), Result: s.result(a.Result(step.Kind))}
		if x := a.Sitting(step.Kind); x != nil {
			b := brief(*x)
			out[n].Session = &b
		}
	}
	return out
}

func ownSteps(o application.Own, now time.Time) []OwnStep {
	out := make([]OwnStep, len(o.Intake.Steps))
	for n, step := range o.Intake.Steps {
		row := OwnStep{Kind: string(step.Kind), Choices: []SessionBrief{}}
		if a := o.Application; a != nil {
			row.Settled = a.IsSettled(step.Kind)
			if x := a.Sitting(step.Kind); x != nil {
				b := brief(*x)
				row.Session = &b
			}
			for _, x := range o.Sittings {
				if x.Step == step.Kind && x.Taken < x.Room && a.Pick(x, now) == nil {
					row.Choices = append(row.Choices, brief(x))
				}
			}
		}
		out[n] = row
	}
	return out
}
