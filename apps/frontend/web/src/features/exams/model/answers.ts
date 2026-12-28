import type {
  ExamAnswerChange,
  ExamAnswerChanges,
  ExamItem,
  ExamPupil,
} from "@cendekia/api-client/exam";

import { hasKey } from "./question";

/** What was typed for one pupil and is still to save. An empty cell takes the saved answer away. */
export type Draft = { absent?: boolean; cells: Readonly<Record<number, string>> };
export type Drafts = Readonly<Record<string, Draft>>;

/** An answer a pupil left open. */
const blank = "-";

/** What a cell shows: the typed text, else the saved answer or points. */
export function shown(item: ExamItem, pupil: ExamPupil, draft?: Draft): string {
  const typed = draft?.cells[item.number];
  if (typed !== undefined) return typed;
  const saved = pupil.answers.find(({ number }) => number === item.number);
  if (!saved) return "";
  return hasKey(item.question.kind) ? saved.answer : String(saved.points);
}

export const isAbsent = (pupil: ExamPupil, draft?: Draft) => draft?.absent ?? pupil.absent;

/** Brings a typed answer to the form it is saved in; undefined when the question has no such answer. */
export function readAnswer(item: ExamItem, typed: string): string | undefined {
  const value = typed.toUpperCase().replace(/[\s,]/g, "");
  const { kind, options } = item.question;
  if (!hasKey(kind))
    return /^\d{1,3}$/.test(value) && Number(value) <= item.maxPoints
      ? String(Number(value))
      : undefined;
  if (value === blank) return value;
  const letters = kind === "statement" ? "BS" : "ABCDEFGHIJ".slice(0, options.length);
  const each = Array.from(value);
  const known = (part: string, or = "") => (letters + or).includes(part);
  if (kind === "choice") return each.length === 1 && known(value) ? value : undefined;
  if (kind === "multiple") {
    const picked = new Set(each);
    const right = each.length > 0 && picked.size === each.length && each.every((x) => known(x));
    return right ? each.toSorted().join("") : undefined;
  }
  return each.length === options.length && each.every((x) => known(x, blank)) ? value : undefined;
}

/** Whether nothing can be added to the answer, so that typing goes on in the next cell. */
export function isFull(item: ExamItem, typed: string): boolean {
  const { kind, options } = item.question;
  if (!hasKey(kind) || kind === "multiple" || readAnswer(item, typed) === undefined) return false;
  return typed.length >= (kind === "choice" ? 1 : options.length);
}

/** Sets one cell; typing back what is saved leaves nothing to save. */
export function typeCell(drafts: Drafts, pupil: ExamPupil, item: ExamItem, typed: string): Drafts {
  const draft = drafts[pupil.studentId];
  const { [item.number]: _, ...others } = draft?.cells ?? {};
  const same = typed === shown(item, pupil);
  return keep(drafts, pupil, {
    ...draft,
    cells: same ? others : { ...others, [item.number]: typed },
  });
}

/** An absent pupil has no answers, so what was typed for them goes. */
export function markAbsent(drafts: Drafts, pupil: ExamPupil, absent: boolean): Drafts {
  return keep(drafts, pupil, {
    ...(absent === pupil.absent ? {} : { absent }),
    cells: absent ? {} : (drafts[pupil.studentId]?.cells ?? {}),
  });
}

function keep(drafts: Drafts, { studentId }: ExamPupil, draft: Draft): Drafts {
  const { [studentId]: _, ...others } = drafts;
  const empty = draft.absent === undefined && Object.keys(draft.cells).length === 0;
  return empty ? others : { ...others, [studentId]: draft };
}

const wrongCells = (items: readonly ExamItem[], { cells }: Draft) =>
  items
    .filter(({ number }) => cells[number])
    .filter((item) => readAnswer(item, cells[item.number] ?? "") === undefined).length;

export const invalidCount = (items: readonly ExamItem[], drafts: Drafts) =>
  Object.values(drafts).reduce((sum, draft) => sum + wrongCells(items, draft), 0);

/** How many questions of a pupil have no answer yet. */
export const missingCount = (items: readonly ExamItem[], pupil: ExamPupil, draft?: Draft) =>
  isAbsent(pupil, draft) ? 0 : items.filter((item) => shown(item, pupil, draft) === "").length;

