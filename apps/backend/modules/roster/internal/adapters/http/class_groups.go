package http

import (
	"context"
	"errors"
	"slices"
	"strconv"
	"strings"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/flag"
	"github.com/cendekia-app/platform/apps/backend/kernel/server"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/access"
	"github.com/cendekia-app/platform/apps/backend/modules/entitlement"
	"github.com/cendekia-app/platform/apps/backend/modules/roster/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/roster/internal/domain"
)

type Groups struct {
	Years      *application.SchoolYears
	Events     *application.SchoolEvents
	Grades     *application.GradeLevels
	Enrolments application.Enrolments
	Core       entitlement.Service
	Use        *application.ClassGroups
	Access     access.Service
	Rollovers  *application.Rollovers
	Flags      *flag.Store
}

func groupProblem(err error) error {
	for _, p := range []struct {
		err         error
		status      int
		code, title string
	}{
		{application.ErrAudit, 503, "audit-unavailable", "Pencatatan aktivitas belum tersedia"},
		{entitlement.ErrModuleReadOnly, 403, "module-read-only", "Modul hanya bisa dibaca"},
		{entitlement.ErrModuleNotActive, 403, "module-not-active", "Modul belum aktif"},
		{domain.ErrNoCurrentSemester, 404, "no-current-semester", "Belum ada semester berjalan"},
		{domain.ErrInactiveStudent, 409, "student-not-active", "Siswa tidak aktif"},
		{domain.ErrAlreadyEnrolled, 409, "student-already-enrolled", "Siswa sudah punya rombel di semester ini"},
		{domain.ErrWrongYear, 422, "class-group-wrong-year", "Rombel bukan dari tahun ajaran semester ini"},
		{domain.ErrOutsideSemester, 422, "effective-date-outside-semester", "Tanggal di luar semester"},
		{domain.ErrPlacementDate, 422, "placement-date-invalid", "Tanggal pindah rombel harus setelah penempatan terakhir"},
		{domain.ErrEnded, 409, "enrolment-ended", "Penempatan siswa sudah berakhir"},
		{application.ErrUnavailable, 501, "not-implemented", "Fitur ini belum tersedia"},
		{domain.ErrNotFound, 404, "not-found", "Data tidak ditemukan"},
		{access.ErrNotFound, 404, "not-found", "Data tidak ditemukan"},
		{access.ErrForbidden, 403, "forbidden", "Anda tidak punya akses"},
		{domain.ErrClassGroupNameTaken, 409, "class-group-name-taken", "Nama rombel sudah dipakai di tahun ajaran ini"},
		{domain.ErrClassGroupArchived, 409, "class-group-archived", "Rombel sudah diarsipkan"},
		{domain.ErrSchoolYearOverlap, 422, "school-year-overlap", "Tanggal tahun ajaran bertumpang tindih"},
		{domain.ErrSemesterDatesInvalid, 422, "semester-dates-invalid", "Periksa tanggal kedua semester"},
		{domain.ErrActiveYearExists, 409, "active-year-exists", "Sudah ada tahun ajaran aktif"},
		{domain.ErrOutsideDates, 409, "enrolments-outside-dates", "Ada penempatan siswa di luar tanggal baru"},
		{domain.ErrGradeLevelsExist, 409, "grade-levels-exist", "Tingkat kelas sudah tersedia"},
		{domain.ErrGradeLevelNameTaken, 409, "grade-level-name-taken", "Nama tingkat kelas sudah dipakai"},
		{domain.ErrGradeLevelInUse, 409, "grade-level-in-use", "Tingkat kelas masih dipakai rombel"},
		{domain.ErrGradeLevelNotFound, 404, "not-found", "Tingkat kelas tidak ditemukan"},
		{domain.ErrSchoolEventNotFound, 404, "not-found", "Kegiatan tidak ditemukan"},
		{domain.ErrSchoolYearClosed, 409, "school-year-closed", "Tahun ajaran sudah ditutup"},
		{domain.ErrGradeLevelArchived, 409, "grade-level-archived", "Tingkat kelas sudah diarsipkan"},
		{domain.ErrClassGroupNotEmpty, 409, "class-group-not-empty", "Rombel masih berisi siswa"},
		{domain.ErrStaffNotAssignable, 422, "staff-not-assignable", "Pegawai tidak bertugas di unit ini"},
		{domain.ErrHomeroomDateInvalid, 422, "homeroom-date-invalid", "Tanggal mulai wali kelas tidak valid"},
		{domain.ErrVersionMismatch, 412, "version-mismatch", "Data sudah diubah orang lain, muat ulang lalu coba lagi"},
		{domain.ErrRolloverExists, 409, "rollover-exists", "Kenaikan kelas tahun ini sudah disiapkan"},
		{domain.ErrRolloverYear, 409, "rollover-year-conflict", "Tahun ajaran berikutnya belum cocok"},
		{domain.ErrRolloverLocked, 409, "rollover-locked", "Tahun ajaran sudah dibuka"},
		{domain.ErrRolloverDecision, 422, "rollover-decision-invalid", "Periksa keputusan dan rombel tujuan"},
		{domain.ErrRolloverBlocked, 409, "rollover-blocked", "Masih ada yang perlu diselesaikan"},
		{domain.ErrRolloverNotSubmitted, 409, "rollover-not-submitted", "Rencana belum diajukan"},
		{domain.ErrRolloverStale, 409, "rollover-stale", "Data berubah. Ajukan ulang rencana ini"},
		{domain.ErrRolloverEarly, 409, "rollover-too-early", "Tahun ajaran baru belum bisa dibuka"},
		{domain.ErrRolloverSamePerson, 422, "same-person-refused", "Persetujuan harus dilakukan petugas lain"},
		{domain.ErrNotContinuable, 409, "semester-not-continuable", "Semester ini belum bisa dilanjutkan"},
		{domain.ErrIdempotencyKeyReused, 409, "idempotency-key-reused", "Kunci idempotensi sudah dipakai untuk permintaan lain"},
	} {
		if errors.Is(err, p.err) {
			return &app.ProblemDetails{Type: "https://cendekia.app/problems/" + p.code, Status: p.status, Title: p.title}
		}
	}
	var field *domain.FieldError
	if errors.As(err, &field) {
		return &app.ProblemDetails{Status: 422, Type: "https://cendekia.app/problems/validation-failed", Title: field.Message, Errors: []app.ProblemDetail{{Location: field.Location, Message: field.Message}}}
	}
	return app.Failure(503, "Layanan belum tersedia", err)
}

