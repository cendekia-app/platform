import type { BookAccount, BookBudget } from "@cendekia/api-client/accounting";
import { expect, test } from "vitest";

import { budgetGroups, overspent, plannedAmounts, used } from "./budget";

const account = (id: string, kind: BookAccount["kind"], archived = false): BookAccount => ({
  id,
  code: "1000",
  name: id,
  kind,
  line: "service",
  locked: false,
  fromFinance: false,
  archived,
  version: 1,
});
const accounts = [
  account("fees", "income"),
  account("salaries", "expense"),
  account("paper", "expense"),
  account("cash", "asset"),
  account("old", "expense", true),
  account("older", "expense", true),
];
const budget: BookBudget = {
  year: 2026,
  from: "2026-07-01",
  to: "2027-06-30",
  state: "draft",
  planned: [
    { accountId: "fees", amount: 900 },
    { accountId: "salaries", amount: 600 },
  ],
  actual: [
    { accountId: "salaries", amount: 650 },
    { accountId: "old", amount: 10 },
  ],
  version: 1,
};

test("a budget has income and expenses, and an archived account only where it was used", () => {
  const [income, expense] = budgetGroups(accounts, budget);
  expect(income?.planned).toBe(900);
  expect(expense?.rows.map(({ account: { id } }) => id)).toEqual(["salaries", "paper", "old"]);
  expect(expense?.actual).toBe(660);
});

test("typed amounts replace the plan, and an emptied one leaves it", () => {
  const groups = budgetGroups(accounts, budget, { salaries: 0, paper: 40 });
  expect(plannedAmounts(groups)).toEqual([
    { accountId: "fees", amount: 900 },
    { accountId: "paper", amount: 40 },
  ]);
});

test("spending over the plan is marked, earning more is not", () => {
  const row = { account: account("salaries", "expense"), planned: 600, actual: 650 };
  expect(overspent("expense", row)).toBe(true);
  expect(overspent("income", row)).toBe(false);
  expect(used(row)).toBe(108);
  expect(used({ planned: 0, actual: 5 })).toBeUndefined();
});
