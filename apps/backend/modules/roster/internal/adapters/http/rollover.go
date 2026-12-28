package http

import (
	"context"
	"slices"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/server"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/access"
	"github.com/cendekia-app/platform/apps/backend/modules/roster/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/roster/internal/domain"
)

const (
	rolloverRead = "roster.rollover.read"
	// RolloverFlag keeps the year rollover off for real units until its spec is approved.
	RolloverFlag = "roster.rollover"
)

type RolloverPath struct {
	RolloverID value.ID `path:"rolloverId" format:"uuid" maxLength:"36" doc:"Rollover plan ID."`
}

type CreateYearRolloverRequest struct {
	SourceYearID value.ID `json:"sourceYearId" format:"uuid" maxLength:"36" doc:"The active school year."`
}

func (CreateYearRolloverRequest) SchemaDescription() string { return "The school year to close." }

type DecideYearRolloverRequest struct {
	SourceClassGroupID *value.ID   `json:"sourceClassGroupId,omitempty" format:"uuid" maxLength:"36" nullable:"false" doc:"Every pupil of this class. Leave out studentIds."`
	StudentIDs         []value.ID  `json:"studentIds,omitempty" minItems:"1" maxItems:"200" uniqueItems:"true" format:"uuid" maxLength:"36" nullable:"false" doc:"Only these pupils."`
	Outcome            string      `json:"outcome" enum:"promote,repeat,graduate"`
	TargetClassGroupID *value.ID   `json:"targetClassGroupId,omitempty" format:"uuid" maxLength:"36" nullable:"false" doc:"Class in the next year, for promote and repeat."`
	Reason             string      `json:"reason,omitempty" enum:"school_decision,continued_learning,attendance" doc:"Only for repeat."`
	DecisionReference  string      `json:"decisionReference,omitempty" maxLength:"100" pattern:"^[A-Za-z0-9][A-Za-z0-9 _.:/-]{0,99}$" doc:"Number of the school's decision, for repeat and graduate."`
	GraduatesOn        *value.Date `json:"graduatesOn,omitempty" format:"date" maxLength:"10" nullable:"false" doc:"Graduation date, for graduate."`
}

func (DecideYearRolloverRequest) SchemaDescription() string {
	return "One decision for a whole class or for chosen pupils. It applies to all of them or to none."
}

// Resolve asks for a class or pupils, never both.
func (r *DecideYearRolloverRequest) Resolve(_ huma.Context, path *huma.PathBuffer) []error {
	if (r.SourceClassGroupID == nil) == (len(r.StudentIDs) == 0) {
		return []error{&huma.ErrorDetail{Location: path.With("studentIds"), Message: "Pilih satu rombel atau beberapa murid"}}
	}
	return nil
}

type LockYearRolloverRequest struct {
	ApprovalReference   string `json:"approvalReference" minLength:"1" maxLength:"100" pattern:"^[A-Za-z0-9][A-Za-z0-9 _.:/-]{0,99}$" doc:"Number of the principal's decision."`
	AcknowledgeWarnings bool   `json:"acknowledgeWarnings" doc:"The principal has read every warning."`
}

func (LockYearRolloverRequest) SchemaDescription() string {
	return "The principal's approval to close the year and open the next."
}

type RolloverCheck struct {
	Code        string        `json:"code" enum:"undecided,class_invalid,teacher_invalid,over_capacity,graduates_savings,unpaid_fees,reports_unpublished"`
	Severity    string        `json:"severity" enum:"blocker,warning"`
	Count       int32         `json:"count" format:"int32" minimum:"1" maximum:"1000000"`
	TotalAmount *value.Rupiah `json:"totalAmount,omitempty" format:"int64" minimum:"0" maximum:"9000000000000000" nullable:"false" doc:"Whole rupiah, only for readers of the unit's money."`
}

func (RolloverCheck) SchemaDescription() string {
	return "Something that blocks the plan or that the principal must acknowledge."
}

type RolloverTarget struct {
	ClassGroupID value.ID `json:"classGroupId" format:"uuid" maxLength:"36"`
	Name         string   `json:"name" maxLength:"50" pattern:"^[^\\x00-\\x1f\\x7f]+$"`
	Count        int32    `json:"count" format:"int32" minimum:"1" maximum:"1000000"`
}

