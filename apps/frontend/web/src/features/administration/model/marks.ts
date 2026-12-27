import type {
  Graduate,
  Graduation,
  GraduationForm,
  ReportAverages,
} from "@cendekia/api-client/administration";

import { readPupilTable } from "~/lib/pasted-table";

const highest = 10_000;

/** "80,5" as 8050 hundredths: undefined for an empty cell, null for anything that is no mark from 0 to 100. */
export function parseMark(text: string): number | undefined | null {
  const clean = text.trim();
  if (!clean) return undefined;
  const [, whole = "", part = ""] = /^(\d{1,3})(?:[.,](\d{1,2}))?$/.exec(clean) ?? [];
  if (!whole) return null;
  const hundredths = Number(whole + part.padEnd(2, "0"));
  return hundredths > highest ? null : hundredths;
}

/** 8050 hundredths as "80,50", the way a transcript prints it. */
export const showMark = (hundredths: number) =>
  `${Math.trunc(hundredths / 100)},${String(hundredths % 100).padStart(2, "0")}`;

/** The mean as the server rounds it, half up to a whole hundredth; undefined while a mark is missing. */
export function averageOf(marks: readonly (number | null | undefined)[]) {
  let sum = 0;
  for (const mark of marks) {
    if (typeof mark !== "number") return undefined;
    sum += mark;
  }
  return marks.length ? Math.floor((2 * sum + marks.length) / (2 * marks.length)) : undefined;
}

/** What was typed for one pupil and is still to save. Marks are kept as text by the place of their subject. */
export type GraduateDraft = { graduated?: boolean; marks: Readonly<Record<number, string>> };
export type GraduateDrafts = Readonly<Record<string, GraduateDraft>>;

const savedText = ({ marks }: Graduate, column: number) => {
  const mark = marks[column]?.hundredths;
  return mark === undefined ? "" : showMark(mark);
};
export const markText = (one: Graduate, column: number, draft?: GraduateDraft) =>
  draft?.marks[column] ?? savedText(one, column);
export const decisionOf = (one: Graduate, draft?: GraduateDraft) =>
  draft?.graduated ?? one.graduated;
const marksOf = (one: Graduate, subjects: number, draft?: GraduateDraft) =>
  Array.from({ length: subjects }, (_, column) => parseMark(markText(one, column, draft)));
export const averageNow = (one: Graduate, subjects: number, draft?: GraduateDraft) =>
  averageOf(marksOf(one, subjects, draft));

/** Keeps only what differs from what is saved, so typing a mark back leaves nothing to save. */
function put(drafts: GraduateDrafts, one: Graduate, next: GraduateDraft): GraduateDrafts {
  const { [one.pupil.id]: _, ...rest } = drafts;
  const marks = Object.fromEntries(
    Object.entries(next.marks).filter(([column, text]) => {
      const mark = parseMark(text);
      return mark === null || mark !== one.marks[Number(column)]?.hundredths;
    }),
  );
  const decided = next.graduated !== undefined && next.graduated !== one.graduated;
  if (!decided && !Object.keys(marks).length) return rest;
  return { ...rest, [one.pupil.id]: { marks, ...(decided ? { graduated: next.graduated } : {}) } };
}

export function typeMark(drafts: GraduateDrafts, one: Graduate, column: number, text: string) {
  const draft = drafts[one.pupil.id];
  return put(drafts, one, { ...draft, marks: { ...draft?.marks, [column]: text } });
}
export const decide = (drafts: GraduateDrafts, one: Graduate, graduated: boolean) =>
  put(drafts, one, { marks: drafts[one.pupil.id]?.marks ?? {}, graduated });

/** Marks everybody without a decision as graduated. */
export const graduateRest = (drafts: GraduateDrafts, pupils: readonly Graduate[]) =>
  pupils.reduce(
    (now, one) => (decisionOf(one, now[one.pupil.id]) === undefined ? decide(now, one, true) : now),
    drafts,
  );

export const draftCount = (drafts: GraduateDrafts) =>
  Object.values(drafts).reduce(
    (count, { marks, graduated }) =>
      count + Object.keys(marks).length + (graduated === undefined ? 0 : 1),
    0,
  );
export const invalidMarks = (drafts: GraduateDrafts) =>
  Object.values(drafts)
    .flatMap(({ marks }) => Object.values(marks))
    .filter((text) => parseMark(text) === null).length;

type Pupils = GraduationForm["pupils"];
const markBody = (mark: number | null | undefined) =>
  typeof mark === "number" ? { hundredths: mark } : {};

