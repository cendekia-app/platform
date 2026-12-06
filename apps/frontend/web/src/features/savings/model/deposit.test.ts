import { describe, expect, it } from "vitest";

import { depositFormSchema } from "./deposit";

describe("depositFormSchema", () => {
  it("accepts a valid collective deposit", () => {
    const res = depositFormSchema.safeParse({
      lines: [{ accountId: "0196f3c2-7d1e-7b8a-9c4d-2e5f6a7b8c9d", amount: 5000 }],
    });
    expect(res.success).toBe(true);
  });

  it("rejects an empty deposit and a zero amount", () => {
    expect(depositFormSchema.safeParse({ lines: [] }).success).toBe(false);
    expect(
      depositFormSchema.safeParse({
        lines: [{ accountId: "0196f3c2-7d1e-7b8a-9c4d-2e5f6a7b8c9d", amount: 0 }],
      }).success,
    ).toBe(false);
  });
});