func (RolloverTarget) SchemaDescription() string { return "Where some of a class's pupils go." }

type RolloverClass struct {
	ClassGroupID *value.ID        `json:"classGroupId,omitempty" format:"uuid" maxLength:"36" nullable:"false" doc:"Absent for pupils without a class."`
	Name         string           `json:"name" maxLength:"50" pattern:"^[^\\x00-\\x1f\\x7f]*$"`
	GradeLevelID *value.ID        `json:"gradeLevelId,omitempty" format:"uuid" maxLength:"36" nullable:"false"`
	MayGraduate  bool             `json:"mayGraduate"`
	Pupils       int32            `json:"pupils" format:"int32" minimum:"0" maximum:"1000000"`
	Promoted     int32            `json:"promoted" format:"int32" minimum:"0" maximum:"1000000"`
	Repeated     int32            `json:"repeated" format:"int32" minimum:"0" maximum:"1000000"`
	Graduated    int32            `json:"graduated" format:"int32" minimum:"0" maximum:"1000000"`
	Undecided    int32            `json:"undecided" format:"int32" minimum:"0" maximum:"1000000"`
	Targets      []RolloverTarget `json:"targets" maxItems:"200" nullable:"false"`
}

func (RolloverClass) SchemaDescription() string {
	return "One class of the closing year and what was decided for its pupils."
}

type YearRollover struct {
	ID             value.ID        `json:"id" format:"uuid" maxLength:"36"`
	Status         string          `json:"status" enum:"draft,submitted,locked"`
	Stale          bool            `json:"stale" doc:"Something changed after submission, so the plan must be submitted again."`
	SourceYearID   value.ID        `json:"sourceYearId" format:"uuid" maxLength:"36"`
	TargetYearID   value.ID        `json:"targetYearId" format:"uuid" maxLength:"36"`
	SourceYearName string          `json:"sourceYearName" maxLength:"9" pattern:"^[0-9]{4}/[0-9]{4}$"`
	TargetYearName string          `json:"targetYearName" maxLength:"9" pattern:"^[0-9]{4}/[0-9]{4}$"`
	StartsOn       value.Date      `json:"startsOn" format:"date" maxLength:"10" doc:"First day of the next year."`
	OpensAt        *time.Time      `json:"opensAt,omitempty" format:"date-time" maxLength:"40" nullable:"false" doc:"Earliest moment the principal may open the year. Absent until the first submission."`
	LockedAt       *time.Time      `json:"lockedAt,omitempty" format:"date-time" maxLength:"40" nullable:"false"`
	SecondPerson   bool            `json:"secondPerson" doc:"The caller neither changed nor submitted this plan."`
	Classes        []RolloverClass `json:"classes" maxItems:"200" nullable:"false"`
	Checks         []RolloverCheck `json:"checks" maxItems:"20" nullable:"false"`
	Version        int32           `json:"version" format:"int32" minimum:"1" maximum:"2147483647"`
}

func (YearRollover) SchemaDescription() string {
	return "A unit's move from the active school year to the next."
}

type YearRolloverSummary struct {
	ID           value.ID   `json:"id" format:"uuid" maxLength:"36"`
	Status       string     `json:"status" enum:"draft,submitted,locked"`
	SourceYearID value.ID   `json:"sourceYearId" format:"uuid" maxLength:"36"`
	TargetYearID value.ID   `json:"targetYearId" format:"uuid" maxLength:"36"`
	LockedAt     *time.Time `json:"lockedAt,omitempty" format:"date-time" maxLength:"40" nullable:"false"`
}

func (YearRolloverSummary) SchemaDescription() string { return "One plan in the unit's list." }

type YearRolloverPage struct {
	Items []YearRolloverSummary `json:"items" maxItems:"200" nullable:"false"`
}

func (YearRolloverPage) SchemaDescription() string { return "The unit's plans, newest first." }

