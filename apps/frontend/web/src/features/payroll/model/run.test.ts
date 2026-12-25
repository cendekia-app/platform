import type { PayRunSummary, PaySlip } from "@cendekia/api-client/payroll";
import { describe, expect, it } from "vitest";

import { bpjsTable, moved, openMonths, premiums, takenOff, taxTable, unfinished } from "./run";

const run = (month: string, state: PayRunSummary["state"]) => ({ month, state }) as PayRunSummary;
const slip: PaySlip = {
  staffId: "a",
  name: "Tari Contoh",
  terms: {
    taxStatus: "K/1",
    permanent: true,
    health: true,
    accident: true,
    oldAge: true,
    pension: true,
  },
  lines: [],
  final: false,
  wage: 4_000_000,
  earnings: 4_300_000,
  taxGross: 4_472_000,
  taxRate: 25,
  tax: 11_180,
  employer: { health: 160_000, accident: 9600, death: 12_000, oldAge: 148_000, pension: 80_000 },
  worker: { health: 40_000, accident: 0, death: 0, oldAge: 80_000, pension: 40_000 },
  deductions: 0,
  zakat: 0,
  net: 4_128_820,
};

describe("openMonths", () => {
  it("starts with the year for a school without runs, and stops after next month", () => {
    const months = openMonths([], "2026-03-10");
    expect(months).toEqual(["2026-01", "2026-02", "2026-03", "2026-04"]);
  });
  it("goes on after the last month that stands, over the new year", () => {
    const runs = [run("2026-12", "void"), run("2026-11", "paid")];
    expect(openMonths(runs, "2026-12-25")).toEqual(["2026-12", "2027-01"]);
  });
  it("offers nothing once the coming month is open", () => {
    expect(openMonths([run("2027-01", "draft")], "2026-12-25")).toEqual([]);
  });
});

it("finds the month that holds up the next one", () => {
  expect(unfinished([run("2026-12", "submitted")])?.month).toBe("2026-12");
  expect(unfinished([run("2026-12", "approved"), run("2026-11", "void")])).toBeUndefined();
});

it("takes tax that comes back out of the deductions", () => {
  expect(takenOff(slip)).toBe(171_180);
  expect(takenOff({ earnings: 4_000_000, net: 4_100_000 })).toBe(-100_000);
});

it("adds up what BPJS gets for one person", () => {
  expect(premiums(slip)).toBe(569_600);
});

it("compares with last month only for who was paid then", () => {
  expect(moved(slip)).toBeUndefined();
  expect(moved({ ...slip, netLastMonth: 4_000_000 })).toBe(128_820);
});

it("exports whole rupiah, and says when tax was calculated over the year", () => {
  const [row] = taxTable({ month: "2026-11", slips: [slip] }).rows;
  expect(row).toEqual(["Tari Contoh", "November 2026", "K/1", "Tetap", 4_472_000, "0,25%", 11_180]);
  const year = {
    gross: 0,
    jobCost: 0,
    months: 12,
    pension: 0,
    relief: 0,
    tax: 0,
    taxable: 0,
    withheld: 0,
    zakat: 0,
  };
  expect(taxTable({ month: "2026-12", slips: [{ ...slip, year }] }).rows[0]?.[5]).toBe("Setahun");
  const bpjs = bpjsTable({ slips: [slip] });
  expect(bpjs.rows[0]).toHaveLength(bpjs.header.length);
  expect(bpjs.rows[0]?.slice(1)).toEqual([
    4_000_000, 160_000, 40_000, 9600, 12_000, 148_000, 80_000, 80_000, 40_000,
  ]);
});
