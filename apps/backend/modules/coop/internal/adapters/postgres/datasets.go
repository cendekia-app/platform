package postgres

import "github.com/cendekia-app/platform/apps/backend/kernel/export"

// Datasets are the module's tables in the school's own copy (spec 0050).
func Datasets() []export.Dataset {
	return []export.Dataset{
		{
			Name: "aturan-koperasi", Title: "Aturan dan pengurus koperasi", Tables: []string{"coop.rules", "coop.task"},
			SQL: `SELECT t.staff_id AS "ID pegawai", t.role AS "Tugas", t.since AS "Sejak", t.until AS "Sampai", r.entry AS "Simpanan pokok", r.regular AS "Simpanan wajib"
FROM coop.task t FULL JOIN coop.rules r ON r.unit_id = t.unit_id WHERE coalesce(t.unit_id, r.unit_id) = tenancy.current_unit() ORDER BY t.since, t.id`,
		},
		{
			Name: "anggota-koperasi", Title: "Anggota koperasi", Tables: []string{"coop.member"},
			SQL: `SELECT id AS "ID anggota", number AS "Nomor", staff_id AS "ID pegawai", student_id AS "ID siswa", guardian_agreed_on AS "Wali menyetujui", joined_on AS "Masuk", left_on AS "Keluar"
FROM coop.member WHERE unit_id = tenancy.current_unit() ORDER BY number`,
		},
		{
			Name: "barang-koperasi", Title: "Barang koperasi", Tables: []string{"coop.product", "coop.variant"},
			SQL: `SELECT p.id AS "ID barang", p.name AS "Barang", p.kind AS "Jenis", p.about AS "Keterangan", p.archived AS "Diarsipkan", v.id AS "ID ukuran", v.label AS "Ukuran", v.price AS "Harga", v.archived AS "Ukuran diarsipkan"
FROM coop.product p JOIN coop.variant v ON (v.unit_id, v.product_id) = (p.unit_id, p.id) WHERE p.unit_id = tenancy.current_unit() ORDER BY p.name, p.id, v.place, v.id`,
		},
		{
			Name: "catatan-koperasi", Title: "Catatan uang dan barang koperasi", Tables: []string{"coop.movement", "coop.fund"},
			SQL: `SELECT m.id AS "ID", m.kind AS "Jenis", m.member_id AS "ID anggota", m.student_id AS "ID siswa", m.from_staff_id AS "Diterima dari pegawai", f.name AS "Dana", m.order_id AS "ID pesanan", m.return_of AS "Pengembalian untuk",
 m.via AS "Lewat", m.amount AS "Jumlah", m.note AS "Catatan", m.day AS "Hari", m.staff_id AS "ID petugas", m.recorded_at AS "Dicatat pada", m.journal_id AS "ID jurnal", m.counted AS "Hasil hitung stok"
FROM coop.movement m LEFT JOIN coop.fund f ON (f.unit_id, f.id) = (m.unit_id, m.fund_id) WHERE m.unit_id = tenancy.current_unit() ORDER BY m.recorded_at, m.id`,
		},
		{
			Name: "isi-catatan-koperasi", Title: "Barang di setiap catatan koperasi", Tables: []string{"coop.movement_line"},
			SQL: `SELECT movement_id AS "ID catatan", line AS "Baris", variant_id AS "ID ukuran", name AS "Barang", price AS "Harga", quantity AS "Jumlah", cost AS "Harga beli"
FROM coop.movement_line WHERE unit_id = tenancy.current_unit() ORDER BY movement_id, line`,
		},
		{
			Name: "pesanan-koperasi", Title: "Pesanan koperasi", Tables: []string{"coop.customer_order", "coop.order_line"},
			SQL: `SELECT o.id AS "ID pesanan", o.student_id AS "ID siswa", o.state AS "Status", o.reason AS "Alasan", o.ordered_at AS "Dipesan pada", l.name AS "Barang", l.price AS "Harga", l.quantity AS "Jumlah"
FROM coop.customer_order o JOIN coop.order_line l ON (l.unit_id, l.order_id) = (o.unit_id, o.id) WHERE o.unit_id = tenancy.current_unit() ORDER BY o.ordered_at, o.id, l.line`,
		},
		{
			Name: "koreksi-koperasi", Title: "Koreksi koperasi", Tables: []string{"coop.correction"},
			SQL: `SELECT id AS "ID", movement_id AS "ID catatan", reason AS "Alasan", requested_by AS "Diajukan oleh", requested_at AS "Diajukan pada", state AS "Status", decided_by AS "Diputuskan oleh", decided_at AS "Diputuskan pada"
FROM coop.correction WHERE unit_id = tenancy.current_unit() ORDER BY requested_at, id`,
		},
		{
			Name: "pembagian-hasil-usaha", Title: "Pembagian hasil usaha koperasi", Tables: []string{"coop.profit", "coop.profit_part"},
			SQL: `SELECT p.year AS "Tahun", p.amount AS "Hasil usaha", p.meeting_on AS "Tanggal rapat", p.approved_at AS "Disetujui pada", t.name AS "Bagian", t.permille / 10.0 AS "Persen", t.amount AS "Jumlah"
FROM coop.profit p JOIN coop.profit_part t ON (t.unit_id, t.year) = (p.unit_id, p.year) WHERE p.unit_id = tenancy.current_unit() ORDER BY p.year, t.place`,
		},
		{
			Name: "bagian-anggota-koperasi", Title: "Bagian hasil usaha setiap anggota", Tables: []string{"coop.profit_share"},
			SQL: `SELECT year AS "Tahun", member_id AS "ID anggota", from_savings AS "Dari simpanan", from_purchases AS "Dari belanja" FROM coop.profit_share WHERE unit_id = tenancy.current_unit() ORDER BY year, member_id`,
		},
		{
			Name: "jurnal-koperasi", Title: "Jurnal koperasi", Tables: []string{"coop.ledger_journal", "coop.ledger_posting", "coop.ledger_account"},
			SQL: `SELECT j.id AS "ID jurnal", j.source AS "Sumber", j.posted_on AS "Tanggal", j.reversal_of AS "Membatalkan ID jurnal", j.reason AS "Alasan", p.line AS "Baris", a.kind AS "Akun", a.holder_id AS "ID pemilik akun",
 p.amount AS "Nominal (Rp)", p.balance_after AS "Saldo sesudahnya (Rp)"
FROM coop.ledger_journal j JOIN coop.ledger_posting p ON (p.unit_id, p.journal_id) = (j.unit_id, j.id) JOIN coop.ledger_account a ON (a.unit_id, a.id) = (p.unit_id, p.account_id)
WHERE j.unit_id = tenancy.current_unit() ORDER BY j.recorded_at, j.id, p.line`,
		},
	}
}
