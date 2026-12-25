import type { EmployeeSummary } from "@cendekia/api-client/hr";
import { describe, expect, it } from "vitest";

import { employeeTable, matching, toCheck } from "./employee";

const one: EmployeeSummary = {
  staffId: "1",
  name: "Sari Contoh Lestari",
  positions: ["teacher", "librarian"],
  employment: { status: "contract", certified: false },
  contract: {
    id: "c",
    kind: "contract",
    number: "012/K",
    duty: "",
    startsOn: "2026-07-13",
    endsOn: "2027-06-30",
    version: 1,
  },
};
const { employment: _, contract: __, ...unfilled } = one;

describe("what the office should check", () => {
  it.each([
    ["a contract with time left", one, undefined],
    ["a contract that ends", { ...one, alert: "ends-soon" as const }, "Berakhir 30 Juni 2027"],
    ["no contract left", { ...one, alert: "lapsed" as const }, "Kontrak habis"],
    ["an empty record", unfilled, "Belum diisi"],
  ])("%s", (_name, employee, text) => {
    expect(toCheck(employee)?.text).toBe(text);
  });
});

it("finds a person by any part of the name", () => {
  expect(matching([one], " lestari sari ")).toEqual([one]);
  expect(matching([one], "sari budi")).toEqual([]);
  expect(matching([one], "")).toEqual([one]);
});

it("exports a person without a record as empty cells", () => {
  const { header, rows } = employeeTable([one, unfilled]);
  expect(rows.map((row) => row.length)).toEqual([header.length, header.length]);
  expect(rows[0]).toContain("Guru, Pustakawan");
  expect(rows[1]?.slice(2)).toEqual(["", "", "", "", "", "", ""]);
});
