import type { Dormitory, Holiday, ResidentLeave } from "@cendekia/api-client/boarding";
import { describe, expect, it } from "vitest";

import { sleepersOf } from "./beds";
import { holidayFigures, homegoersOf, mayGoHome, viewOf } from "./holidays";
import { groupLeaves } from "./leaves";

const holiday: Holiday = {
  id: "h1",
  name: "Libur Ramadan",
  message: "",
  dormitoryIds: ["putra"],
  from: "2027-02-13T01:00:00Z",
  dueAt: "2027-02-28T10:00:00Z",
  version: 1,
};
const resident = (id: string, away = false) => ({
  studentId: id,
  studentName: id,
  leftSchool: false,
  ...(away && { away: { leaveId: "l", dueAt: holiday.dueAt, late: false } }),
});
const house = (id: string, residents: ReturnType<typeof resident>[]): Dormitory => ({
  id,
  name: id,
  gender: "male",
  staffId: "s",
  staffName: "Pengasuh",
  version: 1,
  rooms: [{ id: `${id}-1`, name: "1", beds: 9, residents }],
});
const leave = (
  studentId: string,
  state: ResidentLeave["state"],
  more: Partial<ResidentLeave> = {},
) =>
  ({
    id: `${studentId}-${state}`,
    studentId,
    studentName: studentId,
    state,
    late: false,
    holidayId: "h1",
    ...more,
  }) as ResidentLeave;

const leaves = [
  leave("edi", "cancelled"),
  leave("edi", "asked", { company: "alone" }),
  leave("budi", "outside", { late: true }),
  leave("budi", "returned"),
  leave("cici", "returned"),
  leave("pindah", "outside"),
  leave("keluar", "asked"),
  leave("adi", "outside", { holidayId: "h2" }),
];
const pupils = homegoersOf(
  holiday,
  sleepersOf([
    house("putra", [
      resident("edi"),
      resident("adi", true),
      resident("budi", true),
      resident("cici"),
    ]),
    house("putri", [resident("dewi")]),
  ]),
  leaves,
  ({ dormitory, room }) => `${dormitory.name} ${room.name}`,
);

describe("a holiday", () => {
  it("places every resident it reaches by their newest use of it", () => {
    expect(pupils.map((one) => [one.name, viewOf(one), one.elsewhere])).toEqual([
      ["adi", "belum", true],
      ["budi", "pulang", false],
      ["cici", "kembali", false],
      ["edi", "belum", false],
      ["pindah", "pulang", false],
    ]);
  });

  it("counts who is away and late, and knows when it begins and ends", () => {
    const at = (today: string, of = leaves) => holidayFigures(holiday, of, today);
    expect(at("2027-02-20")).toEqual({ away: 2, late: 1, used: true, stage: "running" });
    expect(at("2027-02-12", []).stage).toBe("ahead");
    expect(at("2027-02-28", []).stage).toBe("running");
    expect(at("2027-03-01", []).stage).toBe("over");
    // Somebody is still away, so it is not over.
    expect(at("2027-03-01").stage).toBe("running");
    expect(at("2027-02-12", [leave("edi", "asked")]).used).toBe(false);
  });

  it("lets pupils go from the first day until they are due back", () => {
    expect(
      ["2027-02-12", "2027-02-13", "2027-02-28", "2027-03-01"].map((day) =>
        mayGoHome(holiday, day),
      ),
    ).toEqual([false, true, true, false]);
  });

  it("stays out of the ordinary leaves", () => {
    expect(groupLeaves(leaves)).toEqual([]);
  });
});
