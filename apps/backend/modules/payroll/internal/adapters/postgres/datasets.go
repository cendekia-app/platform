package postgres

import (
	"github.com/cendekia-app/platform/apps/backend/kernel/export"
)

// Datasets are the module's tables in the school's own copy (spec 0050).
func Datasets() []export.Dataset {
	return []export.Dataset{
		{
			Name: "tarif-gaji-sekolah", Title: "Tarif BPJS dan upah minimum", Tables: []string{"payroll.school_rate"},
			SQL: `SELECT valid_from AS "Berlaku mulai", accident_rate AS "Tarif JKK (perseratus persen)", pension_ceiling AS "Batas upah JP", minimum_wage AS "Upah minimum", source AS "Dasar"
FROM payroll.school_rate WHERE unit_id = tenancy.current_unit() ORDER BY valid_from`,
		},
		{
			Name: "komponen-gaji", Title: "Komponen gaji", Tables: []string{"payroll.component"},
			SQL: `SELECT id AS "ID komponen", name AS "Nama", kind AS "Jenis", archived AS "Tidak dipakai" FROM payroll.component WHERE unit_id = tenancy.current_unit() ORDER BY id`,
		},
		{
			Name: "pengaturan-gaji", Title: "Pengaturan gaji pegawai", Tables: []string{"payroll.setup"},
			SQL: `SELECT staff_id AS "ID pegawai", tax_status AS "Status PTKP", permanent AS "Pegawai tetap", health AS "JKN", accident AS "JKK dan JKM", old_age AS "JHT", pension AS "JP", opening_year AS "Tahun saldo awal", opening_months AS "Bulan", opening_gross AS "Penghasilan bruto", opening_pension AS "Iuran pensiun", opening_zakat AS "Zakat", opening_tax AS "PPh 21"
FROM payroll.setup WHERE unit_id = tenancy.current_unit() ORDER BY staff_id`,
		},
		{
			Name: "jumlah-komponen-pegawai", Title: "Jumlah tiap komponen gaji", Tables: []string{"payroll.setup_amount"},
			SQL: `SELECT staff_id AS "ID pegawai", component_id AS "ID komponen", amount AS "Jumlah" FROM payroll.setup_amount WHERE unit_id = tenancy.current_unit() ORDER BY staff_id, component_id`,
		},
		{
			Name: "penggajian", Title: "Penggajian per bulan", Tables: []string{"payroll.run"},
			SQL: `SELECT id AS "ID penggajian", month AS "Bulan", state AS "Status", created_by AS "ID penyusun", submitted_by AS "ID pengaju", decided_by AS "ID pemutus", note AS "Catatan", paid_on AS "Tanggal bayar"
FROM payroll.run WHERE unit_id = tenancy.current_unit() ORDER BY month, id`,
		},
		{
			Name: "slip-gaji", Title: "Slip gaji", Tables: []string{"payroll.slip"},
			SQL: `SELECT run_id AS "ID penggajian", staff_id AS "ID pegawai", tax_status AS "Status PTKP", permanent AS "Pegawai tetap", final AS "Bulan terakhir bekerja", lines::text AS "Rincian", earnings AS "Penghasilan", wage AS "Upah dasar BPJS",
employer_health AS "JKN sekolah", employer_accident AS "JKK", employer_death AS "JKM", employer_old_age AS "JHT sekolah", employer_pension AS "JP sekolah", worker_health AS "JKN pegawai", worker_old_age AS "JHT pegawai", worker_pension AS "JP pegawai",
deductions AS "Potongan lain", zakat AS "Zakat", tax_gross AS "Penghasilan bruto pajak", tax_rate AS "Tarif TER (perseratus persen)", tax AS "PPh 21", net AS "Gaji bersih", year::text AS "Perhitungan setahun"
FROM payroll.slip WHERE unit_id = tenancy.current_unit() ORDER BY run_id, staff_id`,
		},
	}
}
