import type { ShuttleRoute } from "@cendekia/api-client/transport";
import { expect, it } from "vitest";

import { type PendingMark, forBilling, project, remaining } from "./manifest";

const trip = {
  id: "today",
  direction: "home",
  day: "2026-01-01",
  began: "2026-01-01T05:00:00Z",
  roll: [
    { studentId: "one", absent: false },
    { studentId: "two", absent: false },
  ],
} as const;
const route: ShuttleRoute = {
  id: "route",
  version: 5,
  plan: {
    provider: "hired",
    label: "East",
    plate: "A",
    driverId: "a",
    attendantId: "b",
    seats: 2,
    riders: [],
    registration: "",
    inspection: "",
    licence: "",
    archived: false,
  },
  trip: { ...trip, roll: [...trip.roll] },
};
const item = (
  version: number,
  studentId: string,
  event: PendingMark["mark"]["event"],
): PendingMark => ({
  version,
  key: String(version),
  trip: trip.id,
  mark: { studentId, event, observed: trip.began },
});

it("counts each unsent mark once, preserving a correction in order", () => {
  const aboard = item(5, "one", "board");
  const correcting = [aboard, item(6, "one", "reset"), item(7, "two", "absent")];
  const during = project(route, correcting);
  expect(remaining(during.trip?.roll ?? [])).toEqual({ aboard: 0, waiting: 1, clear: false });
  const all = [...correcting, item(8, "one", "board"), item(9, "one", "alight")];
  expect(remaining(project(during, all).trip?.roll ?? []).clear).toBe(true);
  expect(project(project(route, [aboard]), all)).toEqual(project(route, all));
  expect(route.version).toBe(5);
});

it("never projects a stale mark onto a different trip or a later revision", () => {
  const old = item(5, "one", "board");
  expect(
    project(route, [
      { ...old, trip: "previous" },
      { ...old, version: 4 },
    ]),
  ).toBe(route);
});

it("does not show an alighting when another device took the boarding version", () => {
  const changed = project(route, [item(5, "two", "absent")]);
  const queued = [item(5, "one", "board"), item(6, "one", "alight")];
  expect(project(changed, queued)).toEqual(changed);
});

it("asks Finance for one activity restricted to the active riders", () => {
  const group = { id: "r", label: "A", version: 2, pupils: [{ id: "one", name: "Test" }] };
  expect(forBilling(group, "plan")).toEqual({
    feePlanId: "plan",
    occurrence: "once",
    scopeMode: "students",
    studentIds: ["one"],
  });
});
