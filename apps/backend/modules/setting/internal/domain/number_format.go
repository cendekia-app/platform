// Package domain holds setting's rules that need no database: the number format grammar and its expansion.
package domain

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// ErrInvalidFormat wraps every reason a number format is refused; the wrapped message names the rule in Indonesian.
var ErrInvalidFormat = errors.New("invalid number format")

// Reset is how often a series' sequence starts over.
type Reset string

// The reset periods of a series.
const (
	Yearly  Reset = "yearly"
	Monthly Reset = "monthly"
	Never   Reset = "never"
)

// Valid reports whether r is one of the three reset periods.
func (r Reset) Valid() bool { return r == Yearly || r == Monthly || r == Never }

const (
	// MaxNumberLen is the longest number a series may issue (issued_number.number).
	MaxNumberLen = 40
	// MaxSeq is the largest sequence a series can start at or reach (9 digits, as the contract allows).
	MaxSeq                     = 999_999_999
	minFormatLen, maxFormatLen = 6, 60
)

// FormatError is a refused format with the rule it broke, in Indonesian, safe to show next to the field.
type FormatError struct{ Rule string }

func (e *FormatError) Error() string { return "invalid number format: " + e.Rule }

// Is makes every FormatError match ErrInvalidFormat.
func (e *FormatError) Is(target error) bool { return target == ErrInvalidFormat }

func invalid(format string, args ...any) error {
	return &FormatError{Rule: fmt.Sprintf(format, args...)}
}

// Invalid is the error for a number series setting outside the format grammar, such as a start beyond MaxSeq.
func Invalid(rule string) error { return &FormatError{Rule: rule} }

// token is one piece of a parsed format: literal text, or a token with its width.
type token struct {
	kind  string // "lit", "YYYY", "YY", "MM", "ROM", "SEQ"
	text  string
	width int
}

// braceToken parses the name between { and }.
func braceToken(name string) (token, error) {
	switch {
	case name == "YYYY" || name == "YY" || name == "MM" || name == "ROM":
		return token{kind: name}, nil
	case strings.HasPrefix(name, "SEQ:"):
		n, err := strconv.Atoi(name[4:])
		if err != nil || len(name) != 5 || n < 1 || n > 9 {
			return token{}, invalid("{SEQ:n} memakai n dari 1 sampai 9")
		}
		return token{kind: "SEQ", width: n}, nil
	default:
		return token{}, invalid("bagian {%s} tidak dikenal", name)
	}
}

func isLiteral(c byte) bool {
	return c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '/' || c == '.' || c == '-'
}

func parse(format string) ([]token, error) {
	var out []token
	for i := 0; i < len(format); {
		c := format[i]
		switch {
		case c == '{':
			end := strings.IndexByte(format[i:], '}')
			if end < 0 {
				return nil, invalid("tanda { harus ditutup dengan }")
			}
			t, err := braceToken(format[i+1 : i+end])
			if err != nil {
				return nil, err
			}
			out = append(out, t)
			i += end + 1
		case isLiteral(c):
			out = append(out, token{kind: "lit", text: string(c)})
			i++
		default:
			return nil, invalid("karakter %q tidak boleh dipakai; pakai huruf besar, angka, / . -", string(c))
		}
	}
	return out, nil
}

// shape counts the tokens of a format and the longest number it can print.
type shape struct{ seqs, year, month, longest int }

func measure(toks []token) shape {
	var s shape
	for _, t := range toks {
		switch t.kind {
		case "SEQ":
			s.seqs++
			s.longest += max(t.width, 9) // a larger sequence prints in full
		case "YYYY":
			s.year++
			s.longest += 4
		case "YY":
			s.year++
			s.longest += 2
		case "MM":
			s.month++
			s.longest += 2
		case "ROM":
			s.month++
			s.longest += 4 // VIII
		default:
			s.longest++
		}
	}
	return s
}

// ValidateFormat applies the grammar of spec 0010 (FR-019): one {SEQ:n}, a period token fitting the reset period, and
// numbers that never pass MaxNumberLen. The error wraps ErrInvalidFormat.
func ValidateFormat(format string, reset Reset) error {
	if !reset.Valid() {
		return invalid("periode reset tidak dikenal")
	}
	if len(format) < minFormatLen || len(format) > maxFormatLen {
		return invalid("format harus %d sampai %d karakter", minFormatLen, maxFormatLen)
	}
	toks, err := parse(format)
	if err != nil {
		return err
	}
	s := measure(toks)
	switch {
	case s.seqs != 1:
		return invalid("format harus memuat tepat satu {SEQ:n}")
	case reset == Yearly && s.year == 0:
		return invalid("seri tahunan harus memuat {YYYY} atau {YY}")
	case reset == Monthly && (s.year == 0 || s.month == 0):
		return invalid("seri bulanan harus memuat tahun ({YYYY} atau {YY}) dan bulan ({MM} atau {ROM})")
	case s.longest > MaxNumberLen:
		return invalid("nomor bisa lebih dari %d karakter", MaxNumberLen)
	}
	return nil
}

var romans = [...]string{"I", "II", "III", "IV", "V", "VI", "VII", "VIII", "IX", "X", "XI", "XII"}

// Expand fills a valid format with the sequence and the document's school day. It does not validate.
func Expand(format string, seq int64, on value.Date) string {
	toks, _ := parse(format)
	t := on.MidnightUTC()
	var b strings.Builder
	for _, k := range toks {
		switch k.kind {
		case "YYYY":
			fmt.Fprintf(&b, "%04d", t.Year())
		case "YY":
			fmt.Fprintf(&b, "%02d", t.Year()%100)
		case "MM":
			fmt.Fprintf(&b, "%02d", int(t.Month()))
		case "ROM":
			b.WriteString(romans[t.Month()-1])
		case "SEQ":
			fmt.Fprintf(&b, "%0*d", k.width, seq)
		default:
			b.WriteString(k.text)
		}
	}
	return b.String()
}

// PeriodKey is the period a document's school day falls in: "2027", "2027-01" or "all".
func PeriodKey(r Reset, on value.Date) string {
	t := on.MidnightUTC()
	switch r {
	case Yearly:
		return fmt.Sprintf("%04d", t.Year())
	case Monthly:
		return fmt.Sprintf("%04d-%02d", t.Year(), int(t.Month()))
	case Never:
		return "all"
	}
	return "all"
}
