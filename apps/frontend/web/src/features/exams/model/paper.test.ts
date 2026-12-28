import type { ExamItem, ExamSittingLine } from "@cendekia/api-client/exam";
import { expect, test } from "vitest";

import { movePick, nextStep } from "./paper";
import { contentIssue, keyWords, matchesOf, type Content } from "./question";

const items = [{}] as ExamItem[];
const sitting = (change: Partial<ExamSittingLine>) =>
  ({ mine: true, started: 0, sentCurrent: false, ...change }) as ExamSittingLine;

test.each([
  ["questions", "draft", [], []],
  ["finalize", "draft", items, []],
  ["class", "final", items, [sitting({ mine: false, started: 3 })]],
  ["answers", "final", items, [sitting({}), sitting({ started: 2 })]],
  ["send", "final", items, [sitting({ started: 2 })]],
  ["done", "final", items, [sitting({ started: 2, sentCurrent: true })]],
] as const)("the exam waits for %s", (step, status, questions, sittings) => {
  expect(nextStep({ status, items: [...questions], sittings: [...sittings] })).toBe(step);
});

test("a question moves one place and stops at the ends", () => {
  const picks = ["a", "b", "c"].map((questionId) => ({ questionId, points: 1 }));
  const order = (index: number, to: "up" | "down") =>
    movePick(picks, index, to)
      .map(({ questionId }) => questionId)
      .join("");
  expect(order(1, "up")).toBe("bac");
  expect(order(1, "down")).toBe("acb");
  expect(order(0, "up")).toBe("abc");
  expect(order(2, "down")).toBe("abc");
});

const base: Content = {
  kind: "choice",
  passage: "",
  text: "x",
  indicator: "",
  guide: "",
  options: [
    { text: "a", correct: true },
    { text: "b", correct: false },
  ],
};
test.each<[Partial<Content>, string | undefined]>([
  [{}, undefined],
  [{ text: " " }, "Isi pertanyaannya"],
  [{ options: [] }, "Isi paling sedikit 2 baris"],
  [{ options: base.options.map((o) => ({ ...o, correct: true })) }, "Tandai satu jawaban saja"],
  [{ options: base.options.map((o) => ({ ...o, text: "a" })) }, "Ada pilihan yang sama"],
  [{ kind: "statement" }, undefined],
  [{ kind: "match" }, "Isi pasangan setiap baris"],
  [{ kind: "essay", options: [] }, undefined],
])("says what a question misses", (change, issue) => {
  expect(contentIssue({ ...base, ...change })).toBe(issue);
});

test("keys read as a teacher writes them", () => {
  expect(keyWords({ kind: "multiple", key: "AC", guide: "" })).toBe("A, C");
  expect(keyWords({ kind: "statement", key: "BS", guide: "" })).toBe("1 B, 2 S");
  expect(keyWords({ kind: "short", key: "", guide: "Bandung" })).toBe("Bandung");
  expect(
    matchesOf([
      { text: "1", correct: false, match: "Z" },
      { text: "2", correct: false, match: "K" },
    ]),
  ).toEqual(["K", "Z"]);
});
