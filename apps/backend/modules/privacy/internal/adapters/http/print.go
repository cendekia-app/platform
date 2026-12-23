package http

import (
	"bytes"
	"errors"
	"fmt"
	"strings"

	a "github.com/cendekia-app/platform/apps/backend/modules/privacy/internal/application"
)

// errGlyph marks a letter the printed copy cannot show.
var errGlyph = errors.New("unsupported notice glyph")

// windows1252 places the punctuation word processors write where WinAnsiEncoding keeps it.
var windows1252 = map[rune]byte{'\u20ac': 0x80, '\u2026': 0x85, '\u2018': 0x91, '\u2019': 0x92, '\u201c': 0x93, '\u201d': 0x94, '\u2022': 0x95, '\u2013': 0x96, '\u2014': 0x97}

// A4, fixed-width text in WinAnsiEncoding. Fail closed on unsupported glyphs
// rather than dropping a word from a published notice.
func printNotice(n a.Notice) ([]byte, error) {
	text := fmt.Sprintf("%s\nVersi %d    Berlaku %s\n\n%s", n.Title, n.Version, n.EffectiveFrom, n.Body)
	text = strings.NewReplacer("\r\n", "\n", "\r", "\n", "\t", "    ").Replace(text)
	var lines []string
	for _, line := range strings.Split(text, "\n") {
		var b bytes.Buffer
		for _, r := range line {
			if c, ok := windows1252[r]; ok {
				b.WriteByte(c)
				continue
			}
			if r < 32 || r > 255 || r >= 127 && r < 160 {
				return nil, errGlyph
			}
			b.WriteByte(byte(r))
		}
		line = b.String()
		for len(line) > 82 {
			cut := strings.LastIndexByte(line[:82], ' ')
			if cut < 1 {
				cut = 82
			}
			lines = append(lines, line[:cut])
			line = line[cut:]
		}
		lines = append(lines, line)
	}
	var objects []string
	var kids strings.Builder
	objects = append(objects, "<< /Type /Catalog /Pages 2 0 R >>", "", "<< /Type /Font /Subtype /Type1 /BaseFont /Courier /Encoding /WinAnsiEncoding >>")
	for len(lines) > 0 {
		end := min(len(lines), 51)
		var page strings.Builder
		page.WriteString("BT /F 10 Tf 48 790 Td 14 TL\n")
		for _, line := range lines[:end] {
			fmt.Fprintf(&page, "<%x> Tj T*\n", line)
		}
		page.WriteString("ET\n")
		lines = lines[end:]
		fmt.Fprintf(&kids, "%d 0 R ", len(objects)+1)
		objects = append(objects, fmt.Sprintf("<< /Type /Page /Parent 2 0 R /MediaBox [0 0 595 842] /Resources << /Font << /F 3 0 R >> >> /Contents %d 0 R >>", len(objects)+2), fmt.Sprintf("<< /Length %d >>\nstream\n%sendstream", page.Len(), page.String()))
	}
	objects[1] = fmt.Sprintf("<< /Type /Pages /Count %d /Kids [%s] >>", (len(objects)-3)/2, kids.String())
	var out, refs bytes.Buffer
	out.WriteString("%PDF-1.4\n")
	for i, obj := range objects {
		fmt.Fprintf(&refs, "%010d 00000 n \n", out.Len())
		fmt.Fprintf(&out, "%d 0 obj\n%s\nendobj\n", i+1, obj)
	}
	fmt.Fprintf(&out, "xref\n0 %d\n0000000000 65535 f \n%strailer\n<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", len(objects)+1, refs.String(), len(objects)+1, out.Len())
	return out.Bytes(), nil
}
