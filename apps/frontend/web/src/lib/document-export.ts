import { m } from "@cendekia/i18n/messages";

import { saveFile, type ExportTable } from "~/lib/spreadsheet";

/**
 * Real files for exports that have no rows handed to them: the rows come from what the page shows next to the export
 * control (its table, else its list), so a download always holds what the person saw.
 */
export function scrapeTable(origin: Element | null): ExportTable {
  const scope =
    origin?.closest("[data-slot=card]") ??
    origin?.closest("main") ??
    document.querySelector("main");
  const table = scope?.querySelector("table") ?? origin?.closest("main")?.querySelector("table");
  return table ? tableOf(table) : listOf(scope);
}

const text = (el: Element) => (el.textContent ?? "").replace(/\s+/g, " ").trim();

function tableOf(table: Element): ExportTable {
  const header = [...table.querySelectorAll("thead th")].map(text);
  const rows = [...table.querySelectorAll("tbody tr")].map((tr) =>
    [...tr.querySelectorAll("td,th")].map(text),
  );
  return {
    header: header.length
      ? header
      : (rows[0]?.map((_, i) => m.kit_export_column({ n: i + 1 })) ?? []),
    rows,
  };
}

function listOf(scope: Element | null | undefined): ExportTable {
  const items = [...(scope?.querySelectorAll("li") ?? [])].map(text).filter(Boolean);
  return {
    header: [m.kit_export_content()],
    rows: items.length ? items.map((t) => [t]) : [[text(scope ?? document.body).slice(0, 400)]],
  };
}

const latin1 = (s: string) =>
  s
    .replace(/[‘’]/g, "'")
    .replace(/[“”]/g, '"')
    .replace(/[–—]/g, "-")
    .replace(/[^\x20-\xff]/g, "?");
const pdfText = (s: string) => latin1(s).replace(/[\\()]/g, (c) => `\\${c}`);

/** A plain A4 PDF (Helvetica): title, date, then one line per row. Enough for a real, openable file. */
export function downloadPdf(title: string, t: ExportTable, base: string) {
  const lines = [t.header.join("  |  "), ...t.rows.map((r) => r.join("  |  "))].flatMap((l) =>
    (l.match(/.{1,95}(\s|$)|.{95}/g) ?? [""]).map((x) => x.trim()),
  );
  const perPage = 48;
  const pages: string[][] = [];
  for (let i = 0; i < Math.max(1, lines.length); i += perPage)
    pages.push(lines.slice(i, i + perPage));
  const objs: string[] = [];
  const add = (body: string) => objs.push(body); // object n = index + 1
  add("<< /Type /Catalog /Pages 2 0 R >>");
  add(""); // pages, filled below
  add("<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica /Encoding /WinAnsiEncoding >>");
  add("<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica-Bold /Encoding /WinAnsiEncoding >>");
  const kids: number[] = [];
  const date = new Date().toLocaleDateString("id-ID", {
    day: "numeric",
    month: "long",
    year: "numeric",
  });
  pages.forEach((page, p) => {
    const head =
      p === 0
        ? `BT /F2 16 Tf 56 790 Td (${pdfText(title)}) Tj ET BT /F1 9 Tf 56 772 Td (${pdfText(m.kit_export_downloaded({ date }))}) Tj ET `
        : "";
    const top = p === 0 ? 744 : 790;
    const body = page
      .map(
        (l, i) =>
          `BT /F${i === 0 && p === 0 ? 2 : 1} 9 Tf 56 ${top - i * 14} Td (${pdfText(l)}) Tj ET`,
      )
      .join(" ");
    const stream = head + body;
    add(`<< /Length ${stream.length} >>\nstream\n${stream}\nendstream`);
    const contents = objs.length;
    add(
      `<< /Type /Page /Parent 2 0 R /MediaBox [0 0 595 842] /Resources << /Font << /F1 3 0 R /F2 4 0 R >> >> /Contents ${contents} 0 R >>`,
    );
    kids.push(objs.length);
  });
  objs[1] = `<< /Type /Pages /Kids [${kids.map((k) => `${k} 0 R`).join(" ")}] /Count ${kids.length} >>`;
  let out = "%PDF-1.4\n";
  const offsets = objs.map((o, i) => {
    const at = out.length;
    out += `${i + 1} 0 obj\n${o}\nendobj\n`;
    return at;
  });
  const xref = out.length;
  out += `xref\n0 ${objs.length + 1}\n0000000000 65535 f \n${offsets.map((o) => `${String(o).padStart(10, "0")} 00000 n \n`).join("")}`;
  out += `trailer\n<< /Size ${objs.length + 1} /Root 1 0 R >>\nstartxref\n${xref}\n%%EOF`;
  saveFile(
    new Blob([Uint8Array.from(out, (c) => c.charCodeAt(0))], { type: "application/pdf" }),
    `${base}.pdf`,
  );
}

const esc = (s: string) =>
  s.replace(/[&<>"]/g, (c) => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;" })[c] ?? c);

/** A Word document (HTML that Word opens natively, saved as .doc). */
export function downloadDoc(title: string, t: ExportTable, base: string) {
  const rows = t.rows
    .map((r) => `<tr>${r.map((c) => `<td>${esc(String(c))}</td>`).join("")}</tr>`)
    .join("");
  const html = `<html><head><meta charset="utf-8"><title>${esc(title)}</title></head><body style="font-family:Calibri,sans-serif"><h1 style="font-size:16pt">${esc(title)}</h1><table border="1" cellpadding="4" style="border-collapse:collapse;font-size:10pt"><thead><tr>${t.header.map((h) => `<th>${esc(h)}</th>`).join("")}</tr></thead><tbody>${rows}</tbody></table></body></html>`;
  saveFile(new Blob(["﻿", html], { type: "application/msword" }), `${base}.doc`);
}
