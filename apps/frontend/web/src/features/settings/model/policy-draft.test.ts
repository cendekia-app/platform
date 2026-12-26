import { expect, it } from "vitest";

import { draftProblem, toDecide } from "./policy-draft";
import { jakartaToday, valueText } from "./policy-text";
import type { Policy, PolicyChange } from "./settings-repository";

const limit: Policy = {
  key: "finance.withdrawal_max_amount",
  module: "finance",
  type: "amount_limit",
  money: true,
  constraints: { minAmount: 1, maxAmount: 100_000_000, noLimitAllowed: true },
  value: { noLimit: true },
  isDefault: true,
};

it("refuses an unchanged value and an amount outside the limits", () => {
  expect(draftProblem(limit, { noLimit: true })).toContain("Nilai masih sama");
  expect(draftProblem(limit, {})).toContain("Rp 1");
  expect(draftProblem(limit, { amount: 100_000_001 })).not.toBeNull();
  expect(draftProblem(limit, { amount: 300_000 })).toBeNull();
});

it("keeps times on five-minute steps inside the allowed hours", () => {
  const time: Policy = {
    ...limit,
    type: "time_of_day",
    constraints: { earliest: "06:00", latest: "20:00" },
    value: { timeOfDay: "13:00" },
  };
  for (const timeOfDay of ["13:02", "05:55", "20:05", ""])
    expect(draftProblem(time, { timeOfDay })).not.toBeNull();
  expect(draftProblem(time, { timeOfDay: "13:05" })).toBeNull();
});

it("words values and reads today in Jakarta", () => {
  expect(valueText({ weekdays: [6, 1, 2, 3, 4, 5] })).toBe("Senin–Sabtu");
  expect(valueText({ weekdays: [1, 3] })).toBe("Senin, Rabu");
  expect(jakartaToday(new Date("2027-01-10T18:00:00Z"))).toBe("2027-01-11");
});

it("leaves a person's own proposal to someone else", () => {
  const change = (id: string, status: PolicyChange["status"], proposedBy: string) =>
    ({ id, status, proposedBy }) as PolicyChange;
  const changes = [
    change("own", "proposed", "me"),
    change("colleague", "proposed", "other"),
    change("done", "approved", "other"),
  ];
  expect(toDecide(changes, "me").map(({ id }) => id)).toEqual(["colleague"]);
});
