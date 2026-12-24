package org

import "testing"

func TestPlace(t *testing.T) {
	t.Parallel()
	for line, want := range map[string]string{
		"Kabupaten Sleman, DI Yogyakarta 55281": "Sleman",
		"Kota Bandung, Jawa Barat 40111":        "Bandung",
		"Karangasem, Bali 80811":                "Karangasem",
	} {
		if got := (Letterhead{AddressLines: []string{"Jalan Melati 1", "Caturtunggal, Depok", line}}).Place(); got != want {
			t.Errorf("place(%q) = %q, want %q", line, got, want)
		}
	}
	if got := (Letterhead{}).Place(); got != "" {
		t.Errorf("a school without an address got %q", got)
	}
}

func TestStaffNumber(t *testing.T) {
	t.Parallel()
	if got := StaffNumber("nip", "197001011995121001"); got != "NIP. 197001011995121001" {
		t.Errorf("staff number = %q", got)
	}
	if got := StaffNumber("nip", ""); got != "" {
		t.Errorf("somebody without a number got %q", got)
	}
}
