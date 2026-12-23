package application

import (
	"archive/zip"
	"bytes"
	"io"
	"strings"
	"testing"

	"github.com/cendekia-app/platform/apps/backend/modules/people"
)

func TestMaskedReport(t *testing.T) {
	o := Outcome{Row: Row{Sheet: "students", Number: 2, Cells: map[string]string{"Nama Lengkap": "Synthetic Name", "No. HP": "081234567890", "NIK": "0123456789012345", "Alamat": "Private street", "Tanggal Lahir": "2011-01-01"}}, Issues: []people.RowIssue{{Column: "NIK", Code: "invalid-format", Message: "Periksa nomor"}, {Column: "Nama Lengkap", Code: "required", Message: "Kolom ini wajib diisi."}, {Column: "Alamat", Code: "formula-not-allowed", Message: "Salin sebagai nilai."}}}
	for _, format := range []string{"csv", "xlsx"} {
		data, e := Report(format, o.ReportIssues)
		if e != nil {
			t.Fatal(e)
		}
		if format == "xlsx" {
			z, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
			if err != nil {
				t.Fatal(err)
			}
			f, err := z.Open("xl/worksheets/sheet1.xml")
			if err != nil {
				t.Fatal(err)
			}
			data, err = io.ReadAll(f)
			_ = f.Close()
			if err != nil || bytes.Count(data, []byte("<row ")) != 4 {
				t.Fatal("expected header and three issues")
			}
		} else if !bytes.HasPrefix(data, []byte("\ufeff\"Lembar\",\"Baris\"")) || bytes.Count(data, []byte("\r\n")) != 4 {
			t.Fatal("CSV format")
		}
		for _, v := range o.Cells {
			if strings.Contains(string(data), v) {
				t.Fatal("source value disclosed")
			}
		}
		for _, v := range []string{"Lembar", "Baris", "Kolom", "Kode", "Pesan", "Siswa", "••••", "Periksa nomor"} {
			if !strings.Contains(string(data), v) {
				t.Fatal("missing correction cue")
			}
		}
	}
}