func view(g domain.ClassGroup, on value.Date) ClassGroup {
	h, _ := g.Homeroom(on)
	return ClassGroup{ID: g.ID, EnrolledCount: g.EnrolledCount, SchoolYearID: g.SchoolYearID, GradeLevelID: g.GradeLevelID, Name: g.Name, Capacity: g.Capacity, Archived: g.Archived, Version: g.Version, HomeroomStaffID: h.StaffID}
}

func (h *Groups) change(ctx context.Context, c application.GroupChange) (*result[ClassGroup], error) {
	if h.Access == nil {
		return nil, groupProblem(application.ErrUnavailable)
	}
	g, err := h.Use.Change(ctx, c)
	if err != nil {
		return nil, groupProblem(err)
	}
	return &result[ClassGroup]{view(g, value.Today(h.Use.Clock))}, nil
}

func (h *Groups) create(ctx context.Context, in *created[CreateClassGroupRequest]) (*result[ClassGroup], error) {
	b := in.Body
	return h.change(ctx, application.GroupChange{Key: in.Key, Year: b.SchoolYearID, Grade: &b.GradeLevelID, Name: &b.Name, SetCapacity: true, Capacity: b.Capacity.Value, Staff: b.HomeroomStaffID})
}

func (h *Groups) assign(ctx context.Context, in *assignHomeroomInput) (*result[ClassGroup], error) {
	return h.change(ctx, application.GroupChange{Key: in.Key, ID: in.ClassGroupID, Staff: in.Body.StaffID, From: in.Body.EffectiveFrom})
}

func version(v string) int32 {
	n, _ := strconv.ParseInt(strings.Trim(v, "\""), 10, 32)
	return int32(n)
}

func (h *Groups) update(ctx context.Context, in *updateClassGroupInput) (*result[ClassGroup], error) {
	b := in.Body
	if b.GradeLevelID.Value == nil && b.Name.Value == nil && !b.Capacity.Set {
		return nil, app.Problem(422, "Pilih data yang ingin diubah", nil)
	}
	return h.change(ctx, application.GroupChange{ID: in.ClassGroupID, Version: version(in.IfMatch), Grade: b.GradeLevelID.Value, Name: b.Name.Value, SetCapacity: b.Capacity.Set, Capacity: b.Capacity.Value})
}

