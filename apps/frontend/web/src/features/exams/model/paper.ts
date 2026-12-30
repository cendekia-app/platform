import type { ExamItem, ExamPaper, ExamPick, ExamSittingLine } from "@cendekia/api-client/exam";

/** Whether the person may write exams and record results, and whether pupils may take exams on screen. */
export type ExamAccess = {
  paper: boolean;
  result: boolean;
  screens: boolean;
  locks: boolean;
  /** The school scores with rubrics and this person may. */
  rubrics: boolean;
};

export type Direction = "up" | "down";

export const toPicks = (items: readonly ExamItem[]): ExamPick[] =>
  items.map(({ question, points }) => ({ questionId: question.id, points }));

export function movePick(picks: readonly ExamPick[], index: number, to: Direction): ExamPick[] {
  const other = to === "up" ? index - 1 : index + 1;
  const [a, b] = [picks[index], picks[other]];
  if (!a || !b) return [...picks];
  return picks.map((pick, i) => (i === index ? b : i === other ? a : pick));
}

/** The one thing the exam waits for (UX-003). */
export type Step = "questions" | "finalize" | "class" | "answers" | "send" | "done";

export function nextStep({
  status,
  items,
  sittings,
}: Pick<ExamPaper, "status" | "items" | "sittings">): Step {
  if (status === "draft") return items.length ? "finalize" : "questions";
  const mine = sittings.filter((sitting) => sitting.mine);
  if (!mine.length) return "class";
  if (mine.some((sitting) => sitting.started === 0)) return "answers";
  return mine.every((sitting) => sitting.sentCurrent) ? "done" : "send";
}

export type SittingState = "waiting" | "answers" | "changed" | "sent";

export function sittingState({ sentAt, sentCurrent, started }: ExamSittingLine): SittingState {
  if (sentAt) return sentCurrent ? "sent" : "changed";
  return started ? "answers" : "waiting";
}

/** What the marks are about: the topics of the questions, in the order they first appear. */
export const topicsOf = (items: readonly ExamItem[]) => [
  ...new Set(items.map(({ question }) => question.topic)),
];
