package postgres

import "github.com/cendekia-app/platform/apps/backend/kernel/export"

// BookDatasets are the ledger's tables in the school's own copy (spec 0050).
func BookDatasets() []export.Dataset {
	return []export.Dataset{
		{
			Name: "akun-buku", Title: "Akun buku besar", Tables: []string{"finance.ledger_account"},
			SQL: `SELECT id AS "ID akun", kind AS "Jenis", holder_kind AS "Jenis pemegang", holder_id AS "ID pemegang", normal_side AS "Sisi normal", balance AS "Saldo (Rp)", status AS "Status", opened_at AS "Dibuka pada", closed_at AS "Ditutup pada"
FROM finance.ledger_account WHERE unit_id = tenancy.current_unit() ORDER BY kind, opened_at, id`,
		},
		{
			Name: "jurnal", Title: "Jurnal", Tables: []string{"finance.ledger_journal"},
			SQL: `SELECT id AS "ID jurnal", source AS "Sumber", source_ref AS "ID sumber", posted_on AS "Tanggal", memo AS "Keterangan", recorded_at AS "Dicatat pada", reversal_of AS "Membatalkan ID jurnal", reason AS "Alasan"
FROM finance.ledger_journal WHERE unit_id = tenancy.current_unit() ORDER BY recorded_at, id`,
		},
		{
			Name: "baris-jurnal", Title: "Baris jurnal", Tables: []string{"finance.ledger_posting"},
			SQL: `SELECT id AS "ID", journal_id AS "ID jurnal", line AS "Baris", account_id AS "ID akun", amount AS "Nominal (Rp)", posted_on AS "Tanggal", balance_after AS "Saldo sesudahnya (Rp)"
FROM finance.ledger_posting WHERE unit_id = tenancy.current_unit() ORDER BY journal_id, line`,
		},
		{
			Name: "batas-kunci-buku", Title: "Batas kunci buku", Tables: []string{"finance.ledger_period"},
			SQL: `SELECT locked_through AS "Terkunci sampai", updated_at AS "Diubah pada"
FROM finance.ledger_period WHERE unit_id = tenancy.current_unit()`,
		},
		{
			Name: "rekening-bank", Title: "Rekening bank sekolah", Tables: []string{"finance.bank_account"},
			SQL: `SELECT id AS "ID rekening", ledger_account_id AS "ID akun", label AS "Nama rekening", bank_name AS "Bank", account_number_last4 AS "4 angka terakhir", created_at AS "Dicatat pada"
FROM finance.bank_account WHERE unit_id = tenancy.current_unit() ORDER BY created_at, id`,
		},
		{
			Name: "pemeriksaan-daerah", Title: "Pemeriksaan aturan daerah", Tables: []string{"finance.regional_check"},
			SQL: `SELECT id AS "ID", checked_on AS "Diperiksa pada", review_by AS "Periksa lagi sebelum", region AS "Daerah", authority AS "Instansi", scope AS "Cakupan", outcome AS "Hasil", sources AS "Sumber"
FROM finance.regional_check WHERE unit_id = tenancy.current_unit() ORDER BY checked_on, id`,
		},
	}
}

