package application

func FeePDF(r FeeReceipt) []byte {
	var p page
	y := 796
	line := func(s string) { p.fitComplete(40, y, 11, 510, s); y -= 22 }
	line(r.UnitName)
	if r.UnitAddress != nil {
		line(*r.UnitAddress)
	}
	title := receiptTitle(r.Kind)
	line(title + "   " + r.Number)
	if r.Reversed {
		line("DIBATALKAN")
	}
	if r.RefundedByReceiptID != nil {
		line("DIKEMBALIKAN")
	}
	if r.StudentDisplay != nil {
		line(*r.StudentDisplay)
	}
	if r.ClassGroupName != nil {
		line(*r.ClassGroupName)
	}
	if r.SchoolYearLabel != nil {
		line(*r.SchoolYearLabel)
	}
	if r.ReceivedOn != nil {
		line("Diterima " + *r.ReceivedOn)
	}
	line("Dibukukan " + r.PostedOn)
	if r.Channel != nil {
		line(map[string]string{"cash": "Tunai", "bank_transfer": "Transfer bank", "online": "Daring"}[*r.Channel])
	}
	for _, l := range r.Lines {
		s := l.Description + "   " + l.Amount.String()
		if l.RemainingBalanceAfter != nil {
			s += "   Sisa " + l.RemainingBalanceAfter.String()
		}
		line(s)
	}
	line("Jumlah " + r.Amount.String())
	line(r.AmountInWords)
	line("Petugas " + r.IssuedBy)
	if r.StampReviewRequired {
		line("Periksa kebutuhan meterai")
	}
	return savingsPDF([]page{p})
}

func receiptTitle(kind string) string {
	switch kind {
	case "payment":
		return "Bukti pembayaran"
	case "contribution":
		return "Bukti sumbangan sukarela"
	case "payment_reversal":
		return "Pembatalan pembayaran"
	case "contribution_reversal":
		return "Pembatalan sumbangan"
	case "invoice_credit":
		return "Pengurangan tagihan"
	case "payment_refund":
		return "Pengembalian pembayaran"
	}
	return "Bukti transaksi"
}
