import type {
  Gradebook,
  GradebookPupil,
  PupilScore,
  ScoreChanges,
} from "@cendekia/api-client/grading";

/** Scores typed but not saved, by pupil and assessment, as the person typed them. */
export type PupilDraft = Readonly<Record<string, string>>;
export type Drafts = Readonly<Record<string, PupilDraft>>;
/** Narratives written but not saved, by pupil. */
export type Words = Readonly<Record<string, string>>;

type Rules = Pick<Gradebook, "method" | "passing" | "plan" | "reporting">;

/** The whole number from 0 to 100, undefined when empty, null when it is neither. */
export function parseScore(text: string): number | null | undefined {
  const typed = text.trim();
  if (!typed) return undefined;
  if (!/^\d{1,3}$/.test(typed)) return null;
  const score = Number(typed);
  return score <= 100 ? score : null;
}

export const markOf = (pupil: GradebookPupil, assessment: string): PupilScore | undefined =>
  pupil.scores.find(({ assessmentId }) => assessmentId === assessment);

const savedText = (pupil: GradebookPupil, assessment: string) =>
  String(markOf(pupil, assessment)?.score ?? "");

export const shownText = (pupil: GradebookPupil, assessment: string, draft?: PupilDraft) =>
  draft?.[assessment] ?? savedText(pupil, assessment);

/** Puts what was typed in the draft; typing the saved score back takes it out again. */
export function typeScore(
  drafts: Drafts,
  pupil: GradebookPupil,
  assessment: string,
  text: string,
): Drafts {
  const row = { ...drafts[pupil.studentId] };
  if (text.trim() === savedText(pupil, assessment)) delete row[assessment];
  else row[assessment] = text;
  return without({ ...drafts, [pupil.studentId]: row });
}

const without = (drafts: Drafts): Drafts =>
  Object.fromEntries(Object.entries(drafts).filter(([, row]) => Object.keys(row).length > 0));

export function writeWords(words: Words, pupil: GradebookPupil, text: string): Words {
  const next = { ...words };
  if (text.trim() === pupil.description.trim()) delete next[pupil.studentId];
  else next[pupil.studentId] = text;
  return next;
}

const counted = (mark: PupilScore | undefined, typed: string | undefined): number | undefined => {
  if (mark?.excused) return undefined;
  const score = typed === undefined ? mark?.score : parseScore(typed);
  if (score === undefined || score === null) return undefined;
  return Math.max(score, mark?.remedial ?? 0);
};

/** The final score as the server will compute it, so the table answers while the person types. */
export function finalScore(rules: Rules, pupil: GradebookPupil, draft?: PupilDraft) {
  let sum = 0;
  let weights = 0;
  for (const { id, weight } of rules.plan) {
    const score = counted(markOf(pupil, id), draft?.[id]);
    if (score === undefined) continue;
    const share = rules.method === "weighted" ? weight : 1;
    sum += share * score;
    weights += share;
  }
  return weights ? Math.floor((2 * sum + weights) / (2 * weights)) : undefined;
}

/** Whether nothing is left to fill in for the pupil. */
export function isComplete(rules: Rules, pupil: GradebookPupil, draft?: PupilDraft, text?: string) {
  if (rules.reporting === "narrative") return !!(text ?? pupil.description).trim();
  return (
    rules.plan.length > 0 &&
    rules.plan.every(({ id }) => {
      const mark = markOf(pupil, id);
      return !!mark?.excused || typeof parseScore(shownText(pupil, id, draft)) === "number";
    })
  );
}

export const changeCount = (drafts: Drafts, words: Words) =>
  Object.values(drafts).reduce((sum, row) => sum + Object.keys(row).length, 0) +
  Object.keys(words).length;

export const invalidCount = (drafts: Drafts) =>
  Object.values(drafts).flatMap((row) => Object.values(row).filter((t) => parseScore(t) === null))
    .length;

/** What to send. A changed score keeps its remedial score; an emptied one loses it. */
export function toChanges(
  pupils: readonly GradebookPupil[],
  drafts: Drafts,
  words: Words,
): ScoreChanges {
  return {
    scores: pupils.flatMap((pupil) =>
      Object.entries(drafts[pupil.studentId] ?? {}).map(([assessmentId, text]) => {
        const score = parseScore(text) ?? undefined;
        const remedial = markOf(pupil, assessmentId)?.remedial;
        return {
          studentId: pupil.studentId,
          assessmentId,
          ...(score === undefined ? {} : { score }),
          ...(score === undefined || remedial === undefined ? {} : { remedial }),
        };
      }),
    ),
    descriptions: pupils.flatMap(({ studentId }) => {
      const text = words[studentId];
      return text === undefined ? [] : [{ studentId, description: text.trim() }];
    }),
  };
}