export function toChanges(
  items: readonly ExamItem[],
  pupils: readonly ExamPupil[],
  drafts: Drafts,
): ExamAnswerChanges {
  return {
    items: pupils.flatMap((pupil) => {
      const draft = drafts[pupil.studentId];
      if (!draft) return [];
      return {
        studentId: pupil.studentId,
        absent: isAbsent(pupil, draft),
        answers: items.flatMap((item) => cellChange(item, draft.cells[item.number])),
      };
    }),
  };
}

function cellChange(item: ExamItem, typed: string | undefined): ExamAnswerChange[] {
  if (typed === undefined) return [];
  const { number } = item;
  const value = readAnswer(item, typed);
  if (value === undefined) return [{ number }];
  return [
    hasKey(item.question.kind) ? { number, answer: value } : { number, points: Number(value) },
  ];
}

/** Answers copied from a spreadsheet or a scanner's file: a column of NIS, then one column per question number. */
export type Imported = {
  drafts: Drafts;
  pupils: number;
  /** Rows whose NIS is not in this class. */
  unknown: string[];
  /** Cells that are not an answer to their question; they are left out. */
  invalid: number;
  /** Undefined when a header with NIS and question numbers was not found. */
  columns?: number;
};

const cellsOf = (line: string) => {
  const by = line.includes("\t") ? "\t" : line.includes(";") ? ";" : ",";
  return line.split(by).map((cell) => cell.trim().replace(/^"(.*)"$/, "$1"));
};

/** An answer for a pupil who was marked absent says they were there. */
const present = (drafts: Drafts, pupil: ExamPupil) =>
  isAbsent(pupil, drafts[pupil.studentId]) ? markAbsent(drafts, pupil, false) : drafts;

export function readTable(
  text: string,
  items: readonly ExamItem[],
  pupils: readonly ExamPupil[],
): Imported {
  const rows = text
    .replaceAll("\r", "")
    .replace(/^\uFEFF/, "")
    .split("\n")
    .filter((l) => l.trim());
  const head = rows.findIndex((row) => cellsOf(row).some((cell) => /^nis$/i.test(cell)));
  const out: Imported = { drafts: {}, pupils: 0, unknown: [], invalid: 0 };
  const header = cellsOf(rows[head] ?? "");
  const columns = items.flatMap((item) => {
    const at = header.indexOf(String(item.number));
    return at < 0 ? [] : [{ item, at }];
  });
  if (head < 0 || !columns.length) return out;
  out.columns = columns.length;
  const nis = header.findIndex((cell) => /^nis$/i.test(cell));
  for (const cells of rows.slice(head + 1).map(cellsOf)) {
    // A pupil can be without NIS too, so an empty cell names nobody.
    if (!cells[nis]) continue;
    const pupil = pupils.find((one) => one.nis === cells[nis]);
    if (!pupil) {
      out.unknown.push(cells[nis] ?? "");
      continue;
    }
    out.pupils += 1;
    for (const { item, at } of columns) {
      const typed = cells[at] ?? "";
      if (!typed) continue;
      const value = readAnswer(item, typed);
      if (value === undefined) out.invalid += 1;
      else out.drafts = typeCell(present(out.drafts, pupil), pupil, item, value);
    }
  }
  return out;
}

/** The answer after a tap on a letter: tapping what is chosen takes it back. */
export function tapLetter({ question }: ExamItem, value: string, letter: string): string {
  if (question.kind === "choice") return value === letter ? "" : letter;
  const picked = value === blank ? [] : Array.from(value);
  const next = picked.includes(letter)
    ? picked.filter((one) => one !== letter)
    : [...picked, letter];
  return next.toSorted().join("");
}

/** The same for one line of statements or pairs; lines without an answer stay open. */
export function tapLine({ question }: ExamItem, value: string, line: number, letter: string) {
  const lines = question.options.map((_, i) =>
    value === blank ? blank : value.charAt(i) || blank,
  );
  lines[line] = lines[line] === letter ? blank : letter;
  return lines.every((one) => one === blank) ? "" : lines.join("");
}
