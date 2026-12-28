import type { ChildDay } from "@cendekia/api-client/attendance";
import { expect, it } from "vitest";

import { letterDays, openPage } from "./attendance-book";

function marked(day: string, status: ChildDay["status"] = "alpa"): ChildDay {
  return { day, status, late: false };
}

it("reads at most five recorded days in order across the year, without filling gaps or changing the source", () => {
  const dates = [
    "2027-01-06",
    "2027-01-05",
    "2027-01-04",
    "2026-12-31",
    "2026-12-30",
    "2026-12-28",
  ];
  const days = dates.map((day) => marked(day));
  expect(openPage(days).map(({ day }) => day)).toEqual([
    "2026-12-30",
    "2026-12-31",
    "2027-01-04",
    "2027-01-05",
    "2027-01-06",
  ]);
  expect(days.map(({ day }) => day)).toEqual(dates);
  expect(openPage([])).toEqual([]);
});

it("uses the school's unanswered dates and the guardian's active letters, including both endpoints", () => {
  const firstDay = "2027-01-04";
  const lastDay = "2027-01-06";
  const other = "2027-01-08";
  const days = [marked(other), marked(lastDay), marked("2027-01-05", "sakit"), marked(firstDay)];
  expect(
    letterDays({ days, unexplained: [other, lastDay] }, [
      { firstDay, lastDay, cancelled: false },
      { firstDay: other, lastDay: other, cancelled: true },
    ]),
  ).toEqual({
    pending: [{ from: other, through: other }],
    sent: [
      { from: firstDay, through: firstDay },
      { from: lastDay, through: lastDay },
    ],
  });
  expect(letterDays({ days, unexplained: [] }, [])).toEqual({ pending: [], sent: [] });
});
