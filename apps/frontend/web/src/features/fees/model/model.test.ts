import { describe, expect, it } from "vitest";

import { amounts, fits, mostBills, pickedOnly, reference, split, sum, type Line } from "./payment";
import { currentPeriod, dueOf, monthsBetween, periodsOf, splitTerms } from "./periods";

const bill = (id: string, balance: number, overdueDays = 0) => ({
  id,
  balance,
  overdueDays,
  dueOn: "2026-12-10",
});

describe("a payment at the desk", () => {
  it("suggests what is late, or the oldest bill when nothing is", () => {
    expect(amounts([bill("a", 100, 40), bill("b", 100, 9), bill("c", 100)], {})).toEqual({
      a: 100,
      b: 100,
    });
    expect(amounts([bill("a", 100), bill("b", 100)], {})).toEqual({ a: 100 });
  });

  it("keeps each pupil's money apart and drops a pupil who pays nothing", () => {
    const lines: Line[] = [
      { studentId: "x", bills: [bill("a", 100, 3), bill("b", 50)], edits: { b: 20 } },
      { studentId: "y", bills: [bill("c", 70)], edits: { c: null } },
      { studentId: "z", bills: [bill("d", 70)], edits: {} },
    ];
    const pupils = split(lines);
    expect(pupils.map(({ studentId, amount }) => [studentId, amount])).toEqual([
      ["x", 120],
      ["z", 70],
    ]);
    for (const { amount, allocations } of pupils)
      expect(sum(allocations.map((part) => part.amount))).toBe(amount);
  });

  it("refuses more than what is left and more bills than one receipt holds", () => {
    expect(fits([{ studentId: "x", bills: [bill("a", 100)], edits: { a: 101 } }])).toBe(false);
    // An amount being retyped is not a payment yet.
    expect(fits([{ studentId: "x", bills: [bill("a", 100)], edits: { a: 0 } }])).toBe(false);
    const many = Array.from({ length: mostBills + 1 }, (_, i) => bill(String(i), 10));
    const edits = Object.fromEntries(many.map(({ id }) => [id, 10]));
    expect(fits([{ studentId: "x", bills: many, edits }])).toBe(false);
    // The suggestion itself never goes over the limit.
    const lateBills = many.map(({ id, balance }) => bill(id, balance, 5));
    expect(fits([{ studentId: "x", bills: lateBills, edits: {} }])).toBe(true);
  });

  it("writes a file number in the letters the record accepts", () => {
    expect(reference(" 012/SK/VII/2026 ")).toBe("012-SK-VII-2026");
    expect(reference("///")).toBe("");
  });
});

describe("a payment recorded again", () => {
  it("settles only the bills that were picked", () => {
    const bills = [
      { id: "a", balance: 100, overdueDays: 5, dueOn: "2026-12-10" },
      { id: "b", balance: 200, overdueDays: 0, dueOn: "2027-01-10" },
    ];
    expect(amounts(bills, pickedOnly(bills, {}))).toEqual({});
    expect(amounts(bills, pickedOnly(bills, { b: 150 }))).toEqual({ b: 150 });
  });
});

describe("the periods of a plan", () => {
  const spp = {
    kind: "spp" as const,
    amount: 350_000,
    schedule: { opensOn: "2026-07-13", closesOn: "2027-06-19", eligibilityDay: 1, dueDay: 5 },
  };

  it("bills a school year month by month", () => {
    const months = monthsBetween(spp.schedule.opensOn, spp.schedule.closesOn);
    expect([months.length, months[0], months.at(-1)]).toEqual([12, "2026-07", "2027-06"]);
    expect(dueOf(spp, "2026-12")).toBe("2026-12-05");
    expect(dueOf(spp, "2026-07")).toBe("2026-07-13");
    expect(currentPeriod(spp, "2026-12-24")).toBe("2026-12");
    expect(currentPeriod(spp, "2026-05-01")).toBe("2026-07");
  });

  it("splits a fee into terms that add up", () => {
    const installments = splitTerms(1_000_000, 3, "2026-11-15", "2026-07-13");
    expect(installments.map(({ dueOn }) => dueOn)).toEqual([
      "2026-11-15",
      "2026-12-15",
      "2027-01-15",
    ]);
    expect(sum(installments.map(({ amount }) => amount))).toBe(1_000_000);
    const plan = {
      kind: "admission" as const,
      amount: 1_000_000,
      schedule: { opensOn: "2026-07-13", closesOn: "2027-06-19", installments },
    };
    expect(periodsOf(plan)).toEqual(["term_01", "term_02", "term_03"]);
  });
});
