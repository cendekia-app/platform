package domain

import (
	"archive/zip"
	"bytes"
	"testing"
)

func TestUploadDeclarations(t *testing.T) {
	for _, tc := range []struct {
		purpose, kind string
		size          int64
		console       bool
	}{
		{"unit_logo", "image/png", 1 << 20, false},
		{"privacy.consent_form", "image/jpeg", 1 << 20, false},
		{"importer.import", "text/csv", 5 << 20, false},
		{"finance.regional_check", "image/png", 10 << 20, true},
		{"billing.activation_evidence", "application/pdf", 10 << 20, true},
	} {
		p, ok := Purposes[tc.purpose]
		if !ok || p.Console != tc.console || p.Check(tc.kind, tc.size) != "" || p.Check(tc.kind, tc.size+1) != "too_large" || p.Check("image/gif", 1) != "wrong_type" {
			t.Error(tc.purpose)
		}
	}
}
func TestSignatures(t *testing.T) {
	var buf bytes.Buffer
	z := zip.NewWriter(&buf)
	for _, name := range []string{"[Content_Types].xml", "xl/workbook.xml"} {
		if _, err := z.Create(name); err != nil {
			t.Fatal(err)
		}
	}
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		kind  string
		data  []byte
		valid bool
	}{
		{XLSX, buf.Bytes(), true}, {XLSX, []byte("PK\x03\x04"), false},
		{"text/csv", []byte("a,b\n1,2"), true}, {"text/csv", []byte("%PDF-1.7"), false},
		{"text/csv", []byte{0xff}, false}, {"application/pdf", []byte("%PDF-"), true},
		{"image/jpeg", []byte{0xff, 0xd8, 0xff}, true}, {"image/png", []byte("%PDF-"), false},
	} {
		if Matches(tc.kind, tc.data) != tc.valid {
			t.Error(tc.kind)
		}
	}
}
