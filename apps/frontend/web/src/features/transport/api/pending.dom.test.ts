import { it, expect } from "vitest";

import { forgetKeys } from "~/lib/key-store";

import { forgetMark, keepMark, loadMarks, placeOf } from "./pending";

it("isolates pending marks by account, school and route and retries in version order", async () => {
  const place = placeOf("me", "here", "route");
  const row = {
    key: crypto.randomUUID(),
    version: 3,
    trip: crypto.randomUUID(),
    mark: {
      event: "board" as const,
      studentId: crypto.randomUUID(),
      observed: "2026-12-26T05:23:00Z",
    },
  };
  const next = {
    ...row,
    key: crypto.randomUUID(),
    version: 4,
    mark: { ...row.mark, event: "alight" as const },
  };
  await keepMark(place, next);
  await keepMark(place, row);
  expect(JSON.stringify(localStorage)).not.toContain(row.mark.studentId);
  await forgetKeys();
  const scopes = [
    placeOf("other", "here", "route"),
    placeOf("me", "away", "route"),
    placeOf("me", "here", "next"),
  ];
  expect(await Promise.all(scopes.map(loadMarks))).toEqual([[], [], []]);
  expect(await loadMarks(place)).toEqual([row, next]);
  forgetMark(place, row);
  expect(await loadMarks(place)).toEqual([next]);
  forgetMark(place, next);
});
