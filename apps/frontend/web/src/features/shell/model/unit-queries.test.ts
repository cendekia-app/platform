import { describe, expect, it } from "vitest";

import { heldByUnit } from "./unit-queries";

describe("heldByUnit", () => {
  it.each([
    [["shell", "context", "sd"], "sd", true],
    [["savings", "accounts", "sd"], "sd", true],
    [["savings", "accounts", "smp"], "sd", false],
    [["shell", "workspace"], "sd", false],
    [["shell", "context", null], null, true],
    [["savings", "accounts", "sd"], null, false],
    [["shell", "workspace"], null, false],
  ] as const)("%j is held by %j: %s", (key, unit, want) => {
    expect(heldByUnit(key, unit)).toBe(want);
  });
});
