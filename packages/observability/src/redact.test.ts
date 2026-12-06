import { describe, expect, it } from "vitest";

import { redact } from "./redact";

describe("redact", () => {
  it("hides sensitive keys at any depth and keeps the rest", () => {
    const out = redact({
      student_id: "s1",
      NISN: "0098765432",
      guardian: { phone: "0812", relation: "ibu" },
      rows: [{ email: "a@b.c" }],
    });
    expect(out).toEqual({
      student_id: "s1",
      NISN: "[redacted]",
      guardian: { phone: "[redacted]", relation: "ibu" },
      rows: [{ email: "[redacted]" }],
    });
  });
  it("survives circular objects", () => {
    const a: Record<string, unknown> = {};
    a.self = a;
    expect(redact(a)).toEqual({ self: "[circular]" });
  });
});
