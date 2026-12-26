package postgres

import (
	"github.com/cendekia-app/platform/apps/backend/kernel/export"
)

// Datasets are the module's tables in the school's own copy (spec 0050).
func Datasets() []export.Dataset {
	return []export.Dataset{
		{
			Name: "persetujuan-data", Title: "Persetujuan data pribadi", Tables: []string{"privacy.consent_decision"},
			SQL: `SELECT id AS "ID", student_id AS "ID siswa", guardian_id AS "ID wali", purpose_id AS "ID tujuan", decision AS "Keputusan", evidence AS "Bukti", decided_on AS "Tanggal", recorded_at AS "Dicatat pada"
FROM privacy.consent_decision WHERE unit_id = tenancy.current_unit() ORDER BY recorded_at, id`,
		},
		{
			Name: "permintaan-data", Title: "Permintaan data pribadi", Tables: []string{"privacy.subject_request"},
			SQL: `SELECT id AS "ID", subject_type AS "Jenis pemohon", subject_id AS "ID pemohon", kind AS "Permintaan", description AS "Uraian", received_at AS "Diterima pada", due_at AS "Batas waktu", status AS "Status", outcome AS "Hasil", closed_at AS "Selesai pada"
FROM privacy.subject_request WHERE unit_id = tenancy.current_unit() ORDER BY received_at, id`,
		},
	}
}
