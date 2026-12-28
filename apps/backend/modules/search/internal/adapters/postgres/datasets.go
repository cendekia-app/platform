package postgres

import "github.com/cendekia-app/platform/apps/backend/kernel/export"

func Datasets() []export.Dataset {
	return []export.Dataset{
		{Name: "aturan-kehadiran", Title: "Aturan kehadiran", Tables: []string{"search.automation_rule"}, SQL: `SELECT kind AS "Aturan",days AS "Batas hari",enabled AS "Aktif",version AS "Versi",changed_at AS "Diubah",changed_by AS "ID petugas" FROM search.automation_rule WHERE unit_id=tenancy.current_unit() ORDER BY kind`},
		{Name: "tugas-wali-kelas", Title: "Tugas wali kelas", Tables: []string{"search.follow_up"}, SQL: `SELECT id AS "ID",student_id AS "ID murid",class_id AS "ID kelas",kind AS "Aturan",week_of AS "Awal minggu",created_on AS "Ditugaskan",days AS "Batas hari",observed AS "Jumlah hari",done_at AS "Selesai",done_by AS "ID petugas" FROM search.follow_up WHERE unit_id=tenancy.current_unit() ORDER BY created_on,id`},
	}
}
