import { describe, expect, it } from "vitest";

import { badgeCount } from "./badge-count";

describe("badgeCount", () => {
  it.each([
    ["a single notice", 1, "1"],
    ["the most spelled out", 99, "99"],
    ["one past the most", 100, "99+"],
    ["a lower limit", 12, "9+", 9],
  ])("%s", (_, count, shown, max?: number) => {
    expect(badgeCount(count, max)).toBe(shown);
  });
});
