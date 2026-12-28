package http

import (
	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/server"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// versioned lists the error statuses an If-Match write adds to the defaults.
func versioned() []int { return []int{412, 428, 409} }

type SchoolYearPath struct {
	SchoolYearID value.ID `path:"schoolYearId" format:"uuid" maxLength:"36" doc:"School year ID."`
}

type SemesterPath struct {
	SemesterID value.ID `path:"semesterId" format:"uuid" maxLength:"36" doc:"Semester ID."`
}

type GradeLevelPath struct {
	GradeLevelID value.ID `path:"gradeLevelId" format:"uuid" maxLength:"36" doc:"Grade level ID."`
}

type ClassGroupPath struct {
	ClassGroupID value.ID `path:"classGroupId" format:"uuid" maxLength:"36" doc:"Class group ID."`
}

type EnrolmentPath struct {
	EnrolmentID value.ID `path:"enrolmentId" format:"uuid" maxLength:"36" doc:"Enrolment ID."`
}

type SearchQuery struct {
	Q string `query:"q" minLength:"2" maxLength:"100" pattern:"^[^\\x00-\\x1f]*$" doc:"Search by name."`
}

func (*SearchQuery) Resolve(ctx huma.Context) []error { return server.ResolveSearch(ctx) }

type created[B any] struct {
	CreationHeaders
	Body B
}

type activateSchoolYearInput struct {
	SchoolYearPath
	VersionHeaders
}

type archiveGradeLevelInput struct {
	GradeLevelPath
	VersionHeaders
}

type archiveClassGroupInput struct {
	ClassGroupPath
	VersionHeaders
}

type updateSchoolYearInput struct {
	SchoolYearPath
	VersionHeaders
	Body UpdateSchoolYearRequest
}

type listSemestersInput struct {
	server.PageParams
	SchoolYearID string `query:"schoolYearId" format:"uuid" maxLength:"36" doc:"Only semesters of this school year."`
}

type currentSemesterInput struct {
	On string `query:"on" format:"date" maxLength:"10" doc:"School date to look up. Defaults to today in Asia/Jakarta."`
}

type updateSemesterInput struct {
	SemesterPath
	VersionHeaders
	Body UpdateSemesterRequest
}

type listGradeLevelsInput struct {
	server.PageParams
	IncludeArchived bool `query:"includeArchived" default:"false" doc:"Include archived grade levels."`
}

type updateGradeLevelInput struct {
	GradeLevelPath
	VersionHeaders
	Body UpdateGradeLevelRequest
}

type listClassGroupsInput struct {
	server.PageParams
	SearchQuery
	SchoolYearID    string `query:"schoolYearId" format:"uuid" maxLength:"36" doc:"School year. Defaults to the active year."`
	GradeLevelID    string `query:"gradeLevelId" format:"uuid" maxLength:"36" doc:"Only class groups of this grade level."`
	IncludeArchived bool   `query:"includeArchived" default:"false" doc:"Include archived class groups."`
}

type updateClassGroupInput struct {
	ClassGroupPath
	VersionHeaders
	Body UpdateClassGroupRequest
}

type assignHomeroomInput struct {
	ClassGroupPath
	CreationHeaders
	Body AssignHomeroomRequest
}

type listHomeroomInput struct {
	ClassGroupPath
	server.PageParams
}

type listEnrolmentsInput struct {
	server.PageParams
	SearchQuery
	SemesterID   string `query:"semesterId" format:"uuid" maxLength:"36" doc:"Semester. Defaults to the current semester."`
	ClassGroupID string `query:"classGroupId" format:"uuid" maxLength:"36" doc:"Only enrolments in this class group."`
	Status       string `query:"status" enum:"active,ended" doc:"Only enrolments with this status."`
}

type moveEnrolmentInput struct {
	EnrolmentPath
	VersionHeaders
	Body MoveEnrolmentRequest
}

type cancelEnrolmentInput struct {
	EnrolmentPath
	VersionHeaders
	Body CancelEnrolmentRequest
}

type classHistoryInput struct {
	StudentPath
	server.PageParams
}

// RegisterContracts binds the roster operations.
func (h *Groups) RegisterContracts(c app.Contracts) {
	h.registerCalendar(c)
	h.registerSchoolEvents(c)
	h.registerGradeLevels(c)
	h.registerClassGroups(c)
	h.registerEnrolments(c)
	h.registerRollovers(c)
}

func (h *Groups) registerCalendar(c app.Contracts) {
	app.Handle[server.PageParams, result[SchoolYearPage]](c, "unit", "roster.school_year.read", huma.Operation{
		OperationID: "listSchoolYears", Method: "GET", Path: "/school-years",
		Summary: "List school years", Description: "Newest start date first, then ID.",
	}, setupHandler(h, false, h.listSchoolYears))
	app.Handle[created[CreateSchoolYearRequest], result[SchoolYear]](c, "unit", "roster.school_year.create", huma.Operation{
		OperationID: "createSchoolYear", Method: "POST", Path: "/school-years",
		Summary: "Create school year", Description: "Create school year. Problems: school-year-overlap, semester-dates-invalid.",
		DefaultStatus: 201, RequestBody: &huma.RequestBody{Description: "Create school year."},
	}, setupHandler(h, true, h.createSchoolYear))
	app.Handle[SchoolYearPath, result[SchoolYear]](c, "unit", "roster.school_year.read", huma.Operation{
		OperationID: "getSchoolYear", Method: "GET", Path: "/school-years/{schoolYearId}",
		Summary: "Get school year", Description: "Get school year.",
	}, setupHandler(h, false, h.getSchoolYear))
	app.Handle[updateSchoolYearInput, result[SchoolYear]](c, "unit", "roster.school_year.update", huma.Operation{
		OperationID: "updateSchoolYear", Method: "PATCH", Path: "/school-years/{schoolYearId}",
		Summary:     "Update school year",
		Description: "Update school year. Problems: school-year-overlap, semester-dates-invalid, enrolments-outside-dates.",
		Errors:      versioned(), RequestBody: &huma.RequestBody{Description: "Update school year."},
	}, setupHandler(h, true, h.updateSchoolYear))
	app.Handle[activateSchoolYearInput, result[SchoolYear]](c, "unit", "roster.school_year.activate", huma.Operation{
		OperationID: "activateSchoolYear", Method: "POST", Path: "/school-years/{schoolYearId}/activate",
		Summary: "Activate school year", Description: "Activate school year. Problems: active-year-exists, school-year-closed.",
		Errors: versioned(),
	}, setupHandler(h, true, h.activateSchoolYear))
	app.Handle[listSemestersInput, result[SemesterPage]](c, "unit", "roster.school_year.read", huma.Operation{
		OperationID: "listSemesters", Method: "GET", Path: "/semesters",
		Summary: "List semesters", Description: "Ordered by start date and ID.",
	}, setupHandler(h, false, h.listSemesters))
	app.Handle[currentSemesterInput, result[Semester]](c, "unit", "roster.school_year.read", huma.Operation{
		OperationID: "getCurrentSemester", Method: "GET", Path: "/semesters/current",
		Summary: "Get current semester", Description: "The semester that contains the date. Problems: no-current-semester.",
	}, setupHandler(h, false, h.getCurrentSemester))
	app.Handle[updateSemesterInput, result[Semester]](c, "unit", "roster.school_year.update", huma.Operation{
		OperationID: "updateSemester", Method: "PATCH", Path: "/semesters/{semesterId}",
		Summary: "Update semester", Description: "Update semester. Problems: semester-dates-invalid, enrolments-outside-dates.",
		Errors: versioned(), RequestBody: &huma.RequestBody{Description: "Update semester."},
	}, setupHandler(h, true, h.updateSemester))
}

func (h *Groups) registerGradeLevels(c app.Contracts) {
	app.Handle[listGradeLevelsInput, result[GradeLevelPage]](c, "unit", "roster.grade_level.read", huma.Operation{
		OperationID: "listGradeLevels", Method: "GET", Path: "/grade-levels",
		Summary: "List grade levels", Description: "Ordered by position and ID.",
	}, setupHandler(h, false, h.listGradeLevels))
	app.Handle[CreationHeaders, result[GradeLevelPage]](c, "unit", "roster.grade_level.create", huma.Operation{
		OperationID: "seedGradeLevels", Method: "POST", Path: "/grade-levels/seed",
		Summary: "Seed grade levels", Description: "Creates the standard grade levels of the unit's level. Problems: grade-levels-exist.",
		Errors: []int{409}, DefaultStatus: 201,
	}, setupHandler(h, true, h.seedGradeLevels))
	app.Handle[created[CreateGradeLevelRequest], result[GradeLevel]](c, "unit", "roster.grade_level.create", huma.Operation{
		OperationID: "createGradeLevel", Method: "POST", Path: "/grade-levels",
		Summary: "Create grade level", Description: "Create grade level. Problems: grade-level-name-taken.",
		Errors: []int{409}, DefaultStatus: 201,
		RequestBody: &huma.RequestBody{Description: "Create grade level."},
	}, setupHandler(h, true, h.createGradeLevel))
	app.Handle[updateGradeLevelInput, result[GradeLevel]](c, "unit", "roster.grade_level.update", huma.Operation{
		OperationID: "updateGradeLevel", Method: "PATCH", Path: "/grade-levels/{gradeLevelId}",
		Summary: "Update grade level", Description: "Update grade level. Problems: grade-level-name-taken, grade-level-archived.",
		Errors: versioned(), RequestBody: &huma.RequestBody{Description: "Update grade level."},
	}, setupHandler(h, true, h.updateGradeLevel))
	app.Handle[archiveGradeLevelInput, result[GradeLevel]](c, "unit", "roster.grade_level.archive", huma.Operation{
		OperationID: "archiveGradeLevel", Method: "POST", Path: "/grade-levels/{gradeLevelId}/archive",
		Summary: "Archive grade level", Description: "Archive grade level. Problems: grade-level-in-use.",
		Errors: versioned(),
	}, setupHandler(h, true, h.archiveGradeLevel))
}

func (h *Groups) registerClassGroups(c app.Contracts) {
	app.Handle[listClassGroupsInput, result[ClassGroupPage]](c, "unit", "roster.class_group.read", huma.Operation{
		OperationID: "listClassGroups", Method: "GET", Path: "/class-groups",
		Summary: "List class groups", Description: "A homeroom teacher sees only the groups they lead. Ordered by grade position, name and ID.",
	}, h.list)
	app.Handle[created[CreateClassGroupRequest], result[ClassGroup]](c, "unit", "roster.class_group.create", huma.Operation{
		OperationID: "createClassGroup", Method: "POST", Path: "/class-groups",
		Summary:     "Create class group",
		Description: "Create class group. Problems: class-group-name-taken, school-year-closed, grade-level-archived, staff-not-assignable.",
		Errors:      []int{409}, DefaultStatus: 201,
		RequestBody: &huma.RequestBody{Description: "Create class group."},
	}, h.create)
	app.Handle[ClassGroupPath, result[ClassGroup]](c, "unit", "roster.class_group.read", huma.Operation{
		OperationID: "getClassGroup", Method: "GET", Path: "/class-groups/{classGroupId}",
		Summary: "Get class group", Description: "A homeroom teacher reads only the groups they lead.",
	}, h.get)
	app.Handle[updateClassGroupInput, result[ClassGroup]](c, "unit", "roster.class_group.update", huma.Operation{
		OperationID: "updateClassGroup", Method: "PATCH", Path: "/class-groups/{classGroupId}",
		Summary:     "Update class group",
		Description: "Update class group. Problems: class-group-name-taken, class-group-archived, grade-level-archived.",
		Errors:      versioned(), RequestBody: &huma.RequestBody{Description: "Update class group."},
	}, h.update)
	app.Handle[assignHomeroomInput, result[ClassGroup]](c, "unit", "roster.class_group.assign_homeroom", huma.Operation{
		OperationID: "assignHomeroomTeacher", Method: "POST", Path: "/class-groups/{classGroupId}/homeroom",
		Summary:     "Assign homeroom teacher",
		Description: "Assign homeroom teacher. Problems: homeroom-date-invalid, staff-not-assignable, class-group-archived.",
		Errors:      []int{409}, RequestBody: &huma.RequestBody{Description: "Assign homeroom teacher."},
	}, h.assign)
	app.Handle[listHomeroomInput, result[HomeroomAssignmentPage]](c, "unit", "roster.class_group.read", huma.Operation{
		OperationID: "listHomeroomAssignments", Method: "GET", Path: "/class-groups/{classGroupId}/homeroom-history",
		Summary: "List homeroom assignments", Description: "Newest effective date first, then newest entry, then ID.",
	}, h.history)
	app.Handle[archiveClassGroupInput, result[ClassGroup]](c, "unit", "roster.class_group.archive", huma.Operation{
		OperationID: "archiveClassGroup", Method: "POST", Path: "/class-groups/{classGroupId}/archive",
		Summary: "Archive class group", Description: "Archive class group. Problems: class-group-not-empty.",
		Errors: versioned(),
	}, h.archive)
}

func (h *Groups) registerEnrolments(c app.Contracts) {
	app.Handle[listEnrolmentsInput, result[EnrolmentPage]](c, "unit", "roster.enrolment.read", huma.Operation{
		OperationID: "listEnrolments", Method: "GET", Path: "/enrolments",
		Summary: "List enrolments", Description: "The current semester by default, ordered by student name and ID. Problems: no-current-semester.",
	}, h.listEnrolments)
	app.Handle[created[EnrolStudentRequest], result[Enrolment]](c, "unit", "roster.enrolment.create", huma.Operation{
		OperationID: "enrolStudent", Method: "POST", Path: "/enrolments",
		Summary: "Enrol student",
		Description: "Enrol student. Problems: student-not-active, student-already-enrolled, class-group-wrong-year, " +
			"class-group-archived, effective-date-outside-semester.",
		Errors: []int{409}, DefaultStatus: 201,
		RequestBody: &huma.RequestBody{Description: "Enrol student."},
	}, h.enrolStudent)
	app.Handle[moveEnrolmentInput, result[MovedEnrolment]](c, "unit", "roster.enrolment.move", huma.Operation{
		OperationID: "moveEnrolment", Method: "POST", Path: "/enrolments/{enrolmentId}/move",
		Summary: "Move enrolment",
		Description: "Move enrolment. Problems: effective-date-outside-semester, placement-date-invalid, " +
			"class-group-wrong-year, enrolment-ended.",
		Errors: versioned(), RequestBody: &huma.RequestBody{Description: "Move enrolment."},
	}, h.moveEnrolment)
	app.Handle[cancelEnrolmentInput, result[Enrolment]](c, "unit", "roster.enrolment.cancel", huma.Operation{
		OperationID: "cancelEnrolment", Method: "POST", Path: "/enrolments/{enrolmentId}/cancel",
		Summary: "Cancel enrolment", Description: "Cancel an enrolment entered in error. Problems: enrolment-ended.",
		Errors: versioned(), RequestBody: &huma.RequestBody{Description: "Cancel enrolment."},
	}, h.cancelEnrolment)
	app.Handle[classHistoryInput, result[ClassPlacementPage]](c, "unit", "roster.enrolment.read", huma.Operation{
		OperationID: "listStudentClassHistory", Method: "GET", Path: "/students/{studentId}/class-history",
		Summary: "List student class history", Description: "Newest effective date first, then ID.",
	}, h.classHistory)
}
