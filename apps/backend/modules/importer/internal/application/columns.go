// Package application prepares school spreadsheets for the owning modules.
package application

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/people"
)

const (
	maxFile     = 5 << 20
	maxExpanded = 50 << 20
	maxRows     = 5000
	maxColumns  = 40
)

var (
	ErrSize   = errors.New("file-too-large")
	ErrLimit  = errors.New("too-many-rows")
	ErrType   = errors.New("file-type-not-supported")
	ErrRead   = errors.New("file-unreadable")
	ErrSheet  = errors.New("no-known-sheet")
	ErrUpload = errors.New("upload-invalid")
)

type sheet struct {
	kind, name string
	columns    []string
}

var sheets = []sheet{
	{"staff", "Pegawai", []string{"Nama Lengkap*", "Jenis Kelamin*", "NIK", "NIP", "NUPTK", "Email", "No. HP", "Jabatan*", "Mulai Bertugas"}},
	{"class_groups", "Rombel", []string{"Tahun Ajaran*", "Tingkat*", "Nama Rombel*", "Wali Kelas", "Kapasitas"}},
	{"students", "Siswa", []string{"Nama Lengkap*", "Jenis Kelamin*", "Tanggal Lahir*", "Tempat Lahir", "NIS", "NISN", "NIK", "Alamat", "Rombel", "Tanggal Masuk Rombel", "Asal Sekolah", "NPSN Asal Sekolah"}},
	{"guardians", "Wali", []string{"NIS Siswa", "NISN Siswa", "Nama Wali*", "Hubungan*", "Wali Utama", "NIK Wali", "No. HP Wali", "Email Wali"}},
}

type choice struct{ label, code string }

var choices = map[string][]choice{
	"Jenis Kelamin": {{"L", "male"}, {"P", "female"}, {"Laki-laki", "male"}, {"Perempuan", "female"}},
	"Hubungan":      {{"Ayah", "father"}, {"Ibu", "mother"}, {"Wali", "guardian"}, {"Lainnya", "other"}},
	"Wali Utama":    {{"Ya", "true"}, {"Tidak", "false"}},
	"Jabatan":       {{"Kepala Sekolah", "principal"}, {"Wakil Kepala Sekolah", "vice_principal"}, {"Guru", "teacher"}, {"Bendahara", "treasurer"}, {"Tata Usaha", "administration"}, {"Operator", "operator"}, {"Guru BK", "counselor"}, {"Pustakawan", "librarian"}, {"Tenaga Pendukung", "support"}, {"Lainnya", "other"}},
}

func identifier(s string) bool {
	switch s {
	case "NIK", "NIP", "NUPTK", "NIS", "NISN", "NPSN", "NSM", "NPSN Asal Sekolah", "NIK Wali", "NIS Siswa", "NISN Siswa", "Wali Kelas":
		return true
	}
	return false
}

type Row struct {
	ExclusionReason string
	ProposedID      value.ID
	Sheet           string
	Number          int32
	Cells           map[string]string
	Problems        []people.RowIssue
	Excluded        bool
}

type cell struct {
	raw             string
	number, formula bool
}

type table struct {
	def      sheet
	headers  [maxColumns]string
	rows     []Row
	date1904 bool
}

func key(s string) string {
	return strings.ToLower(strings.Join(strings.Fields(strings.ReplaceAll(s, "*", "")), ""))
}

func (t *table) header(cells []cell) error {
	seen := map[string]bool{}
	for i, c := range cells {
		if c.formula || strings.HasPrefix(strings.TrimSpace(c.raw), "=") || utf8.RuneCountInString(c.raw) > 500 {
			return ErrRead
		}
		for _, label := range t.def.columns {
			if key(label) == key(c.raw) {
				if seen[label] {
					return ErrRead
				}
				seen[label] = true
				t.headers[i] = strings.TrimSuffix(label, "*")
			}
		}
	}
	if len(seen) == 0 {
		return ErrSheet
	}
	return nil
}

