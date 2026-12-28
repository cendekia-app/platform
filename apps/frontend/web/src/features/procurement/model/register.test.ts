import type { SchoolGoods } from "@cendekia/api-client/procurement";
import { describe, expect, it } from "vitest";

import {
  estimated,
  goodsStatus,
  importedLines,
  labelCode,
  roomEntries,
  unchecked,
} from "./register";

describe("school registers", () => {
  it("imports tabular prices as whole rupiah within the limit", () => {
    const lines = importedLines("Kertas\t3\t50000\nTinta\t2\t60000");
    expect(lines && estimated(lines)).toBe(270000);
    for (const bad of [
      "Kertas\t1.5\t10",
      "Pena\t1\t-1",
      "Pena\t100000\t999999999999",
      "Pena\t1\t=1",
    ])
      expect(importedLines(bad)).toBeUndefined();
  });
  it("checks the whole room before bringing in equipment or stock", () => {
    const row = "lab-2\tLampu\tHibah\t2025\tBaik";
    const existing = ["A"];
    const read = (s: string) =>
      roomEntries(s, 2026, existing, {
        good: "Baik",
        broken: "Rusak berat",
        repair: "Perlu perbaikan",
      });
    expect(read(row + "\nB\tTinta\tBOS\t2024\t15\t2")).toMatchObject({
      rows: [
        { code: "LAB-2", condition: "good", quantity: 1 },
        { code: "B", consumable: true, quantity: 15, minimum: 2 },
      ],
    });
    for (const bad of [
      row,
      row.replace("lab-2", "A"),
      row.replace("2025", "2027"),
      row.replace("Baik", "??"),
      row.replace("Baik", "1\t-1"),
    ])
      expect(read(row + "\n" + bad)).toEqual({ bad: 2 });
  });
  it("accepts the printed code and refuses arbitrary URLs", () => {
    expect(labelCode(" lab/03-2 ")).toBe("LAB/03-2");
    expect(labelCode("https://invalid.example")).toBeUndefined();
  });
  it("keeps missing equipment and low stock distinct", () => {
    const r: SchoolGoods = {
      id: "a",
      version: 1,
      countedOn: "2025-06-01",
      registration: {
        item: "Kabel",
        code: "A",
        room: "Lab",
        condition: "good",
        quantity: 0,
        minimum: 0,
        year: 2024,
        source: "Hibah",
        custodianId: "b",
        consumable: false,
      },
    };
    const now = "2026-01-01";
    expect(unchecked(r, now)).toBe(true);
    expect(goodsStatus(r, now)).toBe("absent");
    expect(goodsStatus({ ...r, registration: { ...r.registration, consumable: true } }, now)).toBe(
      "low",
    );
    expect(goodsStatus({ ...r, loan: { borrowerId: "c", dueOn: now } }, now)).toBe("lent");
    expect(goodsStatus({ ...r, loan: { borrowerId: "c", dueOn: "2025-12-31" } }, now)).toBe(
      "overdue",
    );
  });
});
