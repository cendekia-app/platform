import { expect, it } from "vitest";

import { billActions } from "./bill-actions";

it("keeps review open without offering to pay twice", () => {
  expect(billActions("review", 25000, true)).toEqual({
    request: false,
    refresh: true,
    reloadBills: false,
  });
  expect(billActions("paid", 25000, true)).toEqual({
    request: false,
    refresh: false,
    reloadBills: true,
  });
});
it("allows a new instruction for an outstanding bill only", () => {
  for (const status of ["partial", "changed", "expired", "pending"] as const) {
    expect(billActions(status, 25000, true).request).toBe(true);
    expect(billActions(status, 0, true).request).toBe(false);
    expect(billActions(status, 25000, false).request).toBe(false);
  }
});
