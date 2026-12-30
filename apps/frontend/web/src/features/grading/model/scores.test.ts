import type { GradebookPupil } from "@cendekia/api-client/grading";
import { expect, test } from "vitest";

import {
  changeCount,
  finalScore,
  invalidCount,
  isComplete,
  parseScore,
  toChanges,
  typeScore,
  writeWords,
} from "./scores";

const assessment = (id: string, weight: number) => ({
  id,
  weight,
  kind: "topic" as const,
  title: id,
  topic: id,
  sourced: false,
});
const rules = {
  method: "average" as const,
  passing: 75,
  reporting: "score" as const,
  plan: [assessment("a", 1), assessment("b", 3)],
};
const pupil: GradebookPupil = {
  studentId: "budi",
  name: "Budi",
  nis: "1",
  complete: false,
  composedDescription: "",
  description: "",
  scores: [{ assessmentId: "a", score: 60, remedial: 75, excused: false }],
};

test("a score is a whole number from 0 to 100", () => {
  expect(["", " 0 ", "100", "101", "7,5", "-1", "abc"].map(parseScore)).toEqual([
    undefined,
    0,
    100,
    null,
    null,
    null,
    null,
  ]);
});

test("the final score follows the server: half up, the higher of two scores, empty ones left out", () => {
  expect(finalScore(rules, pupil)).toBe(75);
  expect(finalScore(rules, pupil, { b: "80" })).toBe(78);
  expect(finalScore({ ...rules, method: "weighted" }, pupil, { b: "80" })).toBe(79);
  expect(finalScore(rules, pupil, { a: "90" })).toBe(90);
  expect(finalScore(rules, { ...pupil, scores: [] })).toBeUndefined();
});

test("an excused assessment counts as filled in and not towards the score", () => {
  const excused = { ...pupil, scores: [...pupil.scores, { assessmentId: "b", excused: true }] };
  expect(isComplete(rules, pupil)).toBe(false);
  expect(isComplete(rules, excused)).toBe(true);
  expect(finalScore(rules, excused)).toBe(75);
});

test("typing the saved score back is no change", () => {
  const typed = typeScore({}, pupil, "a", "65");
  expect(changeCount(typed, {})).toBe(1);
  expect(typeScore(typed, pupil, "a", "60")).toEqual({});
  expect(changeCount({}, writeWords({}, pupil, "Sudah bisa berbagi"))).toBe(1);
  expect(writeWords({ budi: "x" }, pupil, "")).toEqual({});
});

test("changes keep the remedial score unless the score itself is emptied", () => {
  const send = (text: string) => toChanges([pupil], typeScore({}, pupil, "a", text), {}).scores[0];
  expect(send("65")).toEqual({ studentId: "budi", assessmentId: "a", score: 65, remedial: 75 });
  expect(send("")).toEqual({ studentId: "budi", assessmentId: "a" });
  expect(invalidCount(typeScore({}, pupil, "a", "6o"))).toBe(1);
});
