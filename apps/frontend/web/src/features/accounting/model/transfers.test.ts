import type { Contribution, ContributionMonth } from "@cendekia/api-client/accounting";
import { describe, expect, it } from "vitest";

import { owed, shareOf, standing, transferMark, undoable } from "./transfers";

const today = "2026-12-14";
const month = (day: string, sent = 0, received = 0, due?: number): ContributionMonth => ({
  month: day,
  sent,
  received,
  ...(due === undefined ? {} : { due }),
});

describe("a month of a contribution", () => {
  it.each([
    ["unpaid", month("2026-11-01", 0, 0, 500), 0],
    ["part", month("2026-11-01", 200, 200, 500), 0],
    ["on_way", month("2026-11-01", 500, 200, 500), 0],
    ["paid", month("2026-11-01", 500, 500, 500), 0],
    ["nothing", month("2026-11-01", 0, 0, 0), 250],
    ["running", month("2026-12-01", 0, 0, 0), 250],
    ["running", month("2026-12-01", 100, 100, 500), 250],
    ["unpaid", month("2026-12-01", 0, 0, 500), 0],
    ["unpaid", month("2026-11-01"), 250],
    ["running", month("2026-12-01"), 250],
    ["on_way", month("2026-11-01", 300, 0), 250],
    ["paid", month("2026-11-01", 300, 300), 250],
  ] as const)("is %s", (want, one, share) => {
    expect(standing(one, share, today)).toBe(want);
  });
});

it("asks a school for the oldest month first and leaves out what the office reads", () => {
  const base = { share: 0, amount: 500, name: "Iuran", version: 1, firstMonth: "2026-10-01" };
  const other = { id: "u", name: "Kantor" };
  const items: Contribution[] = [
    {
      ...base,
      other,
      id: "a",
      out: true,
      months: [month("2026-12-01", 0, 0, 500), month("2026-11-01", 500, 500, 500)],
    },
    { ...base, other, id: "b", out: true, months: [month("2026-10-01", 100, 0, 500)] },
    { ...base, other, id: "c", out: false, months: [month("2026-10-01", 0, 0, 500)] },
  ];
  expect(owed(items, today).map(({ contribution }) => contribution.id)).toEqual(["b", "a"]);
});

it("reads a share as a person types it", () => {
  expect([shareOf("2,5"), shareOf("10"), shareOf(" 0.25 "), shareOf("100")]).toEqual([
    250, 1000, 25, 10_000,
  ]);
  for (const wrong of ["", "0", "101", "1,234", "-1", "lima"])
    expect(shareOf(wrong)).toBeUndefined();
});

it("lets each side undo only what it did", () => {
  const states = ["sent", "received", "refused", "cancelled"] as const;
  expect(states.map((state) => undoable({ state, out: true }))).toEqual([
    "cancel",
    undefined,
    "cancel",
    undefined,
  ]);
  expect(states.map((state) => undoable({ state, out: false }))).toEqual([
    undefined,
    "receipt",
    "refusal",
    undefined,
  ]);
  expect(transferMark({ state: "sent", out: false }).tone).toBe("warning");
});
