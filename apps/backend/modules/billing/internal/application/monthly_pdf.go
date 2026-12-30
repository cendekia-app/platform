package application

import (
	"context"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/billing/internal/domain"
	"github.com/cendekia-app/platform/apps/backend/modules/document"
	"github.com/cendekia-app/platform/apps/backend/modules/org"
)

const unmeasured = "belum terukur"

func reportPercent(points int32) string {
	return fmt.Sprintf("%d,%02d%%", points/100, points%100)
}

func roleShare(active, total, days int32) string {
	if days == 0 {
		return "Libur"
	}
	if total == 0 {
		return unmeasured
	}
	return reportPercent(int32(int64(active) * 10000 / int64(total))) //nolint:gosec // weekly constraints keep active within total
}

func completeness(points *int32) string {
	if points == nil {
		return unmeasured
	}
	return reportPercent(*points)
}

func (s *ClientReports) PDF(ctx context.Context, r ClientReport) ([]byte, error) {
	if s.Directory == nil {
		return nil, domain.ErrReportUnavailable
	}
	names, err := s.Directory.Names(ctx, r.FoundationID)
	if err != nil {
		return nil, fmt.Errorf("report heading: %w", err)
	}
	return document.RenderPDF(ctx, "client_report_monthly", monthlyRows(r, names))
}

func weekStart(day string) string {
	d, err := value.ParseDate(day)
	if err != nil {
		return day
	}
	return d.Long()
}

// Only organisation labels and aggregate fields enter the template. Never print the console actor.
func monthlyRows(r ClientReport, names org.FoundationNames) []string {
	f := r.Figures
	unit := func(id value.ID) string {
		if label := names.Units[id]; label != "" {
			return label
		}
		return "Satuan pendidikan " + id.String()
	}
	response := unmeasured
	if v := f.MedianFirstResponseWorkingMinutes; v != nil {
		response = fmt.Sprintf("%d menit kerja", *v)
	}
	drill := map[string]string{"passed": "Berhasil", "failed": "Gagal", "not_run": "Tidak dilakukan"}[r.RestoreDrillOutcome]
	month, _ := value.ParseDate(r.Month + "-01")
	rows := []string{names.Name, "Periode " + value.MonthName(month.MidnightUTC().Month()) + " " + r.Month[:4], "", "LAYANAN",
		"Ketersediaan layanan  " + reportPercent(r.Availability),
		fmt.Sprintf("Pencadangan berhasil  %d hari", r.BackupDaysSucceeded),
		"Uji pemulihan         " + drill,
		fmt.Sprintf("Insiden kritis baru   %d", f.Incidents.CriticalOpened),
		fmt.Sprintf("Lebih dari 3 hari kerja  %d", f.Incidents.CriticalOverThreeWorkingDays),
		fmt.Sprintf("Usia terlama insiden kritis  %d hari kerja", f.Incidents.MaxCriticalAgeWorkingDays),
		fmt.Sprintf("Permintaan bantuan   %d", f.SupportContacts), "Median waktu jawaban pertama  " + response,
		"", "PENGGUNAAN", "Minggu mulai       Bendahara aktif    Wali kelas aktif    Setoran dan nilai"}
	if len(f.Weeks) == 0 {
		rows = append(rows, unmeasured)
	}
	for _, w := range f.Weeks {
		rows = append(rows, unit(w.UnitID), fmt.Sprintf("%-17s  %-17s  %-17s  %d / %s", weekStart(w.WeekStart), roleShare(w.TreasurersActive, w.TreasurersTotal, w.OpenDays), roleShare(w.HomeroomActive, w.HomeroomTotal, w.OpenDays), w.DepositsCount, strings.Replace(w.DepositsTotal.String(), "Rp ", "Rp", 1)))
	}
	rows = append(rows, "", "REKONSILIASI")
	if len(f.Weeks) == 0 {
		rows = append(rows, unmeasured)
	}
	for _, w := range f.Weeks {
		rows = append(rows, unit(w.UnitID), fmt.Sprintf("%-17s  Tutup kas %d dari %d hari    Selisih tanpa penjelasan %d", weekStart(w.WeekStart), w.DailyCloses, w.OpenDays, w.UnexplainedDifferences))
	}
	rows = append(rows, "", "KELENGKAPAN DATA SAAT AKTIVASI")
	if len(f.Completeness) == 0 {
		rows = append(rows, unmeasured)
	}
	for _, c := range f.Completeness {
		rows = append(rows, unit(c.UnitID), "Siswa "+completeness(c.StudentCompleteness)+"    Rombel "+completeness(c.ClassGroupCompleteness))
	}
	notes := r.Notes
	if notes == "" {
		notes = "Tidak ada catatan."
	}
	return append(append(rows, "", "CATATAN"), wrapLines(notes, 80)...)
}

// wrapLines breaks text between words, so that the fixed-width layout does not cut one.
func wrapLines(text string, width int) []string {
	var lines []string
	for paragraph := range strings.SplitSeq(text, "\n") {
		line := ""
		for word := range strings.FieldsSeq(paragraph) {
			if line != "" && utf8.RuneCountInString(line)+1+utf8.RuneCountInString(word) > width {
				lines, line = append(lines, line), ""
			}
			line = strings.TrimPrefix(line+" "+word, " ")
		}
		lines = append(lines, line)
	}
	return lines
}
