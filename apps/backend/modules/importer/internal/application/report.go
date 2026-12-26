package application

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"fmt"
	"io"
	"strconv"
	"strings"
)

// ReportRows supplies diagnostics only. No source cell values are needed.
type ReportRows func(emit func([]string) error) error

func Report(format string, rows ReportRows) ([]byte, error) {
	if format == "csv" {
		var b bytes.Buffer
		b.WriteString("\ufeff")
		err := writeDiagnostics(rows, func(_ int, fields []string) error {
			for i, v := range fields {
				if i > 0 {
					b.WriteByte(',')
				}
				b.WriteByte('"')
				if strings.ContainsAny(firstNonSpace(v), "=+-@") {
					b.WriteByte('\'')
				}
				b.WriteString(strings.ReplaceAll(v, `"`, `""`))
				b.WriteByte('"')
			}
			b.WriteString("\r\n")
			return nil
		})
		return b.Bytes(), err
	}
	if format != "xlsx" {
		return nil, ErrType
	}
	return buildWorkbook([]sheet{{name: "Kesalahan"}}, nil, func(z *zip.Writer, name string, _ sheet) error {
		w, err := z.Create(name)
		if err != nil {
			return fmt.Errorf("create report: %w", err)
		}
		if _, err = fmt.Fprintf(w, `<worksheet xmlns="%s"><sheetData>`, mainNS); err != nil {
			return fmt.Errorf("start report: %w", err)
		}
		if err = writeDiagnostics(rows, func(n int, fields []string) error { return reportLine(w, n, fields) }); err != nil {
			return err
		}
		if _, err = io.WriteString(w, "</sheetData></worksheet>"); err != nil {
			return fmt.Errorf("finish report: %w", err)
		}
		return nil
	})
}

func firstNonSpace(v string) string {
	v = strings.TrimSpace(v)
	return v[:min(1, len(v))]
}

func reportLine(w io.Writer, n int, fields []string) error {
	var b strings.Builder
	fmt.Fprintf(&b, `<row r="%d">`, n)
	for col, v := range fields {
		fmt.Fprintf(&b, `<c r="%c%d" t="inlineStr"><is><t>`, 'A'+col, n)
		if err := xml.EscapeText(&b, []byte(v)); err != nil {
			return fmt.Errorf("escape issue: %w", err)
		}
		b.WriteString("</t></is></c>")
	}
	b.WriteString("</row>")
	if _, err := io.WriteString(w, b.String()); err != nil {
		return fmt.Errorf("write issue: %w", err)
	}
	return nil
}

func writeDiagnostics(rows ReportRows, write func(int, []string) error) error {
	if err := write(1, []string{"Lembar", "Baris", "Kolom", "Kode", "Pesan", "Nilai"}); err != nil {
		return err
	}
	n := 1
	return rows(func(fields []string) error { n++; return write(n, fields) })
}

func (o Outcome) ReportIssues(emit func([]string) error) error {
	label := ""
	for _, s := range sheets {
		if s.kind == o.Sheet {
			label = s.name
		}
	}
	for _, issue := range o.Issues {
		masked := ""
		if identifier(issue.Column) {
			masked = "••••"
		}
		if err := emit([]string{label, strconv.Itoa(int(o.Number)), issue.Column, issue.Code, issue.Message, masked}); err != nil {
			return err
		}
	}
	return nil
}
