import { describe, expect, it } from "vitest";

import { heldAfterReturns, refundReason, refundFits, refundDecision } from "./refund";

describe("returns through the original payment method", () => {
  it("keeps unallocated money separate from settled or returned money", () => {
    expect(heldAfterReturns({ captured: 120001, applied: 100000, refunded: 20000 })).toBe(1);
    expect(heldAfterReturns({ captured: 120001, applied: 100000, refunded: 20001 })).toBe(0);
  });
  it("uses the actual reason when known", () => {
    expect(refundReason("excess")).toBe("excess");
    expect(refundReason("duplicate")).toBe("duplicate");
    expect(refundReason("expired")).toBe("unallocated");
    expect(refundReason("unavailable")).toBe("unallocated");
  });
  it.each([0, -1, 1.5, 5001, NaN])("refuses %s when only 5000 is unreserved", (amount) => {
    expect(refundFits(5000, amount)).toBe(false);
  });
  it("accepts part or all of the unreserved amount", () => {
    expect(refundFits(5000, 1)).toBe(true);
    expect(refundFits(5000, 5000)).toBe(true);
  });
  it("requires a choice and keeps disputed payments out of approvals", () => {
    expect(refundDecision(false)).toBeUndefined();
    expect(refundDecision(true, "evidence_confirmed")).toBeUndefined();
    expect(refundDecision(false, "evidence_confirmed")?.decision).toBe("approve");
    expect(refundDecision(true, "duplicate")).toEqual({
      decision: "reject",
      decisionReason: "duplicate",
    });
  });
});
