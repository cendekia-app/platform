package domain

import (
	"slices"
	"strings"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// Kinds of question. The first four have a key; a teacher marks the last two.
const (
	Choice    = "choice"
	Multiple  = "multiple"
	Statement = "statement"
	Match     = "match"
	Short     = "short"
	Essay     = "essay"
)

// Option is one line under a question: an answer to choose, a statement to judge, or the left side of a pair.
// Correct marks the key of the first two uses; Match is the right side of a pair.
type Option struct {
	Text    string `json:"text"`
	Correct bool   `json:"correct,omitempty"`
	Match   string `json:"match,omitempty"`
}

// Content is what a pupil reads together with its key.
type Content struct {
	Passage string   `json:"passage,omitempty"`
	Text    string   `json:"text"`
	Options []Option `json:"options,omitempty"`
	// Guide is the answer of a short question, how to mark an essay, or why the key is right.
	Guide string `json:"guide,omitempty"`
}

type Question struct {
	ID, Author, Subject     value.ID
	Grade, Topic, Indicator string
	Kind                    string
	Content                 Content
	Shared, Archived        bool
	CreatedAt               time.Time
	Version                 int32
}

// HasKey reports whether answers are marked without a teacher.
func HasKey(kind string) bool { return kind != Short && kind != Essay }

func line(s string) string { return strings.Join(strings.Fields(s), " ") }

func text(s string) string { return strings.TrimSpace(strings.ReplaceAll(s, "\r\n", "\n")) }

// Clean trims a question and refuses one that cannot be asked or marked.
func (q Question) Clean() (Question, error) {
	q.Grade, q.Topic, q.Indicator = line(q.Grade), line(q.Topic), line(q.Indicator)
	c := &q.Content
	c.Passage, c.Text, c.Guide = text(c.Passage), text(c.Text), text(c.Guide)
	if q.Grade == "" || q.Topic == "" {
		return q, &FieldError{"topic", "Isi tingkat dan materi soal"}
	}
	if c.Text == "" {
		return q, &FieldError{"text", "Isi pertanyaannya"}
	}
	options := make([]Option, len(c.Options))
	right := 0
	for i, o := range c.Options {
		o.Text, o.Match = text(o.Text), line(o.Match)
		if o.Text == "" {
			return q, &FieldError{"options", "Isi setiap pilihan atau pernyataan"}
		}
		if q.Kind != Match {
			o.Match = ""
		} else {
			o.Correct = false
		}
		if o.Correct {
			right++
		}
		options[i] = o
	}
	c.Options = options
	return q, checkKey(q.Kind, options, right)
}

func checkKey(kind string, options []Option, right int) error {
	n := len(options)
	switch kind {
	case Choice, Multiple:
		if n < 2 || n > 6 {
			return &FieldError{"options", "Isi 2 sampai 6 pilihan"}
		}
		if kind == Choice && right != 1 {
			return &FieldError{"options", "Tandai satu jawaban benar"}
		}
		if right == 0 {
			return &FieldError{"options", "Tandai jawaban yang benar"}
		}
		for i, o := range options {
			if slices.ContainsFunc(options[:i], func(p Option) bool { return p.Text == o.Text }) {
				return &FieldError{"options", "Ada pilihan yang sama"}
			}
		}
	case Statement:
		if n < 1 || n > 10 {
			return &FieldError{"options", "Isi 1 sampai 10 pernyataan"}
		}
	case Match:
		if n < 2 || n > 10 {
			return &FieldError{"options", "Isi 2 sampai 10 pasangan"}
		}
		for i, o := range options {
			if o.Match == "" {
				return &FieldError{"options", "Isi pasangan setiap baris"}
			}
			if slices.ContainsFunc(options[:i], func(p Option) bool { return p.Match == o.Match }) {
				return &FieldError{"options", "Setiap pasangan harus berbeda"}
			}
		}
	case Short, Essay:
		if n > 0 {
			return &FieldError{"options", "Bentuk soal ini tidak memakai pilihan"}
		}
	default:
		return &FieldError{"kind", "Pilih bentuk soal"}
	}
	return nil
}

// Matches lists the right sides of the pairs as they are printed: in alphabetical order, so that the page does not
// give the pairs away.
func (c Content) Matches() []string {
	out := make([]string, len(c.Options))
	for i, o := range c.Options {
		out[i] = o.Match
	}
	slices.Sort(out)
	return out
}

func letter(i int) byte { return "ABCDEFGHIJ"[i] }

// Key is the right answer in the letters of the paper: "B", "AC", "BSB" for true and false statements, or the letter
// of the right side for each pair. It is empty for kinds without a key.
func (q Question) Key() string {
	var out []byte
	matches := q.Content.Matches()
	for i, o := range q.Content.Options {
		switch q.Kind {
		case Choice, Multiple:
			if o.Correct {
				out = append(out, letter(i))
			}
		case Statement:
			if o.Correct {
				out = append(out, 'B')
			} else {
				out = append(out, 'S')
			}
		case Match:
			out = append(out, letter(slices.Index(matches, o.Match)))
		}
	}
	return string(out)
}

// Blank is an answer a pupil left open.
const Blank = "-"

// ReadAnswer brings a typed answer to the form of the key and refuses one that the question does not have.
func (q Question) ReadAnswer(typed string) (string, error) {
	s := strings.ToUpper(strings.Join(strings.Fields(strings.ReplaceAll(typed, ",", " ")), ""))
	bad := &FieldError{"answer", "Jawaban tidak sesuai dengan pilihan soal"}
	if s == Blank {
		return s, nil
	}
	n := len(q.Content.Options)
	last := letter(max(n, 1) - 1)
	in := func(b byte) bool { return b >= 'A' && b <= last }
	switch q.Kind {
	case Choice:
		if len(s) != 1 || !in(s[0]) {
			return "", bad
		}
	case Multiple:
		letters := []byte(s)
		slices.Sort(letters)
		if len(s) == 0 || !in(letters[0]) || !in(letters[len(letters)-1]) || len(slices.Compact(letters)) != len(s) {
			return "", bad
		}
		return string(letters), nil
	case Statement, Match:
		if len(s) != n {
			return "", bad
		}
		for i := range len(s) {
			ok := s[i] == Blank[0] || q.Kind == Match && in(s[i]) || q.Kind == Statement && (s[i] == 'B' || s[i] == 'S')
			if !ok {
				return "", bad
			}
		}
		if strings.Trim(s, Blank) == "" {
			return Blank, nil
		}
	default:
		return "", bad
	}
	return s, nil
}
