import type { ExamSitting } from "@cendekia/api-client/exam";

/** Below these numbers a coincidence cannot be told from anything else, so nothing is said. */
const fewestPupils = 10;
const fewestSame = 5;
/** How often a class without any copying would still show a pair: about one exam in a hundred. */
const falseAlarm = 0.01;

export type Pair = { pupils: readonly [string, string]; same: number; bothWrong: number };

type Sheet = { name: string; wrong: ReadonlyMap<number, string> };

/** Whether a class is large enough, and has questions with one answer, to compare at all. */
export const canCompare = ({ items, paper }: ExamSitting) =>
  items.filter(({ answers }) => answers.length > 0).length >= fewestPupils &&
  paper.items.filter(({ question }) => question.kind === "choice").length >= fewestSame;

/**
 * Pairs that gave the same wrong answer far more often than the class explains. Right answers say nothing, because good
 * pupils agree. For each question both missed, chance is how often two wrong answers of this class are equal, so a
 * popular mistake weighs little. The bound is divided over all pairs (Bonferroni). It is a reason to talk, never proof.
 */
export function alike(sitting: ExamSitting): Pair[] {
  if (!canCompare(sitting)) return [];
  const choices = sitting.paper.items.filter(({ question }) => question.kind === "choice");
  const sheets = sitting.items
    .filter(({ answers }) => answers.length > 0)
    .map(({ name, answers }): Sheet => {
      const given = new Map(answers.map(({ number, answer }) => [number, answer]));
      const wrong = choices.flatMap(({ number, question }): [number, string][] => {
        const answer = given.get(number);
        return answer && answer !== "-" && answer !== question.key ? [[number, answer]] : [];
      });
      return { name, wrong: new Map(wrong) };
    });
  const chance = new Map(
    choices.map(({ number, question }) => {
      const picked = sheets.flatMap(({ wrong }) => wrong.get(number) ?? []);
      return [number, equalByChance(picked, question.options.length - 1)];
    }),
  );
  const bound = falseAlarm / ((sheets.length * (sheets.length - 1)) / 2);
  return sheets
    .flatMap((a, i) =>
      sheets.slice(i + 1).flatMap((b) => {
        const both = [...a.wrong.keys()].filter((number) => b.wrong.has(number));
        const same = both.filter((number) => a.wrong.get(number) === b.wrong.get(number)).length;
        if (same < fewestSame) return [];
        const odds = atLeast(
          both.map((number) => chance.get(number) ?? 1),
          same,
        );
        return odds < bound
          ? [{ pupils: [a.name, b.name] as const, same, bothWrong: both.length, odds }]
          : [];
      }),
    )
    .toSorted((a, b) => a.odds - b.odds)
    .map(({ pupils, same, bothWrong }) => ({ pupils, same, bothWrong }));
}

/** How likely two wrong answers are equal. Every wrong option counts once more, so a small class is not overread. */
export function equalByChance(picked: readonly string[], options: number) {
  const counts = new Map<string, number>();
  for (const answer of picked) counts.set(answer, (counts.get(answer) ?? 0) + 1);
  const total = picked.length + options;
  const unpicked = Math.max(0, options - counts.size);
  return (
    [...counts.values()].reduce((sum, count) => sum + ((count + 1) / total) ** 2, 0) +
    unpicked / total ** 2
  );
}

/** The chance that at least `least` of these independent events happen. */
export function atLeast(chances: readonly number[], least: number) {
  let exactly = [1];
  for (const p of chances)
    exactly = Array.from(
      { length: exactly.length + 1 },
      (_, k) => (exactly[k] ?? 0) * (1 - p) + (exactly[k - 1] ?? 0) * p,
    );
  return exactly.slice(least).reduce((sum, p) => sum + p, 0);
}
