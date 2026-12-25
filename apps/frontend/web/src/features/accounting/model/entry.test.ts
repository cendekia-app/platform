import type { BookAccount } from "@cendekia/api-client/accounting";
import { expect, test } from "vitest";

import { draftLines, emptyLine, forOpening, moveLines, moves, route, sides, usable } from "./entry";

const account = (id: string, change: Partial<BookAccount>): BookAccount => ({
  id,
  code: "1000",
  name: id,
  kind: "asset",
  line: "cash",
  locked: false,
  fromFinance: false,
  archived: false,
  version: 1,
  ...change,
});
const cash = account("Kas kecil", {});
const feeCash = account("Kas biaya", { fromFinance: true });
const savings = account("Kas tabungan", { locked: true, fromFinance: true });
const tools = account("Peralatan", { line: "fixed" });
const debt = account("Utang usaha", { kind: "liability", line: "payable" });
const costs = account("Listrik", { kind: "expense", line: "administrative" });
const gifts = account("Sumbangan", { kind: "income", line: "donation" });
const old = account("Kas lama", { archived: true });
const all = [cash, feeCash, savings, tools, debt, costs, gifts, old];

test("an everyday entry offers only what fits, and never the savings of pupils", () => {
  const offered = (takes: (one: BookAccount) => boolean) =>
    usable(all)
      .filter(takes)
      .map(({ id }) => id);
  expect(offered(moves.expense.to.takes)).toEqual(["Peralatan", "Utang usaha", "Listrik"]);
  expect(offered(moves.expense.from.takes)).toEqual(["Kas kecil", "Kas biaya"]);
  expect(offered(moves.income.from.takes)).toEqual(["Peralatan", "Utang usaha", "Sumbangan"]);
  expect(offered(moves.transfer.to.takes)).toEqual(["Kas kecil", "Kas biaya"]);
});

test("the opening balance asks for nothing finance already knows", () =>
  expect(forOpening(all).map(({ id }) => id)).toEqual(["Kas kecil", "Peralatan", "Utang usaha"]));

test("an everyday entry debits what it is for and credits what it came from", () => {
  const lines = moveLines(costs.id, cash.id, "umum", 250_000);
  expect(sides(lines)).toEqual({ debit: 250_000, credit: 250_000 });
  expect(route(lines, (id) => id)).toBe("Kas kecil → Listrik");
});

test("typed lines carry their side as the sign", () => {
  const debit = { ...emptyLine("umum", "debit"), accountId: "a", amount: 70 };
  const credit = { ...emptyLine("umum", "credit"), accountId: "b", amount: 70 };
  expect(draftLines([debit, credit]).map(({ amount }) => amount)).toEqual([70, -70]);
});
