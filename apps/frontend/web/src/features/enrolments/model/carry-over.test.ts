import type { SchoolYear, Semester } from "@cendekia/api-client/roster";
import { expect, test } from "vitest";

import { carryOverOpen } from "./carry-over";

const term = { number: 2, startsOn: "2027-01-04" } as Semester;
const year = { status: "active" } as SchoolYear;

test.each([
  ["2026-12-03", false],
  ["2026-12-04", true],
  ["2027-02-04", true],
  ["2027-02-05", false],
])("semester 2 can be filled from semester 1 on %s: %s", (today, open) => {
  expect(carryOverOpen(year, term, today)).toBe(open);
});

test("only the second semester of the running year takes classes over", () => {
  expect(carryOverOpen(year, { ...term, number: 1 }, "2027-01-04")).toBe(false);
  expect(carryOverOpen({ ...year, status: "closed" }, term, "2027-01-04")).toBe(false);
});
