package postgres

import "github.com/cendekia-app/platform/apps/backend/kernel/export"

// Datasets are the module's tables in the school's own copy (spec 0050).
func Datasets() []export.Dataset {
	return []export.Dataset{
		{
			Name: "profil-yayasan", Title: "Profil yayasan", Tables: []string{"consolidation.foundation_profile"},
			SQL: `SELECT deed_number AS "Nomor akta", deed_on AS "Tanggal akta", decree_number AS "Nomor SK", decree_on AS "Tanggal SK", tax_number AS "NPWP", address AS "Alamat", phone AS "Telepon", email AS "Email", website AS "Situs", members AS "Susunan organ"
FROM consolidation.foundation_profile WHERE unit_id = ANY (tenancy.readable_units())`,
		},
		{
			Name: "kebijakan-yayasan", Title: "Kebijakan yayasan", Tables: []string{"consolidation.policy", "consolidation.policy_unit"},
			SQL: `SELECT p.id AS "ID kebijakan", p.title AS "Judul", p.number AS "Nomor", p.body AS "Isi", p.starts_on AS "Berlaku mulai", p.state AS "Status", p.issued_on AS "Diterbitkan pada", p.reason AS "Alasan dicabut", u.school_id AS "ID sekolah", u.confirmed_on AS "Dibaca pada", u.confirmed_by AS "ID pembaca"
FROM consolidation.policy p LEFT JOIN consolidation.policy_unit u ON u.policy_id = p.id
WHERE p.unit_id = ANY (tenancy.readable_units()) OR u.school_id = ANY (tenancy.readable_units()) ORDER BY p.id, u.school_id`,
		},
		{
			Name: "audit-internal", Title: "Audit internal", Tables: []string{"consolidation.audit", "consolidation.finding"},
			SQL: `SELECT a.id AS "ID audit", a.school_id AS "ID sekolah", a.subject AS "Yang diperiksa", a.checked_from AS "Periode dari", a.checked_to AS "Periode sampai", a.starts_on AS "Mulai", a.ends_on AS "Selesai", a.lead AS "Ketua pemeriksa", a.closed_on AS "Ditutup pada", a.conclusion AS "Kesimpulan",
 f.id AS "ID temuan", f.title AS "Temuan", f.condition AS "Kondisi", f.criterion AS "Kriteria", f.cause AS "Sebab", f.effect AS "Akibat", f.recommendation AS "Saran", f.weight AS "Bobot", f.due_on AS "Batas", f.state AS "Status temuan", f.sent_on AS "Dikirim pada", f.answer AS "Jawaban", f.answered_on AS "Dijawab pada", f.reason AS "Alasan"
FROM consolidation.audit a LEFT JOIN consolidation.finding f ON f.audit_id = a.id
WHERE a.unit_id = ANY (tenancy.readable_units()) OR (a.school_id = ANY (tenancy.readable_units()) AND (a.starts_on <= (now() AT TIME ZONE 'Asia/Jakarta')::date OR a.closed_on IS NOT NULL OR f.id IS NOT NULL)) ORDER BY a.id, f.id`,
		},
	}
}
