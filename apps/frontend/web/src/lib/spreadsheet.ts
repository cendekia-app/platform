/** A table ready to leave the app: a header row and plain cell values. */
export type ExportTable = {
  header: string[];
  rows: (string | number)[][];
  /** Columns of numbers that are names, such as a NIS: Excel then keeps the zeros in front. Counted from 0. */
  text?: number[];
  /** A second sheet of an Excel file, such as the rows left out of the first. CSV keeps the first sheet only. */
  more?: { name: string; header: string[]; rows: (string | number)[][] };
};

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

/** Excel refuses these characters in a sheet name, an apostrophe at either end, and more than 31 characters. */
const sheetName = (name: string) =>
  name
    .replace(/[\\/?*:[\]]/g, "-")
    .slice(0, 31)
    .replace(/^'+|'+$/g, "") || "Data";

/** Writes the table as a real CSV or Excel file and starts the download. ExcelJS loads only when Excel is chosen. */
export async function downloadTable(t: ExportTable, base: string, format: "csv" | "xlsx") {
  if (format === "csv") {
    saveFile(new Blob([toCsv(t)], { type: "text/csv;charset=utf-8" }), `${base}.csv`);
    return;
  }
  const { Workbook } = await import("exceljs");
  const wb = new Workbook();
  const sheet = (name: string, part: Pick<ExportTable, "header" | "rows" | "text">) => {
    const ws = wb.addWorksheet(sheetName(name));
    ws.addRow(part.header).font = { bold: true };
    part.rows.forEach((r) => ws.addRow(r));
    ws.columns.forEach((col, i) => {
      col.width = Math.min(
        48,
        Math.max(
          10,
          ...[part.header[i], ...part.rows.map((r) => r[i])].map((v) => String(v ?? "").length + 2),
        ),
      );
    });
    part.text?.forEach((column) => (ws.getColumn(column + 1).numFmt = "@"));
    ws.views = [{ state: "frozen", ySplit: 1 }];
  };
  sheet(base, t);
  if (t.more?.rows.length) sheet(t.more.name, t.more);
  const buf = await wb.xlsx.writeBuffer();
  saveFile(
    new Blob([buf], { type: "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet" }),
    `${base}.xlsx`,
  );
}

export type Cell = string | number | Date;

/** Reads the first sheet of an Excel file, or a CSV with commas or semicolons, as rows of plain cells. */
export async function readTable(file: File): Promise<Cell[][]> {
  if (!/\.xlsx$/i.test(file.name)) return fromCsv(await file.text());
  const { Workbook } = await import("exceljs");
  const book = new Workbook();
  await book.xlsx.load(await file.arrayBuffer());
  const rows: Cell[][] = [];
  book.worksheets[0]?.eachRow({ includeEmpty: true }, (row, at) => {
    const cells: Cell[] = [];
    row.eachCell({ includeEmpty: true }, (cell, column) => {
      const value = cell.formula ? cell.result : cell.value;
      cells[column - 1] = typeof value === "number" || value instanceof Date ? value : cell.text;
    });
    rows[at - 1] = Array.from(cells, (cell) => cell ?? "");
  });
  return Array.from(rows, (row) => row ?? []);
}

/** Excel on Indonesian Windows writes semicolons, because the comma is the decimal mark. Copied cells come with tabs. */
export function fromCsv(text: string): string[][] {
  const body = text.replace(/^\uFEFF/, "");
  const head = body.slice(0, body.search(/[\r\n]|$/));
  const semicolons = head.split(";").length > head.split(",").length;
  const mark = head.includes("\t") ? "\t" : semicolons ? ";" : ",";
  const rows: string[][] = [[""]];
  let quoted = false;
  for (let i = 0; i < body.length; i++) {
    const c = body[i]!;
    const row = rows.at(-1)!;
    if (quoted && c === '"' && body[i + 1] === '"') {
      row[row.length - 1] += '"';
      i++;
    } else if (c === '"') quoted = !quoted;
    else if (quoted) row[row.length - 1] += c;
    else if (c === mark) row.push("");
    else if (c === "\n") rows.push([""]);
    else if (c !== "\r") row[row.length - 1] += c;
  }
  return rows;
}