// SavingsDatasets are the savings accounts and what went in.
func SavingsDatasets() []export.Dataset {
	return []export.Dataset{
		{
			Name: "rekening-tabungan", Title: "Rekening tabungan", Tables: []string{"finance.savings_account"},
			SQL: `SELECT a.id AS "ID tabungan", a.student_id AS "ID siswa", a.ledger_account_id AS "ID akun", coalesce(l.balance, a.balance) AS "Saldo (Rp)", a.status AS "Status", a.frozen_reason AS "Alasan dibekukan", a.opened_on AS "Dibuka", a.closed_on AS "Ditutup", a.left_on AS "Siswa keluar pada"
FROM finance.savings_account a LEFT JOIN finance.ledger_account l ON (l.unit_id, l.id) = (a.unit_id, a.ledger_account_id)
WHERE a.unit_id = tenancy.current_unit() ORDER BY a.created_at, a.id`,
		},
		{
			Name: "pembatalan-keluar", Title: "Pembatalan status siswa keluar", Tables: []string{"finance.savings_reinstatement"},
			SQL: `SELECT student_id AS "ID siswa", entry_id AS "ID catatan keluar yang dibatalkan"
FROM finance.savings_reinstatement WHERE unit_id = tenancy.current_unit() ORDER BY student_id, entry_id`,
		},
		{
			Name: "kartu-tabungan", Title: "Kartu tabungan", Tables: []string{"finance.savings_card"},
			SQL: `SELECT id AS "ID kartu", account_id AS "ID tabungan", status AS "Status", issued_at AS "Diterbitkan pada", blocked_at AS "Diblokir pada", blocked_reason AS "Alasan diblokir"
FROM finance.savings_card WHERE unit_id = tenancy.current_unit() ORDER BY issued_at, id`,
		},
		{
			Name: "mutasi-tabungan-awal", Title: "Mutasi tabungan sebelum buku besar", Tables: []string{"finance.savings_entry"},
			SQL: `SELECT id AS "ID", account_id AS "ID tabungan", kind AS "Jenis", amount AS "Nominal (Rp)", note AS "Catatan", created_at AS "Dicatat pada"
FROM finance.savings_entry WHERE unit_id = tenancy.current_unit() ORDER BY created_at, id`,
		},
		{
			Name: "setoran", Title: "Setoran tabungan", Tables: []string{"finance.deposit", "finance.deposit_line"},
			SQL: `SELECT l.id AS "ID setoran", d.id AS "ID kumpulan", d.channel AS "Cara", d.class_group_id AS "ID kelas", d.posted_on AS "Tanggal", l.position AS "Baris", l.student_id AS "ID siswa", l.account_id AS "ID tabungan", l.journal_id AS "ID jurnal",
 l.amount AS "Nominal (Rp)", l.receipt_number AS "Nomor kuitansi", l.balance_after AS "Saldo sesudahnya (Rp)", l.status AS "Status", d.note AS "Catatan", d.recorded_by AS "ID pencatat"
FROM finance.deposit d JOIN finance.deposit_line l ON (l.unit_id, l.deposit_id) = (d.unit_id, d.id)
WHERE d.unit_id = tenancy.current_unit() ORDER BY d.posted_on, d.id, l.position`,
		},
		{
			Name: "koreksi-setoran", Title: "Koreksi setoran", Tables: []string{"finance.deposit_correction"},
			SQL: `SELECT id AS "ID", deposit_line_id AS "ID setoran", original_amount AS "Nominal awal (Rp)", corrected_amount AS "Nominal benar (Rp)", reason AS "Alasan", status AS "Status", requested_at AS "Diajukan pada", decided_at AS "Diputuskan pada", decision_reason AS "Alasan keputusan", reversal_journal_id AS "ID jurnal pembatalan", adjustment_journal_id AS "ID jurnal penyesuaian", receipt_number AS "Nomor kuitansi", requested_by AS "ID pengaju", decided_by AS "ID pemutus"
FROM finance.deposit_correction WHERE unit_id = tenancy.current_unit() ORDER BY requested_at, id`,
		},
		{
			Name: "pengembalian-tabungan", Title: "Pengembalian tabungan", Tables: []string{"finance.payout"},
			SQL: `SELECT id AS "ID", batch_id AS "ID jadwal", account_id AS "ID tabungan", student_id AS "ID siswa", reason AS "Alasan", amount AS "Nominal (Rp)", posting_date AS "Tanggal buku", journal_id AS "ID jurnal", receipt_number AS "Nomor kuitansi", guardian_id AS "ID wali", paid_at AS "Dibayar pada", closed_account AS "Tabungan ditutup", paid_by AS "ID pembayar"
FROM finance.payout WHERE unit_id = tenancy.current_unit() ORDER BY paid_at, id`,
		},
		{
			Name: "jadwal-pengembalian", Title: "Jadwal pengembalian tabungan", Tables: []string{"finance.payout_batch", "finance.payout_batch_class"},
			SQL: `SELECT b.id AS "ID jadwal", b.pay_on AS "Tanggal bayar", b.status AS "Status", c.class_group_id AS "ID kelas", b.requested_at AS "Diajukan pada", b.decided_at AS "Diputuskan pada", b.reason AS "Alasan", b.requested_by AS "ID pengaju", b.decided_by AS "ID pemutus"
FROM finance.payout_batch b LEFT JOIN finance.payout_batch_class c ON (c.unit_id, c.batch_id) = (b.unit_id, b.id)
WHERE b.unit_id = tenancy.current_unit() ORDER BY b.requested_at, b.id, c.class_group_id`,
		},
	}
}

