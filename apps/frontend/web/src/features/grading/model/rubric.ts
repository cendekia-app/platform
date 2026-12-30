import type { Criterion } from "@cendekia/api-client/grading";

/** A rubric while it is typed: points are text, and each row keeps its own key. */
export type LevelDraft = { key: string; name: string; description: string; points: string };
export type CriterionDraft = { key: string; name: string; levels: LevelDraft[] };

export const newLevel = (): LevelDraft => ({
  key: crypto.randomUUID(),
  name: "",
  description: "",
  points: "",
});

export const newCriterion = (): CriterionDraft => ({
  key: crypto.randomUUID(),
  name: "",
  levels: [newLevel(), newLevel()],
});

export const draftOf = (criteria: readonly Criterion[] | undefined): CriterionDraft[] =>
  criteria?.map(({ name, levels }) => ({
    key: crypto.randomUUID(),
    name,
    levels: levels.map((l) => ({ ...l, key: crypto.randomUUID(), points: String(l.points) })),
  })) ?? [newCriterion()];

export const fromDraft = (criteria: readonly CriterionDraft[]): Criterion[] =>
  criteria.map(({ name, levels }) => ({
    name: name.trim(),
    levels: levels.map((l) => ({
      name: l.name.trim(),
      description: l.description.trim(),
      points: Number(l.points) || 0,
    })),
  }));
