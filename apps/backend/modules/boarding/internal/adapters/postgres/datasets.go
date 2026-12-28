package postgres

import "github.com/cendekia-app/platform/apps/backend/kernel/export"

// Datasets are the module's tables in the school's own copy (spec 0050). Health records stay with the health post.
func Datasets() []export.Dataset {
	return []export.Dataset{
		{
			Name: "asrama", Title: "Asrama dan kamar", Tables: []string{"boarding.dormitory", "boarding.room"},
			SQL: `SELECT h.id AS "ID asrama", h.name AS "Asrama", h.gender AS "Untuk", h.staff_id AS "ID pengasuh", h.archived AS "Asrama diarsipkan", r.id AS "ID kamar", r.name AS "Kamar", r.beds AS "Tempat tidur",
 r.archived AS "Kamar diarsipkan"
FROM boarding.dormitory h LEFT JOIN boarding.room r ON (r.unit_id, r.dormitory_id) = (h.unit_id, h.id) WHERE h.unit_id = tenancy.current_unit() ORDER BY h.name, h.id, r.place, r.id`,
		},
		{
			Name: "penghuni-asrama", Title: "Penghuni asrama", Tables: []string{"boarding.resident"},
			SQL: `SELECT id AS "ID", student_id AS "ID siswa", room_id AS "ID kamar", since AS "Sejak", until AS "Sampai"
FROM boarding.resident WHERE unit_id = tenancy.current_unit() ORDER BY since, id`,
		},
		{
			Name: "libur-asrama", Title: "Libur bersama asrama", Tables: []string{"boarding.holiday"},
			SQL: `SELECT id AS "ID", name AS "Nama", message AS "Pesan untuk wali", dormitories::text AS "ID asrama", from_at AS "Boleh pulang mulai", due_at AS "Harus kembali", cancelled AS "Dibatalkan"
FROM boarding.holiday WHERE unit_id = tenancy.current_unit() ORDER BY from_at, id`,
		},
		{
			Name: "izin-keluar-asrama", Title: "Izin keluar asrama", Tables: []string{"boarding.leave"},
			SQL: `SELECT id AS "ID", student_id AS "ID siswa", holiday_id AS "ID libur", kind AS "Jenis", reason AS "Alasan", begins_on AS "Tanggal pergi", due_at AS "Harus kembali", company AS "Pergi bersama", companion_name AS "Nama penjemput",
 companion_relationship AS "Hubungan", guardian_id AS "ID wali", given_via AS "Disampaikan lewat", state AS "Status", asked_at AS "Diajukan pada", decided_at AS "Diputuskan pada", note AS "Catatan keputusan",
 cancelled_at AS "Dibatalkan pada", identity_checked AS "Identitas dicocokkan", went_at AS "Pergi pada", back_at AS "Kembali pada"
FROM boarding.leave WHERE unit_id = tenancy.current_unit() ORDER BY asked_at, id`,
		},
		{
			Name: "petugas-pos-kesehatan", Title: "Petugas pos kesehatan", Tables: []string{"boarding.health_keeper"},
			SQL: `SELECT id AS "ID", staff_id AS "ID pegawai", since AS "Sejak", until AS "Sampai"
FROM boarding.health_keeper WHERE unit_id = tenancy.current_unit() ORDER BY since, id`,
		},
	}
}
