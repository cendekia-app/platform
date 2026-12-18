import { describe, expect, it } from "vitest";

import {
  buildClosingExportTable,
  canProceedClosingStep,
  computeCountedTotal,
  computeDifference,
  computeExpectedTotal,
  zeroCounts,
} from "./cash-closing-model";
import type { CashClosingSnapshot, DenominationSpec } from "./cash-closing-repository";

const DENOMS: readonly DenominationSpec[] = [
  { value: 100_000, form: "note", initialCount: 10 },
  { value: 50_000, form: "note", initialCount: 4 },
  { value: 1_000, form: "coin", initialCount: 5 },
];

const SNAPSHOT: CashClosingSnapshot = {
  businessDateLabel: "Senin, 9 November 2026",
  nextPostingDateLabel: "Selasa, 10 November 2026",
  deadlineTime: "15.00",
  locked: false,
  openingBalance: 1_000_000,
  movements: [
    { key: "deposits", label: "Masuk hari ini", amount: 500_000 },
    { key: "withdrawals", label: "Keluar (penarikan)", amount: -200_000 },
    { key: "bank", label: "Setor ke bank", amount: -95_000 },
  ],
  desks: [],
  envelopes: [],
  denominations: DENOMS,
};

describe("cash-closing model", () => {
  it("computes integer rupiah denomination totals and clamps negatives", () => {
    expect(computeCountedTotal(DENOMS, { 100_000: 10, 50_000: 4, 1_000: 5 })).toBe(1_205_000);
    expect(computeCountedTotal(DENOMS, { 100_000: -2, 50_000: 1, 1_000: 0 })).toBe(50_000);
    expect(computeCountedTotal(DENOMS, zeroCounts(DENOMS))).toBe(0);
  });

  it("computes expected safe balance from opening and signed movements (BR-011)", () => {
    expect(computeExpectedTotal(SNAPSHOT.openingBalance, SNAPSHOT.movements)).toBe(1_205_000);
  });

  it("computes signed difference (shortage negative, surplus positive)", () => {
    expect(computeDifference(1_200_000, 1_205_000)).toBe(-5_000);
    expect(computeDifference(1_210_000, 1_205_000)).toBe(5_000);
    expect(computeDifference(1_205_000, 1_205_000)).toBe(0);
  });

  it("gates blind count on step 2 (UX-003)", () => {
    expect(
      canProceedClosingStep({
        step: 2,
        countSaved: false,
        difference: 0,
        note: "",
        locked: false,
        canLock: true,
      }),
    ).toBe(false);
    expect(
      canProceedClosingStep({
        step: 2,
        countSaved: true,
        difference: 0,
        note: "",
        locked: false,
        canLock: true,
      }),
    ).toBe(true);
  });

  it("requires a 10-character note when a difference exists on step 3 (FR-024)", () => {
    expect(
      canProceedClosingStep({
        step: 3,
        countSaved: true,
        difference: -50_000,
        note: "terlalu",
        locked: false,
        canLock: true,
      }),
    ).toBe(false);
    expect(
      canProceedClosingStep({
        step: 3,
        countSaved: true,
        difference: -50_000,
        note: "Uang kembalian kelas 5B belum dicatat",
        locked: false,
        canLock: true,
      }),
    ).toBe(true);
    expect(
      canProceedClosingStep({
        step: 3,
        countSaved: true,
        difference: 0,
        note: "",
        locked: false,
        canLock: true,
      }),
    ).toBe(true);
  });

  it("gates locking on permission and unlocked status", () => {
    expect(
      canProceedClosingStep({
        step: 4,
        countSaved: true,
        difference: 0,
        note: "",
        locked: false,
        canLock: false,
      }),
    ).toBe(false);
    expect(
      canProceedClosingStep({
        step: 4,
        countSaved: true,
        difference: 0,
        note: "",
        locked: true,
        canLock: true,
      }),
    ).toBe(false);
    expect(
      canProceedClosingStep({
        step: 4,
        countSaved: true,
        difference: 0,
        note: "",
        locked: false,
        canLock: true,
      }),
    ).toBe(true);
  });

  it("builds a closing report export table", () => {
    const table = buildClosingExportTable(
      SNAPSHOT,
      { 100_000: 10, 50_000: 3, 1_000: 5 },
      "Selisih kembalian kelas 5B",
      true,
    );
    expect(table.header).toEqual(["Pos", "Nilai"]);
    expect(table.rows.some(([k, v]) => k === "Status" && v === "Hari dikunci")).toBe(true);
    expect(table.rows.some(([k]) => k === "Catatan selisih")).toBe(true);
  });
});
