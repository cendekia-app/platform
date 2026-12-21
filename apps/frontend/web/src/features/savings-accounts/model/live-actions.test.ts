import type { SavingsAccount } from "@cendekia/api-client/finance";
import { expect, it } from "vitest";

import { allowedActions, validPeriod, sameSnapshot } from "./live-actions";

const active: SavingsAccount = {
  id: "a",
  studentId: "s",
  balance: 0,
  pendingAmount: 0,
  status: "active",
  version: 1,
};
const rights = {
  treasurer: true,
  principal: false,
  status: true,
  issue: true,
  block: true,
  create: true,
  sheet: true,
  passbook: true,
};
it("allows closing only after cash settles and principal-only reopening", () => {
  expect(allowedActions(active, rights)).toContain("close");
  expect(allowedActions({ ...active, status: "frozen" }, rights)).toContain("close");
  for (const change of [
    { pendingAmount: 1 },
    { balance: 1 },
    { pendingAmount: undefined },
    { version: undefined },
  ]) {
    expect(allowedActions({ ...active, ...change }, rights)).not.toContain("close");
    expect(sameSnapshot(active, { ...active, ...change })).toBe(false);
  }
  expect(allowedActions({ ...active, status: "frozen" }, rights)).not.toContain("reopen");
  expect(
    allowedActions(
      { ...active, status: "frozen" },
      { ...rights, treasurer: false, principal: true },
    ),
  ).toEqual(["reopen"]);
  expect(allowedActions(active, { ...rights, treasurer: false })).toEqual([]);
});
it("requires fresh card confirmation when the active card changes", () => {
  const card = { id: "c", status: "active" as const, version: 1 };
  expect(allowedActions({ ...active, card }, rights)).toContain("replace");
  expect(sameSnapshot({ ...active, card }, { ...active, card: { ...card, id: "other" } })).toBe(
    false,
  );
});
it("limits inclusive passbook periods to 366 calendar days", () => {
  expect(validPeriod("2028-01-01", "2028-12-31")).toBe(true);
  expect(validPeriod("2028-01-01", "2029-01-01")).toBe(false);
  expect(validPeriod("2028-01-01", "2027-12-31")).toBe(false);
});
