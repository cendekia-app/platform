import { readSemesters } from "~/hooks/use-semester";

import { gradingApi } from "./grading-api";

/** Reads one list of the current semester; between semesters nothing waits. */
async function thisSemester<Row>(
  unit: string,
  read: (unit: string, semester: string) => Promise<Row[]>,
  waits: (row: Row) => boolean,
) {
  const { current } = await readSemesters(unit);
  return { items: current ? (await read(unit, current)).filter(waits) : [] };
}

/** The caller's subjects that came back. An open one is not listed: that is a whole semester of ordinary work. */
export const returnedBooks = (unit: string) =>
  thisSemester(
    unit,
    (id, semester) => gradingApi.books(id, semester),
    ({ mine, status, returnReason }) => mine && status === "open" && returnReason !== "",
  );

/** Classes whose report cards came back, or have every subject in and can go to the principal. */
export const reportsToHandIn = (unit: string) =>
  thisSemester(
    unit,
    gradingApi.reports,
    ({ status, returnReason, subjects, subjectsHandedIn }) =>
      status === "draft" &&
      (returnReason !== "" || (subjects > 0 && subjectsHandedIn === subjects)),
  );

export const reportsToPublish = (unit: string) =>
  thisSemester(unit, gradingApi.reports, ({ status }) => status === "submitted");
