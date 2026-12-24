package postgres

import "github.com/cendekia-app/platform/apps/backend/kernel/export"

// Datasets are the module's tables in the school's own copy (spec 0050).
func Datasets() []export.Dataset {
	return []export.Dataset{
		{
			Name: "surat-keluar", Title: "Surat keluar", Tables: []string{"administration.letter"},
			SQL: `SELECT id AS "ID surat", number AS "Nomor", issued_on AS "Tanggal terbit", kind AS "Jenis", state AS "Status", subject AS "Perihal", addressee AS "Tujuan", attachment AS "Lampiran", body AS "Isi",
 student_id AS "ID siswa", reason AS "Alasan", head::text AS "Kop surat", about::text AS "Data siswa saat terbit"
FROM administration.letter WHERE unit_id = tenancy.current_unit() ORDER BY id`,
		},
		{
			Name: "surat-masuk", Title: "Surat masuk", Tables: []string{"administration.incoming_letter"},
			SQL: `SELECT id AS "ID surat", number AS "Nomor agenda", received_on AS "Tanggal terima", written_on AS "Tanggal surat", letter_number AS "Nomor surat", sender AS "Pengirim", summary AS "Ringkasan", addressee AS "Untuk", note AS "Catatan"
FROM administration.incoming_letter WHERE unit_id = tenancy.current_unit() ORDER BY id`,
		},
		{
			Name: "kelulusan", Title: "Kelulusan", Tables: []string{"administration.graduation"},
			SQL: `SELECT id AS "ID kelulusan", school_year_id AS "ID tahun ajaran", year_name AS "Tahun ajaran", decided_on AS "Tanggal keputusan", number AS "Nomor keputusan", state AS "Status", revision AS "Terbitan ke-", issued_on AS "Tanggal terbit",
 array_to_string(subjects, '; ') AS "Mata pelajaran", reason AS "Alasan", head::text AS "Kop surat"
FROM administration.graduation WHERE unit_id = tenancy.current_unit() ORDER BY id`,
		},
		{
			Name: "lulusan", Title: "Siswa dalam kelulusan", Tables: []string{"administration.graduate"},
			SQL: `SELECT graduation_id AS "ID kelulusan", student_id AS "ID siswa", graduated AS "Lulus", array_to_string(marks, '; ', '-') AS "Nilai dalam perseratus", letter_number AS "Nomor SKL", transcript_number AS "Nomor transkrip", diploma_number AS "Nomor ijazah",
 pupil::text AS "Data siswa"
FROM administration.graduate WHERE unit_id = tenancy.current_unit() ORDER BY graduation_id, position`,
		},
	}
}
