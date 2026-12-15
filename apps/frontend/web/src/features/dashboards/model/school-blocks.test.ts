import { describe, expect, it } from "vitest";

import { shownStats } from "./school-blocks";

describe("shownStats", () => {
  it("keeps the first four bought blocks in order", () => {
    expect(shownStats(() => true)).toEqual(["attendance", "billing", "reportCards", "staff"]);
  });

  it("drops a block whose module or part the school has not bought", () => {
    const savingsOnly = shownStats((ref) => ref.module === "finance" && ref.part === "savings");
    expect(savingsOnly).toEqual(["savings"]);
    expect(shownStats(() => false)).toEqual([]);
  });
});
