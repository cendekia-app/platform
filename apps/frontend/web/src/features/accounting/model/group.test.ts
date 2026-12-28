import type { FinancialStatement, FoundationStatements } from "@cendekia/api-client/accounting";
import { describe, expect, it } from "vitest";

import { groupColumns, groupTable, groupYears, unmatchedParties } from "./group";

const statement = (more: Partial<FinancialStatement> = {}): FinancialStatement => ({
  from: "2027-01-01",
  to: "2027-02-12",
  position: [],
  activities: [],
  netStart: { free: 0, restricted: 0 },
  netEnd: { free: 0, restricted: 0 },
  released: 0,
  adjusted: { free: 0, restricted: 0 },
  cashFlows: [],
  cashStart: 0,
  cashEnd: 0,
  accounts: [],
  ...more,
});
const group: FoundationStatements = {
  total: statement({ position: [{ line: "cash", kind: "asset", amount: 700 }] }),
  unmatched: 250,
  units: [
    {
      unitId: "sd",
      name: "SD",
      level: "sd",
      statement: statement({
        position: [{ line: "cash", kind: "asset", amount: 700 }],
        activities: [{ line: "to_units", kind: "expense", free: 250, restricted: 0 }],
      }),
    },
    { unitId: "tk", name: "TK", level: "tk" },
  ],
};

describe("the statements of a foundation", () => {
  it("starts with the total and leaves out a school without books", () => {
    expect(groupColumns(group).map(({ key }) => key)).toEqual(["total", "sd"]);
    expect(groupTable("position", group).rows).toContainEqual(["Kas dan setara kas", 700, 700]);
  });

  it("names who sent money that nobody received", () => {
    expect(unmatchedParties(group)).toEqual([expect.stringMatching(/^SD mengirim Rp\s250$/)]);
    expect(unmatchedParties({ ...group, unmatched: 0 })).toEqual([]);
  });

  it("offers school years and calendar years that have started", () => {
    const years = groupYears("2027-02-12");
    expect(years.map(({ label }) => label)).toEqual([
      "2027",
      "2026/2027",
      "2026",
      "2025/2026",
      "2025",
    ]);
    expect(years[0]?.months).toEqual(["2027-01", "2027-02"]);
  });
});
