import { expect, test } from "vitest";

import { admissionCode, applyLink, familyAdmission, followLink } from "./admission-paths";

test("only the two public admission pages stand outside the sign-in", () => {
  expect(familyAdmission("/daftar/sd-contoh")).toEqual({ page: "apply", address: "sd-contoh" });
  expect(familyAdmission("/daftar/sd-contoh/")).toEqual({ page: "apply", address: "sd-contoh" });
  expect(familyAdmission("/pendaftaran")).toEqual({ page: "follow" });
  for (const path of ["/", "/daftar", "/daftar/", "/daftar/SD", "/daftar/a/b", "/admissions/waves"])
    expect(familyAdmission(path)).toBeUndefined();
});

test("a link keeps the code out of the address a server sees", () => {
  const link = new URL(followLink("AAAA-BBBB-CCCC-DDDD"), "https://example.test");
  expect(link.pathname + link.search).toBe("/pendaftaran");
  expect(admissionCode(link.hash)).toBe("AAAA-BBBB-CCCC-DDDD");
  expect(applyLink("https://example.test", "sd-contoh")).toBe(
    "https://example.test/daftar/sd-contoh",
  );
});

test("a code may be typed without its marks", () => {
  expect(admissionCode(" aaaa bbbbcccc-dddd ")).toBe("AAAA-BBBB-CCCC-DDDD");
  expect(admissionCode("AAAA-BBBB")).toBeUndefined();
  expect(admissionCode("")).toBeUndefined();
});