type RolloverStudent struct {
	StudentID          value.ID    `json:"studentId" format:"uuid" maxLength:"36"`
	StudentName        string      `json:"studentName" maxLength:"150" pattern:"^[^\\x00-\\x1f\\x7f]+$"`
	StudentNIS         *string     `json:"studentNis,omitempty" maxLength:"20" pattern:"^[^\\x00-\\x1f]*$" nullable:"false"`
	SourceClassGroupID *value.ID   `json:"sourceClassGroupId,omitempty" format:"uuid" maxLength:"36" nullable:"false"`
	Outcome            *string     `json:"outcome,omitempty" enum:"promote,repeat,graduate" nullable:"false" doc:"Absent until decided."`
	TargetClassGroupID *value.ID   `json:"targetClassGroupId,omitempty" format:"uuid" maxLength:"36" nullable:"false"`
	TargetName         *string     `json:"targetName,omitempty" maxLength:"50" pattern:"^[^\\x00-\\x1f\\x7f]+$" nullable:"false"`
	Reason             *string     `json:"reason,omitempty" enum:"school_decision,continued_learning,attendance" nullable:"false"`
	DecisionReference  *string     `json:"decisionReference,omitempty" maxLength:"100" pattern:"^[^\\x00-\\x1f]*$" nullable:"false"`
	GraduatesOn        *value.Date `json:"graduatesOn,omitempty" format:"date" maxLength:"10" nullable:"false"`
}

func (RolloverStudent) SchemaDescription() string { return "One pupil and the decision for them." }

type RolloverStudentPage struct {
	Items      []RolloverStudent `json:"items" maxItems:"200" nullable:"false"`
	NextCursor *string           `json:"nextCursor,omitempty" maxLength:"200" nullable:"false" pattern:"^[^\\x00-\\x1f]*$"`
}

func (RolloverStudentPage) SchemaDescription() string { return "Pupils of the plan by name, then ID." }

type ContinuedSemester struct {
	Placed int32 `json:"placed" format:"int32" minimum:"0" maximum:"1000000" doc:"Pupils placed by this request."`
}

func (ContinuedSemester) SchemaDescription() string {
	return "How many pupils were carried into the second semester."
}

type listRolloverStudentsInput struct {
	RolloverPath
	server.PageParams
	SearchQuery
	SourceClassGroupID string `query:"sourceClassGroupId" format:"uuid" maxLength:"36" doc:"Only pupils of this class."`
	Unplaced           bool   `query:"unplaced" default:"false" doc:"Only pupils without a class this year."`
}

type decideRolloverInput struct {
	RolloverPath
	VersionHeaders
	Body DecideYearRolloverRequest
}

type rolloverVersionInput struct {
	RolloverPath
	VersionHeaders
}

type lockRolloverInput struct {
	RolloverPath
	VersionHeaders
	Body LockYearRolloverRequest
}

type continueSemesterInput struct {
	SemesterPath
	CreationHeaders
}

