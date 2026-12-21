import { expect, it } from "vitest";

import { eligible, protectedAccount } from "./staff-access";

it("requires a current assignment without a linked account or pending invitation", () => {
  const staff = { id: "s", positions: ["teacher"] };
  expect(eligible(staff, [], [])).toBe(true);
  expect(eligible({ ...staff, positions: [] }, [], [])).toBe(false);
  expect(eligible(staff, [{ staffId: "s" }], [])).toBe(false);
  expect(eligible(staff, [], [{ staffId: "s", status: "pending" }])).toBe(false);
  expect(eligible(staff, [], [{ staffId: "s", status: "expired" }])).toBe(true);
});
it("protects self and the only active operator", () => {
  const operator = { accountId: "a", roles: ["operator"], active: true };
  const other = { ...operator, accountId: "b" };
  expect(protectedAccount("a", "a", [operator, other])).toBe(true);
  expect(protectedAccount("a", "c", [operator, { ...other, active: false }])).toBe(true);
  expect(protectedAccount("a", "c", [operator, other])).toBe(false);
});
