package domain

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/ecdh"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/hkdf"
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"testing"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

func TestDeviceProvesItsKey(t *testing.T) {
	t.Parallel()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	public, err := key.PublicKey.Bytes()
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256([]byte("cendekia-exam-1\nanswer\nx\nA"))
	r, s, err := ecdsa.Sign(rand.Reader, key, sum[:])
	if err != nil {
		t.Fatal(err)
	}
	signature := append(r.FillBytes(make([]byte, 32)), s.FillBytes(make([]byte, 32))...)
	id, err := Device{public, signature}.Prove("answer", "x", "A")
	if err != nil || id == (value.ID{}) || id.Version() != 8 {
		t.Fatalf("a right signature gives %v, %v", id, err)
	}
	for name, x := range map[string]func() (value.ID, error){
		"another answer": func() (value.ID, error) { return Device{public, signature}.Prove("answer", "x", "B") },
		"a cut signature": func() (value.ID, error) {
			return Device{public, signature[:63]}.Prove("answer", "x", "A")
		},
		"no key": func() (value.ID, error) { return Device{nil, signature}.Prove("answer", "x", "A") },
	} {
		if _, err := x(); !errors.Is(err, ErrDevice) {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func TestSealOpensOnlyForItsKey(t *testing.T) {
	t.Parallel()
	open := func(key *ecdh.PrivateKey, x Sealed, about string) (string, error) {
		theirs, err := ecdh.P256().NewPublicKey(x.Key)
		if err != nil {
			t.Fatal(err)
		}
		shared, err := key.ECDH(theirs)
		if err != nil {
			t.Fatal(err)
		}
		secret, err := hkdf.Key(sha256.New, shared, nil, "cendekia-exam-seal-1", 32)
		if err != nil {
			t.Fatal(err)
		}
		block, err := aes.NewCipher(secret)
		if err != nil {
			t.Fatal(err)
		}
		box, err := cipher.NewGCMWithRandomNonce(block)
		if err != nil {
			t.Fatal(err)
		}
		plain, err := box.Open(nil, nil, x.Data, []byte(about))
		return string(plain), err //nolint:wrapcheck // The test only asks whether there is one.
	}
	mine, _ := ecdh.P256().GenerateKey(rand.Reader)
	other, _ := ecdh.P256().GenerateKey(rand.Reader)
	x, err := Seal([]byte("soal"), mine.PublicKey().Bytes(), "ujian 1")
	if err != nil {
		t.Fatal(err)
	}
	if got, err := open(mine, x, "ujian 1"); err != nil || got != "soal" {
		t.Errorf("opened %q, %v", got, err)
	}
	if _, err := open(other, x, "ujian 1"); err == nil {
		t.Error("another key opened it")
	}
	if _, err := open(mine, x, "ujian 2"); err == nil {
		t.Error("it opened as another exam")
	}
	if _, err := Seal(nil, []byte("no key"), ""); !errors.Is(err, ErrDevice) {
		t.Errorf("sealed for nobody: %v", err)
	}
}

func TestNewFile(t *testing.T) {
	t.Parallel()
	for start, want := range map[string]string{
		"\x89PNG\r\n\x1a\n....": "image/png", "\xff\xd8\xff\xe0": "image/jpeg", "RIFF\x01\x02\x03\x04WEBPVP8 ": "image/webp",
		"RIFF\x01\x02\x03\x04WAVEfmt ": "audio/wave", "ID3\x04": "audio/mpeg", "\x00\x00\x00 ftypM4A ....": "audio/mp4", "OggS\x00\x02": "application/ogg",
		"<svg onload=alert(1)>": "", "<html>": "", "%PDF-1.7": "", "GIF89a": "", "\x00\x00\x00 ftypheic": "", "": "",
	} {
		got, err := NewFile([]byte(start))
		if got.Type != want || (err == nil) != (want != "") {
			t.Errorf("%q is %q, %v; want %q", start, got.Type, err, want)
		}
	}
	if _, err := NewFile(append([]byte("\x89PNG\r\n\x1a\n"), make([]byte, MostPicture)...)); err == nil {
		t.Error("took a picture over the limit")
	}
}

func TestQuestionWithPictures(t *testing.T) {
	t.Parallel()
	one, two := &Media{File: value.NewID(), Alt: "  Segitiga  siku-siku "}, &Media{File: value.NewID(), Alt: "Persegi"}
	ask := func(options ...Option) (Question, error) {
		return Question{Grade: "7", Topic: "Bangun datar", Kind: Choice, Content: Content{Text: "Mana segitiga?", Picture: one, Options: options}}.Clean()
	}
	q, err := ask(Option{Picture: one, Correct: true}, Option{Picture: two})
	if err != nil || q.Content.Picture.Alt != "Segitiga siku-siku" {
		t.Fatalf("options of pictures alone: %v, %v", q.Content.Picture, err)
	}
	if err := q.Content.CheckFiles(map[value.ID]string{one.File: "image/png", two.File: "image/webp"}); err != nil {
		t.Error(err)
	}
	if q.Content.CheckFiles(map[value.ID]string{one.File: "image/png"}) == nil || q.Content.CheckFiles(map[value.ID]string{one.File: "audio/mpeg", two.File: "image/png"}) == nil {
		t.Error("took a missing file, or a sound for a picture")
	}
	if _, err := ask(Option{Picture: one, Correct: true}, Option{Picture: one}); err == nil {
		t.Error("took the same picture twice")
	}
	if _, err := ask(Option{Picture: &Media{File: two.File}, Correct: true}, Option{Text: "x"}); err == nil {
		t.Error("took a picture without words")
	}
}
