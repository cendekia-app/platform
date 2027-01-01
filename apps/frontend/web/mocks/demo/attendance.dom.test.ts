import { afterEach, expect, it } from "vitest";

import { preview } from "~/features/attendance/hooks/attendance-api";
import { change, pendingRequests, type Change } from "~/features/attendance/hooks/review-api";

afterEach(() => window.history.replaceState(null, "", "/"));

it("scopes queue and preview to the active reader, class and maker after persona changes", async () => {
  const unit = "school-c";
  const day = "2026-01-06";
  const own = (await pendingRequests(unit)).items[0]!;
  const groups = ["demo-class-4a", "demo-class-4b"];
  for (const classGroupId of groups) {
    const { accepted, basis } = await preview(unit, classGroupId, day);
    const item = await change(unit, {
      kind: "propose",
      key: classGroupId,
      register: accepted!,
      body: {
        classGroupId,
        day,
        basis,
        kind: "amend",
        reason: "entry_error",
        marks: accepted!.marks,
      },
    });
    expect((await preview(unit, classGroupId, day)).pending).toEqual(item);
  }
  const all = (await pendingRequests(unit)).items;
  expect(all).toHaveLength(3);
  window.history.replaceState(null, "", "/?persona=homeroom_teacher");
  const mine = { ...own, mine: true };
  expect.soft((await pendingRequests(unit)).items.map(({ id }) => id)).toEqual([own.id]);
  expect((await preview(unit, own.classGroupId, own.day)).pending).toEqual(mine);
  for (const group of groups)
    expect.soft((await preview(unit, group, day)).pending).toBeUndefined();
  const classGroupId = own.classGroupId;
  const { accepted, basis } = await preview(unit, classGroupId, day);
  await expect(
    change(unit, {
      kind: "propose",
      key: "duplicate",
      register: accepted!,
      body: {
        classGroupId,
        day,
        basis,
        kind: "amend",
        reason: "entry_error",
        marks: accepted!.marks,
      },
    }),
  ).rejects.toMatchObject({ status: 409 });
  window.history.replaceState(null, "", "/?persona=guardian");
  expect.soft((await pendingRequests(unit)).items).toEqual([]);
  expect.soft((await preview(unit, own.classGroupId, own.day)).pending).toBeUndefined();
  window.history.replaceState(null, "", "/");
  expect((await pendingRequests(unit)).items).toEqual(all);
});

it("opens the listed demo request on the same register and clears it after approval", async () => {
  const unit = "school-a";
  const item = (await pendingRequests(unit)).items[0]!;
  const read = () => preview(unit, item.classGroupId, item.day);
  const before = await read();
  expect(before.pending).toEqual(item);
  expect(before.accepted?.id).toBe(item.registerId);
  const command: Change = {
    kind: "decide",
    key: "approve",
    request: item,
    body: { decision: "approve", reason: item.reason },
  };
  const answer = await change(unit, command);
  expect(answer.status).toBe("approved");
  expect(await change(unit, command)).toEqual(answer);
  expect((await pendingRequests(unit)).items).toEqual([]);
  const after = await read();
  expect(after.pending).toBeUndefined();
  expect(after.accepted).toMatchObject({ version: 2, marks: item.marks });
});

it("keeps a late proposal across refetch and retry only for its register and unit", async () => {
  window.history.replaceState(null, "", "/?persona=homeroom_teacher");
  const unit = "school-b";
  const classGroupId = "demo-class-4a";
  const day = "2026-01-05";
  const read = () => preview(unit, classGroupId, day);
  const { accepted, basis } = await read();
  const command: Change = {
    kind: "propose",
    key: "submit",
    register: accepted!,
    body: {
      classGroupId,
      day,
      basis,
      kind: "amend",
      reason: "entry_error",
      marks: accepted!.marks,
    },
  };
  await expect(
    change(unit, { ...command, key: "stale", register: { id: accepted!.id, version: 2 } }),
  ).rejects.toMatchObject({ status: 412 });
  const answer = await change(unit, command);
  expect(answer).toMatchObject({ mine: true, status: "pending", registerId: accepted!.id });
  expect(await change(unit, command)).toEqual(answer);
  expect((await read()).pending).toEqual(answer);
  expect((await pendingRequests(unit)).items.filter((r) => r.registerId === accepted!.id)).toEqual([
    answer,
  ]);
  expect((await preview("school-a", classGroupId, day)).pending).toBeUndefined();
  expect((await preview(unit, "demo-class-4b", day)).pending).toBeUndefined();
  window.history.replaceState(null, "", "/");
  expect((await read()).pending?.mine).toBe(false);
});
