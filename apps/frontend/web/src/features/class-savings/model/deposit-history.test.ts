import { describe, expect, it } from "vitest";

import { canCorrect, correctionProblem, maxLine, standingOf } from "./deposit-history";

const reason = "Salah ketik nol";

it.each([
  [{ kind: "amount", amount: 5_000, reason }, null],
  [
    { kind: "amount", amount: 0, reason },
    { field: "amount", code: "missing" },
  ],
  [
    { kind: "amount", amount: 50_000, reason },
    { field: "amount", code: "same" },
  ],
  [
    { kind: "amount", amount: maxLine + 1, reason },
    { field: "amount", code: "exceeds" },
  ],
  [
    { kind: "amount", amount: 5_000, reason: "  salah   " },
    { field: "reason", code: "short" },
  ],
  [{ kind: "cancel", amount: 0, reason }, null],
  [
    { kind: "cancel", amount: 0, reason: "" },
    { field: "reason", code: "short" },
  ],
] as const)("a correction with %j gives %j", (draft, problem) =>
  expect(correctionProblem(draft, 50_000)).toEqual(problem),
);

it("corrects a line once", () => {
  const line = { id: "l", receiptNumber: "TB-1", student: "A", amount: 5_000 };
  expect(canCorrect({ ...line, status: "pending" })).toBe(true);
  expect(canCorrect({ ...line, status: "credited" })).toBe(true);
  expect(canCorrect({ ...line, status: "voided" })).toBe(false);
  expect(canCorrect({ ...line, status: "corrected" })).toBe(false);
});

describe("standingOf", () => {
  it("counts a corrected line at its new amount and leaves out a cancelled one", () => {
    expect(
      standingOf([
        { amount: 73_000, corrected: 37_000, status: "corrected" },
        { amount: 20_000, corrected: 0, status: "corrected" },
        { amount: 10_000, status: "credited" },
      ]),
    ).toEqual({ standing: 47_000, corrected: 2 });
  });

  it("leaves out what a correction voided", () => {
    expect(
      standingOf([
        { amount: 50_000, corrected: 0, status: "corrected" },
        { amount: 15_000, status: "voided" },
        { amount: 10_000, status: "credited" },
        { amount: 5_000, status: "pending" },
      ]),
    ).toEqual({ standing: 15_000, corrected: 2 });
  });
});
