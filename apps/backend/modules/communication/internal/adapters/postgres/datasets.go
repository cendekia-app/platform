package postgres

import (
	"github.com/cendekia-app/platform/apps/backend/kernel/export"
)

// Datasets are the module's tables in the school's own copy (spec 0050).
func Datasets() []export.Dataset {
	return []export.Dataset{
		{
			Name: "pengumuman", Title: "Pengumuman", Tables: []string{"communication.announcement"},
			SQL: `SELECT id AS "ID", title AS "Judul", body AS "Isi", audience AS "Tujuan", class_name AS "Kelas", status AS "Status", created_at AS "Dibuat pada", published_at AS "Diterbitkan pada", withdrawn_at AS "Ditarik pada", withdrawn_note AS "Alasan ditarik"
FROM communication.announcement WHERE unit_id = tenancy.current_unit() ORDER BY created_at, id`,
		},
	}
}
