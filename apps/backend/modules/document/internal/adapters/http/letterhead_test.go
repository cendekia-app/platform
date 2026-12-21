package http

import (
	"bytes"
	"testing"

	"github.com/cendekia-app/platform/apps/backend/modules/org"
)

func TestLetterheadText(t *testing.T) {
	body := letterheadPDF(org.Letterhead{FoundationName: "A (B)\\C\nD", Officials: []org.Official{{Position: "treasurer", Name: "Sari", IdentifierValue: "PRIVATE"}}}, nil)
	if !bytes.Contains(body, []byte(`A \(B\)\\C D`)) || !bytes.Contains(body, []byte("Bendahara")) || bytes.Contains(body, []byte("PRIVATE")) || bytes.Contains(body, []byte("/Logo")) {
		t.Fatal("unsafe or incomplete letterhead")
	}
}

func TestLiteralKeepsTypographicPunctuation(t *testing.T) {
	for in, want := range map[string]string{
		"MTs Ma’arif":     "MTs Ma\x92arif",
		"“Unggul” – 2026": "\x93Unggul\x94 \x96 2026",
		"é €":             "\xe9 \x80",
		"a\u0092b ع":      "a b ?",
	} {
		if got := literal(in); got != want {
			t.Errorf("literal(%q) = %q, want %q", in, got, want)
		}
	}
}