func (h *Groups) registerRollovers(c app.Contracts) {
	app.Handle[struct{}, result[YearRolloverPage]](c, "unit", rolloverRead, huma.Operation{
		OperationID: "listYearRollovers", Method: "GET", Path: "/year-rollovers",
		Summary: "List year rollovers", Description: "Newest plan first.",
	}, rolloverHandler(h, rolloverRead, false, h.listRollovers))
	app.Handle[created[CreateYearRolloverRequest], result[YearRollover]](c, "unit", "roster.rollover.create", huma.Operation{
		OperationID: "createYearRollover", Method: "POST", Path: "/year-rollovers",
		Summary:     "Prepare the next school year",
		Description: "Uses or creates the next year, copies its classes and proposes a class for every pupil. Problems: rollover-exists, rollover-year-conflict.",
		Errors:      []int{409}, DefaultStatus: 201, RequestBody: &huma.RequestBody{Description: "The year to close."},
	}, rolloverHandler(h, "roster.rollover.create", true, func(ctx context.Context, in *created[CreateYearRolloverRequest]) (*result[YearRollover], error) {
		return h.rollover(ctx)(h.Rollovers.Create(ctx, in.Body.SourceYearID, subject(ctx)))
	}))
	app.Handle[RolloverPath, result[YearRollover]](c, "unit", rolloverRead, huma.Operation{
		OperationID: "getYearRollover", Method: "GET", Path: "/year-rollovers/{rolloverId}",
		Summary: "Get year rollover", Description: "The plan, its classes and its open checks as they stand now.",
	}, rolloverHandler(h, rolloverRead, false, func(ctx context.Context, in *RolloverPath) (*result[YearRollover], error) {
		return h.rollover(ctx)(h.Rollovers.Get(ctx, in.RolloverID))
	}))
	app.Handle[listRolloverStudentsInput, result[RolloverStudentPage]](c, "unit", rolloverRead, huma.Operation{
		OperationID: "listYearRolloverStudents", Method: "GET", Path: "/year-rollovers/{rolloverId}/students",
		Summary: "List the pupils of a year rollover", Description: "Ordered by name and ID.",
	}, rolloverHandler(h, rolloverRead, false, h.listRolloverStudents))
	app.Handle[decideRolloverInput, result[YearRollover]](c, "unit", "roster.rollover.update", huma.Operation{
		OperationID: "decideYearRollover", Method: "POST", Path: "/year-rollovers/{rolloverId}/decisions",
		Summary:     "Decide for a class or for pupils",
		Description: "A submitted plan returns to draft. Problems: rollover-locked, rollover-decision-invalid.",
		Errors:      versioned(), RequestBody: &huma.RequestBody{Description: "The decision."},
	}, rolloverHandler(h, "roster.rollover.update", true, h.decideRollover))
	app.Handle[rolloverVersionInput, result[YearRollover]](c, "unit", "roster.rollover.preview", huma.Operation{
		OperationID: "submitYearRollover", Method: "POST", Path: "/year-rollovers/{rolloverId}/submit",
		Summary: "Submit year rollover", Description: "Asks the principal to open the year. Problems: rollover-locked, rollover-blocked.",
		Errors: versioned(),
	}, rolloverHandler(h, "roster.rollover.preview", true, func(ctx context.Context, in *rolloverVersionInput) (*result[YearRollover], error) {
		return h.rollover(ctx)(h.Rollovers.Submit(ctx, in.RolloverID, version(in.IfMatch), subject(ctx)))
	}))
	app.Handle[rolloverVersionInput, result[YearRollover]](c, "unit", "roster.rollover.rollback", huma.Operation{
		OperationID: "returnYearRollover", Method: "POST", Path: "/year-rollovers/{rolloverId}/return",
		Summary: "Return year rollover", Description: "Hands the plan back to the operator. Problems: rollover-not-submitted.",
		Errors: versioned(),
	}, rolloverHandler(h, "roster.rollover.rollback", true, func(ctx context.Context, in *rolloverVersionInput) (*result[YearRollover], error) {
		return h.rollover(ctx)(h.Rollovers.Return(ctx, in.RolloverID, version(in.IfMatch)))
	}))
	app.Handle[lockRolloverInput, result[YearRollover]](c, "unit", "roster.rollover.lock", huma.Operation{
		OperationID: "lockYearRollover", Method: "POST", Path: "/year-rollovers/{rolloverId}/lock",
		Summary: "Open the next school year",
		Description: "Closes the source year, records graduations and places every pupil, all at once. Problems: rollover-not-submitted, " +
			"rollover-stale, rollover-blocked, rollover-too-early, same-person-refused.",
		Errors: versioned(), RequestBody: &huma.RequestBody{Description: "The principal's approval."},
	}, rolloverHandler(h, "roster.rollover.lock", true, func(ctx context.Context, in *lockRolloverInput) (*result[YearRollover], error) {
		return h.rollover(ctx)(h.Rollovers.Open(ctx, in.RolloverID, version(in.IfMatch), application.Approval{
			Reference: in.Body.ApprovalReference, Acknowledged: in.Body.AcknowledgeWarnings, Subject: subject(ctx),
		}))
	}))
	app.Handle[continueSemesterInput, result[ContinuedSemester]](c, "unit", "roster.enrolment.create", huma.Operation{
		OperationID: "continueSemester", Method: "POST", Path: "/semesters/{semesterId}/continue",
		Summary: "Continue into the second semester",
		Description: "Places everyone who finished semester 1 in the same class. Repeating it adds only pupils who are still missing. " +
			"Problems: semester-not-continuable, school-year-closed.",
		Errors: []int{409},
	}, setupHandler(h, true, h.continueSemester))
}

