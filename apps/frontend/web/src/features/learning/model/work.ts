import type { Criterion } from "@cendekia/api-client/grading";
import type {
  Assignment,
  AssignmentLine,
  AssignmentPupil,
  AssignmentWork,
  PupilWork,
} from "@cendekia/api-client/learning";
import { m } from "@cendekia/i18n/messages";

import { readPupilTable } from "~/lib/pasted-table";
import { rubricScore } from "~/lib/rubric";
import type { ExportTable } from "~/lib/spreadsheet";

export type State = NonNullable<PupilWork["state"]>;
const names: Record<State, () => string> = {
  handed_in: m.lrn_state_in,
  late: m.lrn_state_late,
  missing: m.lrn_state_missing,
  excused: m.lrn_state_excused,
};
export const states = Object.keys(names) as State[];
export const stateName = (state: State) => names[state]();

/** What the teacher sees for one pupil: the state, the score and the note as typed, and the rubric levels picked. */
export type Draft = { state?: State; score: string; note?: string; levels?: readonly number[] };
/** Only pupils whose record differs from what is saved. */
export type Drafts = Readonly<Record<string, Draft>>;

const saved = ({ state, score, note, levels }: AssignmentPupil): Draft => ({
  ...(levels ? { levels } : {}),
  ...(state ? { state } : {}),
  score: score === undefined ? "" : String(score),
  ...(note ? { note } : {}),
});
export const shown = (pupil: AssignmentPupil, drafts: Drafts) =>
  drafts[pupil.studentId] ?? saved(pupil);

function put(drafts: Drafts, pupil: AssignmentPupil, next: Draft): Drafts {
  const now = saved(pupil);
  const { [pupil.studentId]: _, ...others } = drafts;
  const same =
    now.state === next.state &&
    now.score === next.score &&
    now.note === next.note &&
    String(now.levels) === String(next.levels);
  return same ? others : { ...others, [pupil.studentId]: next };
}

/** A pupil without a record has nothing else, and one who is excused has no score. */
export const setState = (drafts: Drafts, pupil: AssignmentPupil, state: State | undefined) => {
  const { levels, ...now } = shown(pupil, drafts);
  const kept =
    state === "excused" ? { score: "" } : { score: now.score, ...(levels && { levels }) };
  return put(drafts, pupil, state ? { ...now, state, ...kept } : { score: "" });
};

/** A score means that the work came in, unless the teacher said otherwise. */
export const setScore = (drafts: Drafts, pupil: AssignmentPupil, score: string) => {
  const now = shown(pupil, drafts);
  const state = now.state ?? (score ? "handed_in" : undefined);
  return put(drafts, pupil, { ...now, ...(state ? { state } : {}), score });
};

/** The levels picked on a rubric give the score. Without levels the score goes. */
export const setLevels = (
  drafts: Drafts,
  pupil: AssignmentPupil,
  criteria: readonly Criterion[],
  levels: readonly number[] | undefined,
) => {
  const { levels: _, ...now } = shown(pupil, drafts);
  const state = now.state ?? (levels ? "handed_in" : undefined);
  const score = levels ? String(rubricScore(criteria, levels)) : "";
  return put(drafts, pupil, {
    ...now,
    ...(state ? { state } : {}),
    score,
    ...(levels && { levels }),
  });
};

/** Levels picked on another wording of the rubric say nothing about this one. */
export const withoutLevels = (drafts: Drafts, pupils: readonly AssignmentPupil[]) =>
  pupils
    .filter(({ studentId }) => drafts[studentId]?.levels)
    .reduce((now, pupil) => {
      const { levels: _, ...rest } = shown(pupil, now);
      return put(now, pupil, { ...rest, score: "" });
    }, drafts);

export const setNote = (drafts: Drafts, pupil: AssignmentPupil, text: string) => {
  const { note: _, ...now } = shown(pupil, drafts);
  return put(drafts, pupil, { ...now, ...(text ? { note: text } : {}) });
};

/** Everybody without a record handed it in; the exceptions stay. */
export const allHandedIn = (drafts: Drafts, pupils: readonly AssignmentPupil[]) =>
  pupils
    .filter((pupil) => !shown(pupil, drafts).state)
    .reduce((now, pupil) => setState(now, pupil, "handed_in"), drafts);

export const isScore = (text: string) => text === "" || /^(100|[1-9]?\d)$/.test(text);

/** Nothing recorded yet, or work that came in and still needs its score. */
export const isOpen = ({ state, score }: Draft, scored: boolean) =>
  !state || (scored && score === "" && (state === "handed_in" || state === "late"));

export const toChanges = (drafts: Drafts): AssignmentWork => ({
  items: Object.entries(drafts).map(([studentId, { state, score, note, levels }]) => {
    const change: AssignmentWork["items"][number] = { studentId };
    if (state) change.state = state;
    if (score !== "") change.score = Number(score);
    if (note) change.note = note;
    if (levels) change.levels = [...levels];
    return change;
  }),
});

export type Status = "waiting" | "scoring" | "recorded" | "changed" | "sent";

/** Where an assignment stands, from its counts. */
export function statusOf(line: AssignmentLine): Status {
  if (line.sentAt) return line.sentCurrent ? "sent" : "changed";
  if (line.handedIn + line.missing === 0) return "waiting";
  return line.scored && line.unscored > 0 ? "scoring" : "recorded";
}

/** The class as `readScores` takes it back. */
export const workTable = ({ items, scored }: Assignment): ExportTable => ({
  header: ["NIS", m.rcd_name(), m.lrn_state(), ...(scored ? [m.lrn_score()] : [])],
  rows: items.map(({ nis, name, state, score }) => [
    nis,
    name,
    state ? stateName(state) : "",
    ...(scored ? [score ?? ""] : []),
  ]),
});

export type ReadScores = { drafts: Drafts; pupils: number; unknown: string[]; invalid: number };

/** Scores copied from a spreadsheet: NIS and Nilai, in any order. Undefined when that header is missing. */
export function readScores(
  text: string,
  pupils: readonly AssignmentPupil[],
): ReadScores | undefined {
  const table = readPupilTable(text);
  const column = table?.header.findIndex((cell) => /^(nilai|skor)$/i.test(cell)) ?? -1;
  if (!table || column < 0) return undefined;
  const out: ReadScores = { drafts: {}, pupils: 0, unknown: [], invalid: 0 };
  for (const { nis, cells } of table.rows) {
    // A pupil can be without NIS too, so an empty cell names nobody.
    if (!nis) continue;
    const pupil = pupils.find((one) => one.nis === nis);
    const score = cells[column] ?? "";
    if (!pupil) out.unknown.push(nis);
    else if (!isScore(score)) out.invalid += 1;
    else {
      out.pupils += 1;
      if (score) out.drafts = setScore(out.drafts, pupil, score);
    }
  }
  return out;
}
