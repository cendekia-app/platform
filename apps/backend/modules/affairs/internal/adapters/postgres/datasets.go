package postgres

import (
	"github.com/cendekia-app/platform/apps/backend/kernel/export"
)

// Datasets are the module's tables in the school's own copy (spec 0050). Counselling notes are never exported (spec 0042).
func Datasets() []export.Dataset {
	return []export.Dataset{
		{
			Name: "tata-tertib", Title: "Tata tertib", Tables: []string{"affairs.conduct_policy"},
			SQL: `SELECT rules::text AS "Aturan dan poin", steps::text AS "Tindak lanjut menurut poin" FROM affairs.conduct_policy WHERE unit_id = tenancy.current_unit()`,
		},
		{
			Name: "catatan-perilaku", Title: "Catatan perilaku", Tables: []string{"affairs.incident"},
			SQL: `SELECT id AS "ID catatan", student_id AS "ID siswa", class_name AS "Kelas", happened_on AS "Tanggal", rule_title AS "Aturan", points AS "Poin", note AS "Yang terjadi", recorded_by AS "ID pencatat", created_at AS "Dicatat pada",
 outcome AS "Hasil", guidance AS "Pembinaan", concluded_by AS "ID penindak", concluded_at AS "Ditindaklanjuti pada"
FROM affairs.incident WHERE unit_id = tenancy.current_unit() ORDER BY id`,
		},
		{
			Name: "prestasi", Title: "Prestasi", Tables: []string{"affairs.achievement"},
			SQL: `SELECT id AS "ID prestasi", title AS "Prestasi", organiser AS "Penyelenggara", level AS "Tingkat", field AS "Bidang", achieved_on AS "Tanggal", recorded_by AS "ID pencatat"
FROM affairs.achievement WHERE unit_id = tenancy.current_unit() ORDER BY id`,
		},
		{
			Name: "peraih-prestasi", Title: "Peraih prestasi", Tables: []string{"affairs.achievement_pupil"},
			SQL: `SELECT achievement_id AS "ID prestasi", student_id AS "ID siswa", class_name AS "Kelas" FROM affairs.achievement_pupil WHERE unit_id = tenancy.current_unit() ORDER BY achievement_id, student_id`,
		},
		{
			Name: "ekstrakurikuler", Title: "Ekstrakurikuler", Tables: []string{"affairs.club"},
			SQL: `SELECT id AS "ID ekstrakurikuler", name AS "Nama", coach_id AS "ID pembina", weekday AS "Hari ke-", starts_at AS "Mulai", ends_at AS "Selesai", place AS "Tempat", archived AS "Diarsipkan"
FROM affairs.club WHERE unit_id = tenancy.current_unit() ORDER BY id`,
		},
		{
			Name: "anggota-ekstrakurikuler", Title: "Anggota ekstrakurikuler", Tables: []string{"affairs.club_member"},
			SQL: `SELECT club_id AS "ID ekstrakurikuler", student_id AS "ID siswa" FROM affairs.club_member WHERE unit_id = tenancy.current_unit() ORDER BY club_id, student_id`,
		},
		{
			Name: "pertemuan-ekstrakurikuler", Title: "Pertemuan ekstrakurikuler", Tables: []string{"affairs.club_meeting"},
			SQL: `SELECT club_id AS "ID ekstrakurikuler", held_on AS "Tanggal", activity AS "Kegiatan", recorded_by AS "ID pencatat" FROM affairs.club_meeting WHERE unit_id = tenancy.current_unit() ORDER BY club_id, held_on`,
		},
		{
			Name: "kehadiran-ekstrakurikuler", Title: "Kehadiran ekstrakurikuler", Tables: []string{"affairs.club_attendance"},
			SQL: `SELECT club_id AS "ID ekstrakurikuler", held_on AS "Tanggal", student_id AS "ID siswa", state AS "Kehadiran" FROM affairs.club_attendance WHERE unit_id = tenancy.current_unit() ORDER BY club_id, held_on, student_id`,
		},
	}
}
