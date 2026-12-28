import type { ConductPolicy, ConductPolicyForm } from "@cendekia/api-client/affairs";

type Typed = { key: string; text: string; points: string };
/** A rule keeps its ID, so earlier reports still point at it. */
export type RuleDraft = Typed & { id?: string };
export type PolicyDraft = { rules: RuleDraft[]; steps: Typed[] };

const key = () => crypto.randomUUID();
export const blank = (points = ""): Typed => ({ key: key(), text: "", points });

export const draftOf = ({ rules, steps }: ConductPolicy): PolicyDraft => ({
  rules: rules.length
    ? rules.map(({ id, title, points }) => ({ key: id, id, text: title, points: String(points) }))
    : [blank("0")],
  steps: steps.map(({ points, action }) => ({ key: key(), text: action, points: String(points) })),
});

export const policyOf = ({ rules, steps }: PolicyDraft): ConductPolicyForm => ({
  rules: rules.map(({ id, text, points }) => ({
    ...(id ? { id } : {}),
    title: text.trim(),
    points: Number(points),
  })),
  steps: steps.map(({ text, points }) => ({ action: text.trim(), points: Number(points) })),
});

const cellsOf = (line: string) => {
  const by = line.includes("\t") ? "\t" : line.includes(";") ? ";" : ",";
  return line.split(by).map((cell) => cell.trim().replace(/^"(.*)"$/, "$1"));
};

/** Rules from a table with the columns Aturan and Poin; undefined without that header. */
export function readRules(text: string, known: readonly RuleDraft[]) {
  const [head = [], ...lines] = text
    .replaceAll("\r", "")
    .replace(/^\uFEFF/, "")
    .split("\n")
    .filter((line) => line.trim())
    .map(cellsOf);
  const rule = head.findIndex((cell) => /^aturan$/i.test(cell));
  const point = head.findIndex((cell) => /^poin$/i.test(cell));
  if (rule < 0 || point < 0) return undefined;
  const taken = new Set(known.map((one) => one.text.trim().toLowerCase()));
  const rules: RuleDraft[] = [];
  for (const cells of lines) {
    const title = (cells[rule] ?? "").slice(0, 200);
    const points = cells[point] ?? "";
    if (!title || taken.has(title.toLowerCase()) || !/^(\d{1,2}|100)$/.test(points)) continue;
    taken.add(title.toLowerCase());
    rules.push({ key: key(), text: title, points });
  }
  return { rules, skipped: lines.length - rules.length };
}
