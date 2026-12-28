import type { Club } from "@cendekia/api-client/affairs";
import { describe, expect, it } from "vitest";

import { clubTime, marksOf, memberTable } from "./club";

const pupil = { id: "1", name: "Bima", nis: "260002" };
const club: Club = {
  id: "c",
  name: "Pramuka",
  coachId: "s",
  weekday: 5,
  startsAt: "14:00",
  endsAt: "15:30",
  place: "Lapangan",
  archived: false,
  canEdit: true,
  canManage: true,
  version: 1,
  members: [{ pupil, className: "4A", present: 3, excused: 1, absent: 0 }],
  meetings: [],
};

describe("clubs", () => {
  it("name their weekday and hours", () => {
    expect(clubTime(club)).toBe("Jumat, 14.00 sampai 15.30");
  });

  it("start a meeting with everybody present, and reopen one as it was", () => {
    expect(marksOf(club, undefined)).toEqual([{ pupil, state: "present" }]);
    const marks = [{ pupil, state: "absent" as const }];
    expect(marksOf(club, { day: "2026-11-06", activity: "", marks })).toBe(marks);
  });

  it("export the attendance of each member", () => {
    const { header, rows } = memberTable(club);
    expect(rows).toEqual([["Bima", "260002", "4A", 3, 1, 0]]);
    expect(header).toHaveLength(6);
  });
});
