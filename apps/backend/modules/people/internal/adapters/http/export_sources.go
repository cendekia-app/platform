package http

import (
	"context"
	"strings"

	"github.com/cendekia-app/platform/apps/backend/kernel/export"
)

func ExportSources(h *Students) []export.Source {
	return []export.Source{
		export.List{ID: "people.students", Label: "Daftar siswa", Grant: "people.student.list", Allowed: map[string][]string{"q": nil, "status": {"active", "transferred_out", "graduated", "withdrawn"}}, Read: h.exportStudents, Fields: []export.Column{
			{Key: "fullName", Header: "Nama lengkap", Kind: export.Text}, {Key: "nis", Header: "NIS", Kind: export.Text}, {Key: "gender", Header: "Jenis kelamin", Kind: export.Text}, {Key: "status", Header: "Status", Kind: export.Text},
		}},
		export.List{ID: "people.guardians", Label: "Daftar wali", Grant: "people.guardian.list", Allowed: map[string][]string{"q": nil}, Read: h.exportGuardians, Fields: []export.Column{
			{Key: "fullName", Header: "Nama lengkap", Kind: export.Text}, {Key: "linkedStudentCount", Header: "Jumlah siswa", Kind: export.Number},
		}},
		export.List{ID: "people.staff", Label: "Daftar pegawai", Grant: "people.staff.list", Allowed: map[string][]string{"q": nil, "position": {"principal", "vice_principal", "teacher", "treasurer", "administration", "operator", "counselor", "librarian", "support", "other"}, "includeEnded": {"true", "false"}}, Read: h.exportStaff, Fields: []export.Column{
			{Key: "fullName", Header: "Nama lengkap", Kind: export.Text}, {Key: "gender", Header: "Jenis kelamin", Kind: export.Text}, {Key: "nip", Header: "NIP", Kind: export.Text}, {Key: "nuptk", Header: "NUPTK", Kind: export.Text}, {Key: "positions", Header: "Jabatan", Kind: export.Text},
		}},
	}
}

func (h *Students) exportStudents(ctx context.Context, f map[string]string, y func([]any) error) error {
	in := listStudentsInput{Status: f["status"]}
	if in.Status == "" {
		in.Status = "active"
	}
	in.Q, in.Limit = f["q"], 200
	for {
		p, err := h.listStudents(ctx, &in)
		if err != nil {
			return err
		}
		for _, r := range p.Body.Items {
			if err = y([]any{r.FullName, export.String(r.NIS), string(r.Gender), string(r.Status)}); err != nil {
				return err
			}
		}
		if p.Body.NextCursor == nil {
			return nil
		}
		in.Cursor = *p.Body.NextCursor
	}
}

func (h *Students) exportGuardians(ctx context.Context, f map[string]string, y func([]any) error) error {
	var in listGuardiansInput
	in.Q, in.Limit = f["q"], 200
	for {
		p, err := h.listGuardians(ctx, &in)
		if err != nil {
			return err
		}
		for _, r := range p.Body.Items {
			if err = y([]any{r.FullName, r.LinkedStudentCount}); err != nil {
				return err
			}
		}
		if p.Body.NextCursor == nil {
			return nil
		}
		in.Cursor = *p.Body.NextCursor
	}
}

func (h *Students) exportStaff(ctx context.Context, f map[string]string, y func([]any) error) error {
	in := listStaffInput{Position: f["position"], IncludeEnded: f["includeEnded"] == "true"}
	in.Q, in.Limit = f["q"], 200
	for {
		p, err := h.listStaff(ctx, &in)
		if err != nil {
			return err
		}
		for _, r := range p.Body.Items {
			roles := make([]string, len(r.Positions))
			for i, role := range r.Positions {
				roles[i] = string(role)
			}
			if err = y([]any{r.FullName, string(r.Gender), export.String(r.NIP), export.String(r.NUPTK), strings.Join(roles, ", ")}); err != nil {
				return err
			}
		}
		if p.Body.NextCursor == nil {
			return nil
		}
		in.Cursor = *p.Body.NextCursor
	}
}
