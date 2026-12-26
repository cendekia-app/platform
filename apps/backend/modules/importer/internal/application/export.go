package application

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/cendekia-app/platform/apps/backend/kernel/export"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

var ErrExportLarge = errors.New("export-too-large")

type ExportRequest struct {
	Source, Format, Delimiter string
	Filters                   map[string]string
}

func safeText(s string) string {
	for _, r := range s {
		if strings.ContainsRune("=+-@\t\r\n＝＋－＠", r) {
			return "'" + s
		}
		if !unicode.IsSpace(r) && r != '\ufeff' {
			break
		}
	}
	return s
}

type outputCell struct {
	text          string
	numeric, date bool
}

func exportCell(kind string, v any, excel bool) (outputCell, error) {
	if v == nil {
		return outputCell{}, nil
	}
	switch x := v.(type) {
	case string:
		return exportString(kind, x)
	case value.Date:
		if kind != export.Date {
			return outputCell{}, ErrType
		}
		if x.IsZero() {
			return outputCell{}, nil
		}
		t := x.MidnightUTC()
		if !excel {
			return outputCell{text: t.Format("02/01/2006")}, nil
		}
		days := t.Unix()/86400 + 25569
		if t.Before(time.Date(1900, 3, 1, 0, 0, 0, 0, time.UTC)) {
			days--
		}
		return outputCell{text: strconv.FormatInt(days, 10), numeric: true, date: true}, nil
	case value.Rupiah:
		if kind == export.Money {
			return outputCell{text: strconv.FormatInt(int64(x), 10), numeric: true}, nil
		}
	case int, int32, int64:
		if kind == export.Number {
			return outputCell{text: fmt.Sprint(x), numeric: true}, nil
		}
	}
	return outputCell{}, ErrType
}

func writeLine(w io.Writer, n int, cols []export.Column, values []any, req ExportRequest) error {
	var b strings.Builder
	excel := req.Format == "xlsx"
	if excel {
		fmt.Fprintf(&b, `<row r="%d">`, n)
	}
	for i, col := range cols {
		c := outputCell{text: safeText(col.Header)}
		if n > 1 {
			var err error
			c, err = exportCell(col.Kind, values[i], excel)
			if err != nil {
				return err
			}
		}
		if excel {
			if err := c.xlsx(&b); err != nil {
				return err
			}
		} else {
			if i > 0 {
				if req.Delimiter == "semicolon" {
					b.WriteByte(';')
				} else {
					b.WriteByte(',')
				}
			}
			if c.numeric {
				b.WriteString(c.text)
			} else {
				b.WriteString(`"` + strings.ReplaceAll(c.text, `"`, `""`) + `"`)
			}
		}
	}
	if excel {
		b.WriteString("</row>")
	} else {
		b.WriteString("\r\n")
	}
	if _, err := io.WriteString(w, b.String()); err != nil {
		return fmt.Errorf("write export: %w", err)
	}
	return nil
}

func (c outputCell) xlsx(b *strings.Builder) error {
	if c.numeric {
		style := 0
		if c.date {
			style = 2
		}
		fmt.Fprintf(b, `<c t="n" s="%d"><v>%s</v></c>`, style, c.text)
		return nil
	}
	b.WriteString(`<c t="inlineStr"><is><t xml:space="preserve">`)
	if err := xml.EscapeText(b, []byte(c.text)); err != nil {
		return fmt.Errorf("escape export: %w", err)
	}
	b.WriteString("</t></is></c>")
	return nil
}

func WriteExport(ctx context.Context, src export.Source, req ExportRequest) ([]byte, int32, error) {
	cols := src.Columns()
	var count int32
	write := func(w io.Writer) error {
		if err := writeLine(w, 1, cols, nil, req); err != nil {
			return err
		}
		return src.Rows(ctx, req.Filters, func(row []any) error {
			if count >= 50000 {
				return ErrExportLarge
			}
			if len(row) != len(cols) {
				return ErrType
			}
			count++
			return writeLine(w, int(count)+1, cols, row, req)
		})
	}
	if req.Format == "csv" {
		var b bytes.Buffer
		b.WriteString("\ufeff")
		if err := write(&b); err != nil {
			return nil, 0, err
		}
		return b.Bytes(), count, nil
	}
	if req.Format != "xlsx" {
		return nil, 0, ErrType
	}
	data, err := buildWorkbook([]sheet{{name: "Data"}}, nil, func(z *zip.Writer, name string, _ sheet) error {
		w, e := z.Create(name)
		if e != nil {
			return fmt.Errorf("create export: %w", e)
		}
		if _, e = fmt.Fprintf(w, `<worksheet xmlns="%s"><sheetData>`, mainNS); e != nil {
			return fmt.Errorf("open export: %w", e)
		}
		if e = write(w); e != nil {
			return e
		}
		if _, e = io.WriteString(w, "</sheetData></worksheet>"); e != nil {
			return fmt.Errorf("close export: %w", e)
		}
		return nil
	})
	if err != nil {
		return nil, 0, err
	}
	return data, count, nil
}

func exportString(kind, x string) (outputCell, error) {
	switch kind {
	case export.Phone:
		if strings.HasPrefix(x, "+62") {
			x = "0" + x[3:]
		}
	case export.NIK:
		if len(x) < 4 || strings.Trim(x, "0123456789") != "" {
			return outputCell{}, nil
		}
		x = "************" + x[len(x)-4:]
	case export.Text:
	default:
		return outputCell{}, ErrType
	}
	return outputCell{text: safeText(x)}, nil
}
