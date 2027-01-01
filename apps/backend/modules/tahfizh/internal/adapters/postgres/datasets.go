package postgres

import "github.com/cendekia-app/platform/apps/backend/kernel/export"

// Datasets are the module's tables in the school's own copy (spec 0050). Verses are numbered from 1 to 6236.
func Datasets() []export.Dataset {
	return []export.Dataset{
		{
			Name: "syahadah", Title: "Syahadah tahfizh", Tables: []string{"tahfizh.syahadah"},
			SQL: `SELECT id AS "ID",exam_id AS "ID ujian",student_id AS "ID siswa",edition AS "Terbitan",number AS "Nomor",
pupil AS "Nama siswa",school AS "Sekolah",principal AS "Kepala sekolah",staff_number AS "Nomor pegawai",subject AS "Materi",mark AS "Nilai",
held_on AS "Tanggal ujian",issued_on AS "Tanggal terbit",issued_by AS "ID penerbit",issued_at AS "Diterbitkan pada",
cancelled_at AS "Dibatalkan pada",cancelled_by AS "ID pembatal",reason AS "Alasan batal"
FROM tahfizh.syahadah WHERE unit_id=tenancy.current_unit() ORDER BY issued_at,id`,
		},
		{
			Name: "halaqah", Title: "Halaqah tahfizh", Tables: []string{"tahfizh.halaqah", "tahfizh.membership"},
			SQL: `SELECT h.id AS "ID halaqah", h.name AS "Nama halaqah", h.staff_id AS "ID pengampu", h.archived AS "Diarsipkan", m.student_id AS "ID siswa", m.joined_at AS "Masuk pada", m.left_at AS "Keluar pada"
FROM tahfizh.halaqah h LEFT JOIN tahfizh.membership m ON (m.unit_id, m.halaqah_id) = (h.unit_id, h.id)
WHERE h.unit_id = tenancy.current_unit() ORDER BY h.name, h.id, m.joined_at, m.id`,
		},
		{
			Name: "buku-membaca-alquran", Title: "Buku membaca Al-Qur'an", Tables: []string{"tahfizh.book"},
			SQL: `SELECT id AS "ID", place AS "Urutan", name AS "Nama buku", pages AS "Jumlah halaman", archived AS "Diarsipkan"
FROM tahfizh.book WHERE unit_id = tenancy.current_unit() ORDER BY place, id`,
		},
		{
			Name: "setoran-hafalan", Title: "Setoran hafalan dan bacaan", Tables: []string{"tahfizh.deposit"},
			SQL: `SELECT id AS "ID", student_id AS "ID siswa", halaqah_id AS "ID halaqah", staff_id AS "ID pengampu", heard_on AS "Tanggal", kind AS "Jenis", fluency AS "Kelancaran",
 first_verse AS "Ayat pertama (urutan 1-6236)", last_verse AS "Ayat terakhir (urutan 1-6236)", book_id AS "ID buku", first_page AS "Halaman pertama", last_page AS "Halaman terakhir", note AS "Catatan", recorded_at AS "Dicatat pada", voided_at AS "Dibatalkan pada", void_reason AS "Alasan batal"
FROM tahfizh.deposit WHERE unit_id = tenancy.current_unit() ORDER BY heard_on, recorded_at, id`,
		},
		{
			Name: "ujian-tahfizh", Title: "Ujian juz dan jilid", Tables: []string{"tahfizh.exam"},
			SQL: `SELECT id AS "ID", student_id AS "ID siswa", halaqah_id AS "ID halaqah", staff_id AS "ID pencatat", held_on AS "Tanggal", book_id AS "ID buku", first_juz AS "Juz pertama", last_juz AS "Juz terakhir", mark AS "Nilai",
 passed AS "Lulus", note AS "Catatan", recorded_at AS "Dicatat pada", voided_at AS "Dibatalkan pada", void_reason AS "Alasan batal"
FROM tahfizh.exam WHERE unit_id = tenancy.current_unit() ORDER BY held_on, recorded_at, id`,
		},
		{
			Name: "target-hafalan", Title: "Target hafalan", Tables: []string{"tahfizh.goal"},
			SQL: `SELECT student_id AS "ID siswa", first_verse AS "Ayat pertama (urutan 1-6236)", last_verse AS "Ayat terakhir (urutan 1-6236)", book_id AS "ID buku", page AS "Halaman", due_on AS "Sampai tanggal", set_at AS "Ditetapkan pada"
FROM tahfizh.goal WHERE unit_id = tenancy.current_unit() ORDER BY student_id`,
		},
	}
}
