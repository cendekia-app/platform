import { describe, expect, it } from "vitest";

import { rubricMost, rubricScore } from "./rubric";

const levels = (...points: number[]) => ({ levels: points.map((p) => ({ points: p })) });
const criteria = [levels(0, 20, 40), levels(30, 60)];

describe("rubric score", () => {
  it("adds the chosen level of each criterion", () => {
    expect(rubricMost(criteria)).toBe(100);
    expect(rubricScore(criteria, [1, 1])).toBe(80);
    expect(rubricScore(criteria, [0])).toBe(0);
    expect(rubricScore(criteria, [undefined, 0])).toBe(30);
  });
});
