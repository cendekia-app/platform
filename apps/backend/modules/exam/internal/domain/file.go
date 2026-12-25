package domain

import (
	"bytes"
	"strings"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// Media shows a picture or plays a sound at one place of a question. Alt says in words what it holds.
type Media struct {
	File value.ID `json:"file"`
	Alt  string   `json:"alt"`
}

// File is a picture or a sound of a question. It never changes: another picture is another file.
type File struct {
	ID    value.ID
	Type  string
	Bytes []byte
}

// The browser makes a picture small before it sends it, so these limits only stop what goes around it.
const (
	MostPicture = 1 << 20
	MostSound   = 4 << 20
)

const pictures = "image/"

// signatures are the first bytes of what a browser can show or play; a question mark stands for any byte.
var signatures = []struct{ kind, start string }{
	{"image/png", "\x89PNG\r\n\x1a\n"},
	{"image/jpeg", "\xff\xd8\xff"},
	{"image/webp", "RIFF????WEBPVP"},
	{"audio/wave", "RIFF????WAVE"},
	{"audio/mpeg", "ID3"},
	{"audio/mpeg", "\xff\xfb"}, // MP3 without a tag in front
	{"audio/mpeg", "\xff\xf3"},
	{"audio/mpeg", "\xff\xf2"},
	{"audio/mp4", "????ftypM4A"},
	{"audio/mp4", "????ftypmp42"},
	{"audio/mp4", "????ftypisom"},
	{"application/ogg", "OggS\x00"},
}

func starts(data []byte, with string) bool {
	if len(data) < len(with) {
		return false
	}
	seen := bytes.Clone(data[:len(with)])
	for i := range seen {
		if with[i] == '?' {
			seen[i] = '?'
		}
	}
	return string(seen) == with
}

// NewFile looks at the bytes, never at what the sender calls them.
func NewFile(data []byte) (File, error) {
	for _, x := range signatures {
		if !starts(data, x.start) {
			continue
		}
		most := MostSound
		if strings.HasPrefix(x.kind, pictures) {
			most = MostPicture
		}
		if len(data) > most {
			return File{}, &FieldError{"body.data", "File terlalu besar. Gambar paling besar 1 MB, suara 4 MB"}
		}
		return File{Type: x.kind, Bytes: data}, nil
	}
	return File{}, &FieldError{"body.data", "Pakai gambar PNG, JPG atau WebP, atau suara MP3, M4A, OGG atau WAV"}
}

// Files lists what the question shows and plays, with whether a picture is wanted there.
func (c Content) Files() map[value.ID]bool {
	out := map[value.ID]bool{}
	for _, x := range append([]*Media{c.PassagePicture, c.Picture}, optionPictures(c.Options)...) {
		if x != nil {
			out[x.File] = true
		}
	}
	if c.Audio != nil {
		out[c.Audio.File] = false
	}
	return out
}

func optionPictures(options []Option) []*Media {
	out := make([]*Media, len(options))
	for i, o := range options {
		out[i] = o.Picture
	}
	return out
}

// CheckFiles refuses a question with a file that is not there or of the wrong sort. Types are those of the files found.
func (c Content) CheckFiles(types map[value.ID]string) error {
	for id, picture := range c.Files() {
		if kind, ok := types[id]; !ok || strings.HasPrefix(kind, pictures) != picture {
			return &FieldError{"text", "Gambar atau suara soal ini tidak ditemukan. Unggah lagi"}
		}
	}
	return nil
}

func (x *Media) clean(field string) error {
	if x == nil {
		return nil
	}
	if x.Alt = line(x.Alt); x.Alt == "" {
		return &FieldError{field, "Tulis isi gambar atau suara dengan kata-kata"}
	}
	return nil
}
