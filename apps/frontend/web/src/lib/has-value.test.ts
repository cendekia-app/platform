import { expect, it } from "vitest";

import { hasValue } from "./has-value";

it("rejects drafts that would serialize to an empty request", () => {
  expect(hasValue({})).toBe(false);
  expect(hasValue({ amount: undefined })).toBe(false);
});

it("keeps explicit clears, false switches and zero values", () => {
  expect(hasValue({ phone: null })).toBe(true);
  expect(hasValue({ boolean: false })).toBe(true);
  expect(hasValue({ integer: 0 })).toBe(true);
  expect(hasValue({ dates: [] })).toBe(true);
});