func (h *Groups) archive(ctx context.Context, in *archiveClassGroupInput) (*result[ClassGroup], error) {
	return h.change(ctx, application.GroupChange{ID: in.ClassGroupID, Version: version(in.IfMatch), Archive: true})
}

const readPermission = "roster.class_group.read"

func (h *Groups) read(ctx context.Context, id value.ID) (domain.ClassGroup, error) {
	if h.Access == nil {
		return domain.ClassGroup{}, application.ErrUnavailable
	}
	if err := h.Access.Can(ctx, readPermission, access.Target{ClassGroupID: &id, On: value.Today(h.Use.Clock)}); err != nil {
		return domain.ClassGroup{}, err
	}
	return h.Use.Get(ctx, id)
}

func (h *Groups) get(ctx context.Context, in *ClassGroupPath) (*result[ClassGroup], error) {
	g, err := h.read(ctx, in.ClassGroupID)
	if err != nil {
		return nil, groupProblem(err)
	}
	return &result[ClassGroup]{view(g, value.Today(h.Use.Clock))}, nil
}

func page[T any](items []T, p server.PageParams, id func(T) value.ID) ([]T, *string, error) {
	if p.Cursor != "" {
		i := slices.IndexFunc(items, func(item T) bool { return id(item).String() == p.Cursor })
		if i < 0 {
			return nil, nil, app.Problem(422, "Penanda halaman tidak valid", nil)
		}
		items = items[i+1:]
	}
	if p.Limit > 0 && len(items) > int(p.Limit) {
		items = items[:p.Limit]
		return items, new(id(items[len(items)-1]).String()), nil
	}
	return items, nil, nil
}

func (h *Groups) list(ctx context.Context, in *listClassGroupsInput) (*result[ClassGroupPage], error) {
	if h.Access == nil {
		return nil, groupProblem(application.ErrUnavailable)
	}
	today := value.Today(h.Use.Clock)
	filter, err := h.Access.Filter(ctx, readPermission, today)
	if err != nil {
		return nil, groupProblem(err)
	}
	state, err := h.Use.Store.Read(ctx)
	if err != nil {
		return nil, groupProblem(err)
	}
	year := selectedYear(in.SchoolYearID, state.Years)
	items := []ClassGroup{}
	for _, g := range state.Groups {
		if !filter.All && !slices.Contains(filter.ClassGroups, g.ID) {
			continue
		}
		if year != g.SchoolYearID.String() || g.Archived && !in.IncludeArchived || in.GradeLevelID != "" && in.GradeLevelID != g.GradeLevelID.String() {
			continue
		}
		if strings.Contains(strings.ToLower(g.Name), strings.ToLower(in.Q)) {
			items = append(items, view(g, today))
		}
	}
	items, next, err := page(items, in.PageParams, func(g ClassGroup) value.ID { return g.ID })
	if err != nil {
		return nil, err
	}
	return &result[ClassGroupPage]{ClassGroupPage{Items: items, NextCursor: next}}, nil
}

func (h *Groups) history(ctx context.Context, in *listHomeroomInput) (*result[HomeroomAssignmentPage], error) {
	g, err := h.read(ctx, in.ClassGroupID)
	if err != nil {
		return nil, groupProblem(err)
	}
	items := make([]HomeroomAssignment, 0, len(g.History))
	for _, a := range slices.Backward(g.History) {
		reason := "assigned"
		if a.StaffID == nil {
			reason = "staff_left"
		}
		items = append(items, HomeroomAssignment{ID: a.ID, ClassGroupID: g.ID, StaffID: a.StaffID, EffectiveFrom: a.EffectiveFrom, Reason: reason, CreatedAt: a.CreatedAt})
	}
	items, next, err := page(items, in.PageParams, func(a HomeroomAssignment) value.ID { return a.ID })
	if err != nil {
		return nil, err
	}
	return &result[HomeroomAssignmentPage]{HomeroomAssignmentPage{Items: items, NextCursor: next}}, nil
}

func selectedYear(year string, years []domain.SchoolYear) string {
	if year != "" {
		return year
	}
	for _, y := range years {
		if y.Status == domain.Active {
			return y.ID.String()
		}
	}
	return ""
}
