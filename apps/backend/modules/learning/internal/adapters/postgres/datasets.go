package postgres

import (
	"github.com/cendekia-app/platform/apps/backend/kernel/export"
)

// Datasets are the module's tables in the school's own copy (spec 0050). A plan that is neither shared nor
// taught yet stays with its teacher.
func Datasets() []export.Dataset {
	return []export.Dataset{
		{
			Name: "rencana-pembelajaran", Title: "Rencana pembelajaran", Tables: []string{"learning.plan"},
			SQL: `SELECT p.id AS "ID rencana", p.author_id AS "ID pembuat", p.subject_id AS "ID mapel", p.grade AS "Tingkat", p.title AS "Judul", p.meetings AS "Jumlah pertemuan", p.goals AS "Tujuan", p.steps AS "Langkah",
 p.assessment AS "Asesmen", p.materials::text AS "Bahan ajar", p.created_at AS "Dibuat pada"
FROM learning.plan p WHERE p.unit_id = tenancy.current_unit()
 AND (p.shared OR EXISTS (SELECT 1 FROM learning.meeting m WHERE m.unit_id = p.unit_id AND m.plan_id = p.id)) ORDER BY p.id`,
		},
		{
			Name: "pertemuan", Title: "Rencana per pertemuan", Tables: []string{"learning.meeting"},
			SQL: `SELECT teaching_id AS "ID pengampu", held_on AS "Tanggal", plan_id AS "ID rencana"
FROM learning.meeting WHERE unit_id = tenancy.current_unit() ORDER BY held_on, teaching_id`,
		},
		{
			Name: "tugas", Title: "Tugas", Tables: []string{"learning.assignment"},
			SQL: `SELECT id AS "ID tugas", teaching_id AS "ID pengampu", class_group_id AS "ID kelas", semester_id AS "ID semester", title AS "Judul", topic AS "Materi", instructions AS "Petunjuk", given_on AS "Diberikan",
 due_on AS "Batas waktu", scored AS "Dinilai", on_screen AS "Dikumpulkan di layar", sent_at AS "Nilai dikirim pada"
FROM learning.assignment WHERE unit_id = tenancy.current_unit() ORDER BY given_on, id`,
		},
		{
			Name: "pengumpulan-tugas", Title: "Pengumpulan tugas", Tables: []string{"learning.submission"},
			SQL: `SELECT assignment_id AS "ID tugas", student_id AS "ID siswa", state AS "Status", score AS "Nilai", note AS "Catatan"
FROM learning.submission WHERE unit_id = tenancy.current_unit() ORDER BY assignment_id, student_id`,
		},
		{
			Name: "jawaban-tugas", Title: "Jawaban tugas di layar", Tables: []string{"learning.answer"},
			SQL: `SELECT assignment_id AS "ID tugas", student_id AS "ID siswa", body AS "Jawaban", handed_in_at AS "Dikumpulkan pada"
FROM learning.answer WHERE unit_id = tenancy.current_unit() ORDER BY assignment_id, student_id`,
		},
	}
}
