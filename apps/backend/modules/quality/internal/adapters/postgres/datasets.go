package postgres

import "github.com/cendekia-app/platform/apps/backend/kernel/export"

// Datasets are the module's tables in the school's own copy (spec 0050).
func Datasets() []export.Dataset {
	return []export.Dataset{
		{
			Name: "evaluasi-diri", Title: "Evaluasi diri", Tables: []string{"quality.evaluation", "quality.evaluation_item"},
			SQL: `SELECT e.year AS "Tahun", e.finished_on AS "Selesai pada", i.number AS "Nomor butir", i.level AS "Capaian (1-4)", i.evidence AS "Bukti"
FROM quality.evaluation e LEFT JOIN quality.evaluation_item i ON (i.unit_id, i.year) = (e.unit_id, e.year) WHERE e.unit_id = tenancy.current_unit() ORDER BY e.year, i.number`,
		},
		{
			Name: "rencana-perbaikan", Title: "Rencana perbaikan", Tables: []string{"quality.improvement"},
			SQL: `SELECT id AS "ID perbaikan", year AS "Tahun", item AS "Nomor butir", plan AS "Yang dilakukan", lead AS "Penanggung jawab", due_on AS "Tenggat", done_on AS "Selesai pada", done_note AS "Hasil", cancelled AS "Dibatalkan"
FROM quality.improvement WHERE unit_id = tenancy.current_unit() ORDER BY year, item, due_on`,
		},
		{
			Name: "rencana-bos", Title: "Rencana BOS", Tables: []string{"quality.grant_plan", "quality.grant_item"},
			SQL: `SELECT g.year AS "Tahun", g.programme AS "Jenis bantuan", g.state_school AS "Sekolah negeri", g.granted AS "Dana setahun", g.carried AS "Sisa tahun lalu", g.approved AS "Disetujui", g.met_on AS "Tanggal rapat", g.reason AS "Alasan di luar batas",
 g.half_sent_on AS "Laporan tahap 1 dikirim", g.year_sent_on AS "Laporan tahunan dikirim", i.id AS "ID kebutuhan", i.component AS "Komponen", i.name AS "Kebutuhan", i.books AS "Buku", i.quantity AS "Jumlah per bulan", i.unit AS "Satuan", i.price AS "Harga",
 i.first_month AS "Bulan pertama", i.last_month AS "Bulan terakhir", i.quantity * i.price * (i.last_month - i.first_month + 1) AS "Total", i.improvement_id AS "ID perbaikan"
FROM quality.grant_plan g LEFT JOIN quality.grant_item i ON (i.unit_id, i.grant_id) = (g.unit_id, g.id) WHERE g.unit_id = tenancy.current_unit() ORDER BY g.year, g.programme, i.position`,
		},
		{
			Name: "buku-kas-bos", Title: "Buku kas BOS", Tables: []string{"quality.grant_record"},
			SQL: `SELECT r.id AS "ID catatan", g.year AS "Tahun", g.programme AS "Jenis bantuan", r.day AS "Tanggal", CASE WHEN r.item_id IS NULL THEN r.amount END AS "Masuk", CASE WHEN r.item_id IS NOT NULL THEN r.amount END AS "Keluar",
 r.stage AS "Tahap", r.item_id AS "ID kebutuhan", r.party AS "Penerima", r.proof AS "Nomor bukti", r.cash AS "Tunai", r.reverses AS "Membatalkan ID", r.reason AS "Alasan", r.recorded_by AS "ID pencatat", r.recorded_at AS "Dicatat pada"
FROM quality.grant_record r JOIN quality.grant_plan g ON (g.unit_id, g.id) = (r.unit_id, r.grant_id) WHERE r.unit_id = tenancy.current_unit() ORDER BY g.year, g.programme, r.day, r.id`,
		},
	}
}
