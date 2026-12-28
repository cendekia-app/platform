package application

import (
	"bytes"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
)

type page struct{ bytes.Buffer }

func (p *page) text(x, y, size int, s string) {
	p.fit(x, y, size, 555-x, s)
}

func (p *page) fit(x, y, size, width int, s string) {
	const minimumScale = 75
	scale := min(100, 100*width/max(1, utf8.RuneCountInString(s)*size))
	if scale < minimumScale {
		scale = minimumScale
		room := max(0, 100*width/(size*scale)-3)
		s = string([]rune(s)[:room]) + "..."
	}
	p.scaled(x, y, size, scale, s)
}

// Amounts, receipt numbers and statuses must remain complete even when the column is narrow.
func (p *page) fitComplete(x, y, size, width int, s string) {
	p.scaled(x, y, size, min(100, 100*width/max(1, utf8.RuneCountInString(s)*size)), s)
}

func (p *page) scaled(x, y, size, scale int, s string) {
	fmt.Fprintf(p, "BT /F1 %d Tf %d Tz %d %d Td (%s) Tj ET\n", size, scale, x, y, escapePDF(s))
}

// A4 pages share one built-in font. The cross-reference offsets count bytes.
func savingsPDF(pages []page) []byte {
	var b bytes.Buffer
	b.WriteString("%PDF-1.4\n")
	offsets := []int{0}
	object := func(body string) {
		offsets = append(offsets, b.Len())
		fmt.Fprintf(&b, "%d 0 obj\n%s\nendobj\n", len(offsets)-1, body)
	}
	kids := make([]string, len(pages))
	for i := range pages {
		kids[i] = fmt.Sprintf("%d 0 R", 4+2*i)
	}
	object("<< /Type /Catalog /Pages 2 0 R >>")
	object(fmt.Sprintf("<< /Type /Pages /Kids [%s] /Count %d >>", strings.Join(kids, " "), len(kids)))
	object("<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica /Encoding /WinAnsiEncoding >>")
	for i := range pages {
		object(fmt.Sprintf("<< /Type /Page /Parent 2 0 R /MediaBox [0 0 595 842] /Resources << /Font << /F1 3 0 R >> >> /Contents %d 0 R >>", 5+2*i))
		object(fmt.Sprintf("<< /Length %d >>\nstream\n%sendstream", pages[i].Len(), pages[i].String()))
	}
	xref := b.Len()
	fmt.Fprintf(&b, "xref\n0 %d\n0000000000 65535 f \n", len(offsets))
	for _, offset := range offsets[1:] {
		fmt.Fprintf(&b, "%010d 00000 n \n", offset)
	}
	fmt.Fprintf(&b, "trailer\n<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", len(offsets), xref)
	return b.Bytes()
}

type PrintedCard struct{ Name, Code string }

func cardSheet(unit, class string, cards []PrintedCard) []byte {
	pages := make([]page, max(1, (len(cards)+9)/10))
	if len(cards) == 0 {
		pages[0].text(36, 770, 12, "Belum ada kartu aktif untuk kelas ini.")
	}
	for i, c := range cards {
		p := &pages[i/10]
		x, y := 40+i%2*260, 660-i%10/2*155
		fmt.Fprintf(p, "0.5 w %d %d 245 142 re S\n", x, y)
		p.fit(x+12, y+119, 10, 220, unit)
		p.text(x+12, y+88, 9, "KARTU TABUNGAN")
		p.fit(x+12, y+31, 11, 126, class)
		p.fit(x+12, y+60, 10, 126, c.Name)
		for row, line := range cardSymbol(c.Code) {
			for col, on := range line {
				if on {
					fmt.Fprintf(p, "%d %d 3 3 re\n", x+155+col*3, y+27+(24-row)*3)
				}
			}
		}
		_, _ = p.WriteString("f\n")
	}
	return savingsPDF(pages)
}

// DebitReceipt prints only the committed desk decision.
func DebitReceipt(d Deduction, student, staff string) []byte {
	if d.Status != "approved" || d.PostingDate == nil || d.Approval == nil || d.ReceiptNumber == "" {
		return nil
	}
	purpose := "Penarikan"
	if d.PurposeName != nil {
		purpose = *d.PurposeName
	}
	var p page
	p.text(40, 790, 16, "Bukti transaksi tabungan")
	for i, line := range []string{d.ReceiptNumber, student, purpose, d.Amount.String(), d.PostingDate.String(), "PIN wali di loket", "Petugas: " + staff} {
		p.text(40, 750-i*26, 12, line)
	}
	return savingsPDF([]page{p})
}

// PayoutReceipt proves that a guardian received the whole balance.
func PayoutReceipt(p domain.Payout, student, class, staff string) []byte {
	lines := []string{p.ReceiptNumber, student}
	if class != "" {
		lines = append(lines, "Rombel: "+class)
	}
	lines = append(lines, "Pembagian tabungan, seluruh saldo", p.Amount.String(), p.PostingDate.String(), "Diterima wali dengan PIN di loket", "Petugas: "+staff)
	if p.ClosedAccount {
		lines = append(lines, "Rekening tabungan ditutup karena murid sudah keluar")
	}
	var out page
	out.text(40, 790, 16, "Bukti pembayaran tabungan")
	for i, line := range lines {
		out.text(40, 750-i*26, 12, line)
	}
	return savingsPDF([]page{out})
}
