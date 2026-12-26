package postgres

import (
	"github.com/cendekia-app/platform/apps/backend/kernel/export"
)

// Datasets are the module's tables in the school's own copy (spec 0050).
func Datasets() []export.Dataset {
	return []export.Dataset{
		{
			Name: "presensi", Title: "Presensi harian", Tables: []string{"attendance.register_revision"},
			SQL: `SELECT r.class_group_id AS "ID kelas", r.school_day AS "Tanggal", r.semester_id AS "ID semester", mark->>'studentId' AS "ID siswa", mark->>'status' AS "Status",
 coalesce((mark->>'late')::boolean, false) AS "Terlambat", r.revision AS "Revisi", r.reason AS "Alasan perbaikan", r.created_at AS "Dicatat pada"
FROM attendance.register_revision r CROSS JOIN LATERAL jsonb_array_elements(r.marks) mark
WHERE r.unit_id = tenancy.current_unit() ORDER BY r.school_day, r.class_group_id, r.revision, mark->>'studentId'`,
		},
	}
}
