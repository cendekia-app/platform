package postgres

import "github.com/cendekia-app/platform/apps/backend/kernel/export"

// Datasets are the module's tables in the school's own copy (spec 0050).
func Datasets() []export.Dataset {
	return []export.Dataset{
		{
			Name: "pembukuan", Title: "Pembukuan", Tables: []string{"accounting.book"},
			SQL: `SELECT since AS "Dimulai", first_month AS "Bulan pertama tahun buku", closed_through AS "Ditutup sampai", reason AS "Alasan dibuka lagi"
FROM accounting.book WHERE unit_id = tenancy.current_unit()`,
		},
		{
			Name: "akun", Title: "Akun", Tables: []string{"accounting.account"},
			SQL: `SELECT id AS "ID akun", code AS "Kode", name AS "Nama", line AS "Baris laporan", array_to_string(filled, '; ') AS "Diisi dari Keuangan", archived AS "Diarsipkan"
FROM accounting.account WHERE unit_id = tenancy.current_unit() ORDER BY code`,
		},
		{
			Name: "dana", Title: "Dana", Tables: []string{"accounting.fund"},
			SQL: `SELECT id AS "ID dana", name AS "Nama", restricted AS "Dibatasi", archived AS "Diarsipkan"
FROM accounting.fund WHERE unit_id = tenancy.current_unit() ORDER BY name`,
		},
		{
			Name: "jurnal-akuntansi", Title: "Jurnal akuntansi", Tables: []string{"accounting.entry", "accounting.entry_line"},
			SQL: `SELECT e.id AS "ID jurnal", e.number AS "Nomor", e.day AS "Tanggal", e.memo AS "Keterangan", e.proof AS "Nomor bukti", e.opening AS "Saldo awal", e.reverses AS "Membatalkan ID", e.reason AS "Alasan",
 a.code AS "Kode akun", a.name AS "Akun", f.name AS "Dana", greatest(l.amount, 0) AS "Debit", greatest(-l.amount, 0) AS "Kredit", e.recorded_by AS "ID pencatat", e.recorded_at AS "Dicatat pada"
FROM accounting.entry_line l JOIN accounting.entry e ON (e.unit_id, e.id) = (l.unit_id, l.entry_id)
JOIN accounting.account a ON (a.unit_id, a.id) = (l.unit_id, l.account_id) JOIN accounting.fund f ON (f.unit_id, f.id) = (l.unit_id, l.fund_id)
WHERE l.unit_id = tenancy.current_unit() ORDER BY e.id, l.position`,
		},
		{
			Name: "anggaran", Title: "Anggaran", Tables: []string{"accounting.budget", "accounting.budget_line"},
			SQL: `SELECT b.year AS "Tahun buku", b.state AS "Status", a.code AS "Kode akun", a.name AS "Akun", l.amount AS "Rencana"
FROM accounting.budget b LEFT JOIN accounting.budget_line l ON (l.unit_id, l.year) = (b.unit_id, b.year)
LEFT JOIN accounting.account a ON (a.unit_id, a.id) = (l.unit_id, l.account_id) WHERE b.unit_id = tenancy.current_unit() ORDER BY b.year, a.code`,
		},
		{
			Name: "iuran-yayasan", Title: "Iuran yayasan", Tables: []string{"accounting.contribution"},
			SQL: `SELECT id AS "ID iuran", unit_id AS "ID kantor yayasan", school_id AS "ID sekolah", name AS "Nama", amount AS "Nominal", share / 100.0 AS "Persen dari biaya masuk", first_month AS "Bulan pertama", last_month AS "Bulan terakhir"
FROM accounting.contribution WHERE tenancy.current_unit() IN (unit_id, school_id) ORDER BY id`,
		},
		{
			Name: "transfer-antarlembaga", Title: "Transfer antarlembaga", Tables: []string{"accounting.unit_transfer"},
			SQL: `SELECT id AS "ID transfer", unit_id AS "ID pengirim", receiver_id AS "ID penerima", day AS "Tanggal kirim", amount AS "Nominal", memo AS "Keterangan", proof AS "Nomor bukti", contribution_id AS "ID iuran", month AS "Bulan iuran",
 state AS "Status", received_on AS "Tanggal terima", reason AS "Alasan ditolak", CASE WHEN unit_id = tenancy.current_unit() THEN entry_id ELSE received_entry_id END AS "ID jurnal"
FROM accounting.unit_transfer WHERE tenancy.current_unit() IN (unit_id, receiver_id) ORDER BY id`,
		},
	}
}
