package domain

import (
	"archive/zip"
	"bytes"
	"encoding/csv"
	"slices"
	"unicode/utf8"
)

const XLSX = "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"

type Purpose struct {
	Permission string
	Console    bool
	Limit      int64
	Types      []string
}

var Purposes = map[string]Purpose{
	"unit_logo":                   {"org.unit.update", false, 1 << 20, []string{"image/png", "image/jpeg"}},
	"privacy.consent_form":        {"privacy.consent.record", false, 1 << 20, []string{"image/png", "image/jpeg"}},
	"importer.import":             {"importer.import.create", false, 5 << 20, []string{XLSX, "text/csv"}},
	"finance.regional_check":      {"finance.regional_check.create", true, 10 << 20, []string{"application/pdf", "image/png", "image/jpeg"}},
	"billing.activation_evidence": {"billing.activation_record.create", true, 10 << 20, []string{"application/pdf"}},
}

func (p Purpose) Check(kind string, size int64) string {
	if !slices.Contains(p.Types, kind) || size < 1 {
		return "wrong_type"
	}
	if size > p.Limit {
		return "too_large"
	}
	return ""
}

// Matches checks the container signature. The importer validates the sheet
// contents, row limits and headers before using any records.
func Matches(kind string, data []byte) bool {
	switch kind {
	case "application/pdf":
		return bytes.HasPrefix(data, []byte("%PDF-"))
	case "image/png":
		return bytes.HasPrefix(data, []byte("\x89PNG\r\n\x1a\n"))
	case "image/jpeg":
		return bytes.HasPrefix(data, []byte("\xff\xd8\xff"))
	case "text/csv":
		if !utf8.Valid(data) || bytes.IndexByte(data, 0) >= 0 || Matches("application/pdf", data) {
			return false
		}
		_, err := csv.NewReader(bytes.NewReader(data)).Read()
		return err == nil
	case XLSX:
		if !bytes.HasPrefix(data, []byte("PK\x03\x04")) {
			return false
		}
		z, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
		if err != nil {
			return false
		}
		var types, book bool
		for _, file := range z.File {
			switch file.Name {
			case "[Content_Types].xml":
				types = true
			case "xl/workbook.xml":
				book = true
			}
		}
		return types && book
	}
	return false
}
