package http

import (
	"context"
	"slices"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/server"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/roster/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/roster/internal/domain"
)

// Contract-only servers do not provide the access service.
func setupHandler[I, O any](h *Groups, write bool, handle func(context.Context, *I) (*O, error)) func(context.Context, *I) (*O, error) {
	return func(ctx context.Context, in *I) (*O, error) {
		if h.Access == nil || h.Core == nil {
			return nil, groupProblem(application.ErrUnavailable)
		}
		if err := h.Core.Check(ctx, "core", write); err != nil {
			return nil, groupProblem(err)
		}
		return handle(ctx, in)
	}
}

func semesterView(id value.ID, s domain.Semester) Semester {
	return Semester{SemesterInput: SemesterInput{Number: s.Number, StartsOn: s.Period.Start, EndsOn: s.Period.End}, ID: s.ID, SchoolYearID: id, Version: s.Version}
}

func yearView(y domain.SchoolYear) SchoolYear {
	return SchoolYear{ID: y.ID, Name: y.Name, StartsOn: y.Period.Start, EndsOn: y.Period.End, Status: string(y.Status), Version: y.Version, Semesters: []Semester{semesterView(y.ID, y.Semesters[0]), semesterView(y.ID, y.Semesters[1])}}
}

func yearResult(y domain.SchoolYear, err error) (*result[SchoolYear], error) {
	if err != nil {
		return nil, groupProblem(err)
	}
	return &result[SchoolYear]{yearView(y)}, nil
}

func (h *Groups) listSchoolYears(ctx context.Context, in *server.PageParams) (*result[SchoolYearPage], error) {
	years, err := h.Years.List(ctx)
	if err != nil {
		return nil, groupProblem(err)
	}
	rows, next, err := page(years, *in, func(y domain.SchoolYear) value.ID { return y.ID })
	if err != nil {
		return nil, err
	}
	out := SchoolYearPage{Items: make([]SchoolYear, 0, len(rows)), NextCursor: next}
	for _, y := range rows {
		out.Items = append(out.Items, yearView(y))
	}
	return &result[SchoolYearPage]{out}, nil
}

func (h *Groups) createSchoolYear(ctx context.Context, in *created[CreateSchoolYearRequest]) (*result[SchoolYear], error) {
	b := in.Body
	c := application.CreateSchoolYear{Key: in.Key, Name: b.Name, Period: domain.Period{Start: b.StartsOn, End: b.EndsOn}}
	for _, s := range b.Semesters {
		c.Semesters = append(c.Semesters, domain.SemesterInput{Number: s.Number, Period: domain.Period{Start: s.StartsOn, End: s.EndsOn}})
	}
	return yearResult(h.Years.Create(ctx, c))
}

func (h *Groups) getSchoolYear(ctx context.Context, in *SchoolYearPath) (*result[SchoolYear], error) {
	return yearResult(h.Years.Get(ctx, in.SchoolYearID))
}

func (h *Groups) updateSchoolYear(ctx context.Context, in *updateSchoolYearInput) (*result[SchoolYear], error) {
	return yearResult(h.Years.ChangeDates(ctx, in.SchoolYearID, version(in.IfMatch), in.Body.StartsOn.Value, in.Body.EndsOn.Value))
}

func (h *Groups) activateSchoolYear(ctx context.Context, in *activateSchoolYearInput) (*result[SchoolYear], error) {
	return yearResult(h.Years.Activate(ctx, in.SchoolYearID, version(in.IfMatch)))
}

