package postgres

import "github.com/cendekia-app/platform/apps/backend/kernel/export"

// Datasets are the module's tables in the school's own copy (spec 0050).
func Datasets() []export.Dataset {
	return []export.Dataset{
		{
			Name: "mitra-industri", Title: "Mitra PKL", Tables: []string{"vocational.partner"},
			SQL: `SELECT id AS "ID", name AS "Nama", kind AS "Jenis", address AS "Alamat", contact AS "Kontak", agreement AS "Nomor perjanjian", agreement_until AS "Berlaku sampai", archived AS "Diarsipkan"
FROM vocational.partner WHERE unit_id = tenancy.current_unit() ORDER BY name, id`,
		},
		{
			Name: "lowongan-mitra", Title: "Lowongan dari mitra", Tables: []string{"vocational.vacancy"},
			SQL: `SELECT id AS "ID", partner_id AS "ID mitra", title AS "Pekerjaan", description AS "Penjelasan", how AS "Cara melamar", until AS "Hari terakhir", closed AS "Ditutup"
FROM vocational.vacancy WHERE unit_id = tenancy.current_unit() ORDER BY until, id`,
		},
		{
			Name: "pkl", Title: "Praktik kerja lapangan", Tables: []string{"vocational.placement"},
			SQL: `SELECT id AS "ID", partner_id AS "ID mitra", student_id AS "ID siswa", supervisor_id AS "ID pembimbing", mentor AS "Pembimbing dari mitra", starts_on AS "Hari pertama", ends_on AS "Hari terakhir",
 mode AS "Cara kerja", consent AS "Mitra setuju daring", cancelled_at AS "Dibatalkan pada", reason AS "Alasan batal"
FROM vocational.placement WHERE unit_id = tenancy.current_unit() ORDER BY starts_on, id`,
		},
		{
			Name: "jurnal-pkl", Title: "Jurnal PKL", Tables: []string{"vocational.journal"},
			SQL: `SELECT placement_id AS "ID PKL", day AS "Tanggal", status AS "Kehadiran", body AS "Kegiatan", written_at AS "Ditulis pada", read_at AS "Dibaca pada" FROM vocational.journal WHERE unit_id = tenancy.current_unit() ORDER BY placement_id, day`,
		},
		{
			Name: "pemantauan-pkl", Title: "Pemantauan PKL", Tables: []string{"vocational.visit"},
			SQL: `SELECT placement_id AS "ID PKL", day AS "Tanggal", way AS "Cara", note AS "Catatan" FROM vocational.visit WHERE unit_id = tenancy.current_unit() ORDER BY placement_id, day`,
		},
		{
			Name: "penilaian-pkl", Title: "Penilaian PKL", Tables: []string{"vocational.assessment"},
			SQL: `SELECT placement_id AS "ID PKL", g.goal->>'text' AS "Tujuan", (g.goal->>'score')::integer AS "Skor", g.goal->>'description' AS "Deskripsi", absent AS "Hari tanpa keterangan", mentor AS "Penilai", assessed_on AS "Tanggal",
 note AS "Catatan", certificate AS "Nomor sertifikat"
FROM vocational.assessment, jsonb_array_elements(goals) WITH ORDINALITY g(goal, place) WHERE unit_id = tenancy.current_unit() ORDER BY placement_id, g.place`,
		},
		{
			Name: "uji-kompetensi", Title: "Uji kompetensi", Tables: []string{"vocational.test"},
			SQL: `SELECT id AS "ID", scheme AS "Skema", pattern AS "Pola", body AS "Lembaga penguji", examiner AS "Penguji", place AS "Tempat", held_on AS "Tanggal", cancelled_at AS "Dibatalkan pada", reason AS "Alasan batal"
FROM vocational.test WHERE unit_id = tenancy.current_unit() ORDER BY held_on, id`,
		},
		{
			Name: "hasil-uji-kompetensi", Title: "Hasil uji kompetensi", Tables: []string{"vocational.participant"},
			SQL: `SELECT test_id AS "ID uji", student_id AS "ID siswa", outcome AS "Hasil", score AS "Nilai", certificate AS "Nomor sertifikat" FROM vocational.participant WHERE unit_id = tenancy.current_unit() ORDER BY test_id, student_id`,
		},
	}
}