func (t *table) add(n int32, cells []cell) error {
	if len(cells) > maxColumns || n > maxRows+1 {
		return ErrLimit
	}
	if n == 1 {
		return t.header(cells)
	}
	r := Row{Sheet: t.def.kind, Number: n, Cells: map[string]string{}, Problems: []people.RowIssue{}}
	for i, c := range cells {
		col := t.headers[i]
		v := strings.TrimSpace(c.raw)
		if v == "" && !c.formula && utf8.RuneCountInString(c.raw) <= 500 {
			continue
		}
		v, code, msg := t.normalize(col, c, v)
		if code == "" {
			r.Cells[col] = v
			continue
		}
		severity := "error"
		if code == "unknown-column" {
			severity = "warning"
		}
		if col == "" {
			col = fmt.Sprintf("Kolom %d", i+1)
		}
		r.Problems = append(r.Problems, people.RowIssue{Column: col, Code: code, Severity: severity, Message: msg})
	}
	if len(r.Cells)+len(r.Problems) > 0 {
		t.rows = append(t.rows, r)
	}
	return nil
}

func date(s string, numeric, epoch1904 bool) string {
	if numeric {
		return serial(s, epoch1904)
	}

	if p := strings.Fields(s); len(p) == 3 {
		for i, m := range strings.Fields("Januari Februari Maret April Mei Juni Juli Agustus September Oktober November Desember") {
			if strings.EqualFold(p[1], m) || strings.EqualFold(p[1], m[:3]) {
				s = fmt.Sprintf("%s-%02d-%s", p[0], i+1, p[2])
				break
			}
		}
	}
	for _, layout := range []string{time.DateOnly, "02/01/2006", "2-01-2006"} {
		if d, e := time.Parse(layout, s); e == nil && d.Year() > 0 {
			return d.Format(time.DateOnly)
		}
	}
	return ""
}

func positive(v string) bool { n, e := strconv.ParseInt(v, 10, 32); return e == nil && n > 0 }
func fixed(col, v string) (string, string, string) {
	var code, msg string

	labels := []string{}
	code = "invalid-choice"
	for _, o := range choices[col] {
		labels = append(labels, o.label)
		if strings.EqualFold(o.label, v) {
			v = o.code
			code = ""
			break
		}
	}
	msg = "Pilih salah satu dari " + strings.Join(labels, ", ") + "."
	return v, code, msg
}

func (t *table) normalize(col string, c cell, v string) (string, string, string) {
	code, msg := "", ""
	switch {
	case c.formula || strings.HasPrefix(v, "="):
		code, msg = "formula-not-allowed", "Sel berisi rumus. Salin lalu tempel sebagai nilai."
	case utf8.RuneCountInString(c.raw) > 500:
		code, msg = "cell-too-long", "Isi sel terlalu panjang (maksimal 500 karakter)."
	case col == "":
		code, msg = "unknown-column", "Kolom ini tidak dikenal dan diabaikan."
	case c.number && identifier(col):
		code, msg = "identifier-as-number", "Ketik nomor ini sebagai teks agar angka 0 di depan tidak hilang."
	case col == "Tanggal Lahir" || col == "Mulai Bertugas" || col == "Tanggal Masuk Rombel":
		v = date(v, c.number, t.date1904)
		if v == "" {
			code, msg = "invalid-date", "Tanggal tidak dikenali, gunakan DD/MM/YYYY."
		}
	case choices[col] != nil:
		return fixed(col, v)
	case col == "Kapasitas":
		if !positive(v) {
			code, msg = "invalid-format", "Masukkan bilangan bulat positif."
		}
	}
	return v, code, msg
}

func serial(s string, epoch1904 bool) string {
	days, err := strconv.ParseFloat(s, 64)
	if err != nil || !(days >= 0 && days < 2958466) {
		return ""
	}
	base := time.Date(1899, 12, 31, 0, 0, 0, 0, time.UTC)
	switch {
	case epoch1904:
		base = time.Date(1904, 1, 1, 0, 0, 0, 0, time.UTC)
	case int(days) == 60 || days < 1:
		return ""
	case days > 60:
		days--
	}
	d := base.AddDate(0, 0, int(days))
	if d.Year() > 9999 {
		return ""
	}
	return d.Format(time.DateOnly)
}