// WithdrawalDatasets are what went out of savings at the desk and in deductions.
func WithdrawalDatasets() []export.Dataset {
	return []export.Dataset{
		{
			Name: "penarikan", Title: "Penarikan dan potongan tabungan", Tables: []string{"finance.debit_request"},
			SQL: `SELECT id AS "ID penarikan", kind AS "Jenis", batch_id AS "ID kumpulan", account_id AS "ID tabungan", student_id AS "ID siswa", purpose_id AS "ID tujuan", amount AS "Nominal (Rp)", status AS "Status", requested_at AS "Diajukan pada", decided_at AS "Diputuskan pada", posting_date AS "Tanggal buku", journal_id AS "ID jurnal", cancel_reason AS "Alasan batal", note AS "Catatan", requested_by AS "ID pengaju"
FROM finance.debit_request WHERE unit_id = tenancy.current_unit() ORDER BY requested_at, id`,
		},
		{
			Name: "kumpulan-potongan", Title: "Kumpulan potongan", Tables: []string{"finance.debit_batch"},
			SQL: `SELECT id AS "ID kumpulan", purpose_id AS "ID tujuan", amount AS "Nominal (Rp)", class_group_id AS "ID kelas", note AS "Catatan", created_at AS "Dibuat pada"
FROM finance.debit_batch WHERE unit_id = tenancy.current_unit() ORDER BY created_at, id`,
		},
		{
			Name: "persetujuan-penarikan", Title: "Persetujuan wali atas penarikan", Tables: []string{"finance.debit_approval"},
			SQL: `SELECT id AS "ID", request_id AS "ID penarikan", channel AS "Cara", decision AS "Keputusan", guardian_id AS "ID wali", decided_at AS "Diputuskan pada", receipt_number AS "Nomor kuitansi", desk_staff_id AS "ID petugas"
FROM finance.debit_approval WHERE unit_id = tenancy.current_unit() ORDER BY decided_at, id`,
		},
		{
			Name: "tujuan-potongan", Title: "Tujuan potongan", Tables: []string{"finance.deduction_purpose"},
			SQL: `SELECT id AS "ID tujuan", name AS "Nama", max_amount AS "Batas nominal (Rp)", status AS "Status", proposed_at AS "Diajukan pada", decided_at AS "Diputuskan pada", decision_reason AS "Alasan keputusan"
FROM finance.deduction_purpose WHERE unit_id = tenancy.current_unit() ORDER BY proposed_at, id`,
		},
		{
			Name: "riwayat-tujuan-potongan", Title: "Riwayat tujuan potongan", Tables: []string{"finance.purpose_event"},
			SQL: `SELECT id AS "ID", purpose_id AS "ID tujuan", kind AS "Jenis", action AS "Tindakan", reason AS "Alasan", at AS "Dicatat pada"
FROM finance.purpose_event WHERE unit_id = tenancy.current_unit() ORDER BY at, id`,
		},
		{
			Name: "pembayaran-potongan", Title: "Pembayaran hasil potongan", Tables: []string{"finance.purpose_payment"},
			SQL: `SELECT id AS "ID", purpose_id AS "ID tujuan", amount AS "Nominal (Rp)", recipient AS "Penerima", reference AS "Referensi", status AS "Status", requested_at AS "Diajukan pada", decided_at AS "Diputuskan pada", posting_date AS "Tanggal buku", journal_id AS "ID jurnal", requested_by AS "ID pengaju", decided_by AS "ID pemutus"
FROM finance.purpose_payment WHERE unit_id = tenancy.current_unit() ORDER BY requested_at, id`,
		},
	}
}