func (h *Groups) listSemesters(ctx context.Context, in *listSemestersInput) (*result[SemesterPage], error) {
	years, err := h.Years.List(ctx)
	if err != nil {
		return nil, groupProblem(err)
	}
	items := []Semester{}
	for _, y := range years {
		if in.SchoolYearID == "" || y.ID.String() == in.SchoolYearID {
			items = append(items, yearView(y).Semesters...)
		}
	}
	// Years and their semesters cannot overlap, so start dates are unique.
	slices.SortFunc(items, func(a, b Semester) int { return a.StartsOn.MidnightUTC().Compare(b.StartsOn.MidnightUTC()) })
	rows, next, err := page(items, in.PageParams, func(s Semester) value.ID { return s.ID })
	if err != nil {
		return nil, err
	}
	return &result[SemesterPage]{SemesterPage{Items: rows, NextCursor: next}}, nil
}

func semesterResult(y domain.SchoolYear, s domain.Semester, err error) (*result[Semester], error) {
	if err != nil {
		return nil, groupProblem(err)
	}
	return &result[Semester]{semesterView(y.ID, s)}, nil
}

func (h *Groups) getCurrentSemester(ctx context.Context, in *currentSemesterInput) (*result[Semester], error) {
	var on *value.Date
	if in.On != "" {
		d, err := value.ParseDate(in.On)
		if err != nil {
			return nil, app.Problem(422, "Tanggal tidak valid", nil)
		}
		on = &d
	}
	return semesterResult(h.Years.CurrentSemester(ctx, on))
}

func (h *Groups) updateSemester(ctx context.Context, in *updateSemesterInput) (*result[Semester], error) {
	return semesterResult(h.Years.ChangeSemesterDates(ctx, in.SemesterID, version(in.IfMatch), in.Body.StartsOn.Value, in.Body.EndsOn.Value))
}

func gradeView(g domain.GradeLevel) GradeLevel {
	return GradeLevel{ID: g.ID, Archived: g.Archived, Version: g.Version, CreateGradeLevelRequest: CreateGradeLevelRequest{Code: g.Code, Name: g.Name, Position: g.Position}}
}

func gradeResult(g domain.GradeLevel, err error) (*result[GradeLevel], error) {
	if err != nil {
		return nil, groupProblem(err)
	}
	return &result[GradeLevel]{gradeView(g)}, nil
}

func gradePage(rows []domain.GradeLevel, next *string) *result[GradeLevelPage] {
	out := GradeLevelPage{Items: make([]GradeLevel, 0, len(rows)), NextCursor: next}
	for _, g := range rows {
		out.Items = append(out.Items, gradeView(g))
	}
	return &result[GradeLevelPage]{out}
}

func (h *Groups) listGradeLevels(ctx context.Context, in *listGradeLevelsInput) (*result[GradeLevelPage], error) {
	levels, err := h.Grades.List(ctx, in.IncludeArchived)
	if err != nil {
		return nil, groupProblem(err)
	}
	rows, next, err := page(levels, in.PageParams, func(g domain.GradeLevel) value.ID { return g.ID })
	if err != nil {
		return nil, err
	}
	return gradePage(rows, next), nil
}

func (h *Groups) seedGradeLevels(ctx context.Context, in *CreationHeaders) (*result[GradeLevelPage], error) {
	levels, err := h.Grades.Seed(ctx, in.Key)
	if err != nil {
		return nil, groupProblem(err)
	}
	return gradePage(levels, nil), nil
}

func (h *Groups) createGradeLevel(ctx context.Context, in *created[CreateGradeLevelRequest]) (*result[GradeLevel], error) {
	b := in.Body
	return gradeResult(h.Grades.Create(ctx, application.CreateGradeLevel{Key: in.Key, Code: b.Code, Name: b.Name, Position: b.Position}))
}

func (h *Groups) updateGradeLevel(ctx context.Context, in *updateGradeLevelInput) (*result[GradeLevel], error) {
	return gradeResult(h.Grades.Change(ctx, in.GradeLevelID, version(in.IfMatch), in.Body.Name.Value, in.Body.Position.Value))
}

func (h *Groups) archiveGradeLevel(ctx context.Context, in *archiveGradeLevelInput) (*result[GradeLevel], error) {
	return gradeResult(h.Grades.Archive(ctx, in.GradeLevelID, version(in.IfMatch)))
}
