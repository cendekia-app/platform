import { expect, it } from "vitest";

import { scannedCode } from "./card-code";

it("extracts only a valid savings card from a printed QR or a bare code", () => {
  const code = "ABCDEFGHIJKLMNOPQRSTUVWXYZ";
  expect(scannedCode("CDK1:" + code)).toBe(code);
  expect(scannedCode(code)).toBe(code);
  for (const invalid of [
    "CDK2:" + code,
    "CDK1:" + code + "A",
    "CDK1:" + "1".repeat(26),
    "https://example.invalid/" + code,
  ]) {
    expect(scannedCode(invalid)).toBeUndefined();
  }
});
