package postgres

import (
	"github.com/cendekia-app/platform/apps/backend/kernel/export"
)

// Datasets are the module's tables in the school's own copy (spec 0050).
func Datasets() []export.Dataset {
	return []export.Dataset{
		{
			Name: "aturan", Title: "Aturan sekolah", Tables: []string{"setting.policy_change"},
			SQL: `SELECT id AS "ID", key AS "Aturan", value::text AS "Isi", previous_value::text AS "Isi sebelumnya", effective_from AS "Berlaku mulai", status AS "Status", reason AS "Alasan", created_at AS "Diajukan pada", decided_at AS "Diputuskan pada", decision_note AS "Catatan keputusan"
FROM setting.policy_change WHERE unit_id = tenancy.current_unit() ORDER BY key, effective_from, created_at, id`,
		},
		{
			Name: "kolom-tambahan", Title: "Kolom tambahan", Tables: []string{"setting.custom_field"},
			SQL: `SELECT entity AS "Untuk", key AS "Kode", label AS "Nama", type AS "Jenis", required AS "Wajib", options::text AS "Pilihan", active AS "Dipakai"
FROM setting.custom_field WHERE unit_id = tenancy.current_unit() ORDER BY entity, position, id`,
		},
		{
			Name: "nomor-dokumen", Title: "Nomor dokumen", Tables: []string{"setting.number_series", "setting.issued_number"},
			SQL: `SELECT s.code AS "Jenis dokumen", s.format AS "Format", n.period AS "Periode", n.seq AS "Urutan", n.number AS "Nomor", n.issued_on AS "Tanggal"
FROM setting.issued_number n JOIN setting.number_series s ON (s.unit_id, s.id) = (n.unit_id, n.series_id)
WHERE n.unit_id = tenancy.current_unit() ORDER BY s.code, n.period, n.seq`,
		},
	}
}
