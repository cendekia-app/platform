package postgres

import (
	"testing"

	"github.com/cendekia-app/platform/apps/backend/modules/people/internal/domain"
)

func TestDuplicateImportKeys(t *testing.T) {
	for column := range 4 {
		first, next := make([]string, 4), make([]string, 4)
		first[column] = " Synthetic "
		next[column] = "synthetic"
		got := duplicates([][]string{first, next, {}, nil, next})
		if len(got) != 3 || !got[0] || !got[1] || !got[4] {
			t.Fatalf("duplicate column %d", column)
		}
	}
	if len(duplicates([][]string{{"a", ""}, {"", "a"}})) != 0 {
		t.Fatal("distinct key types")
	}
}

func TestImportGuardianContact(t *testing.T) {
	for _, tc := range []struct {
		name, phone, email string
		valid              bool
	}{
		{"Satu Dua", "+628123456789", "a@example.invalid", true},
		{"Satu Dua", "", "", true}, {"", "", "", false}, {"Contoh", "0812", "", false}, {"Contoh", "", "invalid", false},
	} {
		_, err := domain.ImportContact(tc.name, tc.phone, tc.email)
		if (err == nil) != tc.valid {
			t.Fatal("unexpected guardian validation")
		}
	}
}
