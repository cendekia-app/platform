package postgres

import (
	"github.com/cendekia-app/platform/apps/backend/kernel/export"
)

// Datasets are the module's tables in the school's own copy (spec 0050).
func Datasets() []export.Dataset {
	return []export.Dataset{
		{Name: "riwayat-pegawai", Title: "Atasan dan kepesertaan BPJS", Tables: []string{"hr.credential"}, SQL: `SELECT staff_id AS "ID pegawai", kind AS "Jenis", superior_id AS "ID atasan", starts_on AS "Mulai", ends_on AS "Selesai" FROM hr.credential WHERE unit_id=tenancy.current_unit() ORDER BY id`},
		{
			Name: "kepegawaian", Title: "Data kepegawaian", Tables: []string{"hr.employment"},
			SQL: `SELECT staff_id AS "ID pegawai", status AS "Status", joined_on AS "Mulai bekerja", education AS "Pendidikan terakhir", certified AS "Bersertifikat pendidik"
FROM hr.employment WHERE unit_id = tenancy.current_unit() ORDER BY staff_id`,
		},
		{
			Name: "kontrak-pegawai", Title: "Kontrak kerja dan SK", Tables: []string{"hr.contract"},
			SQL: `SELECT id AS "ID kontrak", staff_id AS "ID pegawai", kind AS "Jenis", number AS "Nomor", duty AS "Tugas", starts_on AS "Mulai", ends_on AS "Selesai", ended_on AS "Diakhiri", end_reason AS "Alasan diakhiri", recorded_by AS "ID pencatat"
FROM hr.contract WHERE unit_id = tenancy.current_unit() ORDER BY id`,
		},
		{
			Name: "aturan-cuti", Title: "Aturan cuti", Tables: []string{"hr.leave_rules"},
			SQL: `SELECT annual_days AS "Hari cuti tahunan", after_months AS "Masa kerja (bulan)" FROM hr.leave_rules WHERE unit_id = tenancy.current_unit()`,
		},
		{
			Name: "cuti-pegawai", Title: "Cuti pegawai", Tables: []string{"hr.leave"},
			SQL: `SELECT id AS "ID cuti", staff_id AS "ID pegawai", kind AS "Jenis", starts_on AS "Mulai", ends_on AS "Selesai", days AS "Hari sekolah", reason AS "Alasan", substitute AS "Pengganti", state AS "Status", requested_by AS "ID pencatat", decided_by AS "ID pemutus", note AS "Catatan"
FROM hr.leave WHERE unit_id = tenancy.current_unit() ORDER BY id`,
		},
	}
}
