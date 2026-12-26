package application

import (
	"bytes"
	"testing"
)

func TestSingleExcel(t *testing.T) {
	for _, kind := range []string{"students", "guardians", "class_groups", "staff"} {
		data, e := Template(kind, false, nil)
		if e != nil {
			t.Fatal(e)
		}
		if _, e = Parse(bytes.NewReader(data), "file.xlsx", kind); e != nil {
			t.Error(kind, e)
		}
		if _, e = Parse(bytes.NewReader(data), "file.xlsx", "unknown"); e == nil {
			t.Fatal("unknown kind accepted")
		}
	}
}
