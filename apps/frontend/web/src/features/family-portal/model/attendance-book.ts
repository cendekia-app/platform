import type { ChildAttendance, ChildDay, LeaveNotice } from "@cendekia/api-client/attendance";

import { dateRanges } from "~/lib/day-ranges";

export const recentDays = 5;

/** The API lists recorded school days newest first. Read the open page from left to right. */
export function openPage(days: readonly ChildDay[]) {
  return days.slice(0, recentDays).toReversed();
}

/** A letter explains a mark, but only the teacher can change the register. */
export function letterDays(
  attendance: Pick<ChildAttendance, "days" | "unexplained">,
  letters: readonly Pick<LeaveNotice, "firstDay" | "lastDay" | "cancelled">[],
) {
  const covered = (date: string) =>
    letters.some(
      ({ firstDay, lastDay, cancelled }) => !cancelled && firstDay <= date && date <= lastDay,
    );
  return {
    pending: dateRanges(attendance.unexplained.filter((date) => !covered(date))),
    sent: dateRanges(
      attendance.days
        .filter(({ status, day }) => status === "alpa" && covered(day))
        .map(({ day }) => day),
    ),
  };
}
