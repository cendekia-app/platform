package postgres

import (
	"github.com/cendekia-app/platform/apps/backend/kernel/export"
)

// Datasets are the module's tables in the school's own copy (spec 0050).
func Datasets() []export.Dataset {
	return []export.Dataset{
		{
			Name: "tahun-ajaran", Title: "Tahun ajaran", Tables: []string{"roster.school_year"},
			SQL: `SELECT id AS "ID tahun ajaran", name AS "Nama", starts_on AS "Mulai", ends_on AS "Selesai", status AS "Status"
FROM roster.school_year WHERE unit_id = tenancy.current_unit() ORDER BY starts_on, id`,
		},
		{
			Name: "semester", Title: "Semester", Tables: []string{"roster.semester"},
			SQL: `SELECT id AS "ID semester", school_year_id AS "ID tahun ajaran", number AS "Semester", starts_on AS "Mulai", ends_on AS "Selesai"
FROM roster.semester WHERE unit_id = tenancy.current_unit() ORDER BY starts_on, id`,
		},
		{
			Name: "tingkat", Title: "Tingkat", Tables: []string{"roster.grade_level"},
			SQL: `SELECT id AS "ID tingkat", code AS "Kode", name AS "Nama", position AS "Urutan", archived_at AS "Diarsipkan pada"
FROM roster.grade_level WHERE unit_id = tenancy.current_unit() ORDER BY position, id`,
		},
		{
			Name: "kelas", Title: "Kelas", Tables: []string{"roster.class_group"},
			SQL: `SELECT id AS "ID kelas", school_year_id AS "ID tahun ajaran", grade_level_id AS "ID tingkat", name AS "Nama", capacity AS "Kapasitas", archived_at AS "Diarsipkan pada"
FROM roster.class_group WHERE unit_id = tenancy.current_unit() ORDER BY school_year_id, name_key, id`,
		},
		{
			Name: "wali-kelas", Title: "Wali kelas", Tables: []string{"roster.homeroom_assignment"},
			SQL: `SELECT id AS "ID", class_group_id AS "ID kelas", staff_id AS "ID pegawai", effective_from AS "Mulai", reason AS "Alasan"
FROM roster.homeroom_assignment WHERE unit_id = tenancy.current_unit() ORDER BY class_group_id, effective_from, id`,
		},
		{
			Name: "peserta-semester", Title: "Peserta semester", Tables: []string{"roster.enrolment"},
			SQL: `SELECT id AS "ID peserta", student_id AS "ID siswa", semester_id AS "ID semester", status AS "Status", ended_on AS "Berakhir pada", end_reason AS "Alasan berakhir"
FROM roster.enrolment WHERE unit_id = tenancy.current_unit() ORDER BY semester_id, student_id, id`,
		},
		{
			Name: "penempatan-kelas", Title: "Penempatan kelas", Tables: []string{"roster.placement"},
			SQL: `SELECT id AS "ID", student_id AS "ID siswa", semester_id AS "ID semester", class_group_id AS "ID kelas", effective_from AS "Mulai", through_day AS "Sampai", reason AS "Alasan pindah"
FROM roster.placement_span WHERE unit_id = tenancy.current_unit() ORDER BY semester_id, student_id, revision`,
		},
		{
			Name: "keputusan-kenaikan", Title: "Keputusan kenaikan kelas", Tables: []string{"roster.rollover_plan", "roster.rollover_decision"},
			SQL: `SELECT p.id AS "ID rencana", p.source_year_id AS "ID tahun asal", p.target_year_id AS "ID tahun tujuan", p.status AS "Status rencana",
 d.student_id AS "ID siswa", d.source_class_id AS "ID kelas asal", d.outcome AS "Keputusan", d.target_class_id AS "ID kelas tujuan", d.reason AS "Alasan", d.decision_ref AS "Nomor keputusan", d.graduates_on AS "Tanggal lulus"
FROM roster.rollover_plan p JOIN roster.rollover_decision d ON (d.unit_id, d.plan_id) = (p.unit_id, p.id)
WHERE p.unit_id = tenancy.current_unit() ORDER BY p.created_at, p.id, d.student_id`,
		},
		{
			Name: "kalender", Title: "Kalender sekolah", Tables: []string{"roster.school_event"},
			SQL: `SELECT id AS "ID", title AS "Kegiatan", kind AS "Jenis", starts_on AS "Mulai", ends_on AS "Selesai", note AS "Catatan", removed_at AS "Dihapus pada"
FROM roster.school_event WHERE unit_id = tenancy.current_unit() ORDER BY starts_on, id`,
		},
	}
}
