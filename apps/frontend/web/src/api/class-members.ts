import {
  type ClassGroup,
  type Enrolment,
  listClassGroups,
  listEnrolments,
  listSchoolYears,
  type SchoolYear,
} from "@cendekia/api-client/roster";

import { json } from "./desk-requests";
import { readAll } from "./savings-accounts";

/** The active year and the semester whose students its classes hold: today's, else the first. */
export function currentSemester(years: readonly SchoolYear[], today: string) {
  const year = years.find(({ status }) => status === "active");
  const semester =
    year?.semesters.find(({ startsOn, endsOn }) => startsOn <= today && today <= endsOn) ??
    year?.semesters[0];
  return year && semester ? { yearId: year.id, semesterId: semester.id } : undefined;
}

/** The classes of the running year, and the semester whose students they hold now. */
export async function readClasses(unit: string, today: string) {
  const term = currentSemester(
    await readAll<SchoolYear>((page) => listSchoolYears({ limit: 100, ...page }, json(unit))),
    today,
  );
  if (!term) return { semesterId: "", items: [] };
  const groups = await readAll<ClassGroup>((page) =>
    listClassGroups({ limit: 100, schoolYearId: term.yearId, ...page }, json(unit)),
  );
  return {
    semesterId: term.semesterId,
    items: groups.toSorted((a, b) => a.name.localeCompare(b.name, "id", { numeric: true })),
  };
}

export const readClassMembers = (unit: string, semesterId: string, classGroupId: string) =>
  readAll<Enrolment>((page) =>
    listEnrolments({ limit: 100, semesterId, classGroupId, status: "active", ...page }, json(unit)),
  );
