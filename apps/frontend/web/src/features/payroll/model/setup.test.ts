import type { PayComponent, PaySetup } from "@cendekia/api-client/payroll";
import { expect, it } from "vitest";

import { rateMonths, ratesDue } from "./rates";
import { changed, draftOf, emptyOpening, formOf, monthly } from "./setup";
import { linesOf, slipForm } from "./slip-draft";

const component = (id: string, kind: PayComponent["kind"]): PayComponent => ({
  id,
  kind,
  name: id,
  archived: false,
  version: 1,
});
const blank: PaySetup = { staffId: "a", name: "Tari Contoh", positions: ["teacher"], version: 1 };
const paid: PaySetup = {
  ...blank,
  setup: {
    terms: draftOf(blank).terms,
    amounts: [
      { componentId: "basic", amount: 4_000_000 },
      { componentId: "lesson", amount: 50_000 },
      { componentId: "loan", amount: 250_000 },
    ],
  },
};

it("leaves out components without an amount", () => {
  const draft = { ...draftOf(paid), amounts: { basic: 0, lesson: 60_000 } };
  expect(formOf(draft).amounts).toEqual([{ componentId: "lesson", amount: 60_000 }]);
});

it("counts work as unsaved only when something differs", () => {
  const draft = draftOf(paid);
  expect(changed(paid, draft)).toBe(false);
  expect(changed(paid, { ...draft, amounts: { ...draft.amounts, meal: 0 } })).toBe(false);
  expect(changed(paid, { ...draft, amounts: { ...draft.amounts, basic: 4_100_000 } })).toBe(true);
  expect(changed(paid, { ...draft, opening: emptyOpening(2026) })).toBe(true);
});

it("adds up what is certain every month, without lessons or deductions", () => {
  const known = [
    component("basic", "fixed"),
    component("lesson", "lesson"),
    component("loan", "deduction"),
  ];
  expect(monthly(paid, known)).toBe(4_000_000);
  expect(monthly(blank, known)).toBe(0);
});

it("keeps the sign of an earning that was taken back", () => {
  const line = { componentId: "meal", name: "Makan", kind: "variable" as const };
  const lines = linesOf({ lines: [{ ...line, lessons: 0, rate: 0, amount: -75_000 }] });
  expect(lines[0]).toMatchObject({ amount: 75_000, less: true });
  expect(slipForm(true, lines)).toEqual({
    final: true,
    lines: [{ componentId: "meal", lessons: 0, amount: -75_000 }],
  });
});

it("asks for new rates in a new year and offers the months still free", () => {
  const school = [
    {
      month: "2026-03",
      accidentRate: 24,
      minimumWage: 1,
      pensionCeiling: 1,
      source: "x",
      version: 1,
    },
  ];
  expect(ratesDue(school, "2026-12-25")).toBe(false);
  expect(ratesDue(school, "2027-01-04")).toBe(true);
  expect(ratesDue([], "2027-01-04")).toBe(false);
  expect(rateMonths(school, "2026-12-25")).not.toContain("2026-03");
  expect(rateMonths(school, "2026-12-25").at(-1)).toBe("2027-02");
});
