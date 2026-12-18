package domain

import (
	"regexp"
	"strconv"
	"strings"
	"unicode"
)

// The national identifier rules mirror packages/core/src/identity (BR-009): a
// number people type may carry spaces, dots and dashes, which are stripped
// before the format check. The database checks the same formats again.
var (
	nisnPattern  = regexp.MustCompile(`^[0-9]{10}$`)
	nikPattern   = regexp.MustCompile(`^[0-9]{16}$`)
	nipPattern   = regexp.MustCompile(`^[0-9]{18}$`)
	nuptkPattern = regexp.MustCompile(`^[0-9]{16}$`)
	nisPattern   = regexp.MustCompile(`^[0-9A-Za-z./-]{1,20}$`)
	npsnPattern  = regexp.MustCompile(`^[0-9A-Z]{8}$`)
)

// stripSeparators removes what core's /[\s.-]/g removes: JavaScript's \s is
// Unicode white space (non-breaking spaces included) plus the byte order mark.
func stripSeparators(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsSpace(r) || r == '\ufeff' || r == '.' || r == '-' {
			return -1
		}
		return r
	}, s)
}

// digitsField checks a typed national number against its pattern after
// stripping separators. The message names the rule, never the value.
func digitsField(raw, location, label string, n int, pattern *regexp.Regexp) (string, *FieldError) {
	v := stripSeparators(raw)
	if !pattern.MatchString(v) {
		return "", &FieldError{Location: location, Message: label + " harus " + strconv.Itoa(n) + " digit angka"}
	}
	return v, nil
}

// NISN is the 10-digit Nomor Induk Siswa Nasional.
func NISN(raw, location string) (string, *FieldError) {
	return digitsField(raw, location, "NISN", 10, nisnPattern)
}

// NIK is the 16-digit Nomor Induk Kependudukan.
func NIK(raw, location string) (string, *FieldError) {
	return digitsField(raw, location, "NIK", 16, nikPattern)
}

// NIP is the 18-digit Nomor Induk Pegawai.
func NIP(raw, location string) (string, *FieldError) {
	return digitsField(raw, location, "NIP", 18, nipPattern)
}

// NUPTK is the 16-digit Nomor Unik Pendidik dan Tenaga Kependidikan.
func NUPTK(raw, location string) (string, *FieldError) {
	return digitsField(raw, location, "NUPTK", 16, nuptkPattern)
}

// NIS is the unit's own school number: 1 to 20 digits, letters, dots,
// slashes or dashes. Its separators are part of the number, so only the
// surrounding space is trimmed.
func NIS(raw, location string) (string, *FieldError) {
	v := strings.TrimSpace(raw)
	if !nisPattern.MatchString(v) {
		return "", &FieldError{Location: location, Message: "NIS hanya boleh 1 sampai 20 angka, huruf, titik, garis miring atau tanda hubung"}
	}
	return v, nil
}

// NPSN is the 8-character school number of the national registry.
func NPSN(raw, location string) (string, *FieldError) {
	v := strings.TrimSpace(raw)
	if !npsnPattern.MatchString(v) {
		return "", &FieldError{Location: location, Message: "NPSN harus 8 karakter angka atau huruf kapital"}
	}
	return v, nil
}

// MaskNIK keeps the last four digits of a valid NIK and hides the rest (FR-037).
func MaskNIK(nik string) string {
	if len(nik) != 16 {
		return ""
	}
	return strings.Repeat("*", 12) + nik[12:]
}

// NameKey is the normalized form of a person's name used for search and the
// possible-duplicate check (FR-025, FR-036): trimmed, inner spaces collapsed to
// one, and lowercased. " Siti  AMINAH " and "siti aminah" share a key.
func NameKey(name string) string {
	return strings.ToLower(strings.Join(strings.FieldsFunc(name, unicode.IsSpace), " "))
}

// CleanText trims a free-text field and reports whether it holds a control
// character other than the line breaks an address may carry.
func CleanText(raw string, allowLineBreaks bool) (string, bool) {
	v := strings.TrimSpace(raw)
	for _, r := range v {
		if allowLineBreaks && (r == '\n' || r == '\t') {
			continue
		}
		if unicode.IsControl(r) {
			return "", false
		}
	}
	return v, true
}
