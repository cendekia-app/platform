import type { FeeOpeningArrearRowInput } from "@cendekia/api-client/finance";
import { m } from "@cendekia/i18n/messages";

import type { Cell } from "~/lib/spreadsheet";

import { kinds } from "./words";

export type ArrearKind = FeeOpeningArrearRowInput["underlyingKind"];
export const arrearKinds: ArrearKind[] = ["spp", "admission", "reenrolment", "activity"];
export const mostArrears = 200;

/** One debt as the file states it. The pupil is still only a number and perhaps a name. */
export type SheetDebt = {
  line: number;
  nis: string;
  name: string;
  kind: ArrearKind;
  label: string;
  dueOn: string;
  amount: number;
};
export type Problem = { line: number; text: string };

export const arrearHeader = () => [
  m.fee_sheet_nis(),
  m.fee_sheet_name(),
  m.fee_type(),
  m.fee_arrear_label(),
  m.fee_arrear_due(),
  m.fee_arrear_amount(),
];

const words = (cell: Cell | undefined) =>
  (cell instanceof Date ? isoOf(cell) : String(cell ?? "")).replaceAll(/\s+/g, " ").trim();
export const sameName = (a: string, b: string) =>
  words(a).localeCompare(words(b), "id", { sensitivity: "base" }) === 0;

const isoOf = (day: Date) => (Number.isNaN(day.getTime()) ? "" : day.toISOString().slice(0, 10));

/** A day as Excel keeps it, as 2026-11-30, or day first as people here write it. Anything else is not guessed. */
export function dayOf(cell: Cell | undefined): string | undefined {
  if (cell instanceof Date) return isoOf(cell) || undefined;
  const text = words(cell);
  const iso = /^(\d{4})-(\d{2})-(\d{2})$/.exec(text);
  const local = /^(\d{1,2})[/-](\d{1,2})[/-](\d{4})$/.exec(text);
  const [year, month, day] = iso ? iso.slice(1) : local ? local.slice(1).toReversed() : [];
  if (!year || !month || !day) return undefined;
  const date = `${year}-${month.padStart(2, "0")}-${day.padStart(2, "0")}`;
  // A day that does not exist, such as 31 November, would roll over into the next month.
  return isoOf(new Date(`${date}T00:00:00Z`)) === date ? date : undefined;
}

/** Whole rupiah: 300000, 300.000 or Rp 300.000,00. A comma for thousands could mean decimals, so it is refused. */
export function rupiahOf(cell: Cell | undefined): number | undefined {
  const text = words(cell)
    .replace(/^Rp\.?\s*/i, "")
    .replace(/,00$/, "");
  if (typeof cell !== "number" && !/^(\d+|\d{1,3}(\.\d{3})+)$/.test(text)) return undefined;
  const amount = typeof cell === "number" ? cell : Number(text.replaceAll(".", ""));
  return Number.isSafeInteger(amount) && amount > 0 && amount <= 100_000_000 ? amount : undefined;
}

/** Reads the sheet without its header. Every wrong row is named, so the file is mended in one go. */
export function readArrears(
  table: Cell[][],
  cutoff: string,
): { debts: SheetDebt[]; problems: Problem[] } {
  const debts: SheetDebt[] = [];
  const problems: Problem[] = [];
  const kindOf = new Map(arrearKinds.map((kind) => [kinds[kind]().toLowerCase(), kind]));
  // Schools write only "SPP".
  kindOf.set("spp", "spp");
  table.forEach((cells, index) => {
    if (index === 0 || cells.every((cell) => words(cell) === "")) return;
    const line = index + 1;
    const [nis, name, type, label, due, left] = cells;
    const kind = kindOf.get(words(type).toLowerCase());
    const dueOn = dayOf(due);
    const amount = rupiahOf(left);
    const wrong = [
      !words(nis) && m.fee_sheet_no_nis(),
      !kind && m.fee_sheet_bad_kind({ kinds: arrearKinds.map((key) => kinds[key]()).join(", ") }),
      (!words(label) || words(label).length > 200) && m.fee_sheet_bad_label(),
      !dueOn && m.fee_sheet_bad_day(),
      dueOn && dueOn > cutoff && m.fee_sheet_late_day(),
      !amount && m.fee_sheet_bad_amount(),
    ].filter((text) => typeof text === "string");
    if (wrong.length || !kind || !dueOn || !amount)
      problems.push(...wrong.map((text) => ({ line, text })));
    else
      debts.push({
        line,
        nis: words(nis),
        name: words(name),
        kind,
        label: words(label),
        dueOn,
        amount,
      });
  });
  return { debts, problems };
}
