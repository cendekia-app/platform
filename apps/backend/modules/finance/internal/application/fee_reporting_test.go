package application

import (
	"testing"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

func TestFeeAgingBoundaries(t *testing.T) {
	r := NewFeeAging(value.Date{}, nil)
	for n, day := range []int32{0, 1, 30, 31, 60, 61, 90, 91} {
		r.Add(day, n%2 == 0, 10)
	}
	for i, v := range []value.Rupiah{10, 20, 20, 20, 10} {
		if r.Buckets[i].Amount != v {
			t.Fatal(i, r.Buckets)
		}
	}
	var count int
	var sum int64
	e := r.Export(func(row []any) error {
		count++
		if row[1] == "total" {
			sum += row[4].(int64)
		}
		return nil
	})
	if e != nil || count != 15 || sum != 80 || r.OpeningArrears.Total != 40 {
		t.Fatal(count, sum, e)
	}
}
