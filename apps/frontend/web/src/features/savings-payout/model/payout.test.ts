import type { DuePayout, Payout, PayoutBatch } from "@cendekia/api-client/finance";
import { describe, expect, it } from "vitest";

import { busyClasses, inOrder, movesOf, paymentOf } from "./payout";

const batch = (over: Partial<PayoutBatch> = {}): PayoutBatch => ({
  id: "day",
  payOn: "2027-06-20",
  status: "waiting",
  classes: [
    {
      classGroupId: "4a",
      paidCount: 0,
      paidAmount: 0,
      remainingCount: 2,
      remainingAmount: 300_000,
    },
  ],
  requestedBy: "treasurer",
  requestedAt: "2027-06-10T02:00:00Z",
  requestedByYou: false,
  version: 1,
  ...over,
});
const everything = { plan: true, approve: true, cancel: true, close: true, pay: true };
const paidOne = [{ ...batch().classes[0]!, paidCount: 1, paidAmount: 100_000 }];

describe("payout days", () => {
  it("puts the nearest unfinished day first and finished days last", () => {
    const days = [
      batch({ id: "old", payOn: "2026-12-10", status: "closed" }),
      batch({ id: "later", payOn: "2027-06-25" }),
      batch({ id: "older", payOn: "2026-06-10", status: "cancelled" }),
      batch({ id: "now", payOn: "2027-06-18", status: "open" }),
    ];
    expect(inOrder(days).map(({ id }) => id)).toEqual(["now", "later", "old", "older"]);
    expect([...busyClasses(days.slice(0, 1))]).toEqual([]);
    expect([...busyClasses(days)]).toEqual(["4a"]);
  });

  it.each([
    ["a waiting day", batch(), { decide: true, cancel: true, close: false }],
    [
      "a day this person planned",
      batch({ requestedByYou: true }),
      { decide: false, cancel: true, close: false },
    ],
    [
      "an open day nobody was paid on",
      batch({ status: "open" }),
      { decide: false, cancel: true, close: true },
    ],
    [
      "an open day with a payment",
      batch({ status: "open", classes: paidOne }),
      { decide: false, cancel: false, close: true },
    ],
    ["a finished day", batch({ status: "closed" }), { decide: false, cancel: false, close: false }],
  ])("offers what fits %s", (_, day, moves) => {
    expect(movesOf(day, everything)).toEqual(moves);
  });
});

describe("finding a payment after a lost answer", () => {
  const due = (over: Partial<DuePayout>): DuePayout => ({
    accountId: "a",
    studentId: "s",
    reason: "scheduled",
    amount: 100_000,
    ...over,
  });
  const payment = (over: Partial<Payout>) =>
    ({ accountId: "a", postingDate: "2027-06-20", ...over }) as Payout;

  it("matches the day the line belongs to, never an earlier one", () => {
    const line = due({ batchId: "june" });
    expect(paymentOf(line, [payment({ batchId: "december" }), payment({})])).toBeUndefined();
    expect(paymentOf(line, [payment({ batchId: "june", id: "p" })])?.id).toBe("p");
  });

  it("matches a leaver's payment only from the day they left", () => {
    const line = due({ reason: "graduated", leftOn: "2027-06-15" });
    expect(paymentOf(line, [payment({ postingDate: "2027-06-01" })])).toBeUndefined();
    expect(paymentOf(line, [payment({ id: "p" })])?.id).toBe("p");
  });
});
