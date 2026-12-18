package application

import (
	"encoding/json"
	"testing"
)

func raw(s string) json.RawMessage { return json.RawMessage(s) }

func TestRedactKeepsOnlyAllowedNonPersonalLeaves(t *testing.T) {
	t.Parallel()
	p := NewPolicy(map[string][]string{"people.guardian.update": {"status", "contact.relation", "contact.phone", "photoId"}})
	got := p.Redact("people.guardian.update", []Change{
		{Field: "status", Old: raw(`"active"`), New: raw(`"archived"`)},
		{Field: "contact", Old: raw(`{"relation":"ayah","phone":"0811","note":"x"}`), New: raw(`{"relation":"ibu","phone":"0812","note":"y"}`)},
		{Field: "nik", Old: raw(`"3209"`), New: raw(`"3210"`)},
		{Field: "photoId", Old: raw(`"a"`), New: raw(`"b"`)},
		{Field: "unchanged", Old: raw(`1`), New: raw(`1`)},
	})
	want := []Kept{
		{Field: "contact.note", Secret: true},
		{Field: "contact.phone", Secret: true},
		{Field: "contact.relation", Old: raw(`"ayah"`), New: raw(`"ibu"`)},
		{Field: "nik", Secret: true},
		{Field: "photoId", Secret: true},
		{Field: "status", Old: raw(`"active"`), New: raw(`"archived"`)},
	}
	assertKept(t, got, want)
}

func TestRedactSecretAndUnreadable(t *testing.T) {
	t.Parallel()
	p := NewPolicy(map[string][]string{"access.guardian_pin.change": {"pin"}})
	got := p.Redact("access.guardian_pin.change", []Change{
		{Field: "pin", Old: raw(`"1234"`), New: raw(`"5678"`)},
		{Field: "token", Secret: true, Old: raw(`"t"`)},
		{Field: "broken", Old: raw(`{`), New: raw(`1`)},
	})
	assertKept(t, got, []Kept{{Field: "broken", Secret: true}, {Field: "pin", Secret: true}, {Field: "token", Secret: true}})
}

func TestRedactListsAndShapes(t *testing.T) {
	t.Parallel()
	p := NewPolicy(map[string][]string{"finance.invoice.update": {"lines[].amount", "tags"}})
	got := p.Redact("finance.invoice.update", []Change{
		{Field: "lines", Old: raw(`[{"amount":1000}]`), New: raw(`[{"amount":2000},{"amount":500,"memo":"m"}]`)},
		{Field: "tags", Old: raw(`"a"`), New: raw(`["a"]`)},
	})
	assertKept(t, got, []Kept{
		{Field: "lines[0].amount", Old: raw(`1000`), New: raw(`2000`)},
		{Field: "lines[1].amount", New: raw(`500`)},
		{Field: "lines[1].memo", Secret: true},
		{Field: "tags", Secret: true},
	})
}

func TestPersonalWords(t *testing.T) {
	t.Parallel()
	for path, want := range map[string]bool{
		"guardianPhone": true, "contact.email": true, "nik": true, "NISN": true, "studentName": true,
		"shippingFee": false, "opinion": false, "endsOn": false, "lines[2].amount": false, "photoURL": true,
	} {
		if got := personal(path); got != want {
			t.Errorf("personal(%q) = %v, want %v", path, got, want)
		}
	}
}

func TestCleanPath(t *testing.T) {
	t.Parallel()
	for in, want := range map[string]string{"a-b": "a_b", "1x": "f1x", "": "f", "ok.path[1]": "ok.path[1]"} {
		if got := cleanPath(in); got != want {
			t.Errorf("cleanPath(%q) = %q, want %q", in, got, want)
		}
	}
}

func assertKept(t *testing.T, got, want []Kept) {
	t.Helper()
	g, _ := json.Marshal(got)
	w, _ := json.Marshal(want)
	if string(g) != string(w) {
		t.Fatalf("got  %s\nwant %s", g, w)
	}
}
