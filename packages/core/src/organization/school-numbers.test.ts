import { describe, expect, it } from "vitest";

import { npsnPattern, nsmPattern } from "./registry-fields";
import { npsn, nsm } from "./school-numbers";

describe("nsm", () => {
  it("takes 12 digits, separators stripped", () => {
    expect(nsm.parse("1112 3209 0001")).toBe("111232090001");
    expect(nsm.safeParse("11123209000").success).toBe(false);
    expect(nsm.safeParse("NSM harus 12").success).toBe(false);
  });
});

describe("npsn", () => {
  it("takes 8 digits or capital letters, like the backend's CHECK", () => {
    expect(npsn.parse("20214567")).toBe("20214567");
    expect(npsn.parse(" p9963871 ")).toBe("P9963871");
    expect(npsn.safeParse("2021456").success).toBe(false);
    expect(npsn.safeParse("2021-4567").success).toBe(false);
  });
});

it("keeps native school number fields stricter than the normalization schemas", () => {
  const school = new RegExp(`^${npsnPattern}$`);
  const madrasah = new RegExp(`^${nsmPattern}$`);
  expect(school.test("A1234567")).toBe(true);
  expect(school.test("a1234567")).toBe(false);
  expect(school.test("1234567")).toBe(false);
  expect(madrasah.test("0".repeat(12))).toBe(true);
  expect(madrasah.test("0".repeat(11))).toBe(false);
  expect(madrasah.test("0".repeat(6) + " " + "0".repeat(6))).toBe(false);
});
