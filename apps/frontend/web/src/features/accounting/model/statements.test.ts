import type { FinancialStatement } from "@cendekia/api-client/accounting";
import { expect, test } from "vitest";

import {
  columnTitle,
  periodText,
  reportPeriod,
  reportRows,
  reportTable,
  type ReportKind,
} from "./statements";

/** Fees of 500, a grant of 300 of which 120 paid for paper, salaries of 200 and equipment for 50. */
const current: FinancialStatement = {
  from: "2026-07-01",
  to: "2026-12-31",
  position: [
    { line: "cash", kind: "asset", amount: 1430 },
    { line: "fixed", kind: "asset", amount: 50 },
    { line: "payable", kind: "liability", amount: 0 },
    { line: "savings", kind: "liability", amount: 400 },
  ],
  activities: [
    { line: "donation", kind: "income", free: 0, restricted: 300 },
    { line: "service", kind: "income", free: 500, restricted: 0 },
    { line: "salaries", kind: "expense", free: 200, restricted: 0 },
    { line: "administrative", kind: "expense", free: 120, restricted: 0 },
  ],
  netStart: { free: 600, restricted: 0 },
  netEnd: { free: 900, restricted: 180 },
  released: 120,
  adjusted: { free: 0, restricted: 0 },
  cashFlows: [
    { flow: "pupils", amount: 500 },
    { flow: "donors", amount: 300 },
    { flow: "staff", amount: -200 },
    { flow: "suppliers", amount: -120 },
    { flow: "savings", amount: 100 },
    { flow: "assets", amount: -50 },
  ],
  cashStart: 900,
  cashEnd: 1430,
  accounts: [],
};
const amounts = (kind: ReportKind) =>
  Object.fromEntries(reportRows(kind, { current }).map(({ label, now }) => [label, now]));

test("what the school owns equals what it owes and its net assets", () => {
  const rows = amounts("position");
  expect(rows["Total aset"]).toBe(1480);
  expect(rows["Total liabilitas dan aset neto"]).toBe(1480);
  expect(rows).not.toHaveProperty("Utang jangka pendek");
});

test("income and expenses end in the change of net assets", () => {
  const rows = amounts("activities");
  expect(rows["Total beban"]).toBe(-320);
  expect(rows["Total penghasilan komprehensif"]).toBe(480);
  const net = reportRows("netAssets", { current });
  const end = net.filter(({ label }) => label === "Saldo akhir").map(({ now }) => now);
  expect(end).toEqual([900, 180]);
  // Each half explains its end: start, surplus and what was released.
  const lines = net.filter(({ level }) => level === "line").map(({ now }) => now ?? 0);
  expect(lines.reduce((sum, amount) => sum + amount, 0)).toBe(1080);
});

test("the cash flows explain the change of cash", () => {
  const rows = amounts("cashFlows");
  expect(rows["Kenaikan (penurunan) neto kas dan setara kas"]).toBe(530);
  expect(rows["Kas dan setara kas pada akhir periode"]).toBe(1430);
});

test("the year before gets its own column, on paper and in the export", () => {
  const previous = { ...current, from: "2025-07-01", to: "2025-12-31" };
  const table = reportTable("position", { current, previous });
  expect(table.header).toHaveLength(3);
  expect(table.rows.every((row) => row.length === 3)).toBe(true);
  expect(columnTitle("position", previous)).toBe("2025");
  expect(columnTitle("activities", { from: "2026-07-01", to: "2027-06-30" })).toBe("2026/2027");
});

test("a period runs to today while its last month still runs", () => {
  expect(reportPeriod("2026-07", "2026-12", "2026-12-14").to).toBe("2026-12-14");
  expect(reportPeriod("2026-07", "2026-11", "2026-12-14").to).toBe("2026-11-30");
  expect(periodText("position", current)).toBe("Per 31 Desember 2026");
});
