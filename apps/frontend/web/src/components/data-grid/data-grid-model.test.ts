import { describe, expect, it } from "vitest";

import {
  applyRules,
  compareCells,
  describeRule,
  matchesRule,
  nextSort,
  sortRows,
  summarize,
  type FilterField,
} from "./data-grid-model";

type Row = { name: string; score: number | null };
const names = (s: Row[]) => s.map((r) => r.name);
const value = (row: Row, id: string) => row[id as keyof Row];
const rows: Row[] = [
  { name: "Citra", score: 70 },
  { name: "ana", score: null },
  { name: "Budi", score: 90 },
  { name: "Dewi", score: 70 },
];

describe("compareCells", () => {
  it("orders numbers numerically, text without case and empties last", () => {
    expect(compareCells(9, 10)).toBeLessThan(0);
    expect(compareCells("ana", "Budi")).toBeLessThan(0);
    expect(compareCells("Kelas 2", "Kelas 10")).toBeLessThan(0);
    expect(compareCells(null, 1)).toBeGreaterThan(0);
    expect(compareCells("", null)).toBe(0);
  });
});

describe("sortRows", () => {
  it("keeps equal rows in place and empties last in both directions", () => {
    expect(names(sortRows(rows, { id: "score", dir: "asc" }, value))).toEqual([
      "Citra",
      "Dewi",
      "Budi",
      "ana",
    ]);
    expect(names(sortRows(rows, { id: "score", dir: "desc" }, value))).toEqual([
      "Budi",
      "Citra",
      "Dewi",
      "ana",
    ]);
  });

  it("returns the rows untouched without a sort", () => {
    expect(sortRows(rows, null, value)).toBe(rows);
  });
});

describe("nextSort", () => {
  it("cycles ascending, descending, unsorted", () => {
    expect(nextSort(null, "a")).toEqual({ id: "a", dir: "asc" });
    expect(nextSort({ id: "a", dir: "asc" }, "a")).toEqual({ id: "a", dir: "desc" });
    expect(nextSort({ id: "a", dir: "desc" }, "a")).toBeNull();
    expect(nextSort({ id: "a", dir: "desc" }, "b")).toEqual({ id: "b", dir: "asc" });
  });
});

describe("matchesRule", () => {
  it("compares numeric ranges as numbers and open ends as unbounded", () => {
    const rule = { id: "r", field: "score", op: "between" as const, value: "60", value2: "75" };
    expect(matchesRule(70, rule, "number")).toBe(true);
    expect(matchesRule(9, rule, "number")).toBe(false);
    expect(matchesRule(null, rule, "number")).toBe(false);
    expect(matchesRule(500, { ...rule, value2: "" }, "number")).toBe(true);
  });

  it("compares ISO dates as text", () => {
    const rule = {
      id: "r",
      field: "d",
      op: "between" as const,
      value: "2026-01-01",
      value2: "2026-06-30",
    };
    expect(matchesRule("2026-03-15", rule, "date")).toBe(true);
    expect(matchesRule("2026-07-01", rule, "date")).toBe(false);
  });

  it("matches text by containment or equality, ignoring case", () => {
    expect(
      matchesRule("Budi Santoso", { id: "r", field: "n", op: "contains", value: "budi" }, "text"),
    ).toBe(true);
    expect(matchesRule("Lunas", { id: "r", field: "s", op: "is", value: "lunas" }, "option")).toBe(
      true,
    );
    expect(matchesRule("Lunas", { id: "r", field: "s", op: "is", value: "lun" }, "option")).toBe(
      false,
    );
  });
});

describe("applyRules", () => {
  const fields: FilterField[] = [{ id: "score", label: "Nilai", kind: "number" }];

  it("keeps rows that pass every rule and ignores unknown fields", () => {
    const kept = applyRules(
      rows,
      [
        { id: "a", field: "score", op: "between", value: "70", value2: "" },
        { id: "b", field: "missing", op: "is", value: "x" },
      ],
      fields,
      value,
    );
    expect(kept.map((r) => r.name)).toEqual(["Citra", "Budi", "Dewi"]);
  });
});

describe("describeRule", () => {
  it("shows the option label, or a range with open ends", () => {
    const field: FilterField = {
      id: "s",
      label: "Status",
      kind: "option",
      options: [{ value: "paid", label: "Lunas" }],
    };
    expect(describeRule({ id: "r", field: "s", op: "is", value: "paid" }, field)).toBe("Lunas");
    expect(
      describeRule({ id: "r", field: "n", op: "between", value: "60", value2: "" }, field),
    ).toBe("60–…");
  });
});

describe("summarize", () => {
  it("sums, averages and counts only what it can", () => {
    const values = [70, null, 90, ""];
    expect(summarize(values, "sum")).toBe(160);
    expect(summarize(values, "avg")).toBe(80);
    expect(summarize(values, "count")).toBe(2);
    expect(summarize(values, "max")).toBe(90);
    expect(summarize([], "min")).toBe(0);
  });
});
