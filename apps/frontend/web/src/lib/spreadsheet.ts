/** A table ready to leave the app: a header row and plain cell values. */
export type ExportTable = { header: string[]; rows: (string | number)[][] };

/** Excel runs a cell that starts like a formula, so typed text gets a leading apostrophe. Signed numbers stay numbers. */
const asText = (s: string) => (/^[=+\-@\t\r]/.test(s) && !/^[+-]?[\d.,]*$/.test(s) ? `'${s}` : s);

const escapeCsv = (v: string | number) => {
  const s = typeof v === "number" ? String(v) : asText(v);
  return /[",\r\n;]/.test(s) ? `"${s.replace(/"/g, '""')}"` : s;
};

/** CSV with a BOM, so Excel on Indonesian Windows opens accents and rupiah without mojibake. */
const toCsv = (t: ExportTable) =>
  "﻿" + [t.header, ...t.rows].map((r) => r.map(escapeCsv).join(",")).join("\r\n");

/** Starts the browser's download of `blob` as `name`. */
export function saveFile(blob: Blob, name: string) {
  const url = URL.createObjectURL(blob);
  const a = Object.assign(document.createElement("a"), { href: url, download: name });
  document.body.append(a);
  a.click();
  a.remove();
  setTimeout(() => URL.revokeObjectURL(url), 1000);
}

/** Writes the table as a real CSV or Excel file and starts the download. ExcelJS loads only when Excel is chosen. */
export async function downloadTable(t: ExportTable, base: string, format: "csv" | "xlsx") {
  if (format === "csv")
    return saveFile(new Blob([toCsv(t)], { type: "text/csv;charset=utf-8" }), `${base}.csv`);
  const { Workbook } = await import("exceljs");
  const wb = new Workbook();
  const ws = wb.addWorksheet(base.slice(0, 31));
  ws.addRow(t.header).font = { bold: true };
  t.rows.forEach((r) => ws.addRow(r));
  ws.columns.forEach((col, i) => {
    col.width = Math.min(
      48,
      Math.max(
        10,
        ...[t.header[i], ...t.rows.map((r) => r[i])].map((v) => String(v ?? "").length + 2),
      ),
    );
  });
  ws.views = [{ state: "frozen", ySplit: 1 }];
  const buf = await wb.xlsx.writeBuffer();
  saveFile(
    new Blob([buf], { type: "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet" }),
    `${base}.xlsx`,
  );
}
