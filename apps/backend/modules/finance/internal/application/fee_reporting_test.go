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
		wantOrigin := []string{"Tagihan berjalan", "Tunggakan awal", "Total"}[count/5]
		wantBucket := []string{"Belum jatuh tempo", "1–30 hari", "31–60 hari", "61–90 hari", "Lebih dari 90 hari"}[count%5]
		if row[1] != wantOrigin || row[2] != wantBucket {
			t.Errorf("row %d: %s, %s", count, row[1], row[2])
		}
		count++
		if row[1] == "Total" {
			sum += row[4].(int64)
		}
		return nil
	})
	if e != nil || count != 15 || sum != 80 || r.OpeningArrears.Total != 40 {
		t.Fatal(count, sum, e)
	}
}
