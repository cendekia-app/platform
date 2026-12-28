package postgres

import (
	"github.com/cendekia-app/platform/apps/backend/kernel/export"
)

// Datasets are the module's tables in the school's own copy (spec 0050).
func Datasets() []export.Dataset {
	return []export.Dataset{
		{
			Name: "aturan-peminjaman", Title: "Aturan peminjaman buku", Tables: []string{"library.lending_rules"},
			SQL: `SELECT pupil_books AS "Buku per siswa", pupil_days AS "Hari untuk siswa", pupil_renewals AS "Perpanjangan siswa", staff_books AS "Buku per pegawai", staff_days AS "Hari untuk pegawai", staff_renewals AS "Perpanjangan pegawai"
FROM library.lending_rules WHERE unit_id = tenancy.current_unit()`,
		},
		{
			Name: "buku", Title: "Katalog buku", Tables: []string{"library.book"},
			SQL: `SELECT id AS "ID buku", title AS "Judul", authors AS "Pengarang", publisher AS "Penerbit", nullif(year, 0) AS "Tahun", isbn AS "ISBN", call_number AS "Nomor panggil", subject AS "Subjek", lendable AS "Boleh dipinjam"
FROM library.book WHERE unit_id = tenancy.current_unit() ORDER BY id`,
		},
		{
			Name: "eksemplar-buku", Title: "Eksemplar buku", Tables: []string{"library.copy"},
			SQL: `SELECT id AS "ID eksemplar", book_id AS "ID buku", code AS "Kode", state AS "Keadaan" FROM library.copy WHERE unit_id = tenancy.current_unit() ORDER BY id`,
		},
		{
			Name: "peminjaman-buku", Title: "Peminjaman buku", Tables: []string{"library.loan"},
			SQL: `SELECT id AS "ID peminjaman", copy_id AS "ID eksemplar", student_id AS "ID siswa", staff_id AS "ID pegawai", borrowed_on AS "Dipinjam", due_on AS "Jatuh tempo", renewals AS "Perpanjangan", lent_by AS "ID petugas", ended_at AS "Selesai pada", outcome AS "Hasil"
FROM library.loan WHERE unit_id = tenancy.current_unit() ORDER BY id`,
		},
	}
}
