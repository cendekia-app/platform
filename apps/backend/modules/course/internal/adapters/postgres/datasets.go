package postgres

import "github.com/cendekia-app/platform/apps/backend/kernel/export"

// Datasets are the module's tables in the school's own copy (spec 0050).
func Datasets() []export.Dataset {
	return []export.Dataset{
		{
			Name: "akreditasi-kursus", Title: "Akreditasi lembaga kursus", Tables: []string{"course.accreditation"},
			SQL: `SELECT number AS "Nomor", valid_until AS "Berlaku sampai", set_at AS "Dicatat pada" FROM course.accreditation WHERE unit_id = tenancy.current_unit()`,
		},
		{
			Name: "program-kursus", Title: "Program kursus", Tables: []string{"course.programme"},
			SQL: `SELECT id AS "ID", name AS "Nama", kind AS "Jenis", materials AS "Materi", pass AS "Nilai lulus", share AS "Kehadiran paling sedikit (%)", credits AS "Beban belajar (SKK)", archived AS "Diarsipkan"
FROM course.programme WHERE unit_id = tenancy.current_unit() ORDER BY name, id`,
		},
		{
			Name: "kelompok-belajar", Title: "Kelompok belajar", Tables: []string{"course.cohort"},
			SQL: `SELECT id AS "ID", programme_id AS "ID program", name AS "Nama", starts_on AS "Hari pertama", ends_on AS "Hari terakhir", places AS "Jumlah tempat"
FROM course.cohort WHERE unit_id = tenancy.current_unit() ORDER BY starts_on, name, id`,
		},
		{
			Name: "peserta-kursus", Title: "Peserta kursus", Tables: []string{"course.learner"},
			SQL: `SELECT id AS "ID", cohort_id AS "ID kelompok", student_id AS "ID siswa", joined_on AS "Masuk", left_on AS "Keluar", reason AS "Alasan keluar"
FROM course.learner WHERE unit_id = tenancy.current_unit() ORDER BY joined_on, id`,
		},
		{
			Name: "sesi-kursus", Title: "Sesi kursus", Tables: []string{"course.session"},
			SQL: `SELECT id AS "ID", cohort_id AS "ID kelompok", day AS "Tanggal", begins AS "Mulai (menit sejak 00.00)", minutes AS "Lama (menit)", mode AS "Cara belajar", tutor_id AS "ID tutor",
 topic AS "Topik", place AS "Tempat", recorded_at AS "Kehadiran dicatat pada", cancelled_at AS "Dibatalkan pada", reason AS "Alasan batal"
FROM course.session WHERE unit_id = tenancy.current_unit() ORDER BY day, begins, id`,
		},
		{
			Name: "kehadiran-kursus", Title: "Kehadiran kursus", Tables: []string{"course.attendance"},
			SQL: `SELECT session_id AS "ID sesi", learner_id AS "ID peserta", status AS "Kehadiran" FROM course.attendance WHERE unit_id = tenancy.current_unit() ORDER BY session_id, learner_id`,
		},
		{
			Name: "nilai-kursus", Title: "Nilai kursus", Tables: []string{"course.score"},
			SQL: `SELECT learner_id AS "ID peserta", material_id AS "ID materi", score AS "Nilai", scored_at AS "Dicatat pada" FROM course.score WHERE unit_id = tenancy.current_unit() ORDER BY learner_id, material_id`,
		},
		{
			Name: "sertifikat-kursus", Title: "Sertifikat kursus", Tables: []string{"course.certificate"},
			SQL: `SELECT id AS "ID", learner_id AS "ID peserta", number AS "Nomor", kind AS "Jenis", issued_on AS "Tanggal terbit", content AS "Isi", cancelled_at AS "Dibatalkan pada", reason AS "Alasan batal"
FROM course.certificate WHERE unit_id = tenancy.current_unit() ORDER BY issued_at, id`,
		},
	}
}
