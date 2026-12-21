package document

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
