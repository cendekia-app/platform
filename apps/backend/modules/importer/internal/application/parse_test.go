package application

import (
	"archive/zip"
	"bytes"
	"errors"
	"io"
	"strings"
	"testing"
)

func sample(t *testing.T, edit func(map[string]string)) []byte {
	t.Helper()
	data, e := Template("workbook", false, []string{"7", "8", "9"})
	if e != nil {
		t.Fatal(e)
	}
	files, e := unpack(data)
	if e != nil {
		t.Fatal(e)
	}
	content := map[string]string{}
	for k, v := range files {
		r, e := v.Open()
		if e != nil {
			t.Fatal(e)
		}
		b, e := io.ReadAll(r)
		_ = r.Close()
		if e != nil {
			t.Fatal(e)
		}
		content[k] = string(b)
	}
	edit(content)
	var out bytes.Buffer
	z := zip.NewWriter(&out)
	for k, v := range content {
		if e = part(z, k, v); e != nil {
			t.Fatal(e)
		}
	}
	if e = z.Close(); e != nil {
		t.Fatal(e)
	}
	return out.Bytes()
}

func TestWorkbookTemplate(t *testing.T) {
	data := sample(t, func(m map[string]string) {
		for _, n := range []string{"Petunjuk", "Pegawai", "Rombel", "Siswa", "Wali"} {
			if !strings.Contains(m["xl/workbook.xml"], n) {
				t.Fatalf("missing %s", n)
			}
		}
		if !strings.Contains(m["xl/styles.xml"], `numFmtId="49"`) || !strings.Contains(m["xl/worksheets/sheet4.xml"], `min="6" max="6" width="26" customWidth="1" style="1"`) || !strings.Contains(m["xl/worksheets/sheet3.xml"], `"7,8,9"`) {
			t.Fatal("text style or dropdown missing")
		}
	})
	if rows, e := workbook(data); e != nil || len(rows) != 0 {
		t.Fatalf("blank template: %v", e)
	}
	for _, s := range sheets {
		b, e := Template(s.kind, true, nil)
		if e != nil || string(b) != strings.Join(s.columns, ",")+"\n" {
			t.Fatal(s.kind)
		}
	}
}

func TestHostileFiles(t *testing.T) {
	for _, tc := range []struct {
		name, kind, body string
		want             error
	}{
		{"a.xls", "workbook", "", ErrType}, {"a.xlsm", "workbook", "", ErrType}, {"a.xlsx", "workbook", "\x89PNG", ErrRead}, {"a.csv", "students", "\xff", ErrRead}, {"a.csv", "students", "x,y\n", ErrSheet}, {"a.csv", "students", "NIS\n\"broken", ErrRead},
		{"a.csv", "students", strings.Repeat("a", 6<<20), ErrSize}, {"a.csv", "students", "NIS\n" + strings.Repeat("a\n", 5001), ErrLimit}, {"a.csv", "students", "NIS" + strings.Repeat(",", 40), ErrLimit},
	} {
		if _, e := Parse(strings.NewReader(tc.body), tc.name, tc.kind); !errors.Is(e, tc.want) {
			t.Fatalf("%s: %v want %v", tc.name, e, tc.want)
		}
	}
	for _, tc := range []struct {
		edit func(map[string]string)
		want error
	}{
		{func(m map[string]string) { m["extra"] = strings.Repeat("x", maxExpanded+1) }, ErrSize},
		{func(m map[string]string) { m["xl/workbook.xml"] = "<workbook/>" }, ErrSheet},
		{func(m map[string]string) {
			m["xl/workbook.xml"] = `<!DOCTYPE foo [<!ENTITY x SYSTEM "file:///invalid">]>` + m["xl/workbook.xml"]
		}, ErrRead},
		{func(m map[string]string) { m["xl/vbaProject.bin"] = "x" }, ErrType},
		{func(m map[string]string) {
			m["xl/worksheets/sheet4.xml"] = `<worksheet><row><c r="AO1"/></row></worksheet>`
		}, ErrLimit},
	} {
		if _, e := workbook(sample(t, tc.edit)); !errors.Is(e, tc.want) {
			t.Fatalf("%v want %v", e, tc.want)
		}
	}
}

