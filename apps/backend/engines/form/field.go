// Package form describes questions that are data and checks the answers people give to them. A module owns its questions;
// this package only knows how each kind of answer is written.
package form

import (
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// Kind is how an answer is written and checked.
type Kind string

const (
	Line   Kind = "line"   // one line of text
	Text   Kind = "text"   // text of several lines
	Number Kind = "number" // a whole number from Min to Max
	Date   Kind = "date"
	Pick   Kind = "choice" // the key of one of Choices
	Digits Kind = "digits" // Min to Max digits, such as a NIK
	Phone  Kind = "phone"
)

// Choice is one answer to pick. The key never changes meaning.
type Choice struct{ Key, Label, LabelEN string }

// Field is one question. Min and Max bound a number, or the length of a text or of digits.
type Field struct {
	Key            string
	Kind           Kind
	Label, LabelEN string
	Choices        []Choice
	Min, Max       int
	// Hint explains the question below it. Required refuses a part without an answer. Only questions a school wrote itself use them.
	Hint     string
	Required bool
}

// Part is a group of questions answered and kept together. A sensitive part has permissions of its own.
type Part struct {
	Key, Label, LabelEN string
	Sensitive           bool
	Fields              []Field
}

// Option returns one answer to pick with its text in Indonesian and English.
func Option(key, id, en string) Choice { return Choice{Key: key, Label: id, LabelEN: en} }

// LineField asks for one line of at most 120 letters.
func LineField(key, id, en string) Field {
	return Field{Key: key, Kind: Line, Label: id, LabelEN: en, Max: 120}
}

// TextField asks for several lines, at most 1,000 letters.
func TextField(key, id, en string) Field {
	return Field{Key: key, Kind: Text, Label: id, LabelEN: en, Max: 1000}
}

func NumberField(key, id, en string, low, high int) Field {
	return Field{Key: key, Kind: Number, Label: id, LabelEN: en, Min: low, Max: high}
}

func DigitsField(key, id, en string, low, high int) Field {
	return Field{Key: key, Kind: Digits, Label: id, LabelEN: en, Min: low, Max: high}
}

func PickField(key, id, en string, choices ...Choice) Field {
	return Field{Key: key, Kind: Pick, Label: id, LabelEN: en, Choices: choices}
}

func DateField(key, id, en string) Field {
	return Field{Key: key, Kind: Date, Label: id, LabelEN: en}
}

func YesNoField(key, id, en string) Field {
	return PickField(key, id, en, Option("yes", "Ya", "Yes"), Option("no", "Tidak", "No"))
}

// Problem is one answer that breaks a rule. Field is empty when the part does not know a question. It never quotes the answer.
type Problem struct{ Field, Message string }

// Find returns a question of the part.
func (p Part) Find(key string) (Field, bool) {
	i := slices.IndexFunc(p.Fields, func(f Field) bool { return f.Key == key })
	if i < 0 {
		return Field{}, false
	}
	return p.Fields[i], true
}

// Clean checks answers against the part and returns them as they are kept, without the empty ones.
func (p Part) Clean(answers map[string]string) (map[string]string, []Problem) {
	out := map[string]string{}
	var problems []Problem
	known := 0
	for _, f := range p.Fields {
		raw, asked := answers[f.Key]
		if asked {
			known++
		}
		clean, message := f.clean(raw)
		if clean == "" && message == "" && f.Required {
			message = "Wajib diisi"
		}
		if message != "" {
			problems = append(problems, Problem{f.Key, message})
		} else if clean != "" {
			out[f.Key] = clean
		}
	}
	if known != len(answers) {
		problems = append(problems, Problem{"", "Ada isian yang tidak dikenal"})
	}
	if len(problems) > 0 {
		return nil, problems
	}
	return out, nil
}

var (
	onlyDigits  = regexp.MustCompile(`^[0-9]+$`)
	phoneNumber = regexp.MustCompile(`^\+[1-9][0-9]{7,14}$`)
)

// clean returns the answer as it is kept, or what is wrong with it.
func (f Field) clean(raw string) (answer, message string) {
	s, ok := CleanText(raw, f.Kind == Text)
	if !ok {
		return "", "Hapus karakter yang tidak bisa dibaca"
	}
	if s == "" {
		return "", ""
	}
	switch f.Kind {
	case Number:
		return f.cleanNumber(s)
	case Date:
		d, err := value.ParseDate(s)
		if err != nil {
			return "", "Isi tanggal yang benar"
		}
		return d.String(), ""
	case Pick:
		if !slices.ContainsFunc(f.Choices, func(c Choice) bool { return c.Key == s }) {
			return "", "Pilih salah satu jawaban"
		}
	case Digits:
		return f.cleanDigits(StripSeparators(s))
	case Phone:
		if s = StripSeparators(s); !phoneNumber.MatchString(s) {
			return "", "Isi nomor HP yang benar, misalnya +6281234567890"
		}
	case Line, Text:
		if len([]rune(s)) > f.Max {
			return "", "Paling banyak " + strconv.Itoa(f.Max) + " huruf"
		}
	}
	return s, ""
}

func (f Field) cleanNumber(s string) (answer, message string) {
	n, err := strconv.Atoi(s)
	if err != nil || n < f.Min || n > f.Max {
		return "", "Isi angka " + strconv.Itoa(f.Min) + " sampai " + strconv.Itoa(f.Max)
	}
	return strconv.Itoa(n), ""
}

func (f Field) cleanDigits(s string) (answer, message string) {
	if onlyDigits.MatchString(s) && len(s) >= f.Min && len(s) <= f.Max {
		return s, ""
	}
	if f.Min == f.Max {
		return "", "Isi " + strconv.Itoa(f.Min) + " angka"
	}
	return "", "Isi " + strconv.Itoa(f.Min) + " sampai " + strconv.Itoa(f.Max) + " angka"
}

// StripSeparators removes what core's /[\s.-]/g removes: JavaScript's \s is
// Unicode white space (non-breaking spaces included) plus the byte order mark.
func StripSeparators(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsSpace(r) || r == '\ufeff' || r == '.' || r == '-' {
			return -1
		}
		return r
	}, s)
}

// CleanText trims a free-text field and reports whether it holds a control
// character other than the line breaks an address may carry.
func CleanText(raw string, allowLineBreaks bool) (string, bool) {
	v := strings.TrimSpace(raw)
	for _, r := range v {
		if allowLineBreaks && (r == '\n' || r == '\t') {
			continue
		}
		if unicode.IsControl(r) {
			return "", false
		}
	}
	return v, true
}

// Lines writes the answers out as "question: answer" in the order of the part, for a copy that people read. A 16-digit number such as a
// NIK leaves with its last four digits only.
func (p Part) Lines(answers map[string]string) []string {
	out := []string{}
	for _, f := range p.Fields {
		answer := answers[f.Key]
		if answer == "" {
			continue
		}
		if i := slices.IndexFunc(f.Choices, func(c Choice) bool { return c.Key == answer }); i >= 0 {
			answer = f.Choices[i].Label
		}
		if f.Kind == Digits && f.Max == 16 && len(answer) == 16 {
			answer = strings.Repeat("*", 12) + answer[12:]
		}
		out = append(out, f.Label+": "+answer)
	}
	return out
}
