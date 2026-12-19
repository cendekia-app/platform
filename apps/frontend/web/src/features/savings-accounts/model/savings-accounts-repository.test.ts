import { describe, expect, it } from "vitest";

import {
  balanceTrend,
  filterAccounts,
  groupActiveByClass,
  totalActiveBalance,
  isLowBalance,
  LOW_BALANCE_THRESHOLD,
  type AccountRecord,
} from "./savings-accounts-repository";

const sample: AccountRecord[] = [
  {
    id: "acc-1",
    nis: "1001",
    name: "Aisyah Putri",
    classCode: "4B",
    balance: 470000,
    spent: 48000,
    last: "Hari ini",
    status: "active",
    canteenLimit: 10000,
  },
  {
    id: "acc-2",
    nis: "1002",
    name: "Dimas Ardiansyah",
    classCode: "4B",
    balance: 20000,
    spent: 96000,
    last: "Hari ini",
    status: "active",
    canteenLimit: 15000,
  },
  {
    id: "acc-3",
    nis: "1003",
    name: "Galih Saputra",
    classCode: "1B",
    balance: 12000,
    spent: 0,
    last: "Rabu",
    status: "frozen",
    canteenLimit: 15000,
    frozenReason: "Kartu hilang",
  },
  {
    id: "acc-4",
    nis: "1004",
    name: "Nayla Putri",
    classCode: "4C",
    balance: 0,
    spent: 0,
    last: "—",
    status: "closed",
    canteenLimit: 15000,
  },
];

describe("savings-accounts-repository", () => {
  it("flags only active accounts below threshold as low balance", () => {
    expect(isLowBalance({ status: "active", balance: 24999 })).toBe(true);
    expect(isLowBalance({ status: "active", balance: LOW_BALANCE_THRESHOLD })).toBe(false);
    expect(isLowBalance({ status: "frozen", balance: 0 })).toBe(false);
    expect(isLowBalance({ status: "closed", balance: 0 })).toBe(false);
  });

  it("filters by status, low balance, and search query sorted by balance descending", () => {
    expect(filterAccounts(sample, "active", "").map((a) => a.nis)).toEqual(["1001", "1002"]);
    expect(filterAccounts(sample, "low", "").map((a) => a.nis)).toEqual(["1002"]);
    expect(filterAccounts(sample, "frozen", "").map((a) => a.nis)).toEqual(["1003"]);
    expect(filterAccounts(sample, "closed", "").map((a) => a.nis)).toEqual(["1004"]);
    expect(filterAccounts(sample, "active", "dimas").map((a) => a.nis)).toEqual(["1002"]);
  });

  it("groups active accounts by class with integer rupiah totals and averages", () => {
    const groups = groupActiveByClass(sample);
    expect(groups).toEqual([
      {
        classCode: "4B",
        count: 2,
        totalBalance: 490000,
        lowCount: 1,
        averageBalance: 245000,
      },
    ]);
  });

  it("produces non-negative integer rupiah trend points ending at the current balance", () => {
    const trend = balanceTrend({ balance: 470000 });
    expect(trend).toHaveLength(6);
    for (const point of trend) {
      expect(Number.isSafeInteger(point.saldo)).toBe(true);
      expect(point.saldo).toBeGreaterThanOrEqual(0);
    }
    expect(trend[trend.length - 1]?.saldo).toBe(470000);
  });
});

it("rejects class totals outside the safe rupiah range", () => {
  const row = sample[0]!;
  expect(totalActiveBalance(sample)).toBe(490000);
  expect(() => totalActiveBalance([{ ...row, balance: Number.MAX_SAFE_INTEGER }, row])).toThrow(
    RangeError,
  );
  expect(() => groupActiveByClass([{ ...row, balance: Number.MAX_SAFE_INTEGER }, row])).toThrow(
    RangeError,
  );
  expect(() => groupActiveByClass([{ ...row, balance: 1.5 }])).toThrow(RangeError);
});

it("truncates odd class averages to whole rupiah and excludes inactive balances", () => {
  const rows = [{ ...sample[0]!, balance: 25001 }, ...sample.slice(1)];
  expect(totalActiveBalance(rows)).toBe(45001);
  expect(groupActiveByClass(rows)).toEqual([
    { classCode: "4B", count: 2, totalBalance: 45001, averageBalance: 22500, lowCount: 1 },
  ]);
  expect(totalActiveBalance([])).toBe(0);
  expect(groupActiveByClass([])).toEqual([]);
});
