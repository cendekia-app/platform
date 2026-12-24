import type { CardContent } from "@cendekia/api-client/grading";
import type { GuardianLink, StatusEntry } from "@cendekia/api-client/people";
import { m } from "@cendekia/i18n/messages";

export const relationshipLabel: Record<GuardianLink["relationship"], () => string> = {
  mother: m.family_mother,
  father: m.family_father,
  guardian: m.family_guardian,
  other: m.family_other,
};
export const eventLabel: Record<StatusEntry["event"], () => string> = {
  registered: m.student_registered,
  transferred_in: m.student_arrived,
  transferred_out: m.student_moved,
  graduated: m.student_graduated,
  withdrawn: m.student_withdrawn,
  reinstated: m.student_reinstated,
};

type Term = Pick<
  CardContent,
  "schoolYear" | "semester" | "className" | "sick" | "excused" | "unexcused"
>;
export type RegisterMarks = {
  terms: Term[];
  /** One row per subject, with a score for each term that has one. */
  rows: { subject: string; scores: (number | undefined)[] }[];
};

/** Every issued report card side by side, from the first semester on. */
export function registerMarks(cards: readonly { content: CardContent }[]): RegisterMarks {
  const inOrder = cards
    .map(({ content }) => content)
    .toSorted((a, b) => a.schoolYear.localeCompare(b.schoolYear) || a.semester - b.semester);
  const names = [...new Set(inOrder.flatMap(({ subjects }) => subjects.map(({ name }) => name)))];
  return {
    terms: inOrder,
    rows: names
      .map((subject) => ({
        subject,
        scores: inOrder.map(({ subjects }) => subjects.find(({ name }) => name === subject)?.score),
      }))
      .filter(({ scores }) => scores.some((score) => score !== undefined)),
  };
}
