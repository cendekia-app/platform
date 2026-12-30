package postgres

import (
	"github.com/cendekia-app/platform/apps/backend/kernel/export"
)

// Datasets are the module's tables in the school's own copy (spec 0050).
func Datasets() []export.Dataset {
	return []export.Dataset{
		{
			Name: "mata-pelajaran", Title: "Mata pelajaran", Tables: []string{"academic.subject"},
			SQL: `SELECT id AS "ID mapel", code AS "Kode", name AS "Nama", name_ar AS "Nama Arab", name_en AS "Nama Inggris", scale AS "Skala nilai", array_to_string(grade_limits, ' ') AS "Batas nilai", category AS "Kelompok", reporting AS "Penulisan di rapor", position AS "Urutan", archived_at AS "Diarsipkan pada"
FROM academic.subject WHERE unit_id = tenancy.current_unit() ORDER BY position, id`,
		},
		{
			Name: "pengampu", Title: "Pengampu mata pelajaran", Tables: []string{"academic.teaching"},
			SQL: `SELECT id AS "ID pengampu", school_year_id AS "ID tahun ajaran", class_group_id AS "ID kelas", subject_id AS "ID mapel", staff_id AS "ID pegawai", active AS "Aktif"
FROM academic.teaching WHERE unit_id = tenancy.current_unit() ORDER BY school_year_id, class_group_id, id`,
		},
		{
			Name: "jam-pelajaran", Title: "Jam pelajaran", Tables: []string{"academic.lesson_hour"},
			SQL: `SELECT school_year_id AS "ID tahun ajaran", weekday AS "Hari ke", position AS "Urutan", number AS "Jam ke", label AS "Keterangan", starts_at AS "Mulai", ends_at AS "Selesai"
FROM academic.lesson_hour WHERE unit_id = tenancy.current_unit() ORDER BY school_year_id, weekday, position`,
		},
		{
			Name: "guru-pengganti", Title: "Perubahan pengajar", Tables: []string{"academic.lesson_cover"},
			SQL: `SELECT id AS "ID perubahan", school_year_id AS "ID tahun ajaran", class_group_id AS "ID kelas", teaching_id AS "ID pengampu", group_id AS "ID kelompok", staff_id AS "ID guru tetap",
lesson_day AS "Tanggal", first_hour AS "Jam pertama", last_hour AS "Jam terakhir", status AS "Status", replacement_id AS "ID guru pengganti", swap_id AS "ID pertukaran", task AS "Tugas", version AS "Versi", created_at AS "Dibuat pada"
FROM academic.lesson_cover WHERE unit_id = tenancy.current_unit() ORDER BY lesson_day, first_hour, id`,
		},
		{
			Name: "jadwal", Title: "Jadwal pelajaran", Tables: []string{"academic.lesson"},
			SQL: `SELECT school_year_id AS "ID tahun ajaran", class_group_id AS "ID kelas", weekday AS "Hari ke", number AS "Jam ke", teaching_id AS "ID pengampu", group_id AS "ID kelompok", room AS "Ruangan"
FROM academic.lesson WHERE unit_id = tenancy.current_unit() ORDER BY school_year_id, class_group_id, weekday, number, group_id`,
		},
		{
			Name: "kelompok-siswa", Title: "Kelompok siswa", Tables: []string{"academic.pupil_group"},
			SQL: `SELECT id AS "ID kelompok", class_group_id AS "ID kelas", division_id AS "ID pembagian", division AS "Pembagian", name AS "Kelompok", teaching_id AS "ID pengampu", staff_id AS "ID pegawai", active AS "Aktif"
FROM academic.pupil_group WHERE unit_id = tenancy.current_unit() ORDER BY class_group_id, division_id, id`,
		},
		{
			Name: "anggota-kelompok", Title: "Anggota kelompok siswa", Tables: []string{"academic.group_member"},
			SQL: `SELECT group_id AS "ID kelompok", student_id AS "ID siswa"
FROM academic.group_member WHERE unit_id = tenancy.current_unit() ORDER BY group_id, student_id`,
		},
		{
			Name: "jurnal-mengajar", Title: "Jurnal mengajar", Tables: []string{"academic.journal_entry"},
			SQL: `SELECT id AS "ID", teaching_id AS "ID pengampu", staff_id AS "ID pegawai", taught_on AS "Tanggal", first_hour AS "Jam pertama", last_hour AS "Jam terakhir",
 outcome AS "Keterlaksanaan", topic AS "Materi", note AS "Catatan", group_id AS "ID kelompok"
FROM academic.journal_entry WHERE unit_id = tenancy.current_unit() ORDER BY taught_on, first_hour, id`,
		},
	}
}
