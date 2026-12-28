package application

import (
	"archive/zip"
	"bytes"
	"context"
	"errors"
	"io"
	"strings"
	"testing"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/export"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

type exampleSource struct {
	export.Source
	n    int
	name string
}

func (exampleSource) Columns() []export.Column {
	return []export.Column{
		{Header: "Nama", Kind: export.Text}, {Header: "Tanggal", Kind: export.Date}, {Header: "No. HP", Kind: export.Phone}, {Header: "NIK", Kind: export.NIK}, {Header: "Saldo", Kind: export.Money}, {Header: "Jumlah", Kind: export.Number},
	}
}
func (s exampleSource) Rows(_ context.Context, _ map[string]string, yield func([]any) error) error {
	for range s.n {
		if e := yield([]any{s.name, value.DateFromUTC(time.Date(2015, 1, 12, 0, 0, 0, 0, time.UTC)), "+6281234567890", "1111222233333456", value.Rupiah(10000), 2}); e != nil {
			return e
		}
	}
	return nil
}

func TestSafeExport(t *testing.T) {
	for _, name := range []string{`=HYPERLINK("x")`, "+1", "-2", "@SUM(A1)", "\t1", "\r1", "\n1", "＝1", "＋1", "－1", "＠1", " \t1"} {
		src := exampleSource{n: 1, name: name}
		csv, _, err := WriteExport(t.Context(), src, ExportRequest{Format: "csv", Delimiter: "semicolon"})
		want := "\ufeff\"Nama\";\"Tanggal\";\"No. HP\";\"NIK\";\"Saldo\";\"Jumlah\"\r\n\"'" + strings.ReplaceAll(name, `"`, `""`) + "\";\"12/01/2015\";\"081234567890\";\"************3456\";10000;2\r\n"
		if err != nil || string(csv) != want {
			t.Fatalf("unsafe CSV: %v", err)
		}
		data, _, err := WriteExport(t.Context(), src, ExportRequest{Format: "xlsx"})
		if err != nil {
			t.Fatal(err)
		}
		z, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
		if err != nil {
			t.Fatal(err)
		}
		f, err := z.Open("xl/worksheets/sheet1.xml")
		if err != nil {
			t.Fatal(err)
		}
		raw, err := io.ReadAll(f)
		_ = f.Close()
		sheet := string(raw)
		if err != nil || strings.Contains(sheet, "<f") || strings.Contains(sheet, "11112222") {
			t.Fatal("invalid sheet")
		}
		for _, fragment := range []string{`t="inlineStr"><is><t xml:space="preserve">&#39;`, `s="2"><v>42016</v>`, `************3456`, `<v>10000</v>`, `<v>2</v>`} {
			if !strings.Contains(sheet, fragment) {
				t.Fatalf("missing %s", fragment)
			}
		}
	}
}

func TestExportScale(t *testing.T) {
	for _, n := range []int{10000, 50000, 50001} {
		start := time.Now()
		data, count, err := WriteExport(t.Context(), exampleSource{n: n, name: "Contoh"}, ExportRequest{Format: "xlsx"})
		took := time.Since(start)
		t.Log(n, took)
		if n > 50000 {
			if !errors.Is(err, ErrExportLarge) || data != nil {
				t.Fatal("oversize result")
			}
		} else if err != nil || int(count) != n || n == 10000 && took >= time.Minute {
			t.Fatal(count, err)
		}
	}
}
