type Criteria = readonly { levels: readonly { points: number }[] }[];

/** The highest score the criteria give. */
export const rubricMost = (criteria: Criteria) =>
  criteria.reduce((sum, { levels }) => sum + Math.max(0, ...levels.map((l) => l.points)), 0);

/** The sum of the chosen levels, as the server will compute it. Criteria without a choice add nothing. */
export const rubricScore = (criteria: Criteria, chosen: readonly (number | undefined)[]) =>
  criteria.reduce((sum, { levels }, at) => sum + (levels[chosen[at] ?? -1]?.points ?? 0), 0);
