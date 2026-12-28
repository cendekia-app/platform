import { m } from "@cendekia/i18n/messages";
import { describe, expect, it } from "vitest";

import { fromCsv } from "~/lib/spreadsheet";

import { arrearHeader, dayOf, readArrears, rupiahOf, sameName } from "./arrear-sheet";

const spp = m.fee_kind_spp();
const read = (...rows: (string | number | Date)[][]) =>
  readArrears([arrearHeader(), ...rows], "2026-12-24");

describe("readArrears", () => {
  it("reads Excel cells and typed text the same way", () => {
    const typed = ["0012", " Siti  Aminah ", spp.toUpperCase(), "SPP November", "30/11/2026"];
    const { debts, problems } = read(
      ["0012", "Siti Aminah", spp, "SPP November", new Date("2026-11-30T00:00:00Z"), 300_000],
      [],
      [...typed, "Rp 300.000,00"],
      ["13", "", "SPP", "SPP November", "2026-11-30", "300000"],
    );
    expect(problems).toEqual([]);
    expect(debts.map(({ line }) => line)).toEqual([2, 4, 5]);
    const [first, second] = debts.map(({ line: _, ...debt }) => debt);
    expect(second).toEqual(first);
    expect(first).toMatchObject({ nis: "0012", kind: "spp", dueOn: "2026-11-30", amount: 300_000 });
  });

  it("names every wrong cell by the row number the spreadsheet shows", () => {
    const { debts, problems } = read(
      ["12", "", spp, "SPP", "01/12/2026", 1000],
      ["", "", "Denda", "", "31/11/2026", "300,000"],
      ["13", "", spp, "SPP", "25/12/2026", 1000],
    );
    expect(debts).toHaveLength(1);
    expect(problems.filter(({ line }) => line === 3)).toHaveLength(5);
    expect(problems.at(-1)).toEqual({ line: 4, text: m.fee_sheet_late_day() });
  });
});

it.each([
  ["300000", 300_000],
  ["1.250.000", 1_250_000],
  [250_000, 250_000],
  ["300,000", undefined],
  ["1.5", undefined],
  ["12.34.567", undefined],
  [1000.5, undefined],
  ["-5000", undefined],
  [-5000, undefined],
  [0, undefined],
  ["1e5", undefined],
  [100_000_001, undefined],
])("reads %s as %s rupiah", (cell, amount) => expect(rupiahOf(cell)).toBe(amount));

it.each([
  ["2026-11-30", "2026-11-30"],
  ["1/2/2026", "2026-02-01"],
  ["29-02-2026", undefined],
  ["11/30/2026", undefined],
  ["30 Nov", undefined],
])("reads %s as %s", (cell, day) => expect(dayOf(cell)).toBe(day));

it("compares names without minding capitals or spaces", () => {
  expect(sameName("SITI  aminah", "Siti Aminah")).toBe(true);
  expect(sameName("Siti Aminah", "Siti Aminah Zahra")).toBe(false);
});

it("reads a CSV from Indonesian or English Excel", () => {
  expect(fromCsv('\uFEFFNIS;Nama\r\n01;"Budi; ""B"""\r\n')).toEqual([
    ["NIS", "Nama"],
    ["01", 'Budi; "B"'],
    [""],
  ]);
  expect(fromCsv("NIS,Nama\n01,Budi")[1]).toEqual(["01", "Budi"]);
});
