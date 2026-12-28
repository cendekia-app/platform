import type { AssignmentText } from "@cendekia/api-client/learning";

import { dayWithin, type Semester } from "~/api/semesters";
import { addDays } from "~/lib/week";

export type AssignmentDays = Pick<AssignmentText, "givenOn" | "dueOn">;

/** New work is given today and due in a week, or on the last day of the semester when that comes first. */
export function firstDays(semesters: readonly Semester[], today: string): AssignmentDays {
  const semester = semesters.find(({ startsOn, endsOn }) => startsOn <= today && today <= endsOn);
  return { givenOn: today, dueOn: dayWithin(semester, addDays(today, 7)) };
}
