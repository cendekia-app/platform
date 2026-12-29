import { describe, expect, it } from "vitest";

import { nik, nip, nisn, nkk, npwp, nuptk, nisnInput } from "./national-numbers";

describe("digit identifiers", () => {
  it.each([
    [nisn, "0098765432", 10],
    [nik, "3209123456789012", 16],
    [nkk, "3209123456789012", 16],
    [nip, "198001012005011001", 18],
    [nuptk, "1234567890123456", 16],
  ] as const)("accepts the right length, separators stripped (%#)", (schema, value, n) => {
    const spaced = `${value.slice(0, 4)} ${value.slice(4)}`;
    expect(schema.parse(spaced)).toBe(value);
    expect(schema.safeParse(value.slice(1)).success).toBe(false);
    expect(schema.safeParse(`${value}1`).success).toBe(false);
    expect(schema.safeParse("x".repeat(n)).success).toBe(false);
  });
  it("explains the rule in Indonesian", () => {
    expect(nisn.safeParse("123").error?.issues[0]?.message).toBe("NISN harus 10 digit angka");
  });
});

describe("npwp", () => {
  it("takes the 16-digit and the older 15-digit format", () => {
    expect(npwp.parse("01.234.567.8-901.000")).toBe("012345678901000");
    expect(npwp.parse("3209123456789012")).toBe("3209123456789012");
    expect(npwp.safeParse("12345678901234").success).toBe(false);
  });
});

it("accepts exactly ten bare digits in the NISN field", () => {
  const bare = new RegExp(`^${nisnInput.pattern}$`);
  expect(nisnInput.maxLength).toBe(10);
  expect(bare.test("0".repeat(10))).toBe(true);
  expect(bare.test("0".repeat(9))).toBe(false);
  expect(bare.test("0".repeat(11))).toBe(false);
  expect(bare.test("0".repeat(5) + " " + "0".repeat(5))).toBe(false);
});
