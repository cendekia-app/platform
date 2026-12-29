package http

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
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

// closePDF writes A4 pages with the built-in Courier font and a byte-offset index.
func reportPDF(title string, rows []string) []byte {
	var pages []string
	var stream strings.Builder
	line := 0
	flush := func() { pages = append(pages, stream.String()+"ET\n"); stream.Reset(); line = 0 }
	write := func(s string) {
		if line == 47 {
			flush()
		}
		if line == 0 {
			fmt.Fprintf(&stream, "BT /F 10 Tf 48 790 Td 15 TL (%s   /   %d) Tj T* T*\n", title, len(pages)+1)
		}
		fmt.Fprintf(&stream, "(%s) Tj T*\n", strings.NewReplacer("\\", "\\\\", "(", "\\(", ")", "\\)").Replace(s))
		line++
	}
	for _, s := range rows {
		var b bytes.Buffer
		for _, r := range s {
			if r < 32 || r > 255 {
				r = ' '
			}
			b.WriteByte(byte(r))
			if b.Len() == 80 {
				write(b.String())
				b.Reset()
			}
		}
		write(b.String())
	}
	if line > 41 {
		flush()
	}
	write("")
	write("Bendahara                                Kepala sekolah")
	write("")
	write("")
	write("")
	write("________________________                 ________________________")
	flush()
	return assemblePages(pages)
}

func assemblePages(pages []string) []byte {
	var kids strings.Builder
	objects := make([]string, 0, 3+2*len(pages))
	objects = append(objects, "<< /Type /Catalog /Pages 2 0 R >>", "", "<< /Type /Font /Subtype /Type1 /BaseFont /Courier /Encoding /WinAnsiEncoding >>")
	for _, s := range pages {
		id := len(objects) + 1
		fmt.Fprintf(&kids, "%d 0 R ", id)
		objects = append(objects, fmt.Sprintf("<< /Type /Page /Parent 2 0 R /MediaBox [0 0 595 842] /Resources << /Font << /F 3 0 R >> >> /Contents %d 0 R >>", id+1), fmt.Sprintf("<< /Length %d >>\nstream\n%sendstream", len(s), s))
	}
	objects[1] = fmt.Sprintf("<< /Type /Pages /Count %d /Kids [%s] >>", len(pages), kids.String())
	var pdf, index bytes.Buffer
	pdf.WriteString("%PDF-1.4\n")
	for i, o := range objects {
		fmt.Fprintf(&index, "%010d 00000 n \n", pdf.Len())
		fmt.Fprintf(&pdf, "%d 0 obj\n%s\nendobj\n", i+1, o)
	}
	pos := pdf.Len()
	fmt.Fprintf(&pdf, "xref\n0 %d\n0000000000 65535 f \n%strailer\n<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", len(objects)+1, index.String(), len(objects)+1, pos)
	return pdf.Bytes()
}
