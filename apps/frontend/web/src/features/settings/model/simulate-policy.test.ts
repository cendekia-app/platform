import { expect, it } from "vitest";

import { simulatePolicy } from "./simulate-policy";

const rule = {
  key: "library.loan_days",
  module: "Perpustakaan",
  label: "Lama pinjam",
  value: "7 hari",
  effective: "15 Jul 2026",
  isDefault: true,
};
const proposal = { kind: "propose", change: "10 hari mulai 1 Des 2026", reason: "Libur" } as const;

it("keeps a proposed value separate from the effective rule through a decision", () => {
  const pending = simulatePolicy(rule, "operator", proposal);
  expect(pending).toMatchObject({
    value: rule.value,
    pending: proposal.change,
    reason: proposal.reason,
  });
  expect(simulatePolicy(pending, "operator", { kind: "approve" })).toBe(pending);
  expect(simulatePolicy(pending, "principal", { kind: "approve" })).toMatchObject({
    value: rule.value,
    scheduled: proposal.change,
  });
  expect(simulatePolicy(pending, "principal", { kind: "reject" }).pending).toBeUndefined();
});

it("protects locked rules, pending changes and read-only lenses", () => {
  const locked = { ...rule, locked: true };
  const pending = { ...rule, pending: "10 hari" };
  expect(simulatePolicy(locked, "operator", proposal)).toBe(locked);
  expect(simulatePolicy(pending, "operator", proposal)).toBe(pending);
  expect(simulatePolicy(rule, "reader", proposal)).toBe(rule);
});
