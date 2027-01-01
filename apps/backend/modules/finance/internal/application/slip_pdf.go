package application

import (
	"bytes"
	"fmt"
	"strings"
)

// SlipText is one receipt slip as it is printed. The amounts and the day are already formatted for reading.
type SlipText struct {
	Number, Class, Student, Amount, Day, Channel, Staff, Balance, Status, Pending string
	// Copy marks a reprint: the slip carries "SALINAN".
	Copy bool
}

const (
	slipPageW, slipPageH = 595, 842
	slipMargin           = 28
	slipCols, slipRows   = 2, 4
	slipPerPage          = slipCols * slipRows
	slipCellW            = (slipPageW - 2*slipMargin) / slipCols
	slipCellH            = (slipPageH - 2*slipMargin) / slipRows
	slipPad              = 10
	slipLineH            = 15
	slipFontObj          = 3
	slipFirstPageObj     = 4
	slipObjectsPerPage   = 2
	slipBodyLines        = 10
	slipTitleSize        = 11
	slipBodySize         = 9
	slipCopyMarkSize     = 16
	slipCopyMarkRightPad = 96
)

// SlipsPDF writes the slips as A4 pages of eight, in plain PDF 1.4 with the built-in Helvetica font, so the module needs
// no PDF dependency. No slips give one blank page.
func SlipsPDF(slips []SlipText) []byte {
	pages := max(1, (len(slips)+slipPerPage-1)/slipPerPage)
	objs := make([][]byte, 0, 3+slipObjectsPerPage*pages)
	kids := make([]string, pages)
	for p := range pages {
		kids[p] = fmt.Sprintf("%d 0 R", slipFirstPageObj+p*slipObjectsPerPage)
	}
	objs = append(objs,
		[]byte("<< /Type /Catalog /Pages 2 0 R >>"),
		[]byte(fmt.Sprintf("<< /Type /Pages /Kids [%s] /Count %d >>", strings.Join(kids, " "), pages)),
		[]byte("<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica /Encoding /WinAnsiEncoding >>"),
	)
	for p := range pages {
		content := pageContent(slips[min(p*slipPerPage, len(slips)):min((p+1)*slipPerPage, len(slips))])
		objs = append(objs,
			[]byte(fmt.Sprintf("<< /Type /Page /Parent 2 0 R /MediaBox [0 0 %d %d] /Resources << /Font << /F1 %d 0 R >> >> /Contents %d 0 R >>",
				slipPageW, slipPageH, slipFontObj, slipFirstPageObj+p*slipObjectsPerPage+1)),
			[]byte(fmt.Sprintf("<< /Length %d >>\nstream\n%s\nendstream", len(content), content)),
		)
	}
	var b bytes.Buffer
	b.WriteString("%PDF-1.4\n")
	offsets := make([]int, len(objs))
	for i, o := range objs {
		offsets[i] = b.Len()
		fmt.Fprintf(&b, "%d 0 obj\n%s\nendobj\n", i+1, o)
	}
	xref := b.Len()
	fmt.Fprintf(&b, "xref\n0 %d\n0000000000 65535 f \n", len(objs)+1)
	for _, off := range offsets {
		fmt.Fprintf(&b, "%010d 00000 n \n", off)
	}
	fmt.Fprintf(&b, "trailer\n<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", len(objs)+1, xref)
	return b.Bytes()
}

// pageContent draws up to eight slips, each in a box, left to right and top to bottom.
func pageContent(slips []SlipText) []byte {
	var b page
	for i, s := range slips {
		x := slipMargin + (i%slipCols)*slipCellW
		top := slipPageH - slipMargin - (i/slipCols)*slipCellH
		fmt.Fprintf(&b, "0.5 w %d %d %d %d re S\n", x+4, top-slipCellH+4, slipCellW-8, slipCellH-8)
		fmt.Fprintf(&b, "q %d %d %d %d re W n\n", x+slipPad, top-slipCellH+slipPad, slipCellW-2*slipPad, slipCellH-2*slipPad)
		slipText(&b, x+slipPad, top-slipPad-slipTitleSize, slipTitleSize, "BUKTI SETORAN TABUNGAN")
		if s.Copy {
			slipText(&b, x+slipCellW-slipCopyMarkRightPad, top-slipPad-slipTitleSize-2, slipCopyMarkSize, "SALINAN")
		}
		for n, line := range [slipBodyLines]struct {
			label, text string
			draw        func(int, int, int, int, string)
		}{
			{"Nomor", s.Number, b.fitComplete}, {"Murid", s.Student, b.fit}, {"Rombel", s.Class, b.fit},
			{"Setoran", s.Amount, b.fitComplete}, {"Tanggal", s.Day, b.fitComplete}, {"Cara", s.Channel, b.fitComplete},
			{"Petugas", s.Staff, b.fit}, {"Saldo setelah", s.Balance, b.fitComplete}, {"Status", s.Status, b.fitComplete}, {"Tertunda", s.Pending, b.fitComplete},
		} {
			y := top - slipPad - slipTitleSize - 24 - n*slipLineH
			slipText(&b, x+slipPad, y, slipBodySize, line.label)
			line.draw(x+slipPad+68, y, slipBodySize, slipCellW-2*slipPad-68, line.text)
		}
		_, _ = b.WriteString("Q\n")
	}
	return b.Bytes()
}

func slipText(b *page, x, y, size int, s string) {
	fmt.Fprintf(b, "BT /F1 %d Tf 100 Tz %d %d Td (%s) Tj ET\n", size, x, y, escapePDF(s))
}

// WinAnsi uses Windows-1252 for printable characters outside ASCII.
func winAnsi(r rune) byte {
	if r >= 0 && r <= 255 && (r < 128 || r >= 160) {
		return byte(r)
	}
	code := byte(128)
	for _, c := range "€\x00‚ƒ„…†‡ˆ‰Š‹Œ\x00Ž\x00\x00‘’“”•–—˜™š›œ\x00žŸ" {
		if c == r {
			return code
		}
		code++
	}
	return '?'
}

func escapePDF(s string) string {
	var b strings.Builder
	for _, r := range s {
		if r < 32 || r == 127 {
			continue
		}
		c := winAnsi(r)
		switch {
		case c >= 128:
			fmt.Fprintf(&b, "\\%03o", c)
		case c == '(' || c == ')' || c == '\\':
			b.WriteByte('\\')
			b.WriteByte(c)
		default:
			b.WriteByte(c)
		}
	}
	return b.String()
}
