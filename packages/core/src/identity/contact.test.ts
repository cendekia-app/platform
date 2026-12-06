import { describe, expect, it } from "vitest";

import { phone, postalCode } from "./contact";

describe("postalCode", () => {
  it("takes 5 digits, separators stripped", () => {
    expect(postalCode.parse(" 45 111 ")).toBe("45111");
    expect(postalCode.safeParse("4511").success).toBe(false);
    expect(postalCode.safeParse("451111").success).toBe(false);
  });
});

describe("phone", () => {
  it.each([
    ["0812-3456-7890", "+6281234567890"],
    ["+62 812 3456 7890", "+6281234567890"],
    ["6281234567890", "+6281234567890"],
    ["(021) 555-1234", "+62215551234"],
  ])("normalises %j", (input, want) => {
    expect(phone.parse(input)).toBe(want);
  });
  it.each(["12345", "0012345678", "+1 415 555 0100", "0812345678901234"])("refuses %j", (input) => {
    expect(phone.safeParse(input).success).toBe(false);
  });
});
