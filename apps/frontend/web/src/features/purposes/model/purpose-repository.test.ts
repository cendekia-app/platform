import { describe, expect, it } from "vitest";

import { purposeFilter, purposeNameError } from "./purpose-repository";

const existing = [
  { name: "Seragam", status: "active" as const },
  { name: "Les tambahan", status: "deactivated" as const },
  { name: "Buku", status: "rejected" as const },
];

describe("purposeNameError", () => {
  it.each([
    [" se ", "short"],
    [" SERAGAM ", "taken"],
    ["les tambahan", "taken"],
    ["Buku", null],
    ["Study tour", null],
  ])("%j gives %s", (name, expected) => expect(purposeNameError(name, existing)).toBe(expected));
});

it("shows a purpose with an open change only under waiting", () => {
  expect(purposeFilter({ status: "active", pending: "deactivate" })).toBe("waiting");
  expect(purposeFilter({ status: "active", pending: null })).toBe("active");
  expect(purposeFilter({ status: "rejected", pending: null })).toBe("closed");
});
