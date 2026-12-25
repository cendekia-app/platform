import type { Subject } from "@cendekia/api-client/academic";

export type ScaleKey = NonNullable<Subject["scale"]>;

type Scale = {
  /** The name its owner gives it, the same in every language. */
  name: string;
  /** From the best grade down. The last one has no limit of its own. */
  grades: readonly string[];
  /** Limits to start from, where Cambridge or the IB publishes them (0067 BR-003). */
  usual?: readonly number[];
};

/** The scales of Cambridge and the IB that a report card can show beside the score (spec 0067). */
export const scales: Record<ScaleKey, Scale> = {
  igcse: {
    name: "Cambridge IGCSE A*–G",
    grades: ["A*", "A", "B", "C", "D", "E", "F", "G", "U"],
    usual: [90, 80, 70, 60, 50, 40, 30, 20],
  },
  igcse_9_1: {
    name: "Cambridge IGCSE 9–1",
    grades: ["9", "8", "7", "6", "5", "4", "3", "2", "1", "U"],
  },
  as_level: {
    name: "Cambridge AS Level",
    grades: ["a", "b", "c", "d", "e", "U"],
    usual: [80, 70, 60, 50, 40],
  },
  a_level: {
    name: "Cambridge A Level",
    grades: ["A*", "A", "B", "C", "D", "E", "U"],
    usual: [90, 80, 70, 60, 50, 40],
  },
  // Totals of 28, 24, 19, 15, 10 and 6 out of 32, as a percentage rounded up.
  ib_myp: {
    name: "IB Middle Years",
    grades: ["7", "6", "5", "4", "3", "2", "1"],
    usual: [88, 75, 60, 47, 32, 19],
  },
  ib_dp: { name: "IB Diploma", grades: ["7", "6", "5", "4", "3", "2", "1"] },
};

export const isScale = (key: string): key is ScaleKey => Object.hasOwn(scales, key);

/** Grades that carry a limit: all but the last. */
export const limited = (key: ScaleKey) => scales[key].grades.slice(0, -1);

/** The grade a score earns; undefined without a scale or a score. */
export const gradeOf = (
  grades: readonly { grade: string; from: number }[] | undefined,
  score: number | undefined,
) => (score === undefined ? undefined : grades?.find(({ from }) => score >= from)?.grade);
