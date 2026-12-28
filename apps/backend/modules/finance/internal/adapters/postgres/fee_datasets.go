package postgres

import "github.com/cendekia-app/platform/apps/backend/kernel/export"

// FeeBillDatasets are the fee plans, reliefs and bills in the school's own copy (spec 0050).
func FeeBillDatasets() []export.Dataset {
	return []export.Dataset{
		{
			Name: "rencana-iuran", Title: "Rencana iuran", Tables: []string{"finance.fee_plan"},
			SQL: `SELECT id AS "ID rencana", school_year_id AS "ID tahun ajaran", fee_code AS "Kode", kind AS "Jenis", title AS "Nama", amount AS "Nominal (Rp)", scope::text AS "Cakupan", schedule::text AS "Jadwal", status AS "Status", published_on AS "Diterbitkan", archived_on AS "Diarsipkan", maker_staff AS "ID pengaju", checker_staff AS "ID pemutus"
FROM finance.fee_plan WHERE unit_id = tenancy.current_unit() ORDER BY created_at, id`,
		},
		{
			Name: "keringanan-iuran", Title: "Keringanan iuran", Tables: []string{"finance.fee_relief"},
			SQL: `SELECT id AS "ID keringanan", plan_id AS "ID rencana", student_id AS "ID siswa", from_occurrence AS "Mulai periode", through_occurrence AS "Sampai periode", terms::text AS "Ketentuan", reason AS "Alasan", evidence_reference AS "Bukti", status AS "Status", decision_reason AS "Alasan keputusan", revocation::text AS "Pencabutan", maker_staff AS "ID pengaju", checker_staff AS "ID pemutus"
FROM finance.fee_relief WHERE unit_id = tenancy.current_unit() ORDER BY created_at, id`,
		},
		{
			Name: "tagihan", Title: "Tagihan iuran", Tables: []string{"finance.fee_invoice", "finance.fee_invoice_balance"},
			SQL: `SELECT i.id AS "ID tagihan", i.student_id AS "ID siswa", i.school_year_id AS "ID tahun ajaran", i.plan_id AS "ID rencana", i.fee_code AS "Kode", i.kind AS "Jenis", i.title AS "Nama", i.occurrence AS "Periode", i.issued_on AS "Diterbitkan", i.due_on AS "Jatuh tempo",
 i.gross_amount AS "Nominal (Rp)", i.relief_amount AS "Keringanan (Rp)", b.paid_amount AS "Dibayar (Rp)", b.credit_amount AS "Pengurangan (Rp)", b.balance AS "Sisa (Rp)", i.legacy_reference AS "Nomor lama", i.journal_id AS "ID jurnal"
FROM finance.fee_invoice i LEFT JOIN finance.fee_invoice_balance b ON (b.unit_id, b.invoice_id) = (i.unit_id, i.id)
WHERE i.unit_id = tenancy.current_unit() ORDER BY i.issued_on, i.id`,
		},
		{
			Name: "tunggakan-awal", Title: "Tunggakan awal", Tables: []string{"finance.fee_opening_arrear_batch", "finance.fee_opening_arrear_line"},
			SQL: `SELECT l.id AS "ID", b.id AS "ID kumpulan", b.cutoff_on AS "Per tanggal", b.status AS "Status", l.student_id AS "ID siswa", l.label AS "Nama", l.legacy_reference AS "Nomor lama", l.original_due_on AS "Jatuh tempo", l.amount AS "Nominal (Rp)", l.invoice_id AS "ID tagihan", b.maker_staff AS "ID pengaju", b.checker_staff AS "ID pemutus"
FROM finance.fee_opening_arrear_batch b JOIN finance.fee_opening_arrear_line l ON (l.unit_id, l.batch_id) = (b.unit_id, b.id)
WHERE b.unit_id = tenancy.current_unit() ORDER BY b.created_at, b.id, l.id`,
		},
		{
			Name: "koreksi-iuran", Title: "Koreksi iuran", Tables: []string{"finance.fee_correction"},
			SQL: `SELECT id AS "ID koreksi", kind AS "Jenis", invoice_id AS "ID tagihan", payment_id AS "ID pembayaran", session_id AS "ID sesi", contribution_id AS "ID sumbangan", amount AS "Nominal (Rp)", reason AS "Alasan", evidence_reference AS "Bukti", status AS "Status", decision_reason AS "Alasan keputusan", maker_staff AS "ID pengaju", checker_staff AS "ID pemutus"
FROM finance.fee_correction WHERE unit_id = tenancy.current_unit() ORDER BY created_at, id`,
		},
		{
			Name: "penyesuaian-iuran", Title: "Penyesuaian buku iuran", Tables: []string{"finance.fee_adjustment"},
			SQL: `SELECT id AS "ID", correction_id AS "ID koreksi", original_journal_id AS "ID jurnal awal", journal_id AS "ID jurnal", amount AS "Nominal (Rp)", posted_on AS "Tanggal buku"
FROM finance.fee_adjustment WHERE unit_id = tenancy.current_unit() ORDER BY created_at, id`,
		},
	}
}

