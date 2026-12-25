import type { StudentExamQuestion } from "@cendekia/api-client/exam";
import { m } from "@cendekia/i18n/messages";

type Kind = StudentExamQuestion["kind"];

/** A line of statements or pairs that is still open. */
const open = "-";

export const howTo: Record<Kind, () => string> = {
  choice: m.exr_how_choice,
  multiple: m.exr_how_multiple,
  statement: m.exr_how_statement,
  match: m.exr_how_match,
  short: m.exr_how_short,
  essay: m.exr_how_essay,
};

export const isText = (kind: Kind) => kind === "short" || kind === "essay";

/** What the server has. It marks a question without letters with one sign, and here that is simply nothing. */
export const given = ({ kind, answer }: StudentExamQuestion) =>
  !isText(kind) && answer === open ? "" : answer;

/** The letters in the order the server takes them; taking the last one back leaves the question open. */
export const toggle = (answer: string, letter: string) =>
  (answer.includes(letter)
    ? Array.from(answer).filter((one) => one !== letter)
    : [...Array.from(answer), letter]
  )
    .toSorted()
    .join("");

export const lineOf = (answer: string, line: number) => {
  const letter = answer.charAt(line);
  return letter === open ? "" : letter;
};

/** The answer with one line filled in; the lines without an answer stay open. */
export const withLine = (answer: string, lines: number, line: number, letter: string) =>
  Array.from({ length: lines }, (_, i) => (i === line ? letter : lineOf(answer, i) || open)).join(
    "",
  );

/** Whether nothing is left open in a question. */
export const isComplete = ({ kind }: Pick<StudentExamQuestion, "kind">, answer: string) =>
  answer.trim() !== "" && (isText(kind) || !answer.includes(open));

/** The numbers of the questions that still miss something, for the last look before handing in. */
export const openNumbers = (
  questions: readonly StudentExamQuestion[],
  answers: Readonly<Record<string, string>>,
) =>
  questions.flatMap((question, i) =>
    isComplete(question, answers[question.id] ?? "") ? [] : [i + 1],
  );

/** Whether options can be crossed out, which only helps where one or some are picked. */
export const canStrike = (kind: Kind) => kind === "choice" || kind === "multiple";

const balanced = (text: string) =>
  ["**", "__"].every((sign) => text.split(sign).length % 2 === 1) &&
  text.split("\\(").length === text.split("\\)").length;

/** The sentences of a line with where each starts. A mark or formula that runs over several keeps them together. */
export function sentences(line: string) {
  const out: { at: number; text: string }[] = [];
  for (const { segment, index } of new Intl.Segmenter("id", { granularity: "sentence" }).segment(
    line,
  )) {
    const last = out.at(-1);
    if (last && (!balanced(last.text) || !segment.trim())) last.text += segment;
    else out.push({ at: index, text: segment });
  }
  return out;
}
