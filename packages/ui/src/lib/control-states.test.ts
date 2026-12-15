import { describe, expect, it } from "vitest";

import { controlGroupStates } from "./control-states";

describe("controlGroupStates", () => {
  // A NumberInput at its limit disables one step button; that must not dim the whole control.
  it("reads the disabled state from the input, not from any disabled child", () => {
    expect(controlGroupStates).not.toMatch(/(^| )has-disabled:/);
    expect(controlGroupStates).toContain("has-[input:disabled]:opacity-60");
  });
});
