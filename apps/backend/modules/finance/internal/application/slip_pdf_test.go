package application_test

import (
	"bytes"
	"fmt"
	"regexp"
	"strconv"
	"testing"

	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/application"
)

func slipTexts(n, copies int) []application.SlipText {
	out := make([]application.SlipText, n)
	for i := range out {
		out[i] = application.SlipText{Number: fmt.Sprintf("TAB-2027-%06d", i+1), Student: fmt.Sprintf("Murid %d", i+1), Amount: "Rp 5.000",
			Day: "11 Januari 2027", Channel: "Kolektif", Staff: "Ibu Sari", Balance: "Rp 260.000", Copy: i < copies}
	}
	return out
}

// AC-019: 30 slips are 8 to an A4 page; a reprint carries SALINAN on each slip.
func TestSlipsLayout(t *testing.T) {
	doc := application.SlipsPDF(slipTexts(30, 0))
	if !bytes.HasPrefix(doc, []byte("%PDF-1.4")) || !bytes.HasSuffix(bytes.TrimSpace(doc), []byte("%%EOF")) {
		t.Fatal("not a PDF")
	}
	if n := len(regexp.MustCompile(`/Type /Page\b`).FindAll(doc, -1)); n != 4 {
		t.Fatalf("%d pages for 30 slips, want 4", n)
	}
	if !bytes.Contains(doc, []byte("/MediaBox [0 0 595 842]")) {
		t.Fatal("not A4")
	}
	if bytes.Contains(doc, []byte("SALINAN")) {
		t.Fatal("an original is marked SALINAN")
	}
	for _, want := range []string{"TAB-2027-000030", "Murid 30", "Rp 260.000", "Ibu Sari", "11 Januari 2027", "Kolektif"} {
		if !bytes.Contains(doc, []byte(want)) {
			t.Fatalf("slip lacks %q", want)
		}
	}
}

func TestSlipsMarkOnlyCopies(t *testing.T) {
	doc := application.SlipsPDF(slipTexts(10, 3))
	if n := bytes.Count(doc, []byte("SALINAN")); n != 3 {
		t.Fatalf("%d SALINAN marks, want 3", n)
	}
}

// The cross-reference table must point at real objects or viewers reject the file.
func TestSlipsXref(t *testing.T) {
	doc := application.SlipsPDF(slipTexts(9, 0))
	m := regexp.MustCompile(`startxref\n(\d+)\n%%EOF`).FindSubmatch(doc)
	if m == nil {
		t.Fatal("no startxref")
	}
	at, _ := strconv.Atoi(string(m[1]))
	if !bytes.HasPrefix(doc[at:], []byte("xref\n")) {
		t.Fatalf("startxref %d does not point at xref", at)
	}
	entries := regexp.MustCompile(`(\d{10}) 00000 n \n`).FindAllSubmatch(doc[at:], -1)
	if len(entries) == 0 {
		t.Fatal("no xref entries")
	}
	for i, e := range entries {
		off, _ := strconv.Atoi(string(e[1]))
		if want := fmt.Sprintf("%d 0 obj", i+1); !bytes.HasPrefix(doc[off:], []byte(want)) {
			t.Fatalf("entry %d points at %q, want %q", i+1, doc[off:off+12], want)
		}
	}
}

// Text outside Latin-1 and PDF's own punctuation never break the content stream.
func TestSlipsEscapeText(t *testing.T) {
	s := slipTexts(1, 0)
	s[0].Student = `A (B) \ C 世界`
	doc := application.SlipsPDF(s)
	if !bytes.Contains(doc, []byte(`A \(B\) \\ C ??`)) {
		t.Fatalf("text not escaped: %s", doc)
	}
}

func TestSlipsEmpty(t *testing.T) {
	if n := len(regexp.MustCompile(`/Type /Page\b`).FindAll(application.SlipsPDF(nil), -1)); n != 1 {
		t.Fatalf("%d pages for no slips, want 1 blank page", n)
	}
}

func TestSlipsClipLongNames(t *testing.T) {
	slips := slipTexts(2, 0)
	slips[0].Student = string(bytes.Repeat([]byte("W"), 200))
	slips[0].Staff = slips[0].Student
	doc := application.SlipsPDF(slips)
	if bytes.Count(doc, []byte("re W n")) < 1 || !bytes.Contains(doc, []byte("Murid 2")) {
		t.Error("missing cell clipping or adjacent slip")
	}
}

func TestSlipsWinAnsi(t *testing.T) {
	s := slipTexts(1, 0)
	s[0].Student = "Da’i (Uji)"
	s[0].Staff = "Renée – Œ"
	doc := application.SlipsPDF(s)
	for _, v := range []string{`Da\222i \(Uji\)`, `Ren\351e \226 \214`} {
		if !bytes.Contains(doc, []byte(v)) {
			t.Error("lost WinAnsi characters")
		}
	}
}