func subject(ctx context.Context) string {
	scope, _ := tenancy.From(ctx)
	return scope.Subject
}

// rolloverHandler checks the rollout, the entitlement and the caller before a rollover operation.
func rolloverHandler[I, O any](h *Groups, permission string, write bool, handle func(context.Context, *I) (*O, error)) func(context.Context, *I) (*O, error) {
	return setupHandler(h, write, func(ctx context.Context, in *I) (*O, error) {
		scope, _ := tenancy.From(ctx)
		if h.Flags == nil {
			return nil, groupProblem(access.ErrNotFound)
		}
		if on, err := h.Flags.Enabled(ctx, RolloverFlag, scope.Unit, false); err != nil || !on {
			return nil, groupProblem(access.ErrNotFound)
		}
		if err := h.Access.Can(ctx, permission, access.Target{}); err != nil {
			return nil, groupProblem(err)
		}
		return handle(ctx, in)
	})
}

func (h *Groups) listRollovers(ctx context.Context, _ *struct{}) (*result[YearRolloverPage], error) {
	plans, err := h.Rollovers.List(ctx)
	if err != nil {
		return nil, groupProblem(err)
	}
	out := YearRolloverPage{Items: make([]YearRolloverSummary, len(plans))}
	for i, p := range plans {
		out.Items[i] = YearRolloverSummary{ID: p.ID, Status: p.Status, SourceYearID: p.Source, TargetYearID: p.Target, LockedAt: p.LockedAt}
	}
	return &result[YearRolloverPage]{out}, nil
}

func (h *Groups) decideRollover(ctx context.Context, in *decideRolloverInput) (*result[YearRollover], error) {
	b := in.Body
	return h.rollover(ctx)(h.Rollovers.Decide(ctx, in.RolloverID, version(in.IfMatch), application.Decision{
		Class: b.SourceClassGroupID, Students: b.StudentIDs,
		RolloverDecision: domain.RolloverDecision{
			Outcome: domain.Outcome(b.Outcome), Target: b.TargetClassGroupID, Reason: b.Reason,
			Reference: b.DecisionReference, GraduatesOn: b.GraduatesOn,
		},
	}, subject(ctx)))
}

// rollover shows a plan to the caller. Amounts are only for people who may read the unit's money.
func (h *Groups) rollover(ctx context.Context) func(application.Board, error) (*result[YearRollover], error) {
	return func(b application.Board, err error) (*result[YearRollover], error) {
		if err != nil {
			return nil, groupProblem(err)
		}
		me := subject(ctx)
		out := YearRollover{
			ID: b.ID, Status: b.Status, Stale: b.Stale, SourceYearID: b.Source, TargetYearID: b.Target,
			SourceYearName: b.SourceYear.Name, TargetYearName: b.TargetYear.Name, StartsOn: b.TargetYear.Period.Start,
			LockedAt: b.LockedAt, SecondPerson: me != b.Editor && me != b.Submitter, Classes: rolloverClasses(b.Rollover),
			Checks: make([]RolloverCheck, len(b.Checks)), Version: b.Version,
		}
		if b.Submitted != nil && b.LockedAt == nil {
			out.OpensAt = new(b.OpensAt())
		}
		for i, c := range b.Checks {
			out.Checks[i] = RolloverCheck{Code: c.Code, Severity: c.Severity, Count: c.Count}
			if c.Total != nil && h.Access.Can(ctx, moneyPermission[c.Code], access.Target{}) == nil {
				out.Checks[i].TotalAmount = c.Total
			}
		}
		return &result[YearRollover]{out}, nil
	}
}

var moneyPermission = map[string]string{"graduates_savings": "finance.account.read", "unpaid_fees": "finance.fee_invoice.read"}

