import { describe, expect, it } from "vitest";

import { isReleased } from "./flags";

describe("isReleased", () => {
  const flags = [
    { key: "finance.teller_deposit", enabled: true },
    { key: "finance.payout", enabled: false },
  ];

  it.each([
    ["a feature behind no flag", undefined, true],
    ["a flag that is on", "finance.teller_deposit" as const, true],
    ["a flag that is off", "finance.payout" as const, false],
    ["a flag the unit has no value for", "search.task_inbox" as const, false],
  ])("reads %s", (_, flag, released) => {
    expect(isReleased(flags, flag)).toBe(released);
  });
});
