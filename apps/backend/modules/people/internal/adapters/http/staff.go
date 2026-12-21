package http

import (
	"context"

	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/access"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	"github.com/cendekia-app/platform/apps/backend/modules/people/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/people/internal/domain"
)

// allowStaff checks the permission and the Core entitlement before any staff data is touched.
func (h *Students) allowUnit(ctx context.Context, permission string, write bool) error {
	if h.Access == nil || h.Core == nil {
		return studentError(application.ErrUnavailable)
	}
	if err := h.Access.Can(ctx, permission, access.Target{}); err != nil {
		return studentError(err)
	}
	if err := h.Core.Check(ctx, "core", write); err != nil {
		return studentError(err)
	}
	if write && h.Audit == nil {
		return studentError(application.ErrAudit)
	}
	return nil
}

// recordStaffRead logs a read of staff contact data before it is returned (FR-057, FR-011).
func (h *Students) recordStaffRead(ctx context.Context, op string, id value.ID) error {
	if h.Audit == nil || h.Audit.RecordRead(ctx, audit.Read{Operation: op, Purpose: "view", TargetType: "people.staff", TargetIDs: []value.ID{id}, TargetCount: 1}) != nil {
		return studentError(application.ErrAudit)
	}
	return nil
}

func staffSummary(s domain.Staff, on value.Date) StaffSummary {
	positions := make([]Position, 0, len(s.Assignments))
	for _, p := range s.Positions(on) {
		positions = append(positions, Position(p))
	}
	return StaffSummary{ID: s.ID, FullName: s.FullName, Gender: Gender(s.Gender), NIP: optional(s.NIP), NUPTK: optional(s.NUPTK), Positions: positions, Version: s.Version}
}

func assignmentBody(staff value.ID, a domain.StaffAssignment) StaffAssignment {
	out := StaffAssignment{ID: a.ID, StaffID: staff, Position: Position(a.Position), StartsOn: a.StartsOn, Version: a.Version}
	if !a.EndsOn.IsZero() {
		ends := a.EndsOn.String()
		out.EndsOn = &ends
	}
	return out
}

func (h *Students) today() value.Date {
	if h.Clock == nil {
		return value.Date{}
	}
	return value.Today(h.Clock)
}

func (h *Students) staffDetail(s domain.Staff) Staff {
	out := Staff{StaffSummary: staffSummary(s, h.today()), Email: optional(s.Email), Phone: optional(s.Phone), Assignments: make([]StaffAssignment, len(s.Assignments))}
	if s.NIKLastFour != "" {
		masked := "************" + s.NIKLastFour
		out.NIKMasked = &masked
	}
	for i, a := range s.Assignments {
		out.Assignments[i] = assignmentBody(s.ID, a)
	}
	return out
}

func noChecks(checks []StaffIdentifierCheck) error {
	if len(checks) > 0 {
		return studentError(&domain.FieldError{Location: "body.identifierChecks", Message: "Pemeriksaan pengenal pegawai belum bisa dicatat"})
	}
	return nil
}

func (h *Students) listStaff(ctx context.Context, in *listStaffInput) (*result[StaffSummaryPage], error) {
	if err := h.allowUnit(ctx, "people.staff.list", false); err != nil {
		return nil, err
	}
	rows, next, err := h.Staff.List(ctx, application.StaffQuery{Q: in.Q, Position: in.Position, IncludeEnded: in.IncludeEnded, After: in.Cursor, Limit: in.Limit})
	if err != nil {
		return nil, studentError(err)
	}
	on := h.today()
	page := StaffSummaryPage{Items: make([]StaffSummary, len(rows)), NextCursor: optional(next)}
	for i, s := range rows {
		page.Items[i] = staffSummary(s, on)
	}
	return &result[StaffSummaryPage]{page}, nil
}

func (b CreateStaffRequest) input() domain.StaffInput {
	return domain.StaffInput{FullName: b.FullName, Gender: string(b.Gender), NIK: get(b.NIK), NIP: get(b.NIP),
		NUPTK: get(b.NUPTK), Email: get(b.Email), Phone: get(b.Phone), Position: string(b.Assignment.Position), StartsOn: b.Assignment.StartsOn}
}

// Resolve names field errors even when schema checks reject the request before the handler.
func (b *CreateStaffRequest) Resolve(_ huma.Context) []error {
	if _, _, err := domain.NewStaff(b.input()); err != nil {
		return []error{studentError(err)}
	}
	return nil
}

func (h *Students) createStaff(ctx context.Context, in *createStaffInput) (*result[Staff], error) {
	if err := h.allowUnit(ctx, "people.staff.create", true); err != nil {
		return nil, err
	}
	b := in.Body
	if err := noChecks(get(b.IdentifierChecks)); err != nil {
		return nil, err
	}
	s, err := h.Staff.Create(ctx, in.Key, b.input())
	if err != nil {
		return nil, studentError(err)
	}
	return &result[Staff]{h.staffDetail(s)}, nil
}

