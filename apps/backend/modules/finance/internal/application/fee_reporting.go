package application

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/cendekia-app/platform/apps/backend/kernel/export"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

func NewFeeAging(on value.Date, year *value.ID) FeeAging {
	buckets := func() []FeeAgingBucket {
		out := make([]FeeAgingBucket, 0, 5)
		for _, b := range []string{"current", "days_1_30", "days_31_60", "days_61_90", "days_over_90"} {
			out = append(out, FeeAgingBucket{Bucket: b})
		}
		return out
	}
	return FeeAging{AsOf: on.String(), SchoolYearID: year, Buckets: buckets(), CurrentBills: FeeAgingOriginSummary{Buckets: buckets()}, OpeningArrears: FeeAgingOriginSummary{Buckets: buckets()}, Reconciliation: "pending"}
}
func (r *FeeAging) Add(days int32, opening bool, amount value.Rupiah) {
	if amount <= 0 {
		return
	}
	idx := min(4, (max(0, int(days))+29)/30)
	section := &r.CurrentBills
	if opening {
		section = &r.OpeningArrears
	}
	section.InvoiceCount++
	section.Total += amount
	r.Total += amount
	for _, b := range []*FeeAgingBucket{&section.Buckets[idx], &r.Buckets[idx]} {
		b.InvoiceCount++
		b.Amount += amount
	}
}

type FeeExport struct {
	Fees    *FeeAccess
	Monthly bool
}

func (s FeeExport) Name() string {
	if s.Monthly {
		return "finance.fee_monthly_summary"
	}
	return "finance.fee_aging"
}
func (s FeeExport) Permission() string { return "finance.fee_aging.read" }
func (s FeeExport) Title() string {
	if s.Monthly {
		return "Ringkasan bulanan"
	}
	return "Umur tagihan"
}
func (s FeeExport) Filters() []string {
	if s.Monthly {
		return []string{"month", "schoolYearId"}
	}
	return []string{"asOf", "schoolYearId"}
}
func (s FeeExport) Columns() []export.Column {
	if s.Monthly {
		return []export.Column{{Key: "throughOn", Header: "Sampai", Kind: export.Date}, {Key: "item", Header: "Keterangan", Kind: export.Text}, {Key: "amount", Header: "Jumlah", Kind: export.Money}}
	}
	return []export.Column{{Key: "asOf", Header: "Tanggal", Kind: export.Date}, {Key: "origin", Header: "Asal", Kind: export.Text}, {Key: "bucket", Header: "Umur", Kind: export.Text}, {Key: "count", Header: "Tagihan", Kind: export.Number}, {Key: "amount", Header: "Jumlah", Kind: export.Money}}
}
func (s FeeExport) Rows(ctx context.Context, filters map[string]string, yield func([]any) error) error {
	if s.Fees == nil {
		return FeeForbidden
	}
	if e := s.Fees.Authorize(ctx, s.Permission(), false); e != nil {
		return e
	}
	var year value.ID
	if filters["schoolYearId"] != "" {
		id, e := value.ParseID(filters["schoolYearId"])
		if e != nil {
			return FeeInvalid
		}
		year = id
	}
	c := FeeCommand{Permission: s.Permission(), Operation: "getFeeAging", Read: true, Input: FeeAgingQuery{SchoolYearID: year, AsOf: filters["asOf"]}}
	if s.Monthly {
		c.Operation = "getFeeMonthlySummary"
		c.Input = FeeMonthlySummaryQuery{SchoolYearID: year, Month: filters["month"]}
	}
	data, e := s.Fees.Execute(ctx, c)
	if e != nil {
		return e
	}
	if s.Monthly {
		var r FeeMonthlySummary
		if e = json.Unmarshal(data, &r); e != nil {
			return fmt.Errorf("decode fee report: %w", e)
		}
		for _, v := range []struct {
			name   string
			amount value.Rupiah
		}{{"Saldo awal", r.OpeningReceivable}, {"Tagihan baru", r.NewBillsNet}, {"Tunggakan awal", r.OpeningArrearsAdded}, {"Pembatalan dan pengembalian", r.ReversalsAndRefunds}, {"Pembayaran", r.CollectionsTotal}, {"Pengurangan", r.CreditsTotal}, {"Saldo akhir", r.ClosingReceivable}, {"Buku besar", r.LedgerReceivable}, {"Selisih", r.ReconciliationDifference}, {"Sumbangan sukarela", r.VoluntaryContributionsTotal}} {
			if e = yield([]any{r.ThroughOn, v.name, int64(v.amount)}); e != nil {
				return e
			}
		}
		return nil
	}
	var r FeeAging
	if e = json.Unmarshal(data, &r); e != nil {
		return fmt.Errorf("decode fee report: %w", e)
	}
	return r.Export(yield)
}
func (r FeeAging) Export(yield func([]any) error) error {
	labels := map[string]string{
		"current": "Belum jatuh tempo", "days_1_30": "1–30 hari", "days_31_60": "31–60 hari",
		"days_61_90": "61–90 hari", "days_over_90": "Lebih dari 90 hari",
	}
	for i, buckets := range [][]FeeAgingBucket{r.CurrentBills.Buckets, r.OpeningArrears.Buckets, r.Buckets} {
		origin := []string{"Tagihan berjalan", "Tunggakan awal", "Total"}[i]
		for _, b := range buckets {
			label, ok := labels[b.Bucket]
			if !ok {
				return fmt.Errorf("export fee aging: unknown bucket %q", b.Bucket)
			}
			if e := yield([]any{r.AsOf, origin, label, b.InvoiceCount, int64(b.Amount)}); e != nil {
				return e
			}
		}
	}
	return nil
}
