import type { ExamSitting } from "@cendekia/api-client/exam";
import { expect, it } from "vitest";

import { alike, atLeast, canCompare, equalByChance } from "./similarity";

/** A class in which every string is the answers of one pupil; the key is always A, out of five options. */
const classOf = (...answers: string[]) =>
  ({
    paper: {
      items: Array.from(answers[0] ?? "", (_, i) => ({
        number: i + 1,
        question: { kind: "choice", key: "A", options: Array.from({ length: 5 }) },
      })),
    },
    items: answers.map((sheet, i) => ({
      name: `Murid ${i + 1}`,
      answers: Array.from(sheet, (answer, n) => ({ number: n + 1, answer, points: 0 })),
    })),
  }) as unknown as ExamSitting;

/** The same numbers on every run. */
function dice(seed: number) {
  let state = seed;
  return () => {
    state = (state * 48_271) % 2_147_483_647;
    return state / 2_147_483_647;
  };
}
const guesses = (pupils: number, questions: number, roll: () => number) =>
  Array.from({ length: pupils }, () =>
    Array.from({ length: questions }, () => "ABCDE".charAt(Math.floor(roll() * 5))).join(""),
  );

it("adds up to the binomial when every chance is the same", () => {
  expect(atLeast([0.5, 0.5, 0.5], 2)).toBeCloseTo(0.5);
  expect(atLeast([0.2, 0.7], 0)).toBeCloseTo(1);
  expect(atLeast([0.2, 0.7], 2)).toBeCloseTo(0.14);
});

it("keeps every chance between an even spread and certainty", () => {
  const roll = dice(7);
  for (let n = 0; n < 200; n++) {
    const picked = Array.from({ length: n % 30 }, () => "BCDE".charAt(Math.floor(roll() * 4)));
    const chance = equalByChance(picked, 4);
    expect(chance).toBeGreaterThanOrEqual(0.25 - 1e-9);
    expect(chance).toBeLessThanOrEqual(1);
  }
});

it("finds the two who share their mistakes, whatever their place in the class", () => {
  const sheets = guesses(24, 30, dice(11));
  sheets[17] = sheets[3]!;
  const [first, ...rest] = alike(classOf(...sheets));
  expect(first?.pupils).toEqual(["Murid 4", "Murid 18"]);
  expect(rest).toEqual([]);
});

it("stays silent in classes that did not copy", () => {
  let alarms = 0;
  for (let seed = 1; seed <= 60; seed++)
    alarms += alike(classOf(...guesses(30, 40, dice(seed)))).length;
  expect(alarms).toBeLessThanOrEqual(2);
});

it("does not take a mistake that the whole class made for copying", () => {
  expect(alike(classOf(...Array.from({ length: 25 }, () => "BCDEBCDEAA")))).toEqual([]);
});

it("says nothing about right answers or a class that is too small", () => {
  expect(alike(classOf(...Array.from({ length: 20 }, () => "A".repeat(30))))).toEqual([]);
  expect(canCompare(classOf(...Array.from({ length: 9 }, () => "B".repeat(30))))).toBe(false);
});