func TestSpreadsheetTypes(t *testing.T) {
	b := sample(t, func(m map[string]string) {
		k := "xl/worksheets/sheet4.xml"
		m[k] = strings.Replace(m[k], "</sheetData>", `<row r="2"><c r="A2"><f>A1&amp;B1</f><v>ignore</v></c><c r="C2"><v>42016</v></c><c r="F2"><v>12</v></c><c r="G2"><v>99</v></c></row><row r="3"><c r="F3" t="s"><v>0</v></c></row></sheetData>`, 1)
		m["xl/sharedStrings.xml"] = `<sst><si><r><t>00</t></r><r><t>03</t></r></si></sst>`
	})
	rows, e := workbook(b)
	if e != nil || len(rows) != 2 {
		t.Fatalf("read: %v", e)
	}
	r := rows[0]
	if r.Cells["Tanggal Lahir"] != "2015-01-12" || len(r.Problems) != 3 || r.Problems[0].Code != "formula-not-allowed" || r.Problems[1].Code != "identifier-as-number" || r.Problems[2].Code != "identifier-as-number" || rows[1].Cells["NISN"] != "0003" {
		t.Fatalf("unexpected type conversion, date %s, %d issues", r.Cells["Tanggal Lahir"], len(r.Problems))
	}
}

func TestDatesAndLabels(t *testing.T) {
	for _, s := range []string{"12/01/2015", "12-01-2015", "2015-01-12", "12 Januari 2015", "12 Jan 2015"} {
		rows, e := Parse(strings.NewReader("\ufefftanggalLAHIR*;jenis kelamin\n"+s+";l\n"+s+";Perempuan"), "x.csv", "students")
		if e != nil || len(rows) != 2 || rows[0].Cells["Tanggal Lahir"] != "2015-01-12" || rows[0].Cells["Jenis Kelamin"] != "male" || rows[1].Cells["Jenis Kelamin"] != "female" {
			t.Fatalf("date %s: %v", s, e)
		}
	}
	rows, e := Parse(strings.NewReader("Tanggal Lahir,Jenis Kelamin,Nama Lengkap\n01/13/2015,Pria,"+strings.Repeat("é", 501)), "x.csv", "students")
	if e != nil || len(rows) != 1 || len(rows[0].Problems) != 3 {
		t.Fatalf("expected three issues: %v", e)
	}
	for i, k := range []string{"invalid-date", "invalid-choice", "cell-too-long"} {
		if rows[0].Problems[i].Code != k {
			t.Fatal(k)
		}
	}
}

func TestCSVBoundaries(t *testing.T) {
	b := "Nama Lengkap,NIS\n" + strings.Repeat("\""+strings.Repeat(",", 42)+"\",0002\n", 5000)
	rows, e := Parse(strings.NewReader(b), "a.csv", "students")
	if e != nil || len(rows) != 5000 || rows[4999].Cells["NIS"] != "0002" {
		t.Fatalf("boundary: %v, %d", e, len(rows))
	}
	for _, v := range []struct{ col, label, code string }{{"Jabatan", "gURU", "teacher"}, {"Hubungan", "ayah", "father"}, {"Hubungan", "IBU", "mother"}, {"Hubungan", "wali", "guardian"}, {"Hubungan", "lainnya", "other"}, {"Wali Utama", "ya", "true"}, {"Wali Utama", "TIDAK", "false"}} {
		got, issue, _ := fixed(v.col, v.label)
		if issue != "" || got != v.code {
			t.Fatal(v.col)
		}
	}
	if date("60", true, false) != "" || date("0", true, true) != "1904-01-01" {
		t.Fatal("Excel date epoch")
	}
}

