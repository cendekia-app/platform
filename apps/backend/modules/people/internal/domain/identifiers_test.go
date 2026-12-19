package domain

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// The numbers below are synthetic: they follow the formats and belong to no one.

func TestNationalNumbers(t *testing.T) {
	type check func(raw, location string) (string, *FieldError)
	cases := map[string]struct {
		check check
		raw   string
		want  string // "" means a field error
	}{
		"NISN plain":                 {NISN, "0161234567", "0161234567"},
		"NISN typed with spaces":     {NISN, " 0161 234 567 ", "0161234567"},
		"NISN with no-break spaces":  {NISN, "0161\u00a0234\u00a0567", "0161234567"},
		"NIK with a byte order mark": {NIK, "\ufeff3201010101010001", "3201010101010001"},
		"NISN 9 digits (AC-022)":     {NISN, "016123456", ""},
		"NISN with a letter":         {NISN, "016123456A", ""},
		"NIK with dots and dashes":   {NIK, "3201.0101-0101.0001", "3201010101010001"},
		"NIK 5 digits (AC-022)":      {NIK, "12345", ""},
		"NIP 18 digits":              {NIP, "198001012005011001", "198001012005011001"},
		"NIP 17 digits (AC-054)":     {NIP, "19800101200501100", ""},
		"NUPTK 16 digits":            {NUPTK, "1234567890123456", "1234567890123456"},
		"NUPTK 15 digits (AC-054)":   {NUPTK, "123456789012345", ""},
		"NIS with slash and dash":    {NIS, " 2024/07-001 ", "2024/07-001"},
		"NIS with a space (AC-022)":  {NIS, "A B", ""},
		"NIS 21 characters":          {NIS, strings.Repeat("1", 21), ""},
		"NIS empty":                  {NIS, "  ", ""},
		"NPSN digits":                {NPSN, "20212345", "20212345"},
		"NPSN capitals":              {NPSN, "P9912345", "P9912345"},
		"NPSN 7 characters":          {NPSN, "2021234", ""},
		"NPSN lowercase":             {NPSN, "p9912345", ""},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			got, ferr := c.check(c.raw, "body.field")
			if c.want == "" {
				if ferr == nil {
					t.Fatalf("got %q, want a field error", got)
				}
				if ferr.Location != "body.field" {
					t.Errorf("location = %q", ferr.Location)
				}
				if v := strings.TrimSpace(c.raw); v != "" && strings.Contains(ferr.Message, v) {
					t.Errorf("message %q echoes the value", ferr.Message)
				}
				return
			}
			if ferr != nil || got != c.want {
				t.Fatalf("got %q, %v; want %q", got, ferr, c.want)
			}
		})
	}
}

func TestMaskNIK(t *testing.T) {
	if got := MaskNIK("3201010101010001"); got != "************0001" {
		t.Errorf("MaskNIK = %q", got)
	}
	if got := MaskNIK("123"); got != "" {
		t.Errorf("MaskNIK of a short value = %q, want empty", got)
	}
}

func TestNameKey(t *testing.T) {
	for in, want := range map[string]string{
		" Siti  AMINAH ":   "siti aminah",
		"siti aminah":      "siti aminah",
		"Ahmad\tFauzi\n":   "ahmad fauzi",
		"Nur. Rizky Akbar": "nur. rizky akbar",
	} {
		if got := NameKey(in); got != want {
			t.Errorf("NameKey(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestCleanText(t *testing.T) {
	if v, ok := CleanText(" Jl. Melati 1\nRT 02 ", true); !ok || v != "Jl. Melati 1\nRT 02" {
		t.Errorf("address = %q, %v", v, ok)
	}
	if _, ok := CleanText("Jl. Melati\n1", false); ok {
		t.Error("line break accepted in a one-line field")
	}
	if _, ok := CleanText("Jl.\x00Melati", true); ok {
		t.Error("NUL accepted")
	}
}

func TestValidationErrorListsEveryField(t *testing.T) {
	var f fields
	f.add(nil)
	if f.err() != nil {
		t.Fatal("no field errors gave an error")
	}
	f.add(&FieldError{Location: "body.nisn", Message: "x"})
	f.add(&FieldError{Location: "body.nik", Message: "y"})
	var verr *ValidationError
	if !errors.As(f.err(), &verr) || len(verr.Fields) != 2 {
		t.Fatalf("err = %v", f.err())
	}
}

func TestNewPossibleDuplicateKeepsFive(t *testing.T) {
	if NewPossibleDuplicate(nil) != nil {
		t.Error("no candidates gave an error")
	}
	ids := make([]value.ID, 7)
	var dup *PossibleDuplicateError
	if !errors.As(NewPossibleDuplicate(ids), &dup) || len(dup.CandidateIDs) != MaxDuplicateCandidates {
		t.Fatalf("got %+v", dup)
	}
}

func TestDayOfUsesJakarta(t *testing.T) {
	// 17:30 UTC on 31 December is already 1 January in Jakarta.
	got := value.DayOf(time.Date(2026, 12, 31, 17, 30, 0, 0, time.UTC))
	if got.String() != "2027-01-01" {
		t.Errorf("DayOf = %s, want 2027-01-01", got)
	}
	d, ferr := ParseDay(value.Date{}, "body.birthDate")
	if ferr == nil {
		t.Errorf("a missing date parsed as %s", d)
	}
}
