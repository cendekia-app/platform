package http

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	_ "image/png"
	"io"
	"slices"
	"strings"

	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/modules/org"
)

type Preview struct {
	Objects interface {
		OpenLogo(context.Context, string) (io.ReadCloser, error)
	}
}

func (p Preview) RenderLetterhead(ctx context.Context, h org.Letterhead) ([]byte, error) {
	scope, ok := tenancy.From(ctx)
	if !ok || scope.Unit != h.Unit.ID {
		return nil, errors.New("missing letterhead scope")
	}
	var logo []byte
	var err error
	if h.LogoKey != "" {
		if p.Objects == nil || !strings.HasPrefix(h.LogoKey, "units/"+scope.Unit.String()+"/unit_logo/") {
			return nil, errors.New("invalid letterhead logo")
		}
		logo, err = p.logo(ctx, h.LogoKey)
		if err != nil {
			return nil, fmt.Errorf("read letterhead logo: %w", err)
		}
	}
	return letterheadPDF(h, logo), nil
}

// decoding holds one slot, because a small file can decode to 64 MB.
var decoding = make(chan struct{}, 1)

// Limit decoded pixels before allocating and flatten transparency onto white paper.
func (p Preview) logo(ctx context.Context, key string) ([]byte, error) {
	stream, err := p.Objects.OpenLogo(ctx, key)
	if err != nil {
		return nil, fmt.Errorf("open logo: %w", err)
	}
	defer stream.Close()
	const limit = 1 << 20
	data, err := io.ReadAll(io.LimitReader(stream, limit+1))
	if err != nil || len(data) > limit {
		return nil, errors.New("invalid logo data")
	}
	cfg, kind, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || (kind != "jpeg" && kind != "png") || cfg.Height < 1 || cfg.Width < 1 || cfg.Width > 8_000_000/cfg.Height {
		return nil, errors.New("invalid logo dimensions")
	}
	select {
	case decoding <- struct{}{}:
		defer func() { <-decoding }()
	case <-ctx.Done():
		return nil, fmt.Errorf("wait to decode logo: %w", ctx.Err())
	}
	src, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("decode logo: %w", err)
	}
	return flatten(src, cfg)
}

// flatten fits the logo in a white 240-pixel square and encodes it as JPEG.
func flatten(src image.Image, cfg image.Config) ([]byte, error) {
	const side = 240
	dst := image.NewRGBA(image.Rect(0, 0, side, side))
	scale := max(cfg.Width, cfg.Height)
	for y := range side {
		for x := range side {
			sx, sy := x*scale/side-(scale-cfg.Width)/2, y*scale/side-(scale-cfg.Height)/2
			r, g, b, a := src.At(sx, sy).RGBA()
			white := 65535 - a
			dst.SetRGBA(x, y, color.RGBA{uint8((r + white) >> 8 & 0xff), uint8((g + white) >> 8 & 0xff), uint8((b + white) >> 8 & 0xff), 255})
		}
	}
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, dst, &jpeg.Options{Quality: 90}); err != nil {
		return nil, fmt.Errorf("encode logo: %w", err)
	}
	return buf.Bytes(), nil
}

// winAnsi holds the characters WinAnsi places at 0x80 to 0x9F, in byte order.
// Zero marks the unassigned bytes. Names such as "Ma’arif" need them.
var winAnsi = [32]rune{
	'€', 0, '‚', 'ƒ', '„', '…', '†', '‡', 'ˆ', '‰', 'Š', '‹', 'Œ', 0, 'Ž', 0,
	0, '‘', '’', '“', '”', '•', '–', '—', '˜', '™', 'š', '›', 'œ', 0, 'ž', 'Ÿ',
}

// Keep PDF operators out of the literal and encode text for WinAnsi.
func literal(s string) string {
	var b strings.Builder
	for _, r := range s {
		special := slices.Index(winAnsi[:], r)
		switch {
		case r == '(' || r == ')' || r == '\\':
			b.WriteByte('\\')
			b.WriteRune(r)
		case r < 32 || (r >= 127 && r < 160):
			b.WriteByte(' ')
		case special >= 0:
			b.WriteByte(byte((0x80 + special) & 0xff))
		case r > 255:
			b.WriteByte('?')
		default:
			b.WriteByte(byte(r))
		}
	}
	return b.String()
}

func letterheadPDF(h org.Letterhead, logo []byte) []byte {
	var stream bytes.Buffer
	resources := "/Font << /F1 4 0 R >>"
	if len(logo) > 0 {
		resources += " /XObject << /Logo 6 0 R >>"
		stream.WriteString("q 80 0 0 80 40 722 cm /Logo Do Q\n")
	}
	y := 800
	line := func(text string, size int) {
		chars := []rune(strings.TrimSpace(text))
		for len(chars) > 0 {
			n := min(len(chars), 730/size)
			fmt.Fprintf(&stream, "BT /F1 %d Tf 136 %d Td (%s) Tj ET\n", size, y, literal(string(chars[:n])))
			y -= size + 4
			chars = chars[n:]
		}
	}
	line(h.FoundationName, 13)
	line(h.Unit.Name, 17)
	var ids []string
	if h.Unit.NPSN != "" {
		ids = append(ids, "NPSN "+h.Unit.NPSN)
	}
	if h.Unit.NSM != "" {
		ids = append(ids, "NSM "+h.Unit.NSM)
	}
	line(strings.Join(ids, "    "), 10)
	for _, address := range h.AddressLines {
		line(address, 10)
	}
	line(h.Phone+"  "+h.Email+"  "+h.Website, 10)
	line(h.Tagline, 10)
	y = min(y, 708)
	fmt.Fprintf(&stream, "40 %d m 555 %d l S\n", y, y)
	y -= 36
	for _, official := range h.Officials {
		label := "Kepala sekolah"
		if official.Position == "treasurer" {
			label = "Bendahara"
		}
		line(label, 11)
		line(official.Name, 12)
		y -= 12
	}
	objects := []string{
		"<< /Type /Catalog /Pages 2 0 R >>",
		"<< /Type /Pages /Kids [3 0 R] /Count 1 >>",
		"<< /Type /Page /Parent 2 0 R /MediaBox [0 0 595 842] /Resources << " + resources + " >> /Contents 5 0 R >>",
		"<< /Type /Font /Subtype /Type1 /BaseFont /Courier /Encoding /WinAnsiEncoding >>",
		fmt.Sprintf("<< /Length %d >>\nstream\n%sendstream", stream.Len(), stream.String()),
	}
	if len(logo) > 0 {
		objects = append(objects, fmt.Sprintf("<< /Type /XObject /Subtype /Image /Width 240 /Height 240 /ColorSpace /DeviceRGB /BitsPerComponent 8 /Filter /DCTDecode /Length %d >>\nstream\n%s\nendstream", len(logo), logo))
	}
	var pdf, index bytes.Buffer
	pdf.WriteString("%PDF-1.4\n")
	for i, obj := range objects {
		fmt.Fprintf(&index, "%010d 00000 n \n", pdf.Len())
		fmt.Fprintf(&pdf, "%d 0 obj\n%s\nendobj\n", i+1, obj)
	}
	pos := pdf.Len()
	fmt.Fprintf(&pdf, "xref\n0 %d\n0000000000 65535 f \n%strailer\n<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", len(objects)+1, index.String(), len(objects)+1, pos)
	return pdf.Bytes()
}
