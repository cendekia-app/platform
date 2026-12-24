import type {
  ClassTeaching,
  Subject,
  SubjectCategory,
  SubjectReporting,
  TeachingPost,
} from "@cendekia/api-client/academic";
import { m } from "@cendekia/i18n/messages";

export const categories: Record<SubjectCategory, () => string> = {
  general: m.sub_group_general,
  religion: m.sub_group_religion,
  elective: m.sub_group_elective,
  local: m.sub_group_local,
};

export const reportings: Record<SubjectReporting, { label: () => string; hint: () => string }> = {
  score: { label: m.sub_reporting_score, hint: m.sub_reporting_score_hint },
  narrative: { label: m.sub_reporting_narrative, hint: m.sub_reporting_narrative_hint },
};

export function matching(rows: readonly Subject[], term: string): Subject[] {
  const words = term.trim().toLowerCase();
  return rows.filter(
    ({ name, code }) => name.toLowerCase().includes(words) || code.toLowerCase().includes(words),
  );
}

/** Where a new subject goes: after the last one in use. */
export const nextPosition = (rows: readonly Subject[]) =>
  Math.min(200, Math.max(0, ...rows.filter((s) => !s.archived).map((s) => s.position)) + 1);

/** Teacher by subject, for the subjects a class has. */
export type Posts = Readonly<Record<string, string>>;

export const postsOf = (row: ClassTeaching): Posts =>
  Object.fromEntries(row.items.map(({ subjectId, staffId }) => [subjectId, staffId]));

/** What to send: subjects still in use, each with a teacher. */
export const toItems = (posts: Posts, subjects: readonly Subject[]): TeachingPost[] =>
  subjects.flatMap(({ id, archived }) => {
    const staffId = posts[id];
    return staffId && !archived ? [{ subjectId: id, staffId }] : [];
  });

/** How many different people teach a class. */
export const teachers = (row: ClassTeaching) => new Set(row.items.map((r) => r.staffId)).size;
