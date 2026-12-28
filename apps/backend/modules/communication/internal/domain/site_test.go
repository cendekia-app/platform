package domain

import (
	"bytes"
	"errors"
	"image"
	"image/jpeg"
	"strings"
	"testing"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

func TestNamesOfPupilsAreFound(t *testing.T) {
	t.Parallel()
	aisyah, numan, one := value.NewID(), value.NewID(), value.NewID()
	pupils := map[value.ID]string{aisyah: "Aisyah Putri", numan: "Muhammad Nu'man", one: "Bintang"}
	for text, want := range map[string]int{
		"Selamat kepada AISYAH  putri, juara satu.": 1,
		"Juara: Muhammad Nu’man (7A)":               1,
		"muhammad numan":                            1,
		"Aisyah Putriana dan Siti Aisyah":           0,
		"Bintang kelas bulan ini":                   0,
		"aisyah\nputri dan Muhammad Nu'man":         2,
		"":                                          0,
	} {
		if got := NamedIn(text, pupils); len(got) != want {
			t.Errorf("%q names %d pupils, want %d", text, len(got), want)
		}
	}
}

func TestPagesAreChecked(t *testing.T) {
	t.Parallel()
	good := SitePage{Slug: "visi-misi", Title: " Visi  dan misi ", Body: "Baris satu\r\n\r\n- butir\x00"}
	clean, err := good.Clean()
	if err != nil || clean.Title != "Visi dan misi" || strings.ContainsAny(clean.Body, "\r\x00") {
		t.Errorf("%+v %v", clean, err)
	}
	for _, p := range []SitePage{{Slug: "berita", Title: "x"}, {Slug: "Visi", Title: "x"}, {Slug: "a--b", Title: "x"}, {Slug: "a", Title: " "}, {Slug: "a", Title: "x", Body: strings.Repeat("a", 10_001)}} {
		if _, err := p.Clean(); err == nil {
			t.Errorf("%q %q is accepted", p.Slug, p.Title)
		}
	}
	for _, address := range []string{"ab", "-abc", "a b c", strings.Repeat("a", 41), "sekolah.id"} {
		if _, err := (Site{Address: address}).Clean(); err == nil {
			t.Errorf("address %q is accepted", address)
		}
	}
}

func TestAPhotoIsDrawnAgain(t *testing.T) {
	t.Parallel()
	var plain bytes.Buffer
	if err := jpeg.Encode(&plain, image.NewRGBA(image.Rect(0, 0, 40, 30)), nil); err != nil {
		t.Fatal(err)
	}
	// An APP1 segment, where cameras keep the place and the time.
	secret := []byte("Exif\x00\x00GPS -6.2,106.8")
	marked := append([]byte{0xff, 0xd8, 0xff, 0xe1, 0, byte(len(secret) + 2)}, secret...)
	marked = append(marked, plain.Bytes()[2:]...)
	drawn, w, h, err := Redraw(marked)
	if err != nil || w != 40 || h != 30 || bytes.Contains(drawn, []byte("GPS")) {
		t.Errorf("%dx%d %v, the place is still there: %t", w, h, err, bytes.Contains(drawn, []byte("GPS")))
	}
	for name, data := range map[string][]byte{"empty": nil, "text": []byte("<svg onload=alert(1)>"), "too large": bytes.Repeat([]byte{1}, maxPhoto+1), "cut off": marked[:60]} {
		if _, _, _, err := Redraw(data); !errors.Is(err, ErrPhoto) {
			t.Errorf("%s: %v", name, err)
		}
	}
}
