package postgres

import (
	"github.com/cendekia-app/platform/apps/backend/kernel/export"
)

// Datasets are the module's tables in the school's own copy (spec 0050).
func Datasets() []export.Dataset {
	return []export.Dataset{
		{Name: "perangkat-gerbang", Title: "Perangkat gerbang", Tables: []string{"attendance.gate_device"}, SQL: `SELECT id AS "ID",label AS "Perangkat",kind AS "Jenis",created_at AS "Ditambahkan",last_contact AS "Terhubung terakhir",revoked_at AS "Diputus" FROM attendance.gate_device WHERE unit_id=tenancy.current_unit() ORDER BY created_at,id`},
		{Name: "aturan-gerbang", Title: "Pengaturan gerbang", Tables: []string{"attendance.gate_policy"}, SQL: `SELECT late_after AS "Batas jam masuk",share_with_family AS "Wali dapat melihat kedatangan" FROM attendance.gate_policy WHERE unit_id=tenancy.current_unit()`},
		{Name: "kedatangan", Title: "Kedatangan siswa", Tables: []string{"attendance.gate_tap"}, SQL: `SELECT id AS "ID",device_id AS "ID perangkat",card_id AS "ID kartu",student_id AS "ID siswa",class_id AS "ID kelas",school_day AS "Tanggal",local_time AS "Jam masuk",late AS "Terlambat",arrived_at AS "Waktu kedatangan" FROM attendance.gate_tap WHERE unit_id=tenancy.current_unit() ORDER BY arrived_at,id`},
		{
			Name: "presensi", Title: "Presensi harian", Tables: []string{"attendance.register_revision"},
			SQL: `SELECT r.class_group_id AS "ID kelas", r.school_day AS "Tanggal", r.semester_id AS "ID semester", mark->>'studentId' AS "ID siswa", mark->>'status' AS "Status",
 coalesce((mark->>'late')::boolean, false) AS "Terlambat", r.revision AS "Revisi", r.reason AS "Alasan perbaikan", r.voided AS "Dibatalkan", r.created_at AS "Dicatat pada"
FROM attendance.register_revision r CROSS JOIN LATERAL jsonb_array_elements(r.marks) mark
WHERE r.unit_id = tenancy.current_unit() ORDER BY r.school_day, r.class_group_id, r.revision, mark->>'studentId'`,
		},
		{
			Name: "pengajuan-koreksi-presensi", Title: "Pengajuan koreksi presensi", Tables: []string{"attendance.correction_request"},
			SQL: `SELECT id AS "ID", register_id AS "ID presensi", class_group_id AS "ID kelas", school_day AS "Tanggal", kind AS "Jenis", reason AS "Alasan",
 status AS "Status", marks::text AS "Usulan", created_at AS "Diajukan pada", decided_at AS "Diputuskan pada", decision_reason AS "Alasan keputusan"
FROM attendance.correction_request WHERE unit_id = tenancy.current_unit() ORDER BY created_at, id`,
		},
		{
			Name: "surat-izin", Title: "Surat izin dari wali", Tables: []string{"attendance.leave_notice"},
			SQL: `SELECT id AS "ID", student_id AS "ID siswa", guardian_id AS "ID wali", kind AS "Jenis", first_day AS "Mulai", last_day AS "Sampai", reason AS "Alasan",
 sent_at AS "Dikirim pada", cancelled_at AS "Dibatalkan pada"
FROM attendance.leave_notice WHERE unit_id = tenancy.current_unit() ORDER BY sent_at, id`,
		},
	}
}
