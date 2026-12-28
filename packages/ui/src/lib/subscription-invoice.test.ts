import { expect, it } from "vitest";

import { estimateMonth, invoiceGroups, invoiceMonths } from "./subscription-invoice";

const plain = (text: string | undefined) => text?.replaceAll("\u00A0", " ");

it("names one month alone and a longer period by its ends", () => {
  expect(invoiceMonths({ fromMonth: "2026-09-01", toMonth: "2026-09-01" })).toBe("September 2026");
  expect(invoiceMonths({ fromMonth: "2026-09-01", toMonth: "2027-02-01" })).toBe(
    "September 2026 sampai Februari 2027",
  );
});

it("adds each school up and shows how every amount came about", () => {
  const school = { unitId: "a", unitName: "SD Contoh" };
  const groups = invoiceGroups([
    { kind: "onboarding", amount: 50_000 },
    {
      ...school,
      kind: "usage",
      month: "2026-11-01",
      days: 30,
      studentDays: 3000,
      rate: 2500,
      multiplierBp: 10_000,
      amount: 250_000,
    },
    {
      ...school,
      kind: "usage",
      month: "2026-12-01",
      days: 14,
      studentDays: 1407,
      rate: 2500,
      multiplierBp: 13_000,
      amount: 147_508,
    },
    { ...school, kind: "floor", month: "2026-12-01", days: 14, amount: 2492 },
  ]);
  expect(groups.map(({ name, amount }) => [name, amount])).toEqual([
    ["", 50_000],
    ["SD Contoh", 400_000],
  ]);
  expect(groups[1]?.lines.map(({ title, note }) => [title, plain(note)])).toEqual([
    ["November 2026", "Rata-rata 100 murid × Rp 2.500"],
    ["Desember 2026", "Rata-rata 100,5 murid × Rp 2.500 × 1,3 (14 dari 31 hari)"],
    ["Biaya minimum Desember 2026", "Selisih sampai batas minimum per unit"],
  ]);
});

it("estimates a whole month by the rule of an invoice", () => {
  const plan = { ratePerStudentMonth: 2500, termMultiplierBp: 13_000, unitFloorMonth: 150_000 };
  expect(estimateMonth(plan, 60)).toBe(195_000);
  expect(estimateMonth(plan, 20)).toBe(150_000);
  // Half a rupiah rounds up, as billing does.
  expect(estimateMonth({ ...plan, termMultiplierBp: 5000, unitFloorMonth: 0 }, 1)).toBe(1250);
  expect(
    estimateMonth({ ratePerStudentMonth: 1, termMultiplierBp: 5000, unitFloorMonth: 0 }, 1),
  ).toBe(1);
});
