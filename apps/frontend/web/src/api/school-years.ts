import { listSchoolYears, type SchoolYear } from "@cendekia/api-client/roster";

import { json } from "./desk-requests";
import { readAll } from "./savings-accounts";

/** Every school year of the unit, newest first. */
export const readSchoolYears = async (unit: string) =>
  (
    await readAll<SchoolYear>((page) => listSchoolYears({ limit: 100, ...page }, json(unit)))
  ).toSorted((a, b) => b.startsOn.localeCompare(a.startsOn));
