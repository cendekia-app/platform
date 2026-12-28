import type { LibraryLoan, LibraryReader } from "@cendekia/api-client/library";
import { formatDate, formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";

import { scannedCode } from "~/lib/card-code";
import type { ExportTable } from "~/lib/spreadsheet";

export const day = (iso: string) => formatDate(new Date(iso));

/** Barcodes on books next to QR. An ISBN barcode is left out: every copy of a title carries the same one. */
export const bookFormats = ["qr_code", "code_128", "code_39", "code_93", "codabar"] as const;

/** What a reader saw or somebody typed: a card, or the code on a book. */
export type Scanned = { card: string } | { copy: string };
export function scanned(raw: string): Scanned | undefined {
  const text = raw.trim().toUpperCase();
  const card = scannedCode(text);
  if (card) return { card };
  return /^[A-Z0-9][A-Z0-9./-]{0,31}$/.test(text) ? { copy: text } : undefined;
}

/** What the desk says about the last scan. */
export type Answer = { ok: boolean; text: string };

export const nameOf = ({ name }: LibraryReader) => name || m.lib_reader_gone();
/** The class, or what the person is instead. */
export const groupOf = ({ kind, className, left }: LibraryReader) => {
  if (left) return m.lib_reader_left();
  return kind === "staff" ? m.lib_staff() : className || m.lib_no_class();
};
export const lateText = (days: number) => m.lib_late_days({ days: formatNumber(days) });

/** Late books as a class teacher or the library takes them along: by class, then by name. */
export const loanTable = (items: readonly LibraryLoan[]): ExportTable => ({
  header: [
    m.aff_class(),
    m.lib_borrower(),
    m.lib_book(),
    m.lib_code(),
    m.lib_borrowed_on(),
    m.lib_due_on(),
    m.lib_late_by(),
  ],
  rows: items
    .toSorted(
      (a, b) =>
        groupOf(a.reader).localeCompare(groupOf(b.reader), "id", { numeric: true }) ||
        nameOf(a.reader).localeCompare(nameOf(b.reader), "id"),
    )
    .map((one) => [
      groupOf(one.reader),
      nameOf(one.reader),
      one.title,
      one.code,
      day(one.borrowedOn),
      day(one.dueOn),
      one.lateDays,
    ]),
  text: [3],
});
