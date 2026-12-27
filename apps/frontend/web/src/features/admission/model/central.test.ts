import type {
  IntakeCounts,
  FoundationSchool,
  FoundationWave,
} from "@cendekia/api-client/admission";
import { expect, test } from "vitest";

import {
  applicants,
  chunksOf,
  codeLines,
  departures,
  schoolWaves,
  seatsHeld,
  totals,
} from "./central";

const counts: IntakeCounts = {
  registered: 5,
  ready: 4,
  offered: 3,
  reserve: 2,
  accepted: 6,
  enrolled: 1,
  declined: 1,
  withdrawn: 1,
  expired: 1,
};
const wave: FoundationWave = {
  id: "w",
  name: "Gelombang 1",
  schoolYear: "2027/2028",
  gradeLevel: "Kelas 1",
  ownPupils: false,
  status: "open",
  opensOn: "2027-02-01",
  endsOn: "2027-02-28",
  seats: 28,
  counts,
  waitingOnline: 2,
  fromFoundation: 7,
};

test("a class larger than one request is checked in parts and nobody is lost", () => {
  const all = Array.from({ length: 125 }, (_, at) => at);
  const parts = chunksOf(all, 60);
  expect(parts.map(({ length }) => length)).toEqual([60, 60, 5]);
  expect(parts.flat()).toEqual(all);
  expect(chunksOf([], 60)).toEqual([]);
});

test("each code stands beside the right name, and who stayed behind keeps the reason", () => {
  const result = departures(
    [
      { studentId: "2", code: "BBBB" },
      { studentId: "3", gap: "no_phone" },
      { studentId: "1", code: "AAAA" },
    ],
    [
      { id: "1", name: "Ana", gap: undefined },
      { id: "2", name: "Budi", gap: undefined },
      { id: "3", name: "Citra", gap: undefined },
    ],
  );
  expect(codeLines(result.sent)).toBe("Ana: AAAA\nBudi: BBBB");
  expect(result.left).toEqual([{ id: "3", name: "Citra", gap: "no_phone" }]);
});

test("a ready applicant is counted once, and only held seats fill a wave", () => {
  expect(applicants(counts)).toBe(20);
  expect(seatsHeld(counts)).toBe(10);
});

test("a school without a wave keeps its line and adds nothing to the totals", () => {
  const schools: FoundationSchool[] = [
    { unitId: "a", name: "SD Contoh", waves: [wave, { ...wave, id: "x" }] },
    { unitId: "b", name: "SMP Contoh", waves: [] },
  ];
  const rows = schoolWaves(schools);
  expect(rows.map(({ school, wave: one }) => [school, one?.id])).toEqual([
    ["SD Contoh", "w"],
    ["SD Contoh", "x"],
    ["SMP Contoh", undefined],
  ]);
  expect(totals(rows)).toEqual({
    seats: 56,
    held: 20,
    applicants: 40,
    enrolled: 2,
    fromFoundation: 14,
    waitingOnline: 4,
  });
});
