import { expect, it } from "vitest";

import {
  amountCap,
  deductionProblem,
  maxStudents,
  previewDeductions,
  type DeductionAccount,
} from "./deduction-repository";

const purpose = { id: "p", name: "Seragam", maxAmount: 50_000 };
const account = (name: string, balance: number, status: DeductionAccount["status"] = "active") => ({
  accountId: name,
  studentId: name,
  name,
  classId: "4B",
  className: "4B",
  balance,
  status,
});

it("charges active accounts, names the skipped and warns about a short balance", () => {
  const preview = previewDeductions(
    [account("A", 50_000), account("B", 10_000), account("C", 90_000, "frozen")],
    20_000,
  );
  expect(preview.total).toBe(40_000);
  expect(preview.short.map((item) => item.name)).toEqual(["B"]);
  expect(preview.skipped).toEqual([{ name: "C", reason: "account_frozen" }]);
});

it("names the pupils of the class who have no account", () => {
  const preview = previewDeductions([account("A", 50_000), account("C", 0, "closed")], 20_000, [
    { studentId: "A", name: "A" },
    { studentId: "C", name: "C" },
    { studentId: "D", name: "D" },
  ]);
  expect(preview.charged.map((item) => item.name)).toEqual(["A"]);
  expect(preview.skipped).toEqual([
    { name: "C", reason: "account_closed" },
    { name: "D", reason: "no_account" },
  ]);
});

it("holds the tighter of the purpose's cap and the school's", () => {
  expect(amountCap(purpose, { maxAmount: 30_000 })).toBe(30_000);
  expect(amountCap(purpose, { maxAmount: null })).toBe(50_000);
  expect(amountCap({ ...purpose, maxAmount: null }, undefined)).toBe(100_000_000);
});

const ready = { purpose, chosen: true, charged: 3, asked: 3, amount: 50_000, cap: 50_000 };
it.each([
  [{}, null],
  [{ purpose: undefined }, { field: "purpose", code: "missing" }],
  [{ chosen: false }, { field: "target", code: "missing" }],
  [{ charged: 0 }, { field: "target", code: "nobody" }],
  [
    { charged: maxStudents, asked: maxStudents + 1 },
    { field: "target", code: "too_many" },
  ],
  [{ amount: 0 }, { field: "amount", code: "missing" }],
  [{ amount: 50_001 }, { field: "amount", code: "exceeds" }],
])("a request with %j gives %j", (patch, problem) =>
  expect(deductionProblem({ ...ready, ...patch })).toEqual(problem),
);
