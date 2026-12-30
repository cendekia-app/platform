package domain

import (
	"bytes"
	"fmt"
	"strings"
)

// ReportPDF writes A4 pages with the built-in Courier font and a byte-offset index.
func ReportPDF(title string, rows []string, signatures bool) []byte {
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
	plain := strings.NewReplacer("‘", "'", "’", "'", "“", `"`, "”", `"`, "–", "-", "—", "-")
	for _, s := range rows {
		s = plain.Replace(s)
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
	if signatures {
		if line > 41 {
			flush()
		}
		write("")
		write("Bendahara                                Kepala sekolah")
		write("")
		write("")
		write("")
		write("________________________                 ________________________")
	}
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
