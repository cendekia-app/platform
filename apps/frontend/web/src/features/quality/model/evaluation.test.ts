import type { Evaluation, Improvement } from "@cendekia/api-client/quality";
import { describe, expect, it } from "vitest";

import {
  byComponent,
  evaluationTable,
  evaluationYears,
  improvementState,
  judged,
  nextOpen,
  writable,
} from "./evaluation";

const today = "2027-02-12";
const topic = (number: number, component: string, level = 0) => ({
  number,
  component,
  text: `Butir ${number}`,
  level,
  evidence: "",
  version: 1,
});
const items = [
  topic(1, "Kinerja pendidik", 3),
  topic(2, "Kinerja pendidik"),
  topic(3, "Iklim lingkungan belajar", 1),
];
const improvement = (rest: Partial<Improvement> = {}): Improvement => ({
  id: "i1",
  year: 2027,
  item: 3,
  plan: "Saling mengamati kelas",
  lead: "Wakil kepala",
  dueOn: "2027-03-01",
  cancelled: false,
  doneNote: "",
  version: 1,
  ...rest,
});

describe("self-evaluation", () => {
  it("keeps the order of the decree and finds where to go on", () => {
    expect(byComponent(items).map(({ component, topics }) => [component, topics.length])).toEqual([
      ["Kinerja pendidik", 2],
      ["Iklim lingkungan belajar", 1],
    ]);
    expect(judged(items)).toBe(2);
    expect(nextOpen(items)).toBe(2);
    expect(nextOpen(items.filter(({ level }) => level > 0))).toBeUndefined();
  });

  it("lets a school write about the years next to this one only", () => {
    expect([2025, 2026, 2027, 2028, 2029].filter((year) => writable(year, today))).toEqual([
      2026, 2027, 2028,
    ]);
    expect(evaluationYears(today, [2024, 2026, 2028])).toEqual([2028, 2027, 2026, 2024]);
  });

  it("tells where an improvement stands", () => {
    expect(improvementState(improvement(), today).text).toBe("Berjalan");
    expect(improvementState(improvement({ dueOn: today }), today).text).toBe("Berjalan");
    expect(improvementState(improvement({ dueOn: "2027-02-11" }), today).text).toBe(
      "Lewat tenggat",
    );
    // Done late is still done, and a cancelled one is never late.
    expect(
      improvementState(improvement({ dueOn: "2027-01-01", doneOn: "2027-02-01" }), today).text,
    ).toBe("Selesai");
    expect(
      improvementState(improvement({ dueOn: "2027-01-01", cancelled: true }), today).text,
    ).toBe("Dibatalkan");
  });

  it("exports a row for each improvement and for an item without one", () => {
    const evaluation: Evaluation = {
      year: 2027,
      source: "",
      version: 1,
      items,
      improvements: [improvement(), improvement({ id: "i2", plan: "Pelatihan" })],
    };
    const { header, rows } = evaluationTable(evaluation, today);
    expect(rows).toHaveLength(4);
    expect(rows.every((row) => row.length === header.length)).toBe(true);
    expect(rows[0]).toEqual(["Kinerja pendidik", "1. Butir 1", "Baik", "", "", "", "", ""]);
    expect(rows[3]?.[4]).toBe("Pelatihan");
  });
});
