package postgres

import "github.com/cendekia-app/platform/apps/backend/kernel/export"

// Datasets are the module's tables in the school's own copy (spec 0050).
func Datasets() []export.Dataset {
	return []export.Dataset{
		{
			Name: "aturan-uang-saku", Title: "Aturan uang saku", Tables: []string{"canteen.rules", "canteen.keeper"},
			SQL: `SELECT k.staff_id AS "ID pegawai", k.since AS "Petugas sejak", k.until AS "Petugas sampai", r.daily_limit AS "Batas sekolah per hari"
FROM canteen.keeper k FULL JOIN canteen.rules r ON r.unit_id = k.unit_id WHERE coalesce(k.unit_id, r.unit_id) = tenancy.current_unit() ORDER BY k.since, k.id`,
		},
		{
			Name: "batas-jajan", Title: "Batas jajan murid", Tables: []string{"canteen.spending_limit"},
			SQL: `SELECT student_id AS "ID siswa", daily_limit AS "Batas per hari", set_by AS "Ditetapkan oleh", set_at AS "Ditetapkan pada"
FROM canteen.spending_limit WHERE unit_id = tenancy.current_unit() ORDER BY student_id`,
		},
		{
			Name: "stan-kantin", Title: "Stan kantin dan menu", Tables: []string{"canteen.stall", "canteen.stall_cashier", "canteen.menu_item"},
			SQL: `SELECT s.id AS "ID stan", s.name AS "Stan", s.outside AS "Dikelola pihak luar", s.archived AS "Stan diarsipkan",
 (SELECT string_agg(c.staff_id::text, ', ' ORDER BY c.staff_id) FROM canteen.stall_cashier c WHERE (c.unit_id, c.stall_id) = (s.unit_id, s.id)) AS "ID kasir",
 i.id AS "ID menu", i.name AS "Menu", i.price AS "Harga", i.learning AS "Untuk belajar", i.archived AS "Menu diarsipkan"
FROM canteen.stall s LEFT JOIN canteen.menu_item i ON (i.unit_id, i.stall_id) = (s.unit_id, s.id) WHERE s.unit_id = tenancy.current_unit() ORDER BY s.name, s.id, i.place, i.id`,
		},
		{
			Name: "catatan-uang-saku", Title: "Catatan uang saku", Tables: []string{"canteen.movement"},
			SQL: `SELECT id AS "ID", kind AS "Jenis", student_id AS "ID siswa", stall_id AS "ID stan", from_staff_id AS "Diterima dari pegawai", via AS "Lewat", amount AS "Jumlah", counted AS "Dihitung ke batas",
 note AS "Catatan", refund_of AS "Pengembalian untuk", day AS "Hari batas", late AS "Terlambat masuk", staff_id AS "ID petugas", recorded_at AS "Dicatat pada", journal_id AS "ID jurnal"
FROM canteen.movement WHERE unit_id = tenancy.current_unit() ORDER BY recorded_at, id`,
		},
		{
			Name: "jurnal-uang-saku", Title: "Jurnal uang saku", Tables: []string{"canteen.ledger_journal", "canteen.ledger_posting", "canteen.ledger_account"},
			SQL: `SELECT j.id AS "ID jurnal", j.source AS "Sumber", j.posted_on AS "Tanggal", j.reversal_of AS "Membatalkan ID jurnal", j.reason AS "Alasan", p.line AS "Baris", a.kind AS "Akun", a.holder_id AS "ID pemilik akun",
 p.amount AS "Nominal (Rp)", p.balance_after AS "Saldo sesudahnya (Rp)"
FROM canteen.ledger_journal j JOIN canteen.ledger_posting p ON (p.unit_id, p.journal_id) = (j.unit_id, j.id) JOIN canteen.ledger_account a ON (a.unit_id, a.id) = (p.unit_id, p.account_id)
WHERE j.unit_id = tenancy.current_unit() ORDER BY j.recorded_at, j.id, p.line`,
		},
		{
			Name: "isi-pembelian-kantin", Title: "Isi pembelian kantin", Tables: []string{"canteen.sale_line"},
			SQL: `SELECT movement_id AS "ID pembelian", line AS "Baris", item_id AS "ID menu", name AS "Menu", price AS "Harga", quantity AS "Jumlah", learning AS "Untuk belajar"
FROM canteen.sale_line WHERE unit_id = tenancy.current_unit() ORDER BY movement_id, line`,
		},
		{
			Name: "koreksi-uang-saku", Title: "Koreksi uang saku", Tables: []string{"canteen.correction"},
			SQL: `SELECT id AS "ID", movement_id AS "ID catatan", reason AS "Alasan", requested_by AS "Diajukan oleh", requested_at AS "Diajukan pada", state AS "Status", decided_by AS "Diputuskan oleh", decided_at AS "Diputuskan pada"
FROM canteen.correction WHERE unit_id = tenancy.current_unit() ORDER BY requested_at, id`,
		},
	}
}
