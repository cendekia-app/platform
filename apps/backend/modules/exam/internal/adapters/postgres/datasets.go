package postgres

import (
	"github.com/cendekia-app/platform/apps/backend/kernel/export"
)

// Datasets are the module's tables in the school's own copy (spec 0050). What a teacher has neither shared nor
// given to a class stays with the teacher, as in the bank itself.
func Datasets() []export.Dataset {
	return []export.Dataset{
		{
			Name: "soal", Title: "Bank soal yang dibagikan", Tables: []string{"exam.question"},
			SQL: `SELECT id AS "ID soal", author_id AS "ID pembuat", subject_id AS "ID mapel", grade AS "Tingkat", topic AS "Materi", indicator AS "Indikator", kind AS "Bentuk", content::text AS "Isi soal",
 archived AS "Diarsipkan", created_at AS "Dibuat pada"
FROM exam.question WHERE unit_id = tenancy.current_unit() AND shared ORDER BY id`,
		},
		{
			Name: "berkas-soal", Title: "Gambar dan suara soal", Tables: []string{"exam.file"},
			SQL: `SELECT f.id AS "ID berkas", f.author_id AS "ID pembuat", f.media_type AS "Jenis", encode(f.bytes,'base64') AS "Isi (base64)", f.created_at AS "Dibuat pada"
FROM exam.file f WHERE f.unit_id = tenancy.current_unit() AND (
    EXISTS (SELECT 1 FROM exam.question q WHERE q.unit_id = f.unit_id AND q.shared AND q.content::text LIKE '%' || f.id::text || '%')
    OR EXISTS (SELECT 1 FROM exam.paper_item i JOIN exam.paper p ON p.unit_id = i.unit_id AND p.id = i.paper_id
        WHERE i.unit_id = f.unit_id AND p.status = 'final' AND i.frozen::text LIKE '%' || f.id::text || '%')) ORDER BY f.id`,
		},
		{
			Name: "naskah-ujian", Title: "Naskah ujian", Tables: []string{"exam.paper"},
			SQL: `SELECT id AS "ID naskah", author_id AS "ID pembuat", subject_id AS "ID mapel", grade AS "Tingkat", title AS "Judul", minutes AS "Waktu (menit)", instructions AS "Petunjuk", status AS "Status", created_at AS "Dibuat pada"
FROM exam.paper WHERE unit_id = tenancy.current_unit() AND (shared OR status = 'final') ORDER BY id`,
		},
		{
			Name: "soal-naskah", Title: "Soal dalam naskah ujian", Tables: []string{"exam.paper_item"},
			SQL: `SELECT i.id AS "ID soal naskah", i.paper_id AS "ID naskah", i.question_id AS "ID soal", i.position AS "Nomor", i.points AS "Skor", i.frozen::text AS "Isi soal"
FROM exam.paper_item i JOIN exam.paper p ON p.unit_id = i.unit_id AND p.id = i.paper_id
WHERE i.unit_id = tenancy.current_unit() AND (p.shared OR p.status = 'final') ORDER BY i.paper_id, i.position, i.id`,
		},
		{
			Name: "ujian", Title: "Ujian kelas", Tables: []string{"exam.sitting"},
			SQL: `SELECT id AS "ID ujian", paper_id AS "ID naskah", teaching_id AS "ID pengampu", class_group_id AS "ID kelas", semester_id AS "ID semester", held_on AS "Tanggal", on_screen AS "Di layar", opens_at AS "Dibuka pada", closes_at AS "Ditutup pada", guard AS "Pengamanan", sent_at AS "Nilai dikirim pada"
FROM exam.sitting WHERE unit_id = tenancy.current_unit() ORDER BY held_on, id`,
		},
		{
			Name: "peserta-ujian", Title: "Peserta ujian", Tables: []string{"exam.attempt"},
			SQL: `SELECT sitting_id AS "ID ujian", student_id AS "ID siswa", absent AS "Tidak hadir"
FROM exam.attempt WHERE unit_id = tenancy.current_unit() ORDER BY sitting_id, student_id`,
		},
		{
			Name: "jawaban-ujian", Title: "Jawaban ujian", Tables: []string{"exam.response"},
			SQL: `SELECT sitting_id AS "ID ujian", student_id AS "ID siswa", item_id AS "ID soal naskah", answer AS "Jawaban", points AS "Skor"
FROM exam.response WHERE unit_id = tenancy.current_unit() ORDER BY sitting_id, student_id, item_id`,
		},
		{
			Name: "peserta-ujian-layar", Title: "Peserta ujian di layar", Tables: []string{"exam.seat"},
			SQL: `SELECT sitting_id AS "ID ujian", student_id AS "ID siswa", started_at AS "Mulai", ends_at AS "Batas waktu", finished_at AS "Dikumpulkan pada", away AS "Kali meninggalkan halaman", held_at AS "Dikunci pada", mark AS "Nilai yang dikirim"
FROM exam.seat WHERE unit_id = tenancy.current_unit() ORDER BY sitting_id, student_id`,
		},
		{
			Name: "jawaban-ujian-layar", Title: "Jawaban ujian di layar", Tables: []string{"exam.screen_answer"},
			SQL: `SELECT sitting_id AS "ID ujian", student_id AS "ID siswa", item_id AS "ID soal naskah", answer AS "Jawaban", saved_at AS "Disimpan pada"
FROM exam.screen_answer WHERE unit_id = tenancy.current_unit() ORDER BY sitting_id, student_id, item_id`,
		},
		{
			Name: "catatan-ujian-layar", Title: "Catatan selama ujian di layar", Tables: []string{"exam.seat_event"},
			SQL: `SELECT sitting_id AS "ID ujian", student_id AS "ID siswa", kind AS "Kejadian", seconds AS "Lama (detik)", happened_at AS "Terjadi pada"
FROM exam.seat_event WHERE unit_id = tenancy.current_unit() ORDER BY sitting_id, student_id, happened_at, id`,
		},
	}
}
