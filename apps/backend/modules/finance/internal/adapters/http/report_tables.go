package http

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"fmt"
	"strings"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/application"
)

const (
	pdfType   = "application/pdf"
	sheetType = "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"
)

type reportTable [][]any

func movementCells(m MovementTotals) []any {
	return []any{m.OpeningBalance, m.DepositAmount, m.DeductionAmount, m.WithdrawalAmount, m.CorrectionNetAmount, m.ClosingBalance}
}
func movementHead() []any {
	return []any{"Awal", "Setoran", "Potongan", "Penarikan", "Koreksi", "Akhir"}
}

func foundationTable(p FoundationReportPage) reportTable {
	t := reportTable{{"Tabungan yayasan", p.Period.From, p.Period.To, "Batas", p.AsOfDate, p.Coverage, p.Omissions}, append([]any{"Unit", "Cakupan", "Alasan", "Dikunci", "Mulai", "Sampai", "Selisih fisik", "Penanggung jawab"}, movementHead()...)}
	for _, u := range p.Items {
		row := []any{u.UnitName, u.Coverage, display(u.CoverageReason), display(u.LockedThrough), display(u.IncludedFrom), display(u.IncludedThrough), display(u.PhysicalDifference), u.ResponsibleRole}
		if u.Totals != nil {
			row = append(row, movementCells(*u.Totals)...)
		}
		t = append(t, row)
	}
	if p.Totals != nil {
		t = append(t, append([]any{"Jumlah", p.Coverage, "", "", "", "", "", ""}, movementCells(*p.Totals)...))
	}
	return t
}
func display[T any](v *T) any {
	if v == nil {
		return ""
	}
	return *v
}
func weeklyTable(w application.Week) reportTable {
	t := make(reportTable, 0, 2+len(w.Staff))
	t = append(t, reportTable{{"Laporan mingguan", w.Start, w.Start.AddDays(6)}, {"Petugas", "Pembalikan", "Nilai", "Koreksi", "Naik", "Turun", "Sengketa pemegang", "Sengketa penghitung", "Terlambat", "Kurang", "Nilai kurang", "Lebih", "Nilai lebih", "PIN gagal", "Ditolak atau kedaluwarsa"}}...)
	for _, s := range w.Staff {
		t = append(t, []any{s.Name, s.Reversals, s.Reversed, s.Corrections, s.Up, s.Down, s.Holder, s.Counter, s.Late, s.Shortages, s.Short, s.Surpluses, s.Over, s.Failures, s.Declined})
	}
	return t
}
func tableDocument(content string, t reportTable) (*pdfOutput, error) {
	body, err := t.render(content)
	if err != nil {
		return nil, reportProblem(err)
	}
	return reportDocument(content, body), nil
}

func (t reportTable) render(content string) ([]byte, error) {
	if content == pdfType {
		lines := make([]string, 0, len(t))
		for _, row := range t {
			cells := make([]string, len(row))
			for i, c := range row {
				cells[i] = fmt.Sprint(c)
			}
			lines = append(lines, strings.Join(cells, " | "))
		}
		return reportPDF("Tabungan", lines), nil
	}
	return t.workbook()
}

// Inline strings keep names literal, including those that start with '='.
func (t reportTable) workbook() ([]byte, error) {
	var sheet bytes.Buffer
	sheet.WriteString(`<worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main"><sheetData>`)
	for _, row := range t {
		sheet.WriteString("<row>")
		for _, cell := range row {
			switch v := cell.(type) {
			case value.Rupiah, int32, int:
				fmt.Fprintf(&sheet, "<c><v>%d</v></c>", v)
			default:
				sheet.WriteString(`<c t="inlineStr"><is><t>`)
				if err := xml.EscapeText(&sheet, []byte(fmt.Sprint(cell))); err != nil {
					return nil, fmt.Errorf("report cell: %w", err)
				}
				sheet.WriteString("</t></is></c>")
			}
		}
		sheet.WriteString("</row>")
	}
	sheet.WriteString("</sheetData></worksheet>")
	var out bytes.Buffer
	z := zip.NewWriter(&out)
	for _, part := range []struct{ path, body string }{
		{"[Content_Types].xml", `<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types"><Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/><Default Extension="xml" ContentType="application/xml"/><Override PartName="/xl/workbook.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.sheet.main+xml"/><Override PartName="/xl/worksheets/sheet1.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.worksheet+xml"/></Types>`},
		{"_rels/.rels", `<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships"><Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument" Target="xl/workbook.xml"/></Relationships>`},
		{"xl/workbook.xml", `<workbook xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships"><sheets><sheet name="Tabungan" sheetId="1" r:id="rId1"/></sheets></workbook>`},
		{"xl/_rels/workbook.xml.rels", `<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships"><Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/worksheet" Target="worksheets/sheet1.xml"/></Relationships>`},
		{"xl/worksheets/sheet1.xml", sheet.String()},
	} {
		f, err := z.Create(part.path)
		if err != nil {
			return nil, fmt.Errorf("workbook part: %w", err)
		}
		if _, err = f.Write([]byte(part.body)); err != nil {
			return nil, fmt.Errorf("write workbook: %w", err)
		}
	}
	if err := z.Close(); err != nil {
		return nil, fmt.Errorf("finish workbook: %w", err)
	}
	return out.Bytes(), nil
}
