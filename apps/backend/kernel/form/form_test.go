package form

import "testing"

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
