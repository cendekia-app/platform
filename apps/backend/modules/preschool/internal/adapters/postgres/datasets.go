package postgres

import "github.com/cendekia-app/platform/apps/backend/kernel/export"

// Datasets are the module's tables in the school's own copy (spec 0050).
func Datasets() []export.Dataset {
	return []export.Dataset{
		{
			Name: "penjemput", Title: "Penjemput murid TK", Tables: []string{"preschool.collector_permit"},
			SQL: `SELECT id AS "ID", student_id AS "ID siswa", guardian_id AS "ID wali", name AS "Nama penjemput", relationship AS "Hubungan", first_day AS "Mulai", last_day AS "Sampai",
 given_via AS "Disampaikan lewat", created_at AS "Dicatat pada", withdrawn_at AS "Dicabut pada"
FROM preschool.collector_permit WHERE unit_id = tenancy.current_unit() ORDER BY created_at, id`,
		},
		{
			Name: "datang-pulang", Title: "Datang dan pulang murid TK", Tables: []string{"preschool.gate_record"},
			SQL: `SELECT id AS "ID", student_id AS "ID siswa", class_group_id AS "ID kelas", day AS "Tanggal", kind AS "Jenis", recorded_at AS "Dicatat pada", staff_id AS "ID pegawai",
 guardian_id AS "ID wali", permit_id AS "ID penjemput", collector_name AS "Nama penjemput", relationship AS "Hubungan", identity_checked AS "Identitas dicocokkan",
 voided_at AS "Dibatalkan pada", void_reason AS "Alasan batal"
FROM preschool.gate_record WHERE unit_id = tenancy.current_unit() ORDER BY recorded_at, id`,
		},
		{
			Name: "catatan-harian", Title: "Catatan harian TK", Tables: []string{"preschool.class_day", "preschool.child_note"},
			SQL: `SELECT c.class_group_id AS "ID kelas", c.day AS "Tanggal", c.activity AS "Kegiatan", c.sent_at AS "Dikirim pada", c.updated_at AS "Diubah pada", n.student_id AS "ID siswa",
 n.note AS "Catatan", n.meal AS "Makan", n.mood AS "Suasana hati"
FROM preschool.class_day c LEFT JOIN preschool.child_note n ON (n.unit_id, n.class_day_id) = (c.unit_id, c.id)
WHERE c.unit_id = tenancy.current_unit() ORDER BY c.day, c.class_group_id, n.student_id`,
		},
		{
			Name: "pengamatan", Title: "Pengamatan perkembangan TK", Tables: []string{"preschool.observation"},
			SQL: `SELECT id AS "ID", student_id AS "ID siswa", observed_on AS "Tanggal", array_to_string(aspects, ', ') AS "Aspek", body AS "Yang terlihat", author_id AS "ID guru",
 created_at AS "Dicatat pada", discarded_at AS "Dihapus pada"
FROM preschool.observation WHERE unit_id = tenancy.current_unit() ORDER BY observed_on, id`,
		},
	}
}
