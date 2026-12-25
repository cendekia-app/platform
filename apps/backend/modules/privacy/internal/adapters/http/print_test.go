package http

import (
	"bytes"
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
