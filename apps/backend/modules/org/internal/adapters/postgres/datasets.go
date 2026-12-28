package postgres

import (
	"github.com/cendekia-app/platform/apps/backend/kernel/export"
)

// Datasets are the module's tables in the school's own copy (spec 0050).
func Datasets() []export.Dataset {
	return []export.Dataset{
		{
			Name: "profil-sekolah", Title: "Profil sekolah", Tables: []string{"org.unit"},
			SQL: `SELECT id AS "ID sekolah", name AS "Nama", level AS "Jenjang", npsn AS "NPSN", nsm AS "NSM", time_zone AS "Zona waktu",
 regency AS "Kabupaten/kota", address::text AS "Alamat", phone AS "Telepon", email AS "Email", website AS "Situs"
FROM org.unit WHERE id = tenancy.current_unit()`,
		},
		{
			Name: "pejabat-sekolah", Title: "Pejabat sekolah", Tables: []string{"org.official_appointment"},
			SQL: `SELECT id AS "ID", position AS "Jabatan", name AS "Nama", staff_id AS "ID pegawai", identifier_kind AS "Jenis nomor", identifier AS "Nomor",
 effective_from AS "Mulai menjabat", status AS "Status"
FROM org.official_appointment WHERE unit_id = tenancy.current_unit() ORDER BY position, effective_from, id`,
		},
		{
			Name: "dasar-iuran", Title: "Dasar penarikan iuran", Tables: []string{"org.fee_authority"},
			SQL: `SELECT id AS "ID", revision AS "Revisi", ownership AS "Status sekolah", education_stream AS "Jalur", allowed_fee_kinds AS "Jenis iuran",
 accept_voluntary AS "Menerima sumbangan", relief_approved AS "Keringanan disetujui", valid_from AS "Berlaku mulai", valid_through AS "Berlaku sampai",
 issuer AS "Penerbit", decree_number AS "Nomor keputusan", decreed_on AS "Tanggal keputusan", status AS "Status"
FROM org.fee_authority WHERE unit_id = tenancy.current_unit() ORDER BY revision, id`,
		},
	}
}