// FeePaymentDatasets are the money received for fees and what happened to it.
func FeePaymentDatasets() []export.Dataset {
	return append([]export.Dataset{
		{
			Name: "pembayaran-iuran", Title: "Pembayaran iuran", Tables: []string{"finance.fee_payment"},
			SQL: `SELECT id AS "ID pembayaran", session_id AS "ID sesi", student_id AS "ID siswa", channel AS "Cara bayar", received_on AS "Diterima", posted_on AS "Tanggal buku", amount AS "Nominal (Rp)", journal_id AS "ID jurnal", replaces_payment_id AS "Mengganti ID pembayaran", origin AS "Asal", recorder_staff AS "ID pencatat"
FROM finance.fee_payment WHERE unit_id = tenancy.current_unit() ORDER BY created_at, id`,
		},
		{
			Name: "alokasi-pembayaran", Title: "Alokasi pembayaran iuran", Tables: []string{"finance.fee_payment_allocation"},
			SQL: `SELECT id AS "ID", payment_id AS "ID pembayaran", invoice_id AS "ID tagihan", amount AS "Nominal (Rp)"
FROM finance.fee_payment_allocation WHERE unit_id = tenancy.current_unit() ORDER BY created_at, id`,
		},
		{
			Name: "sesi-pembayaran", Title: "Sesi pembayaran iuran", Tables: []string{"finance.fee_payment_session"},
			SQL: `SELECT id AS "ID sesi", channel AS "Cara bayar", received_on AS "Diterima", posted_on AS "Tanggal buku", total_amount AS "Jumlah (Rp)", pupil_count AS "Jumlah siswa", recorder_staff AS "ID pencatat"
FROM finance.fee_payment_session WHERE unit_id = tenancy.current_unit() ORDER BY created_at, id`,
		},
		{
			Name: "sumbangan", Title: "Sumbangan sukarela", Tables: []string{"finance.fee_contribution"},
			SQL: `SELECT id AS "ID sumbangan", channel AS "Cara bayar", received_on AS "Diterima", posted_on AS "Tanggal buku", amount AS "Nominal (Rp)", journal_id AS "ID jurnal", recorder_staff AS "ID pencatat"
FROM finance.fee_contribution WHERE unit_id = tenancy.current_unit() ORDER BY created_at, id`,
		},
		{
			Name: "pengembalian-iuran", Title: "Pengembalian iuran", Tables: []string{"finance.fee_applied_refund"},
			SQL: `SELECT id AS "ID", payment_id AS "ID pembayaran", amount AS "Nominal (Rp)", posted_on AS "Tanggal buku", confirmation_on AS "Dikonfirmasi", journal_id AS "ID jurnal", maker_staff AS "ID pengaju", checker_staff AS "ID pemutus"
FROM finance.fee_applied_refund WHERE unit_id = tenancy.current_unit() ORDER BY created_at, id`,
		},
		{
			Name: "kuitansi-iuran", Title: "Kuitansi iuran", Tables: []string{"finance.fee_receipt"},
			SQL: `SELECT id AS "ID", number AS "Nomor", kind AS "Jenis", student_id AS "ID siswa", payment_id AS "ID pembayaran", contribution_id AS "ID sumbangan", posted_on AS "Tanggal", amount AS "Nominal (Rp)", original_receipt_id AS "Mengganti ID kuitansi"
FROM finance.fee_receipt WHERE unit_id = tenancy.current_unit() ORDER BY created_at, id`,
		},
		{
			Name: "mutasi-iuran", Title: "Mutasi bank untuk iuran", Tables: []string{"finance.fee_statement_line", "finance.fee_statement_claim"},
			SQL: `SELECT s.id AS "ID mutasi", s.bank_account_id AS "ID rekening", s.received_on AS "Tanggal", s.reference_suffix AS "Akhir referensi", s.amount AS "Nominal (Rp)", s.importer_subject AS "ID pengimpor", c.bank_credit_id AS "ID uang masuk", c.disagrees AS "Tanggal atau jumlah berbeda"
FROM finance.fee_statement_line s LEFT JOIN finance.fee_statement_claim c ON (c.unit_id,c.line_id)=(s.unit_id,s.id)
WHERE s.unit_id=tenancy.current_unit() ORDER BY s.received_on, s.id`,
		},
		{
			Name: "uang-masuk-bank", Title: "Uang masuk bank untuk iuran", Tables: []string{"finance.fee_bank_credit"},
			SQL: `SELECT id AS "ID", bank_account_id AS "ID rekening", verified_amount AS "Nominal (Rp)", verified_on AS "Diperiksa pada", evidence_reference AS "Bukti"
FROM finance.fee_bank_credit WHERE unit_id = tenancy.current_unit() ORDER BY created_at, id`,
		},
		{
			Name: "serah-terima-iuran", Title: "Serah terima kas iuran", Tables: []string{"finance.fee_handover"},
			SQL: `SELECT id AS "ID serah terima", stream AS "Jenis uang", holder_staff_id AS "ID pegawai", business_date AS "Tanggal", expected_amount AS "Nominal menurut catatan (Rp)", status AS "Status", journal_id AS "ID jurnal", closed_at AS "Selesai pada", note AS "Catatan"
FROM finance.fee_handover WHERE unit_id = tenancy.current_unit() ORDER BY created_at, id`,
		},
		{
			Name: "hitungan-kas-iuran", Title: "Hitungan kas iuran", Tables: []string{"finance.fee_handover_count"},
			SQL: `SELECT id AS "ID", handover_id AS "ID serah terima", counted_amount AS "Nominal dihitung (Rp)", counted_at AS "Dihitung pada", counted_by AS "ID penghitung"
FROM finance.fee_handover_count WHERE unit_id = tenancy.current_unit() ORDER BY counted_at, id`,
		},
		{
			Name: "setor-bank-iuran", Title: "Setor bank kas iuran", Tables: []string{"finance.fee_deposit"},
			SQL: `SELECT id AS "ID", stream AS "Jenis uang", bank_account_id AS "ID rekening", amount AS "Nominal (Rp)", reference AS "Referensi", business_date AS "Tanggal", journal_id AS "ID jurnal", recorded_by AS "ID pencatat"
FROM finance.fee_deposit WHERE unit_id = tenancy.current_unit() ORDER BY recorded_at, id`,
		},
	}, gatewayDatasets()...)
}

