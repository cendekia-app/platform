package application

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/cendekia-app/platform/apps/backend/engines/ledger"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/access"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
	"github.com/cendekia-app/platform/apps/backend/modules/org"
)

type StatementStore interface {
	Statement(context.Context, value.ID, value.Date, value.Date) (value.Rupiah, []ledger.Movement, error)
}

func (d *Documents) Passbook(ctx context.Context, id value.ID, from, to value.Date) ([]byte, error) {
	if from.IsZero() || to.IsZero() || to.Before(from) || to.After(from.AddDays(365)) {
		return nil, domain.ErrPassbookRange
	}
	if d.missingProviders() {
		return nil, domain.ErrUnavailable
	}
	const permission = "finance.passbook.read"
	a, err := d.Reads.Detail(ctx, id, permission)
	if err != nil {
		return nil, err
	}
	if err = d.allow(ctx, permission, access.Target{StudentID: &a.StudentID}); err != nil {
		return nil, err
	}
	scope, _ := tenancy.From(ctx)
	head, err := d.Org.Letterhead(ctx, scope.Unit)
	// A unit without a configured letterhead still has its directory name and identifiers.
	if errors.Is(err, org.ErrNotFound) {
		head.Unit, err = d.Org.Unit(ctx, scope.Unit)
		if head.Unit.NPSN != "" {
			head.AddressLines = []string{"NPSN " + head.Unit.NPSN}
		}
	}
	if err != nil {
		return nil, err
	}
	opening, rows, err := d.Statements.Statement(ctx, a.LedgerAccountID, from, to)
	if err != nil {
		return nil, err
	}
	if err = d.Reads.Audit.RecordRead(ctx, audit.Read{Operation: "getSavingsPassbook", Purpose: "print", TargetType: "finance.savings_account", TargetCount: 1, TargetIDs: []value.ID{id}}); err != nil {
		return nil, err
	}
	return passbookPDF(head, a.Name, from, to, opening, rows), nil
}

func movementLabel(m ledger.Movement) string {
	switch m.Source {
	case ledger.SourcePocketDeposit, ledger.SourcePocketPayout, ledger.SourcePocketSale, ledger.SourcePocketRefund, ledger.SourceStallPayment, ledger.SourcePocketTransfer, ledger.SourceCoopSaving, ledger.SourceCoopWithdrawal, ledger.SourceCoopLeaving, ledger.SourceCoopGoods, ledger.SourceCoopSale, ledger.SourceCoopReturn, ledger.SourceCoopCount, ledger.SourceCoopExpense, ledger.SourceCoopIncome, ledger.SourceCoopProfit, ledger.SourceCoopFundUse, ledger.SourceCoopTransfer:
		break
	case ledger.SourceGatewayRefund, ledger.SourceGatewaySettlement, ledger.SourceGatewayCapture, ledger.SourceGatewayApplication, ledger.SourceFeeInvoice, ledger.SourceFeePayment, ledger.SourceFeeContribution, ledger.SourceFeeOpeningArrear, ledger.SourceInvoiceReduction, ledger.SourceFeeReallocation, ledger.SourceFeeRefund, ledger.SourceFeeHandover, ledger.SourceFeeDeposit:
		return "Transaksi biaya sekolah"
	case ledger.SourceCashTransfer:
		return "Transfer kas"
	case ledger.SourceShortageSettlement:
		return "Pelunasan kekurangan kas"
	case ledger.SourceDayCloseDifference:
		return "Selisih tutup kas"
	case ledger.SourceMigration:
		return "Saldo pindahan"
	case ledger.SourceCollectiveDeposit:
		return "Setoran kelas"
	case ledger.SourceTellerDeposit:
		return "Setoran loket"
	case ledger.SourceReversal:
		return "Pembalikan"
	case ledger.SourceDepositCorrection, ledger.SourceHandoverCorrection:
		return "Koreksi setoran"
	case ledger.SourceDepositCredit, ledger.SourceHandover:
		return "Setoran"
	}
	if m.Change < 0 {
		return "Pengeluaran"
	}
	return "Penerimaan"
}

func passbookPDF(head org.Letterhead, name string, from, to value.Date, opening value.Rupiah, rows []ledger.Movement) []byte {
	const perPage = 32
	pages := make([]page, max(1, (len(rows)+perPage-1)/perPage))
	balance := opening
	for i := range pages {
		p := &pages[i]
		p.text(36, 803, 11, head.FoundationName)
		p.text(36, 781, 16, head.Unit.Name)
		p.text(36, 765, 9, strings.Join(head.AddressLines, ", "))
		_, _ = p.WriteString("36 751 m 559 751 l S\n")
		p.text(36, 727, 14, "Buku tabungan")
		p.text(36, 706, 11, name)
		p.text(36, 687, 10, from.String()+" sampai "+to.String())
		p.text(36, 656, 10, "Tanggal")
		p.text(128, 656, 10, "Keterangan")
		p.text(281, 656, 10, "Perubahan")
		p.text(421, 656, 10, "Saldo")
		_, _ = p.WriteString("36 648 m 559 648 l S\n")
		label := "Saldo awal"
		if i > 0 {
			label = "Saldo sebelumnya"
		}
		p.text(128, 632, 10, label)
		p.fitComplete(421, 632, 10, 136, balance.String())
		for j, m := range rows[i*perPage : min((i+1)*perPage, len(rows))] {
			y := 614 - j*17
			p.text(36, y, 10, m.On.String())
			p.text(128, y, 10, movementLabel(m))
			p.fitComplete(281, y, 10, 134, m.Change.String())
			p.fitComplete(421, y, 10, 136, m.BalanceAfter.String())
			balance = m.BalanceAfter
		}
		_, _ = p.WriteString("36 72 m 559 72 l S\n")
		label = "Saldo halaman ini"
		if i == len(pages)-1 {
			label = "Saldo akhir"
		}
		p.text(128, 54, 10, label)
		p.fitComplete(421, 54, 10, 136, balance.String())
		p.text(36, 28, 9, fmt.Sprintf("Halaman %d dari %d", i+1, len(pages)))
	}
	return savingsPDF(pages)
}

func (d *Documents) missingProviders() bool {
	return d.Statements == nil || d.Org == nil || d.Reads == nil || d.Reads.Access == nil || d.Reads.People == nil || d.Reads.Roster == nil || d.Reads.Audit == nil
}