func (h *Students) getStaff(ctx context.Context, in *StaffPath) (*result[Staff], error) {
	if err := h.allowUnit(ctx, "people.staff.read", false); err != nil {
		return nil, err
	}
	s, err := h.Staff.Get(ctx, in.StaffID)
	if err != nil {
		return nil, studentError(err)
	}
	if err := h.recordStaffRead(ctx, "getStaff", s.ID); err != nil {
		return nil, err
	}
	return &result[Staff]{h.staffDetail(s)}, nil
}

func (h *Students) updateStaff(ctx context.Context, in *updateStaffInput) (*result[Staff], error) {
	if err := h.allowUnit(ctx, "people.staff.update", true); err != nil {
		return nil, err
	}
	b := in.Body
	if err := noChecks(get(b.IdentifierChecks)); err != nil {
		return nil, err
	}
	p := domain.StaffPatch{FullName: b.FullName.Value, Gender: (*string)(b.Gender.Value), NIK: patch(b.NIK), NIP: patch(b.NIP),
		NUPTK: patch(b.NUPTK), Email: patch(b.Email), Phone: patch(b.Phone)}
	s, err := h.Staff.Update(ctx, in.StaffID, p, version(in.IfMatch))
	if err != nil {
		return nil, studentError(err)
	}
	return &result[Staff]{h.staffDetail(s)}, nil
}

func (in *matchStaffInput) Resolve(ctx huma.Context) []error { in.response = ctx; return nil }

func (h *Students) matchStaff(ctx context.Context, in *matchStaffInput) (*result[StaffMatch], error) {
	if err := h.allowUnit(ctx, "people.staff.match", true); err != nil {
		return nil, err
	}
	subject, ok := tenancy.SubjectFrom(ctx)
	if !ok {
		return nil, studentError(application.ErrUnavailable)
	}
	b := in.Body
	record := func(ctx context.Context, id value.ID) error {
		if h.Audit == nil || h.Audit.RecordRead(ctx, audit.Read{Operation: "matchStaff", Purpose: "view", TargetType: "people.staff", TargetIDs: []value.ID{id}, TargetCount: 1}) != nil {
			return application.ErrAudit
		}
		return nil
	}
	m, err := h.Staff.Match(ctx, subject, application.MatchInput{NIK: get(b.NIK), NIP: get(b.NIP), NUPTK: get(b.NUPTK), Email: get(b.Email)}, record)
	if err != nil {
		if in.response != nil && isRateLimited(err) {
			in.response.SetHeader("Retry-After", "300")
		}
		return nil, studentError(err)
	}
	return &result[StaffMatch]{StaffMatch{MatchToken: m.Token, MaskedName: m.MaskedName, AssignedInThisUnit: m.Assigned}}, nil
}

func (h *Students) createStaffAssignment(ctx context.Context, in *createStaffAssignmentInput) (*result[StaffAssignment], error) {
	if err := h.allowUnit(ctx, "people.staff_assignment.create", true); err != nil {
		return nil, err
	}
	b := in.Body
	subject, ok := tenancy.SubjectFrom(ctx)
	if !ok {
		return nil, studentError(application.ErrUnavailable)
	}
	a, err := h.Staff.AddAssignment(ctx, in.Key, subject, b.StaffID.Value, get(b.MatchToken), string(b.Position), b.StartsOn)
	if err != nil {
		return nil, studentError(err)
	}
	staff := value.ID{}
	if b.StaffID.Value != nil {
		staff = *b.StaffID.Value
	}
	return &result[StaffAssignment]{assignmentBody(staff, a)}, nil
}

func (h *Students) updateStaffAssignment(ctx context.Context, in *updateStaffAssignmentInput) (*result[StaffAssignment], error) {
	if err := h.allowUnit(ctx, "people.staff_assignment.update", true); err != nil {
		return nil, err
	}
	a, staff, err := h.Staff.ChangePosition(ctx, in.AssignmentID, version(in.IfMatch), string(get(in.Body.Position)))
	if err != nil {
		return nil, studentError(err)
	}
	return &result[StaffAssignment]{assignmentBody(staff, a)}, nil
}

func (h *Students) endStaffAssignment(ctx context.Context, in *endStaffAssignmentInput) (*result[StaffAssignment], error) {
	if err := h.allowUnit(ctx, "people.staff_assignment.end", true); err != nil {
		return nil, err
	}
	a, staff, err := h.Staff.End(ctx, in.AssignmentID, version(in.IfMatch), in.Body.EndsOn)
	if err != nil {
		return nil, studentError(err)
	}
	return &result[StaffAssignment]{assignmentBody(staff, a)}, nil
}
