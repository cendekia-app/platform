import type { ExamOption, ExamQuestion, ExamQuestionForm } from "@cendekia/api-client/exam";
import { m } from "@cendekia/i18n/messages";

export type Kind = ExamQuestionForm["kind"];

/** What a pupil reads and its key, without where it belongs. */
export type Content = Pick<
  ExamQuestionForm,
  | "kind"
  | "passage"
  | "passagePicture"
  | "text"
  | "picture"
  | "audio"
  | "options"
  | "guide"
  | "indicator"
>;

type KindRule = {
  name: () => string;
  /** How many lines the question holds; none for kinds a teacher marks. */
  lines?: { least: number; most: number; start: number };
};

const rules: Record<Kind, KindRule> = {
  choice: { name: m.exm_kind_choice, lines: { least: 2, most: 6, start: 4 } },
  multiple: { name: m.exm_kind_multiple, lines: { least: 2, most: 6, start: 4 } },
  statement: { name: m.exm_kind_statement, lines: { least: 1, most: 10, start: 3 } },
  match: { name: m.exm_kind_match, lines: { least: 2, most: 10, start: 3 } },
  short: { name: m.exm_kind_short },
  essay: { name: m.exm_kind_essay },
};

export const kinds = Object.keys(rules) as Kind[];
export const kindName = (kind: Kind) => rules[kind].name();
export const linesOf = (kind: Kind) => rules[kind].lines;

/** Whether answers are marked from the key; a teacher marks the others. */
export const hasKey = (kind: Kind) => linesOf(kind) !== undefined;

/** Statements and pairs earn points per line. */
export const perLine = (kind: Kind) => kind === "statement" || kind === "match";

export const letter = (index: number) => "ABCDEFGHIJ".charAt(index);

export const emptyOption = (): ExamOption => ({ text: "", correct: false });

export const startLines = (kind: Kind): ExamOption[] =>
  Array.from({ length: linesOf(kind)?.start ?? 0 }, emptyOption);

/** The right sides of the pairs as they are printed: in order of the alphabet, so the page does not give them away. */
export const matchesOf = (options: readonly ExamOption[]) =>
  options.map(({ match }) => match ?? "").toSorted();

/** What still keeps the question from being saved, in the words the person reads. */
export function contentIssue({ kind, text, options }: Content): string | undefined {
  if (!text.trim()) return m.exm_issue_text();
  const lines = linesOf(kind);
  if (!lines) return undefined;
  if (options.length < lines.least) return m.exm_issue_few({ count: lines.least });
  if (options.length > lines.most) return m.exm_issue_many({ count: lines.most });
  if (options.some((option) => !option.text.trim() && !option.picture)) return m.exm_issue_blank();
  if (kind === "match") return pairIssue(options);
  if (kind === "statement") return undefined;
  const right = options.filter(({ correct }) => correct).length;
  if (right === 0) return m.exm_issue_key();
  if (kind === "choice" && right > 1) return m.exm_issue_one_key();
  return repeats(options.map((option) => `${option.text.trim()}\n${option.picture?.fileId ?? ""}`))
    ? m.exm_issue_same()
    : undefined;
}

function pairIssue(options: readonly ExamOption[]) {
  const right = options.map(({ match }) => match?.trim() ?? "");
  if (right.includes("")) return m.exm_issue_pair();
  return repeats(right) ? m.exm_issue_same_pair() : undefined;
}

const repeats = (values: string[]) => new Set(values).size < values.length;

/** The key as a teacher reads it: "B", "A, C", "1 B, 2 S" or the model answer. */
export function keyWords({ kind, key, guide }: Pick<ExamQuestion, "kind" | "key" | "guide">) {
  if (!hasKey(kind)) return guide;
  const letters = Array.from(key);
  return (perLine(kind) ? letters.map((value, i) => `${i + 1} ${value}`) : letters).join(", ");
}
