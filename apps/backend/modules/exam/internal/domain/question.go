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
	Picture *Media `json:"picture,omitempty"`
}

// Content is what a pupil reads together with its key.
type Content struct {
	Passage        string   `json:"passage,omitempty"`
	PassagePicture *Media   `json:"passagePicture,omitempty"`
	Text           string   `json:"text"`
	Picture        *Media   `json:"picture,omitempty"`
	Audio          *Media   `json:"audio,omitempty"`
	Options        []Option `json:"options,omitempty"`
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
	for field, x := range map[string]*Media{"passage": c.PassagePicture, "text": c.Picture, "audio": c.Audio} {
		if err := x.clean(field); err != nil {
			return q, err
		}
	}
	var options []Option // nil without options, as it is read back
	right := 0
	for _, o := range c.Options {
		o.Text, o.Match = text(o.Text), line(o.Match)
		if err := o.Picture.clean("options"); err != nil {
			return q, err
		}
		if o.Text == "" && o.Picture == nil {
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
		options = append(options, o)
	}
	c.Options = options
	return q, checkKey(q.Kind, options, right)
}

func checkKey(kind string, options []Option, right int) error {
	switch kind {
	case Choice, Multiple:
		return checkChoice(kind, options, right)
	case Statement:
		if len(options) < 1 || len(options) > 10 {
			return &FieldError{"options", "Isi 1 sampai 10 pernyataan"}
		}
	case Match:
		return checkPairs(options)
	case Short, Essay:
		if len(options) > 0 {
			return &FieldError{"options", "Bentuk soal ini tidak memakai pilihan"}
		}
	default:
		return &FieldError{"kind", "Pilih bentuk soal"}
	}
	return nil
}

func checkChoice(kind string, options []Option, right int) error {
	switch {
	case len(options) < 2 || len(options) > 6:
		return &FieldError{"options", "Isi 2 sampai 6 pilihan"}
	case kind == Choice && right != 1:
		return &FieldError{"options", "Tandai satu jawaban benar"}
	case right == 0:
		return &FieldError{"options", "Tandai jawaban yang benar"}
	case repeats(options, func(o Option) string {
		if o.Picture != nil {
			return o.Text + "\n" + o.Picture.File.String()
		}
		return o.Text
	}):
		return &FieldError{"options", "Ada pilihan yang sama"}
	}
	return nil
}

func checkPairs(options []Option) error {
	switch {
	case len(options) < 2 || len(options) > 10:
		return &FieldError{"options", "Isi 2 sampai 10 pasangan"}
	case slices.ContainsFunc(options, func(o Option) bool { return o.Match == "" }):
		return &FieldError{"options", "Isi pasangan setiap baris"}
	case repeats(options, func(o Option) string { return o.Match }):
		return &FieldError{"options", "Setiap pasangan harus berbeda"}
	}
	return nil
}

func repeats(options []Option, of func(Option) string) bool {
	seen := map[string]bool{}
	for _, o := range options {
		if seen[of(o)] {
			return true
		}
		seen[of(o)] = true
	}
	return false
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
	if s == Blank && HasKey(q.Kind) {
		return s, nil
	}
	n := len(q.Content.Options)
	ok := false
	switch q.Kind {
	case Choice:
		ok = len(s) == 1 && lettersOf(s, n)
	case Multiple:
		letters := []byte(s)
		slices.Sort(letters)
		s, ok = string(letters), len(s) > 0 && lettersOf(s, n) && len(slices.Compact(letters)) == len(s)
	case Statement:
		ok = len(s) == n && strings.Trim(s, "BS"+Blank) == ""
	case Match:
		ok = len(s) == n && lettersOf(strings.ReplaceAll(s, Blank, ""), n)
	}
	if !ok {
		return "", &FieldError{"answer", "Jawaban tidak sesuai dengan pilihan soal"}
	}
	if strings.Trim(s, Blank) == "" {
		return Blank, nil
	}
	return s, nil
}

// lettersOf reports whether s holds nothing but the letters of n options.
func lettersOf(s string, n int) bool {
	return strings.Trim(s, "ABCDEFGHIJ"[:n]) == ""
}
