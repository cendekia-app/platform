import { expect, it } from "vitest";

import { letterText } from "./letter";

it("writes a letter only about a decision", () => {
  const name = "Bima";
  expect(letterText({ name, status: "offered", offerUntil: "2027-02-20" })).toContain(
    "paling lambat 20 Februari 2027",
  );
  expect(letterText({ name, status: "reserve", reservePlace: 3 })).toContain("cadangan nomor 3");
  expect(letterText({ name, status: "reserve" })).toContain("Bima menjadi cadangan.");
  expect(letterText({ name, status: "declined" })).toContain("tidak diterima");
  for (const status of [
    "draft",
    "waiting",
    "refused",
    "registered",
    "withdrawn",
    "expired",
  ] as const)
    expect(letterText({ name, status })).toBeUndefined();
});
