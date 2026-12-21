import { expect, it } from "vitest";

import { validPeriod } from "./report-period";
it("accepts 366 inclusive days and refuses reversed, future, empty and longer ranges", () => {
  const today = "2024-12-31";
  for (const [from, to, ok] of [
    ["2024-01-01", today, true],
    [today, today, true],
    ["2023-12-31", today, false],
    [today, "2025-01-01", false],
    [today, "2024-01-01", false],
    ["", today, false],
  ] as const)
    expect(validPeriod({ from, to }, today)).toBe(ok);
});
