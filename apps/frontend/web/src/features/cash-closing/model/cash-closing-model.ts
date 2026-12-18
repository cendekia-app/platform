import { formatRupiah } from "@cendekia/i18n";

import type { ExportTable } from "~/lib/spreadsheet";

import type {
  CashClosingSnapshot,
  CashMovementLine,
  DenominationSpec,
} from "./cash-closing-repository";

export type DenominationCounts = Record<number, number>;

const MIN_DIFFERENCE_NOTE_LENGTH = 10;

export function initialCounts(denominations: readonly DenominationSpec[]): DenominationCounts {
  return Object.fromEntries(denominations.map((d) => [d.value, d.initialCount]));
}

export function zeroCounts(denominations: readonly DenominationSpec[]): DenominationCounts {
  return Object.fromEntries(denominations.map((d) => [d.value, 0]));
}

/** Integer rupiah sum across all denominations. */
export function computeCountedTotal(
  denominations: readonly DenominationSpec[],
  counts: DenominationCounts,
): number {
  return denominations.reduce((sum, d) => {
    const qty = Math.max(0, Math.trunc(counts[d.value] ?? 0));
    return sum + d.value * qty;
  }, 0);
}

/** Expected safe balance: opening balance plus inflows minus outflows (spec 0012 BR-011). */
export function computeExpectedTotal(
  openingBalance: number,
  movements: readonly CashMovementLine[],
): number {
  return movements.reduce((sum, line) => sum + line.amount, openingBalance);
}

/** Format integer rupiah with an explicit leading `+` when positive. */
export function formatSignedRupiah(amount: number): string {
  return amount > 0 ? `+${formatRupiah(amount)}` : formatRupiah(amount);
}

/** Counted minus expected; negative is a shortage, positive is a surplus. */
export function computeDifference(counted: number, expected: number): number {
  return counted - expected;
}

export interface StepGateInput {
  readonly step: number;
  readonly countSaved: boolean;
  readonly difference: number;
  readonly note: string;
  readonly locked: boolean;
  readonly canLock: boolean;
}

/**
 * Pure step gate for the 5-step day close wizard:
 * - Step 2 (Hitung kas): must save physical count first (blind count, UX-003).
 * - Step 3 (Catat selisih): non-zero difference requires a note of at least 10 characters (FR-024).
 * - Step 4 (Tutup hari): requires lock permission and an unlocked day.
 */
export function canProceedClosingStep(input: StepGateInput): boolean {
  if (input.locked) return false;
  if (input.step === 2) return input.countSaved;
  if (input.step === 3) {
    return input.difference === 0 || input.note.trim().length >= MIN_DIFFERENCE_NOTE_LENGTH;
  }
  if (input.step === 4) return input.canLock;
  return true;
}

export function buildClosingExportTable(
  snapshot: CashClosingSnapshot,
  counts: DenominationCounts,
  note: string,
  locked: boolean,
): ExportTable {
  const expected = computeExpectedTotal(snapshot.openingBalance, snapshot.movements);
  const counted = computeCountedTotal(snapshot.denominations, counts);
  const diff = computeDifference(counted, expected);
  const rows: string[][] = [
    ["Tanggal", snapshot.businessDateLabel],
    ["Status", locked ? "Hari dikunci" : "Belum dikunci"],
    ["Saldo awal brankas", formatRupiah(snapshot.openingBalance)],
    ...snapshot.movements.map((line) => [
      line.label,
      line.amount > 0 ? formatSignedRupiah(line.amount) : formatRupiah(line.amount),
    ]),
    ["Seharusnya di brankas", formatRupiah(expected)],
    ["Total dihitung", formatRupiah(counted)],
    ["Selisih", diff === 0 ? formatRupiah(0) : formatSignedRupiah(diff)],
  ];
  if (note.trim()) {
    rows.push(["Catatan selisih", note.trim()]);
  }
  return {
    header: ["Pos", "Nilai"],
    rows,
  };
}
