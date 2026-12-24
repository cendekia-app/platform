package postgres

import "github.com/cendekia-app/platform/apps/backend/kernel/export"

// Datasets are the module's tables in the school's own copy (spec 0050). Verses are numbered from 1 to 6236.
func Datasets() []export.Dataset {
	return []export.Dataset{
		{
			Name: "halaqah", Title: "Halaqah tahfizh", Tables: []string{"tahfizh.halaqah", "tahfizh.membership"},
			SQL: `SELECT h.id AS "ID halaqah", h.name AS "Nama halaqah", h.staff_id AS "ID pengampu", h.archived AS "Diarsipkan", m.student_id AS "ID siswa", m.joined_at AS "Masuk pada", m.left_at AS "Keluar pada"
FROM tahfizh.halaqah h LEFT JOIN tahfizh.membership m ON (m.unit_id, m.halaqah_id) = (h.unit_id, h.id)
WHERE h.unit_id = tenancy.current_unit() ORDER BY h.name, h.id, m.joined_at, m.id`,
		},
		{
			Name: "setoran-hafalan", Title: "Setoran hafalan", Tables: []string{"tahfizh.deposit"},
			SQL: `SELECT id AS "ID", student_id AS "ID siswa", halaqah_id AS "ID halaqah", staff_id AS "ID pengampu", heard_on AS "Tanggal", kind AS "Jenis", fluency AS "Kelancaran",
 first_verse AS "Ayat pertama (urutan 1-6236)", last_verse AS "Ayat terakhir (urutan 1-6236)", note AS "Catatan", recorded_at AS "Dicatat pada", voided_at AS "Dibatalkan pada", void_reason AS "Alasan batal"
FROM tahfizh.deposit WHERE unit_id = tenancy.current_unit() ORDER BY heard_on, recorded_at, id`,
		},
		{
			Name: "ujian-juz", Title: "Ujian juz", Tables: []string{"tahfizh.juz_exam"},
			SQL: `SELECT id AS "ID", student_id AS "ID siswa", halaqah_id AS "ID halaqah", staff_id AS "ID penguji", held_on AS "Tanggal", first_juz AS "Juz pertama", last_juz AS "Juz terakhir", mark AS "Nilai",
 passed AS "Lulus", note AS "Catatan", recorded_at AS "Dicatat pada", voided_at AS "Dibatalkan pada", void_reason AS "Alasan batal"
FROM tahfizh.juz_exam WHERE unit_id = tenancy.current_unit() ORDER BY held_on, recorded_at, id`,
		},
		{
			Name: "target-hafalan", Title: "Target hafalan", Tables: []string{"tahfizh.goal"},
			SQL: `SELECT student_id AS "ID siswa", juz AS "Target juz", due_on AS "Sampai tanggal", set_at AS "Ditetapkan pada"
FROM tahfizh.goal WHERE unit_id = tenancy.current_unit() ORDER BY student_id`,
		},
	}
}
