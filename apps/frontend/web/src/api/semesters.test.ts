import type { SchoolYear } from "@cendekia/api-client/roster";
import { expect, test } from "vitest";

import { semestersOf } from "./semesters";

const year = {
  name: "2026/2027",
  semesters: [
    { id: "ganjil", number: 1, startsOn: "2026-07-13", endsOn: "2026-12-19" },
    { id: "genap", number: 2, startsOn: "2027-01-04", endsOn: "2027-06-25" },
  ],
} as SchoolYear;

test.each([
  ["2026-12-01", "ganjil"],
  ["2026-12-24", "ganjil"],
  ["2027-01-04", "genap"],
  ["2026-06-01", "ganjil"],
])("on %s the page opens %s", (today, expected) => {
  expect(semestersOf([year], today).current).toBe(expected);
});

test("without a school year there is nothing to open", () => {
  expect(semestersOf([], "2026-12-24")).toEqual({ items: [], current: undefined });
});
