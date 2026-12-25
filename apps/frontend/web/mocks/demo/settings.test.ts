import { expect, it } from "vitest";

import { demoSettings } from "./settings";

const limit = {
  key: "finance.deposit_line_max_amount",
  value: { amount: 2_000_000 },
  reason: "Rapat komite",
  effectiveFrom: "2026-03-02",
};

function at(day: string, account = "demo-operator") {
  const clock = { day, account };
  const demo = demoSettings(
    () => new Date(`${clock.day}T12:00:00+07:00`),
    undefined,
    () => clock.account,
  );
  const value = async (unit: string) =>
    (await demo.policies(unit)).find((p) => p.key === limit.key)!;
  return { demo, clock, value };
}

it("records the signed-in account as proposer and refuses its own approval", async () => {
  const { demo } = at("2026-03-01", "demo-superadmin");
  const change = await demo.propose("unit-a", limit, "k");
  expect(change.proposedBy).toBe("demo-superadmin");
  await expect(demo.approve("unit-a", change.id)).rejects.toMatchObject({ status: 403 });
  await expect(demo.reject("unit-a", change.id, "tidak")).resolves.toMatchObject({
    status: "rejected",
  });
});

it("lets only the proposer withdraw", async () => {
  const { demo } = at("2026-03-01", "demo-principal");
  const seeded = (await demo.changes("unit-a")).find((c) => c.proposedBy === "demo-bendahara")!;
  await expect(demo.withdraw("unit-a", seeded.id)).rejects.toMatchObject({ status: 403 });
});

it("puts a scheduled value in force on its day without another write", async () => {
  const { demo, clock, value } = at("2026-03-01");
  const change = await demo.propose("unit-a", limit, "k");
  clock.account = "demo-principal";
  await demo.approve("unit-a", change.id);
  expect(await value("unit-a")).toMatchObject({
    value: { amount: 100_000_000 },
    upcoming: { effectiveFrom: "2026-03-02" },
  });
  clock.day = "2026-03-02";
  const now = await value("unit-a");
  expect(now).toMatchObject({ value: { amount: 2_000_000 }, effectiveFrom: "2026-03-02" });
  expect(now.upcoming).toBeUndefined();
});

it("keeps each unit's changes apart", async () => {
  const { demo, value } = at("2026-03-01");
  await demo.propose("unit-a", limit, "k");
  expect((await value("unit-b")).pendingChangeId).toBeUndefined();
  expect((await demo.changes("unit-b")).map((c) => c.key)).not.toContain(limit.key);
  await expect(demo.propose("unit-b", limit, "k")).resolves.toMatchObject({ status: "proposed" });
});