/** The whole graduation as it would be saved now, with what was typed. */
export const toForm = (g: Graduation, drafts: GraduateDrafts): GraduationForm => ({
  decidedOn: g.decidedOn,
  classIds: g.classIds,
  subjects: g.subjects,
  pupils: g.pupils.map((one) => {
    const draft = drafts[one.pupil.id];
    const graduated = decisionOf(one, draft);
    return {
      studentId: one.pupil.id,
      ...(graduated === undefined ? {} : { graduated }),
      marks: marksOf(one, g.subjects.length, draft).map(markBody),
    };
  }),
});

/** One line of the subject list being edited; `from` is its place in the saved list. */
export type SubjectLine = { key: string; name: string; from?: number };

/** Sets the subjects. A renamed or moved subject keeps its marks. */
export const withSubjects = (
  form: GraduationForm,
  lines: readonly SubjectLine[],
): GraduationForm => ({
  ...form,
  subjects: lines.map(({ name }) => name.trim()),
  pupils: form.pupils.map((one) => ({
    ...one,
    marks: lines.map(({ from }) => (from === undefined ? {} : (one.marks[from] ?? {}))),
  })),
});

const same = (a: string, b: string) => a.trim().toLowerCase() === b.trim().toLowerCase();

/** Puts the averages of the chosen report card subjects in. A subject the graduation lacks is added at the end. */
export function withAverages(
  form: GraduationForm,
  averages: ReportAverages,
  chosen: readonly string[],
  replace: boolean,
): GraduationForm {
  const added = chosen.filter((name) => !form.subjects.some((known) => same(known, name)));
  const subjects = [...form.subjects, ...added];
  const source = subjects.map((name) =>
    chosen.some((one) => same(one, name))
      ? averages.subjects.findIndex((known) => same(known, name))
      : -1,
  );
  const of = new Map(averages.pupils.map(({ studentId, marks }) => [studentId, marks]));
  const pupils: Pupils = form.pupils.map((one) => ({
    ...one,
    marks: subjects.map((_, column) => {
      const mine = one.marks[column] ?? {};
      const card = of.get(one.studentId)?.[source[column] ?? -1];
      if (card?.hundredths === undefined) return mine;
      return replace || mine.hundredths === undefined ? card : mine;
    }),
  }));
  return { ...form, subjects, pupils };
}

export type PastedMarks = {
  drafts: GraduateDrafts;
  columns: number;
  pupils: number;
  unknown: string[];
  invalid: number;
};

/** Marks from a pasted table: a NIS column and a column for each subject, under its name. */
export function readMarks(text: string, g: Graduation): PastedMarks | undefined {
  const table = readPupilTable(text);
  if (!table) return undefined;
  const places = g.subjects
    .map((name, column) => ({ column, at: table.header.findIndex((cell) => same(cell, name)) }))
    .filter(({ at }) => at >= 0);
  if (!places.length) return undefined;
  const byNis = new Map(g.pupils.map((one) => [one.pupil.nis, one]));
  const found: PastedMarks = {
    drafts: {},
    columns: places.length,
    pupils: 0,
    unknown: [],
    invalid: 0,
  };
  for (const { nis, cells } of table.rows) {
    const one = nis ? byNis.get(nis) : undefined;
    if (!one) {
      if (nis) found.unknown.push(nis);
      continue;
    }
    found.pupils++;
    for (const { column, at } of places) {
      const cell = cells[at] ?? "";
      const mark = parseMark(cell);
      if (mark === null) found.invalid++;
      else if (mark !== undefined) found.drafts = typeMark(found.drafts, one, column, cell.trim());
    }
  }
  return found;
}

export type PastedNumbers = { numbers: Record<string, string>; unknown: string[] };

/** Diploma numbers from a pasted table: a NIS column and the number in the first column beside it. */
export function readDiplomas(
  text: string,
  graduates: readonly Graduate[],
): PastedNumbers | undefined {
  const table = readPupilTable(text);
  if (!table) return undefined;
  const nis = table.header.findIndex((cell) => /^nis$/i.test(cell));
  const named = table.header.findIndex((cell) => /ijazah/i.test(cell));
  const at = named >= 0 ? named : table.header.findIndex((_, index) => index !== nis);
  if (at < 0) return undefined;
  const byNis = new Map(graduates.map(({ pupil }) => [pupil.nis, pupil.id]));
  const found: PastedNumbers = { numbers: {}, unknown: [] };
  for (const row of table.rows) {
    const id = row.nis ? byNis.get(row.nis) : undefined;
    const number = row.cells[at]?.trim();
    if (id && number) found.numbers[id] = number;
    else if (!id && row.nis) found.unknown.push(row.nis);
  }
  return found;
}
