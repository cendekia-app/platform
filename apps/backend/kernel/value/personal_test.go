package value

import "testing"

func TestHasContactOrID(t *testing.T) {
	t.Parallel()
	for text, want := range map[string]bool{
		"Hubungi 081234567890":                  true,
		"Hubungi +62 812-3456-7890":             true,
		"NISN 1234567890":                       true,
		"Surel test@example.invalid":            true,
		"Terjadi 2027-03-01 10:00 sampai 11:30": false,
		"2027-03-01 081234567890":               true,
		"Laptop berisi 250 data murid hilang":   false,
	} {
		if got := HasContactOrID(text); got != want {
			t.Errorf("HasContactOrID(%q) = %t, want %t", text, got, want)
		}
	}
}
