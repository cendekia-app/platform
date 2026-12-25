package http

import (
	"context"

	"github.com/cendekia-app/platform/apps/backend/kernel/export"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/roster/internal/application"
)

func ExportSources(h *Groups) []export.Source {
	return []export.Source{
		export.List{ID: "roster.class_groups", Label: "Daftar rombel", Grant: readPermission, Allowed: map[string][]string{"q": nil, "schoolYearId": nil, "gradeLevelId": nil, "includeArchived": {"true", "false"}}, Read: h.exportClasses, Fields: []export.Column{
			{Key: "name", Header: "Rombel", Kind: export.Text}, {Key: "capacity", Header: "Kapasitas", Kind: export.Number}, {Key: "enrolledCount", Header: "Jumlah siswa", Kind: export.Number}, {Key: "homeroomStaffName", Header: "Wali kelas", Kind: export.Text},
		}},
		export.List{ID: "roster.enrolments", Label: "Daftar penempatan siswa", Grant: enrolmentRead, Allowed: map[string][]string{"q": nil, "semesterId": nil, "classGroupId": nil, "status": {"active", "ended"}}, Read: h.exportEnrolments, Fields: []export.Column{
			{Key: "studentName", Header: "Nama siswa", Kind: export.Text}, {Key: "studentNis", Header: "NIS", Kind: export.Text}, {Key: "classGroup", Header: "Rombel", Kind: export.Text}, {Key: "effectiveFrom", Header: "Mulai", Kind: export.Date}, {Key: "status", Header: "Status", Kind: export.Text},
		}},
	}
}

func (h *Groups) exportClasses(ctx context.Context, f map[string]string, y func([]any) error) error {
	if h.Core == nil {
		return application.ErrUnavailable
	}
	if e := h.Core.Check(ctx, "core", false); e != nil {
		return e
	}
	in := listClassGroupsInput{SchoolYearID: f["schoolYearId"], GradeLevelID: f["gradeLevelId"], IncludeArchived: f["includeArchived"] == "true"}
	in.Q = f["q"]
	p, err := h.list(ctx, &in)
	if err != nil {
		return err
	}
	for _, r := range p.Body.Items {
		var capacity any
		if r.Capacity != nil {
			capacity = *r.Capacity
		}
		if err = y([]any{r.Name, capacity, r.EnrolledCount, export.String(r.HomeroomStaffName)}); err != nil {
			return err
		}
	}
	return nil
}

func (h *Groups) exportEnrolments(ctx context.Context, f map[string]string, y func([]any) error) error {
	in := listEnrolmentsInput{SemesterID: f["semesterId"], ClassGroupID: f["classGroupId"], Status: f["status"]}
	in.Q = f["q"]
	p, err := h.listEnrolments(ctx, &in)
	if err != nil {
		return err
	}
	state, err := h.Use.Store.Read(ctx)
	if err != nil {
		return err
	}
	names := make(map[value.ID]string, len(state.Groups))
	for _, g := range state.Groups {
		names[g.ID] = g.Name
	}
	for _, r := range p.Body.Items {
		if err = y([]any{r.StudentName, export.String(r.StudentNIS), names[r.ClassGroupID], r.EffectiveFrom, r.Status}); err != nil {
			return err
		}
	}
	return nil
}