func TestXMLBounds(t *testing.T) {
	for _, part := range []string{"xl/sharedStrings.xml", "xl/worksheets/sheet4.xml"} {
		data := sample(t, func(m map[string]string) {
			huge := strings.Repeat("x", 1<<20)
			if part == "xl/sharedStrings.xml" {
				m[part] = "<sst><si><t>" + huge + "</t></si></sst>"
			} else {
				m[part] = strings.Replace(m[part], "Nama Lengkap*", huge, 1)
			}
		})
		if _, err := workbook(data); !errors.Is(err, ErrSize) {
			t.Errorf("unbounded part %s: %v", part, err)
		}
	}
	data := sample(t, func(m map[string]string) { m["xl/workbook.xml"] = "<workbook/>"; m["xl/sharedStrings.xml"] = "!" })
	if _, err := workbook(data); !errors.Is(err, ErrSheet) {
		t.Errorf("read unused strings: %v", err)
	}
}

func TestCustomGradeLabels(t *testing.T) {
	for _, name := range []string{`7, Utama`, `7" & "X`, strings.Repeat("x", 256)} {
		grades := []string{name}
		groups := worksheet(sheets[1], grades)
		if !strings.Contains(groups, "<formula1>TingkatKelas</formula1>") || strings.Contains(groups, name) {
			t.Fatal("custom grade embedded in validation expression")
		}
		data, err := Template("workbook", false, grades)
		if err != nil {
			t.Fatal(err)
		}
		if _, err = Parse(bytes.NewReader(data), "test.xlsx", "workbook"); err != nil {
			t.Fatal(err)
		}
	}
}

func TestCSVLogicalRows(t *testing.T) {
	data := "Nama Lengkap,NIS\n\"Baris\nlanjutan\",1\n" + strings.Repeat("Siswa,2\n", 4999)
	if rows, e := Parse(strings.NewReader(data), "a.csv", "students"); e != nil || len(rows) != 5000 {
		t.Errorf("logical records: %v", e)
	}
	if _, e := Parse(strings.NewReader("NIS,=1\n1,2\n"), "a.csv", "students"); !errors.Is(e, ErrRead) {
		t.Errorf("formula in header: %v", e)
	}
	rows, e := Parse(strings.NewReader("Nama Lengkap,NIS,\"Catatan;;;;\"\n\"Baris\nlanjutan\",1,x\n\n\nSiswa,2,x\n"), "a.csv", "students")
	if e != nil || len(rows) != 2 || rows[0].Number != 2 || rows[1].Number != 5 || rows[1].Cells["NIS"] != "2" {
		t.Errorf("quoted delimiters and blank lines: %v %v", rows, e)
	}
}

func TestWorkbookHintsAndDates(t *testing.T) {
	b := sample(t, func(m map[string]string) {
		k := "xl/worksheets/sheet4.xml"
		m[k] = strings.Replace(m[k], "</sheetData>", `<row r="2"><c r="A2" t="s"><v>0</v></c><c r="C2" t="d"><v>2015-01-12T00:00:00</v></c></row><row r="3"><c r="A3" t="inlineStr"><is><t>Siti</t><rPh sb="0" eb="1"><t>SITI</t></rPh></is></c></row></sheetData>`, 1)
		m["xl/sharedStrings.xml"] = `<sst><si><t>Budi</t><rPh sb="0" eb="1"><t>BUDI</t></rPh></si></sst>`
	})
	rows, e := workbook(b)
	if e != nil || len(rows) != 2 {
		t.Fatalf("read: %v", e)
	}
	if rows[0].Cells["Nama Lengkap"] != "Budi" || rows[1].Cells["Nama Lengkap"] != "Siti" || rows[0].Cells["Tanggal Lahir"] != "2015-01-12" {
		t.Fatalf("hints or dates: %v", rows)
	}
}

func workbook(b []byte) ([]Row, error) { return readWorkbook(b, "workbook") }
