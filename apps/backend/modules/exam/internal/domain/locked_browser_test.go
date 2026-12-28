package domain

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"slices"
	"strings"
	"testing"
)

func unpack(t *testing.T, data []byte) []byte {
	t.Helper()
	r, err := gzip.NewReader(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	out, err := io.ReadAll(r)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func TestLockedBrowserFile(t *testing.T) {
	b := LockedBrowser{Portal: "https://sekolah.example"}
	file, err := b.File()
	if err != nil {
		t.Fatal(err)
	}
	inner, plain := bytes.CutPrefix(unpack(t, file), []byte("plnd"))
	if !plain {
		t.Fatal("the file does not say that it is not encrypted")
	}
	list := string(unpack(t, inner))
	for _, want := range []string{"<key>startURL</key><string>https://sekolah.example/my-children</string>", "<key>allowQuit</key><false/>", "<key>browserWindowWebView</key><integer>3</integer>"} {
		if !strings.Contains(list, want) {
			t.Errorf("%s is missing in %s", want, list)
		}
	}
}

// The key by another road: the JSON encoder of the standard library also sorts names and writes no spaces.
func TestLockedBrowserKey(t *testing.T) {
	b := LockedBrowser{Portal: "https://sekolah.example"}
	all, names := map[string]any{}, make([]string, 0, len(b.settings()))
	for _, s := range b.settings() {
		all[s.key] = s.value
		names = append(names, s.key)
	}
	if !slices.IsSortedFunc(names, func(a, b string) int { return strings.Compare(strings.ToLower(a), strings.ToLower(b)) }) {
		t.Errorf("without case the order is another one: %v", names)
	}
	text, err := json.Marshal(all)
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(text)
	if want := hex.EncodeToString(sum[:]); b.Key() != want {
		t.Errorf("key %s, want %s", b.Key(), want)
	}
}

func TestLockedBrowserProof(t *testing.T) {
	b := LockedBrowser{Portal: "https://sekolah.example"}
	page := b.Room("murid", "ujian")
	proof := hash(page + b.Key())
	if !b.Proves(page, strings.ToUpper(proof)) {
		t.Error("refuses the right proof")
	}
	for name, wrong := range map[string]bool{
		"nothing":       b.Proves(page, ""),
		"another exam":  b.Proves(b.Room("murid", "lain"), proof),
		"other setting": LockedBrowser{Portal: "https://lain.example"}.Proves(page, proof),
	} {
		if wrong {
			t.Errorf("accepts %s", name)
		}
	}
}
