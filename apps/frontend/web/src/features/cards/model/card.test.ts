import type { SchoolYear } from "@cendekia/api-client/roster";
import { expect, test } from "vitest";

import { batches, cardState, currentSemester, sheetsOf } from "./card";

test("large groups are asked and printed in parts", () => {
  const many = Array.from({ length: 101 }, (_, i) => i);
  expect(batches(many).map((part) => part.length)).toEqual([100, 1]);
  expect(sheetsOf(many)).toHaveLength(11);
  expect(sheetsOf([])).toEqual([]);
});

test("a card says why it no longer works", () => {
  const card = {
    id: "c",
    holderKind: "student",
    holderId: "h",
    issuedAt: "2027-01-05T01:00:00Z",
    version: 1,
  } as const;
  expect(cardState().label).toBe("Belum ada kartu");
  expect(cardState(card)).toMatchObject({ tone: "success", label: "Aktif" });
  expect(cardState({ ...card, blockedReason: "lost" }).label).toBe("Diblokir: hilang");
});

test("the class list follows the semester that is on", () => {
  const year = {
    id: "y",
    status: "active",
    semesters: [
      { id: "s1", startsOn: "2026-07-13", endsOn: "2026-12-19" },
      { id: "s2", startsOn: "2027-01-04", endsOn: "2027-06-19" },
    ],
  } as unknown as SchoolYear;
  expect(currentSemester([year], "2027-02-01")?.semesterId).toBe("s2");
  expect(currentSemester([year], "2026-12-25")?.semesterId).toBe("s1");
  expect(currentSemester([], "2027-02-01")).toBeUndefined();
});
