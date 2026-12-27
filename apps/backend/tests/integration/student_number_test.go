//go:build integration

package integration

import (
	"testing"
)

// Spec 0007 FR-026: a student may be created without a NIS, and gets the next number once the unit turns that on.
func TestStudentWithoutNIS(t *testing.T) {
	t.Parallel()
	w := newSavingsWorld(t)
	operator := w.subjects["operator"]
	create := func(name string) map[string]any {
		t.Helper()
		return w.must(w.call(operator, "POST", "/people/students",
			`{"fullName":"`+name+`","gender":"female","birthDate":"2016-03-04","admission":{"kind":"new"}}`), 201)
	}
	if nis, ok := create("Siswa Tanpa Nomor")["nis"]; ok && nis != nil && nis != "" {
		t.Fatalf("a number was given while the setting is off: %v", nis)
	}
	const today = "2027-02-12" // the world's fixed clock
	w.must(w.call(operator, "POST", "/setting/policy-changes",
		`{"key":"people.nis_auto_number","value":{"boolean":true},"effectiveFrom":"`+today+`","reason":"Keputusan rapat"}`), 201)
	first, second := create("Siswa Pertama")["nis"], create("Siswa Kedua")["nis"]
	if first != "2027-0001" || second != "2027-0002" {
		t.Fatalf("numbers %v and %v", first, second)
	}
}