func rolloverClasses(r domain.Rollover) []RolloverClass {
	names := map[value.ID]string{}
	for _, g := range r.Classes {
		names[g.ID] = g.Name
	}
	// The last row collects pupils without a class.
	out := []RolloverClass{}
	at := map[value.ID]int{}
	for _, g := range r.SourceClasses() {
		at[g.ID] = len(out)
		out = append(out, RolloverClass{ClassGroupID: &g.ID, Name: g.Name, GradeLevelID: &g.GradeLevelID, MayGraduate: r.MayGraduate(g.GradeLevelID), Targets: []RolloverTarget{}})
	}
	out = append(out, RolloverClass{Targets: []RolloverTarget{}})
	for _, p := range r.Pupils {
		i := len(out) - 1
		if p.Class != nil {
			if known, ok := at[*p.Class]; ok {
				i = known
			}
		}
		row := &out[i]
		row.Pupils++
		d, ok := r.Decision(p)
		switch {
		case !ok:
			row.Undecided++
		case d.Outcome == domain.Graduate:
			row.Graduated++
		case d.Outcome == domain.Repeat:
			row.Repeated++
		default:
			row.Promoted++
		}
		if ok && d.Target != nil {
			row.Targets = countTarget(row.Targets, *d.Target, names)
		}
	}
	for i := range out {
		slices.SortFunc(out[i].Targets, func(a, b RolloverTarget) int { return strings.Compare(a.Name, b.Name) })
	}
	if out[len(out)-1].Pupils == 0 {
		out = out[:len(out)-1]
	}
	return out
}

func countTarget(targets []RolloverTarget, id value.ID, names map[value.ID]string) []RolloverTarget {
	name, ok := names[id]
	if !ok {
		return targets // archived since; the plan reports class_invalid
	}
	for i := range targets {
		if targets[i].ClassGroupID == id {
			targets[i].Count++
			return targets
		}
	}
	return append(targets, RolloverTarget{ClassGroupID: id, Name: name, Count: 1})
}

func (h *Groups) listRolloverStudents(ctx context.Context, in *listRolloverStudentsInput) (*result[RolloverStudentPage], error) {
	b, err := h.Rollovers.Get(ctx, in.RolloverID)
	if err != nil {
		return nil, groupProblem(err)
	}
	term := strings.ToLower(strings.TrimSpace(in.Q))
	pupils := slices.DeleteFunc(slices.Clone(b.Pupils), func(p domain.RolloverPupil) bool {
		return in.SourceClassGroupID != "" && (p.Class == nil || p.Class.String() != in.SourceClassGroupID) ||
			in.Unplaced && p.Class != nil || !strings.Contains(strings.ToLower(p.Name), term)
	})
	rows, next, err := page(pupils, in.PageParams, func(p domain.RolloverPupil) value.ID { return p.Student })
	if err != nil {
		return nil, err
	}
	names := map[value.ID]string{}
	for _, g := range b.Classes {
		names[g.ID] = g.Name
	}
	out := RolloverStudentPage{Items: make([]RolloverStudent, len(rows)), NextCursor: next}
	for i, p := range rows {
		s := RolloverStudent{StudentID: p.Student, StudentName: p.Name, StudentNIS: present(p.NIS), SourceClassGroupID: p.Class}
		if d, ok := b.Decision(p); ok {
			s.Outcome, s.TargetClassGroupID, s.Reason = new(string(d.Outcome)), d.Target, present(d.Reason)
			s.DecisionReference, s.GraduatesOn = present(d.Reference), d.GraduatesOn
			if d.Target != nil {
				s.TargetName = present(names[*d.Target])
			}
		}
		out.Items[i] = s
	}
	return &result[RolloverStudentPage]{out}, nil
}

func present(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func (h *Groups) continueSemester(ctx context.Context, in *continueSemesterInput) (*result[ContinuedSemester], error) {
	if err := h.Access.Can(ctx, "roster.enrolment.create", access.Target{}); err != nil {
		return nil, groupProblem(err)
	}
	placed, err := h.Rollovers.ContinueSemester(ctx, in.SemesterID)
	if err != nil {
		return nil, groupProblem(err)
	}
	return &result[ContinuedSemester]{ContinuedSemester{Placed: int32(placed)}}, nil //nolint:gosec // a unit's pupils
}
