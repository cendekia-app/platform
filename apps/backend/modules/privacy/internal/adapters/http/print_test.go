package http

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	a "github.com/cendekia-app/platform/apps/backend/modules/privacy/internal/application"
)

func TestPrintNotice(t *testing.T) {
	b, err := printNotice(a.Notice{Title: "Kebijakan privasi", Body: strings.Repeat("Tujuan penggunaan data\n", 110)})
	if err != nil || !bytes.HasPrefix(b, []byte("%PDF-1.4")) || !bytes.Contains(b, []byte("/Count 3 ")) || !bytes.HasSuffix(b, []byte("%%EOF\n")) {
		t.Fatal(err)
	}
}

func TestPrintNoticePunctuation(t *testing.T) {
	b, err := printNotice(a.Notice{Title: "Privasi", Body: "\u201cData\u201d anak \u2013 rahasia"})
	if err != nil || !bytes.Contains(b, []byte("93446174619420616e616b209620726168617369")) {
		t.Fatalf("curly quotes and dashes: %v", err)
	}
	if _, err := printNotice(a.Notice{Title: "Privasi", Body: "Data \u0633"}); !errors.Is(err, errGlyph) {
		t.Fatalf("a letter the font lacks: %v", err)
	}
}
