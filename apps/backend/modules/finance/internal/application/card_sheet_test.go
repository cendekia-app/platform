package application

import (
	"bytes"
	"fmt"
	"strings"
	"testing"

	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
)

// Independent byte-mode vector from qrcode-terminal, version 2-L, mask 0.
func TestCardSymbol(t *testing.T) {
	want := []int{0x1fc8c7f, 0x104ae41, 0x175105d, 0x174dc5d, 0x1748c5d, 0x1043741, 0x1fd557f, 0x19800, 0x1df43c4, 0x1fb338e, 0xdc99db, 0x381c0a, 0x6503db, 0x1bbf8a, 0x13644ef, 0xd33ae9, 0x11dc3f9, 0x1ff1e, 0x1fd5553, 0x105bd11, 0x17501f6, 0x1747e28, 0x175cc7d, 0x1058a32, 0x1fd0397}
	for y, row := range cardSymbol("ABCDEFGHIJKLMNOPQRSTUVWXYZ") {
		v := 0
		for _, dark := range row {
			v *= 2
			if dark {
				v++
			}
		}
		if v != want[y] {
			t.Errorf("row %d got %x want %x", y, v, want[y])
		}
	}
}
func TestCardSheet(t *testing.T) {
	cards := make([]PrintedCard, 30)
	for i := range cards {
		cards[i] = PrintedCard{Name: "Murid (A)", Code: domain.NewCardCode()}
	}
	pdf := cardSheet("Sekolah", "7A", cards)
	for text, want := range map[string]int{"%PDF-1.4": 1, "/Type /Page ": 3, "(Sekolah)": 30, "(7A)": 30, "Murid \\(A\\)": 30, "ABCDEFGHIJKLMNOPQRSTUVWXYZ": 0} {
		if got := bytes.Count(pdf, []byte(text)); got != want {
			t.Errorf("%q: got %d want %d", text, got, want)
		}
	}
}

// Read the byte-mode payload back from the printed rectangles. The vector
// test above independently covers the function patterns and error correction.
func TestPrintedCodes(t *testing.T) {
	cards := make([]PrintedCard, 30)
	for i := range cards {
		cards[i] = PrintedCard{Name: "Contoh", Code: domain.NewCardCode()}
	}
	n := 0
	var grid [25][25]bool
	for line := range strings.Lines(string(cardSheet("Sekolah", "7A", cards))) {
		if strings.HasSuffix(line, " 3 3 re\n") {
			var x, y int
			if _, err := fmt.Sscan(line, &x, &y); err != nil {
				t.Fatal(err)
			}
			col := (x - 195 - n%2*260) / 3
			row := 24 - (y-687+n%10/2*155)/3
			grid[row][col] = true
		}
		if line == "f\n" {
			if readSymbol(grid) != "CDK1:"+cards[n].Code {
				t.Fatalf("wrong payload on card %d", n)
			}
			n++
			grid = [25][25]bool{}
		}
	}
	if n != len(cards) {
		t.Fatalf("decoded %d of %d", n, len(cards))
	}
}

func readSymbol(grid [25][25]bool) string {
	var data [33]byte
	bit := 0
	for stripe, right := range []int{24, 22, 20, 18, 16, 14, 12, 10, 8, 5, 3, 1} {
		for step := range 25 {
			y := step
			if stripe%2 == 0 {
				y = 24 - step
			}
			for _, x := range []int{right, right - 1} {
				if x == 6 || y == 6 || (x <= 8 && (y <= 8 || y >= 17)) || (x >= 17 && y <= 8) || (x >= 16 && x <= 20 && y >= 16 && y <= 20) {
					continue
				}
				if bit < 264 && grid[y][x] != ((x+y)%2 == 0) {
					data[bit/8] |= 128 >> (bit % 8)
				}
				bit++
			}
		}
	}
	if data[0] != 0x41 || data[1]>>4 != 15 {
		return ""
	}
	var result [31]byte
	for i := range result {
		result[i] = data[i+1]<<4 | data[i+2]>>4
	}
	return string(result[:])
}

func TestReadableDocumentNames(t *testing.T) {
	var p page
	p.fit(12, 32, 10, 126, strings.Repeat("W", 200))
	if !strings.Contains(p.String(), "75 Tz") || !strings.Contains(p.String(), "...)") || strings.Contains(p.String(), strings.Repeat("W", 17)) {
		t.Error("long name lacks a readable scale and ellipsis")
	}
}
