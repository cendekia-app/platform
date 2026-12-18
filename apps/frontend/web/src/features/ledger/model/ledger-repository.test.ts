import { describe, expect, it } from "vitest";

import {
  appendReversalEntry,
  canReverseEntry,
  findReversalFor,
  summarizeToday,
  sumRupiah,
  type LedgerEntry,
} from "./ledger-repository";

const sampleEntries: LedgerEntry[] = [
  {
    id: "TX-1",
    at: "08.00",
    day: "Hari ini",
    isToday: true,
    title: "Setoran kelas",
    detail: "4B",
    kind: "handover",
    amount: 500000,
    by: "Ratna Dewi",
    account: "Setoran kelas",
  },
  {
    id: "TX-2",
    at: "09.00",
    day: "Hari ini",
    isToday: true,
    title: "Kantin",
    detail: "Istirahat pertama",
    kind: "spend",
    amount: -120000,
    by: "Kasir kantin",
    account: "Kantin",
  },
  {
    id: "TX-3",
    at: "09.30",
    day: "Hari ini",
    isToday: true,
    title: "Penarikan murid",
    detail: "5A",
    kind: "withdrawal",
    amount: -75000,
    by: "Sri Rahayu",
    account: "Tarik tunai",
  },
  {
    id: "TX-4",
    at: "14.00",
    day: "Jumat 6 Nov",
    isToday: false,
    title: "Setoran kemarin",
    detail: "3A",
    kind: "deposit",
    amount: 200000,
    by: "Sri Rahayu",
    account: "Meja tabungan",
  },
];

describe("ledger-repository", () => {
  it("sums only safe integer rupiah values", () => {
    expect(sumRupiah([10000, 25000, -5000])).toBe(30000);
    expect(sumRupiah([10000, 1.5, Number.NaN, Number.MAX_SAFE_INTEGER + 1])).toBe(10000);
  });

  it("summarizes only today's movements in integer rupiah", () => {
    expect(summarizeToday(sampleEntries)).toEqual({
      inflow: 500000,
      spent: 120000,
      outflow: 75000,
    });
  });

  it("appends a reversing entry without mutating or deleting original rows", () => {
    const updated = appendReversalEntry(sampleEntries, "TX-1", "Salah nominal", "Sri Rahayu", {
      title: "Koreksi balik TX-1",
      day: "Hari ini",
      at: "13.42",
    });

    expect(updated).toHaveLength(sampleEntries.length + 1);
    const reversal = findReversalFor(updated, "TX-1");
    expect(reversal).toBeDefined();
    expect(reversal?.kind).toBe("reversal");
    expect(reversal?.amount).toBe(-500000);
    expect(reversal?.reversesId).toBe("TX-1");
    expect(updated.find((e) => e.id === "TX-1")?.amount).toBe(500000);
    expect(
      canReverseEntry(
        updated,
        updated.find((e) => e.id === "TX-1")!,
      ),
    ).toBe(false);
    expect(canReverseEntry(updated, reversal!)).toBe(false);
  });

  it("rejects empty reasons, repeated reversals, and reversing a reversal", () => {
    const unchanged = appendReversalEntry(sampleEntries, "TX-1", "   ", "Sri Rahayu", {
      title: "Koreksi balik TX-1",
      day: "Hari ini",
      at: "13.42",
    });
    expect(unchanged).toHaveLength(sampleEntries.length);

    const once = appendReversalEntry(sampleEntries, "TX-1", "Salah input", "Sri Rahayu", {
      title: "Koreksi balik TX-1",
      day: "Hari ini",
      at: "13.42",
    });
    const twice = appendReversalEntry(once, "TX-1", "Ulangi", "Sri Rahayu", {
      title: "Koreksi balik TX-1",
      day: "Hari ini",
      at: "13.43",
    });
    expect(twice).toHaveLength(once.length);

    const reversalId = once[0]!.id;
    const reversedReversal = appendReversalEntry(once, reversalId, "Balik lagi", "Sri Rahayu", {
      title: `Koreksi balik ${reversalId}`,
      day: "Hari ini",
      at: "13.44",
    });
    expect(reversedReversal).toHaveLength(once.length);
  });
});
