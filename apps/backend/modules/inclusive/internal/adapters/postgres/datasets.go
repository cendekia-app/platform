package postgres

import "github.com/cendekia-app/platform/apps/backend/kernel/export"

// Datasets are the module's tables in the school's own copy (spec 0050). Plans and progress stay with the support teachers.
func Datasets() []export.Dataset {
	return []export.Dataset{{
		Name: "guru-pembimbing-khusus", Title: "Guru pembimbing khusus", Tables: []string{"inclusive.support_teacher"},
		SQL: `SELECT id AS "ID", staff_id AS "ID pegawai", since AS "Sejak", until AS "Sampai"
FROM inclusive.support_teacher WHERE unit_id = tenancy.current_unit() ORDER BY since, id`,
	}}
}
