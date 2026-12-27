import type { Dormitory, Resident, ResidentLeave } from "@cendekia/api-client/boarding";
import { describe, expect, it } from "vitest";

import { bedCounts, draftsOf, formOf, newRoom, roomsFor, sleepersOf, whereabouts } from "./beds";
import { groupLeaves, mayGo } from "./leaves";
import { restingNow } from "./visits";

const resident = (studentId: string, more: Partial<Resident> = {}): Resident => ({
  studentId,
  studentName: studentId,
  leftSchool: false,
  ...more,
});
const away = (late: boolean) => ({ leaveId: "l", dueAt: "2027-02-13T05:00:00Z", late });
const rest = { outcome: "rest" as const, until: "2027-02-14" };
const dormitory = (
  id: string,
  gender: "male" | "female",
  rooms: Dormitory["rooms"],
): Dormitory => ({
  id,
  name: id,
  gender,
  staffId: "s",
  staffName: "Pengasuh",
  version: 1,
  rooms,
});
const boys = dormitory("putra", "male", [
  { id: "r1", name: "1", beds: 2, residents: [resident("a"), resident("b", { away: away(true) })] },
  { id: "r2", name: "2", beds: 2, residents: [resident("c", { condition: rest })] },
]);
const more = dormitory("putra 2", "male", [{ id: "r3", name: "1", beds: 1, residents: [] }]);
const girls = dormitory("putri", "female", [{ id: "r4", name: "1", beds: 4, residents: [] }]);

describe("beds", () => {
  it("tells the most pressing thing about a resident", () => {
    expect(whereabouts(resident("a"))).toBe("in");
    expect(whereabouts(resident("a", { condition: rest }))).toBe("rest");
    expect(whereabouts(resident("a", { condition: rest, away: away(false) }))).toBe("away");
    expect(whereabouts(resident("a", { away: away(true) }))).toBe("late");
    expect(whereabouts(resident("a", { away: away(true), leftSchool: true }))).toBe("left");
  });

  it("counts beds, who is outside and who rests", () => {
    expect(bedCounts([boys, girls])).toEqual({
      residents: 3,
      beds: 8,
      outside: 1,
      late: 1,
      resting: 1,
    });
  });

  it("offers rooms for the same gender with a bed left", () => {
    const [first] = sleepersOf([boys]);
    if (!first) throw new Error("no resident");
    expect(roomsFor([boys, more, girls], first).map(({ room, free }) => [room.id, free])).toEqual([
      ["r2", 1],
      ["r3", 1],
    ]);
  });

  it("sends a kept room with its ID and a new one without", () => {
    const [kept] = draftsOf(boys.rooms);
    if (!kept) throw new Error("no room");
    expect(kept.held).toBe(2);
    expect(formOf([kept, { ...newRoom(1), name: " Atas " }])).toEqual([
      { id: "r1", name: "1", beds: 2 },
      { name: "Atas", beds: 8 },
    ]);
  });
});

const leave = (id: string, state: ResidentLeave["state"], dueAt: string, late = false) =>
  ({ id, state, dueAt, late, begins: "2027-02-12" }) as ResidentLeave;

describe("leaves", () => {
  it("starts with who is late and ends with what is over", () => {
    const groups = groupLeaves([
      leave("done", "returned", "2027-02-01T05:00:00Z", true),
      leave("unused", "expired", "2027-02-02T05:00:00Z"),
      leave("later", "outside", "2027-02-14T05:00:00Z"),
      leave("sooner", "outside", "2027-02-13T05:00:00Z"),
      leave("late", "outside", "2027-02-11T05:00:00Z", true),
      leave("asked", "asked", "2027-02-15T05:00:00Z"),
    ]);
    expect(
      groups.map(({ group, items }) => ([group] as string[]).concat(items.map(({ id }) => id))),
    ).toEqual([
      ["late", "late"],
      ["outside", "sooner", "later"],
      ["asked", "asked"],
      ["ended", "done", "unused"],
    ]);
  });

  it("lets a pupil go from the first day of an approved leave", () => {
    const approved = leave("a", "approved", "2027-02-14T05:00:00Z");
    expect(mayGo(approved, "2027-02-11")).toBe(false);
    expect(mayGo(approved, "2027-02-12")).toBe(true);
    expect(mayGo({ ...approved, state: "asked" }, "2027-02-12")).toBe(false);
  });
});

const visit = (studentId: string, restUntil?: string, voidReason?: string) => ({
  id: `${studentId}-${restUntil}`,
  studentId,
  studentName: studentId,
  visitedAt: "2027-02-13T05:00:00Z",
  complaint: "Demam",
  care: "Istirahat",
  medicine: "",
  outcome: restUntil ? ("rest" as const) : ("well" as const),
  facility: "",
  ...(restUntil && { restUntil }),
  ...(voidReason && { voidReason }),
});

it("counts a pupil as resting by the last visit that counts", () => {
  const today = "2027-02-14";
  const items = [
    visit("recovered"),
    visit("recovered", "2027-02-16"),
    visit("resting", "2027-02-20", "Salah murid"),
    visit("resting", today),
    visit("rested", "2027-02-13"),
  ];
  expect(restingNow({ items, today })).toBe(1);
});
