package application

import (
	"bytes"
	"os"
	"testing"
)

func TestSchoolKitMatchesDownloads(t *testing.T) {
	for _, kind := range []string{"students", "staff", "guardians", "class_groups", "workbook"} {
		extension := ".csv"
		if kind == "workbook" {
			extension = ".xlsx"
		}
		got, err := os.ReadFile("../../../../../../docs/onboarding/templates/" + kind + extension)
		if err != nil {
			t.Fatal(err)
		}
		want, err := Template(kind, kind != "workbook", []string{"7", "8", "9"})
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(got, want) {
			t.Errorf("refresh school kit for %s", kind)
		}
	}
}
