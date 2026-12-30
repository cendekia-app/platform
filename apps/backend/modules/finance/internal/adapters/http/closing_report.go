package http

import (
	"context"
	"errors"
	"fmt"

	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/document"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
	"github.com/cendekia-app/platform/apps/backend/modules/org"
)

func (h *Savings) closingReport(ctx context.Context, d domain.DayClose) ([]byte, error) {
	scope, ok := tenancy.From(ctx)
	if !ok || h.Org == nil {
		return nil, domain.ErrUnavailable
	}
	head, err := h.Org.LetterheadOn(ctx, scope.Unit, d.Date)
	if errors.Is(err, org.ErrNotFound) {
		// Units without configured letterhead still have their registered school identity.
		head.Unit, err = h.Org.Unit(ctx, scope.Unit)
	}
	if err != nil {
		return nil, fmt.Errorf("read closing letterhead: %w", err)
	}
	return renderClose(head, d), nil
}

var closeLineLabels = map[string]string{
	"handover_in": "Serah terima", "shortage_settlement_in": "Pelunasan kekurangan",
	"bank_to_safe": "Penarikan dari bank", "safe_to_bank": "Setoran ke bank",
	"withdrawal_out": "Penarikan", "purpose_payment_out": "Pembayaran keperluan", "payout_out": "Pengeluaran",
	"deposit_correction_in": "Koreksi setoran, masuk", "deposit_correction_out": "Koreksi setoran, keluar",
}

func renderClose(head org.Letterhead, d domain.DayClose) []byte {
	rows := []string{head.FoundationName, head.Unit.Name}
	if head.Unit.NPSN != "" {
		rows = append(rows, "NPSN "+head.Unit.NPSN)
	}
	rows = append(rows, head.AddressLines...)
	rows = append(rows, "", "BERITA ACARA TUTUP KAS", "Nomor "+d.Report+"    Tanggal "+d.Date.String(), "", "Mutasi kas", "Saldo awal    "+d.Opening.String())
	for _, l := range d.Lines {
		rows = append(rows, fmt.Sprintf("%-30s %4d   %18s", closeLineLabels[l.Kind], l.Count, l.Amount.String()))
	}
	rows = append(rows, "Saldo seharusnya    "+d.Expected.String(), "", "Pecahan                Bentuk        Jumlah              Nilai")
	for _, c := range d.Denominations {
		form := "Kertas"
		if c.Form == "coin" {
			form = "Logam"
		}
		rows = append(rows, fmt.Sprintf("%-22s %-12s %6d %19s", c.Value.String(), form, c.Quantity, (c.Value*value.Rupiah(c.Quantity)).String()))
	}
	rows = append(rows, "Uang terhitung    "+d.Counted.String(), "Selisih    "+d.Difference().String(), "Catatan    "+d.Note)
	for _, s := range d.Streams {
		name := map[string]string{"fees": "Biaya sekolah di brankas", "contributions": "Sumbangan di brankas"}[s.Stream]
		rows = append(rows, "", name, "Saldo awal    "+s.Opening.String(), "Saldo seharusnya    "+s.Expected.String(),
			"Uang terhitung    "+s.Counted.String(), "Selisih    "+s.Difference().String())
	}
	rows = append(rows, "", "Kas pada petugas saat penutupan")
	for _, c := range d.Custody {
		amount := "Disembunyikan"
		if c.Amount != 0 {
			amount = c.Amount.String()
		}
		rows = append(rows, fmt.Sprintf("%s   %18s", c.Staff, amount))
	}
	if len(d.Custody) == 0 {
		rows = append(rows, "Tidak ada saldo pada petugas.")
	}
	return reportPDF("Tutup kas", rows)
}

func reportPDF(title string, rows []string) []byte { return document.SignedReportPDF(title, rows) }
