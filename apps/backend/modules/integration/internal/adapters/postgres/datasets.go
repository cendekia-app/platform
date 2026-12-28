package postgres

import "github.com/cendekia-app/platform/apps/backend/kernel/export"

// Datasets are the module's tables in the school's own copy (spec 0050). Digests and signing secrets stay out of it.
func Datasets() []export.Dataset {
	return []export.Dataset{
		{
			Name: "kunci-api", Title: "Kunci API", Tables: []string{"integration.api_key"},
			SQL: `SELECT id AS "ID kunci", receiver AS "Penerima", purpose AS "Keperluan", array_to_string(data, ', ') AS "Data", test AS "Uji coba", tail AS "Akhir kunci", expires_on AS "Berlaku sampai",
 asked_by AS "ID pengaju", asked_at AS "Diajukan pada", approved_by AS "ID penyetuju", approved_at AS "Disetujui pada", ended_by AS "ID yang mengakhiri", ended_at AS "Diakhiri pada", last_used_on AS "Terakhir dipakai"
FROM integration.api_key WHERE unit_id = tenancy.current_unit() ORDER BY asked_at, id`,
		},
		{
			Name: "webhook", Title: "Alamat webhook", Tables: []string{"integration.webhook"},
			SQL: `SELECT id AS "ID alamat", address AS "Alamat", array_to_string(events, ', ') AS "Kejadian", is_on AS "Menyala", failed AS "Berhenti karena gagal", created_at AS "Dibuat pada"
FROM integration.webhook WHERE unit_id = tenancy.current_unit() ORDER BY created_at, id`,
		},
	}
}
