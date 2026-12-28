import { describe, expect, it } from "vitest";

import { ageSeconds, gateSecret, restoreReader, scanCode } from "./scans";

const scan = { code: "0000098765", key: crypto.randomUUID(), at: 90000000 };

describe("a supervised reader", () => {
  it("accepts only chip numbers or a digital card", () => {
    expect(scanCode(scan.code + "\r")).toBe(scan.code);
    expect(scanCode("CDK1:" + "A".repeat(26))).toBe("A".repeat(26));
    expect(scanCode("12345")).toBeUndefined();
    expect(scanCode("CDK1:" + scan.code)).toBeUndefined();
  });
  it("keeps a stable scan across reload and only sends an age", () => {
    const reader = { token: gateSecret(32), pending: [scan] };
    expect(restoreReader(JSON.stringify(reader))).toEqual(reader);
    expect(ageSeconds(scan, scan.at + 5099)).toBe(5);
    expect(ageSeconds(scan, scan.at + 86400000)).toBe(86400);
    expect(ageSeconds(scan, scan.at + 86401000)).toBeNull();
    expect(ageSeconds(scan, scan.at - 1)).toBeNull();
    expect(gateSecret(8)).toMatch(/^[a-f0-9]{16}$/);
  });
  it("refuses a broken pairing or queue", () => {
    expect(restoreReader(null)).toBeNull();
    expect(() => restoreReader("bad")).toThrow(SyntaxError);
    expect(() =>
      restoreReader(JSON.stringify({ token: gateSecret(32), pending: [{ ...scan, code: "?" }] })),
    ).toThrow("Unreadable gate queue");
    expect(() => restoreReader(JSON.stringify({ token: "", pending: [scan] }))).toThrow(
      "Unreadable gate queue",
    );
  });
});
