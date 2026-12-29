package application

import (
	"bytes"
	"strings"
	"testing"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/billing/internal/domain"
	"github.com/cendekia-app/platform/apps/backend/modules/document"
	"github.com/cendekia-app/platform/apps/backend/modules/finance"
	"github.com/cendekia-app/platform/apps/backend/modules/org"
)

func TestMonthlyReportPDF(t *testing.T) {
	t.Parallel()
	unit := value.NewID()
	r := ClientReport{ReportHeader: domain.ReportHeader{CreatedBy: value.NewID(), CreateClientReportRequest: domain.CreateClientReportRequest{Month: "2027-01", Availability: 9987, BackupDaysSucceeded: 31, RestoreDrillOutcome: "passed",
		Notes: "Pencadangan tanggal 12 diulang – hasilnya baik.\n" + strings.Repeat("Selisih sudah dijelaskan. ", 8)}}}
	r.Figures.Weeks = []finance.UnitWeek{{UnitID: unit, WeekStart: "2027-01-04", OpenDays: 5, TreasurersTotal: 2, TreasurersActive: 2, HomeroomTotal: 30, HomeroomActive: 25, DepositsCount: 140, DepositsTotal: 4200000}}
	rows := monthlyRows(r, org.FoundationNames{Name: "Yayasan Contoh", Units: map[value.ID]string{unit: "MTs"}})
	pdf, err := document.RenderPDF(t.Context(), "client_report_monthly", rows)
	if err != nil {
		t.Fatal(err)
	}
	for _, part := range []string{"%PDF-1.4", "Yayasan Contoh", "uji coba", "LAYANAN", "Periode Januari 2027", "4 Januari 2027", "99,87%", "31 hari", "Berhasil", "PENGGUNAAN", "100,00%", "83,33%", "Rp4.200.000", "REKONSILIASI", "KELENGKAPAN DATA", "belum terukur", "CATATAN", "diulang - hasilnya baik.", "(Selisih sudah dijelaskan. Selisih sudah dijelaskan. Selisih sudah dijelaskan.) Tj", "%%EOF"} {
		if !bytes.Contains(pdf, []byte(part)) {
			t.Errorf("missing %q", part)
		}
	}
	for _, part := range []string{r.CreatedBy.String(), unit.String(), "NISN", "pilot", "Kepala sekolah"} {
		if bytes.Contains(pdf, []byte(part)) {
			t.Errorf("unexpected %q", part)
		}
	}
}
