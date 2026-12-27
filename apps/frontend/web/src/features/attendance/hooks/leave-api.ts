import { type ClassLeaveNotices, listLeaveNotices } from "@cendekia/api-client/attendance";

import { json, ok } from "~/api/desk-requests";

/** Guardians' notices for the classes the person may open; the reasons can hold health data, so nothing is cached. */
export const classLeaves = (unit: string) =>
  ok<ClassLeaveNotices>(listLeaveNotices({ ...json(unit), cache: "no-store" }));

/** Notices for days the register still records without a reason, for Tugas. */
export async function leavesToCheck(unit: string) {
  const { items } = await classLeaves(unit);
  return { items: items.filter(({ daysToCheck }) => daysToCheck.length > 0) };
}
