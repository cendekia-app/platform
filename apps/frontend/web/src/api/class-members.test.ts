import type { SchoolYear } from "@cendekia/api-client/roster";
import { expect, test } from "vitest";

import { currentSemester } from "./class-members";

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
