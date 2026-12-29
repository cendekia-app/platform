package postgres

import (
	"github.com/cendekia-app/platform/apps/backend/kernel/export"
)

// Datasets are the module's tables in the school's own copy (spec 0050).
func Datasets() []export.Dataset {
	return []export.Dataset{
		{
			Name: "buku-nilai", Title: "Buku nilai", Tables: []string{"grading.gradebook"},
			SQL: `SELECT id AS "ID buku nilai", teaching_id AS "ID pengampu", semester_id AS "ID semester", class_group_id AS "ID kelas", method AS "Cara hitung", passing AS "Batas tuntas", status AS "Status", submitted_at AS "Dikirim pada"
FROM grading.gradebook WHERE unit_id = tenancy.current_unit() ORDER BY semester_id, class_group_id, id`,
		},
		{
			Name: "penilaian", Title: "Penilaian", Tables: []string{"grading.assessment"},
			SQL: `SELECT id AS "ID penilaian", gradebook_id AS "ID buku nilai", title AS "Judul", topic AS "Materi", kind AS "Jenis", weight AS "Bobot", position AS "Urutan"
FROM grading.assessment WHERE unit_id = tenancy.current_unit() ORDER BY gradebook_id, position, id`,
		},
		{
			Name: "nilai", Title: "Nilai siswa", Tables: []string{"grading.score"},
			SQL: `SELECT assessment_id AS "ID penilaian", student_id AS "ID siswa", score AS "Nilai", remedial AS "Nilai remedial", excused AS "Tidak dinilai"
FROM grading.score WHERE unit_id = tenancy.current_unit() ORDER BY assessment_id, student_id`,
		},
		{
			Name: "rubrik", Title: "Rubrik penilaian", Tables: []string{"grading.rubric"},
			SQL: `SELECT id AS "ID rubrik", author_id AS "ID pegawai", title AS "Judul", criteria::text AS "Kriteria", retired AS "Dipensiunkan"
FROM grading.rubric WHERE unit_id = tenancy.current_unit() ORDER BY title, id`,
		},
		{
			Name: "rubrik-dipakai", Title: "Rubrik pada pekerjaan", Tables: []string{"grading.rubric_use"},
			SQL: `SELECT kind AS "Jenis pekerjaan", work_id AS "ID pekerjaan", part_id AS "ID soal", label AS "Label", criteria::text AS "Kriteria"
FROM grading.rubric_use WHERE unit_id = tenancy.current_unit() ORDER BY kind, work_id, part_id`,
		},
		{
			Name: "tingkat-rubrik", Title: "Tingkat rubrik siswa", Tables: []string{"grading.rubric_mark"},
			SQL: `SELECT kind AS "Jenis pekerjaan", work_id AS "ID pekerjaan", part_id AS "ID soal", student_id AS "ID siswa", levels::text AS "Tingkat", published::text AS "Yang diterbitkan"
FROM grading.rubric_mark WHERE unit_id = tenancy.current_unit() ORDER BY kind, work_id, part_id, student_id`,
		},
		{
			Name: "capaian", Title: "Deskripsi capaian", Tables: []string{"grading.result"},
			SQL: `SELECT gradebook_id AS "ID buku nilai", student_id AS "ID siswa", description AS "Capaian"
FROM grading.result WHERE unit_id = tenancy.current_unit() ORDER BY gradebook_id, student_id`,
		},
		{
			Name: "rapor-kelas", Title: "Rapor kelas", Tables: []string{"grading.class_report"},
			SQL: `SELECT id AS "ID rapor kelas", class_group_id AS "ID kelas", semester_id AS "ID semester", status AS "Status", submitted_at AS "Diajukan pada", published_at AS "Diterbitkan pada"
FROM grading.class_report WHERE unit_id = tenancy.current_unit() ORDER BY semester_id, class_group_id, id`,
		},
		{
			// Stored in tenths of a cm and of a kg. Whole numbers read the same in every spreadsheet language.
			Name: "catatan-rapor", Title: "Catatan rapor siswa", Tables: []string{"grading.pupil_report"},
			SQL: `SELECT class_report_id AS "ID rapor kelas", student_id AS "ID siswa", sick AS "Sakit", excused AS "Izin", unexcused AS "Tanpa keterangan", note AS "Catatan wali kelas",
 cocurricular AS "Kokurikuler", activities::text AS "Ekstrakurikuler", height AS "Tinggi badan (mm)", weight::int * 100 AS "Berat badan (gram)",
 conduct AS "Kelakuan", diligence AS "Kerajinan", cleanliness AS "Kebersihan"
FROM grading.pupil_report WHERE unit_id = tenancy.current_unit() ORDER BY class_report_id, student_id`,
		},
		{
			Name: "rapor-terbit", Title: "Rapor yang diterbitkan", Tables: []string{"grading.report_card"},
			SQL: `SELECT id AS "ID", student_id AS "ID siswa", semester_id AS "ID semester", class_group_id AS "ID kelas", revision AS "Revisi", issued_on AS "Tanggal rapor", issued_at AS "Diterbitkan pada", content::text AS "Isi rapor"
FROM grading.report_card WHERE unit_id = tenancy.current_unit() ORDER BY semester_id, class_group_id, student_id, revision`,
		},
	}
}
