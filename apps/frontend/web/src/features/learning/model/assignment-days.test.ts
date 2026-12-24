import { expect, it } from "vitest";

import { firstDays } from "./assignment-days";

const semesters = [
  { id: "2", name: "Semester 2", startsOn: "2027-01-04", endsOn: "2027-06-19" },
  { id: "1", name: "Semester 1", startsOn: "2026-07-13", endsOn: "2026-12-31" },
];

it.each([
  ["2026-11-02", "2026-11-09"],
  ["2026-12-25", "2026-12-31"],
  ["2026-12-31", "2026-12-31"],
  ["2027-01-02", "2027-01-09"],
])("work given on %s is due on %s", (today, dueOn) => {
  expect(firstDays(semesters, today)).toEqual({ givenOn: today, dueOn });
});