func gatewayDatasets() []export.Dataset {
	return []export.Dataset{
		{
			Name: "pemeriksaan-pembayaran-daring", Title: "Pemeriksaan pembayaran daring", Tables: []string{"finance.gateway_reconciliation"},
			SQL: `SELECT id AS "ID pemeriksaan", through_on AS "Sampai tanggal", created_at AS "Diperiksa", proof::text AS "Hasil pemeriksaan" FROM finance.gateway_reconciliation WHERE unit_id=tenancy.current_unit() ORDER BY id`,
		},
		{
			Name: "permintaan-pembayaran", Title: "Permintaan pembayaran daring", Tables: []string{"finance.collection_request", "finance.collection_instruction"},
			SQL: `SELECT q.id AS "ID permintaan",q.student_id AS "ID murid",q.invoice_id AS "ID tagihan",q.channel AS "Cara",q.created_at AS "Diminta",i.amount AS "Jumlah (Rp)",i.expires_at AS "Berlaku hingga",i.bank_account_id AS "ID rekening"
FROM finance.collection_request q LEFT JOIN finance.collection_instruction i USING(unit_id,id)
WHERE q.unit_id=tenancy.current_unit() ORDER BY q.id`,
		}, {
			Name: "pembayaran-daring", Title: "Pembayaran daring", Tables: []string{"finance.gateway_notice", "finance.gateway_capture"},
			SQL: `SELECT n.id AS "ID pemberitahuan",n.instruction_id AS "ID permintaan",n.received_at AS "Diterima",n.amount AS "Dilaporkan (Rp)",n.disputed AS "Perlu diperiksa",c.id AS "ID dana masuk",c.journal_id AS "ID jurnal",c.gross AS "Diterima (Rp)",c.applied AS "Dicatat (Rp)",c.receipt_id AS "ID kuitansi",c.reason AS "Hasil"
FROM finance.gateway_notice n LEFT JOIN finance.gateway_capture c ON (c.unit_id,c.notice_id)=(n.unit_id,n.id)
WHERE n.unit_id=tenancy.current_unit() ORDER BY n.id`,
		}, {
			Name: "pengembalian-daring", Title: "Pengembalian dana daring", Tables: []string{"finance.collection_refund", "finance.collection_decision"},
			SQL: `SELECT q.id AS "ID",q.capture_id AS "ID dana masuk",q.amount AS "Jumlah (Rp)",q.reason AS "Alasan",q.maker_staff AS "ID pengaju",q.created_at AS "Diajukan",d.checker_staff AS "ID pemutus",d.created_at AS "Diputuskan",d.approved AS "Disetujui",d.reason AS "Alasan keputusan"
FROM finance.collection_refund q LEFT JOIN finance.collection_decision d USING(unit_id,id)
WHERE q.unit_id=tenancy.current_unit() ORDER BY q.id`,
		}, {
			Name: "hasil-pengembalian", Title: "Hasil pengembalian dana", Tables: []string{"finance.gateway_refund"},
			SQL: `SELECT id AS "ID pengajuan",refund_id AS "ID pengembalian",confirmed_on AS "Tanggal",completed AS "Berhasil",journal_id AS "ID jurnal"
FROM finance.gateway_refund WHERE unit_id=tenancy.current_unit() ORDER BY id`,
		}, {
			Name: "pencairan-daring", Title: "Dana dari penyedia pembayaran", Tables: []string{"finance.gateway_batch", "finance.gateway_settlement"},
			SQL: `SELECT b.id AS "ID",b.batch_id AS "ID pencairan",b.reported_on AS "Tanggal",b.bank_account_id AS "ID rekening",b.gross AS "Bruto (Rp)",b.cost AS "Biaya (Rp)",b.withheld AS "Pengembalian (Rp)",b.net AS "Masuk (Rp)",s.line_id AS "ID mutasi",s.journal_id AS "ID jurnal"
FROM finance.gateway_batch b LEFT JOIN finance.gateway_settlement s USING (unit_id,id)
WHERE b.unit_id=tenancy.current_unit() ORDER BY b.id`,
		}, {
			Name: "rincian-pencairan", Title: "Rincian pencairan dana", Tables: []string{"finance.gateway_batch_item"},
			SQL: `SELECT batch_id AS "ID pencairan",capture_id AS "ID pembayaran",request_id AS "ID pengembalian"
FROM finance.gateway_batch_item WHERE unit_id=tenancy.current_unit() ORDER BY batch_id,id`,
		}, {
			Name: "selisih-daring", Title: "Selisih pembayaran daring", Tables: []string{"finance.gateway_exception"},
			SQL: `SELECT id AS "ID",provider_id AS "ID penyedia",reported_on AS "Tanggal",issue AS "Masalah"
FROM finance.gateway_exception WHERE unit_id=tenancy.current_unit() ORDER BY id`,
		}}
}