// CashDatasets are the handovers, differences and daily closes.
func CashDatasets() []export.Dataset {
	return []export.Dataset{
		{
			Name: "serah-terima-kas", Title: "Serah terima kas", Tables: []string{"finance.handover", "finance.handover_line"},
			SQL: `SELECT h.id AS "ID serah terima", h.holder_staff_id AS "ID pegawai", h.business_date AS "Tanggal", h.status AS "Status", h.expected_amount AS "Nominal menurut catatan (Rp)", h.journal_id AS "ID jurnal", h.closed_at AS "Selesai pada", h.note AS "Catatan", l.deposit_line_id AS "ID setoran"
FROM finance.handover h LEFT JOIN finance.handover_line l ON (l.unit_id, l.handover_id) = (h.unit_id, h.id)
WHERE h.unit_id = tenancy.current_unit() ORDER BY h.created_at, h.id, l.deposit_line_id`,
		},
		{
			Name: "hitungan-serah-terima", Title: "Hitungan serah terima", Tables: []string{"finance.handover_count"},
			SQL: `SELECT id AS "ID", handover_id AS "ID serah terima", counted_amount AS "Nominal dihitung (Rp)", expected_amount AS "Nominal menurut catatan (Rp)", counted_at AS "Dihitung pada", counted_by AS "ID penghitung"
FROM finance.handover_count WHERE unit_id = tenancy.current_unit() ORDER BY counted_at, id`,
		},
		{
			Name: "koreksi-serah-terima", Title: "Koreksi serah terima", Tables: []string{"finance.handover_correction"},
			SQL: `SELECT id AS "ID", handover_id AS "ID serah terima", deposit_line_id AS "ID setoran", old_amount AS "Nominal lama (Rp)", new_amount AS "Nominal baru (Rp)", reason AS "Alasan", journal_id AS "ID jurnal", created_at AS "Dicatat pada", created_by AS "ID pencatat"
FROM finance.handover_correction WHERE unit_id = tenancy.current_unit() ORDER BY created_at, id`,
		},
		{
			Name: "selisih-kas", Title: "Selisih kas", Tables: []string{"finance.cash_difference"},
			SQL: `SELECT id AS "ID selisih", kind AS "Jenis", source AS "Sumber", source_id AS "ID sumber", holder_staff_id AS "ID pegawai", amount AS "Nominal (Rp)", business_date AS "Tanggal", journal_id AS "ID jurnal", note AS "Catatan"
FROM finance.cash_difference WHERE unit_id = tenancy.current_unit() ORDER BY created_at, id`,
		},
		{
			Name: "pelunasan-selisih", Title: "Pelunasan selisih kas", Tables: []string{"finance.shortage_settlement"},
			SQL: `SELECT id AS "ID", difference_id AS "ID selisih", amount AS "Nominal (Rp)", business_date AS "Tanggal", journal_id AS "ID jurnal", note AS "Catatan", created_by AS "ID pencatat"
FROM finance.shortage_settlement WHERE unit_id = tenancy.current_unit() ORDER BY created_at, id`,
		},
		{
			Name: "pindah-kas", Title: "Pemindahan kas dan setor bank", Tables: []string{"finance.cash_transfer"},
			SQL: `SELECT id AS "ID", kind AS "Jenis", from_account_id AS "ID akun asal", to_account_id AS "ID akun tujuan", amount AS "Nominal (Rp)", reference AS "Referensi", business_date AS "Tanggal", journal_id AS "ID jurnal", created_by AS "ID pencatat"
FROM finance.cash_transfer WHERE unit_id = tenancy.current_unit() ORDER BY created_at, id`,
		},
		{
			Name: "tutup-kas", Title: "Tutup kas", Tables: []string{"finance.day_close"},
			SQL: `SELECT id AS "ID", business_date AS "Tanggal", status AS "Status", opening_amount AS "Saldo awal (Rp)", expected_amount AS "Saldo menurut catatan (Rp)", counted_amount AS "Saldo dihitung (Rp)", report_number AS "Nomor berita acara", difference_journal_id AS "ID jurnal selisih", locked_at AS "Dikunci pada", note AS "Catatan", locked_by AS "ID pengunci"
FROM finance.day_close WHERE unit_id = tenancy.current_unit() ORDER BY business_date, id`,
		},
		{
			Name: "hitungan-tutup-kas", Title: "Hitungan tutup kas", Tables: []string{"finance.day_close_count"},
			SQL: `SELECT id AS "ID", day_close_id AS "ID tutup kas", attempt AS "Hitungan ke", denominations::text AS "Pecahan", counted_amount AS "Nominal dihitung (Rp)", counted_at AS "Dihitung pada", counted_by AS "ID penghitung"
FROM finance.day_close_count WHERE unit_id = tenancy.current_unit() ORDER BY day_close_id, attempt, id`,
		},
		{
			Name: "tutup-kas-per-jenis", Title: "Tutup kas per jenis uang", Tables: []string{"finance.day_close_stream"},
			SQL: `SELECT id AS "ID", day_close_id AS "ID tutup kas", attempt AS "Hitungan ke", stream AS "Jenis uang", opening_amount AS "Saldo awal (Rp)", expected_amount AS "Saldo menurut catatan (Rp)", counted_amount AS "Saldo dihitung (Rp)"
FROM finance.day_close_stream WHERE unit_id = tenancy.current_unit() ORDER BY day_close_id, attempt, stream`,
		},
	}
}
