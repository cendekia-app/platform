import { expect, it } from "vitest";

import { normalPhone, logoIssue, officialChange } from "./profile-form";

it("normalises a local landline and permits clearing it", () => {
  expect(normalPhone("0231 123456")).toBe("+62231123456");
  expect(normalPhone("")).toBeNull();
  expect(() => normalPhone("123")).toThrow(/nomor telepon/i);
});
it("accepts PNG or JPEG up to one MiB", () => {
  expect(logoIssue({ type: "image/png", size: 1048576 })).toBeUndefined();
  expect(logoIssue({ type: "image/jpeg", size: 1048577 })).toBe("too_large");
  expect(logoIssue({ type: "image/gif", size: 8 })).toBe("wrong_type");
});
it("omits an in-effect date and an undisclosed identifier from corrections", () => {
  const form = new FormData();
  form.set("name", "B");
  expect(officialChange(form)).toEqual({ name: "B" });
});
