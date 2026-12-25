import type { StudentExamQuestion } from "@cendekia/api-client/exam";
import { expect, it } from "vitest";

import { isComplete, lineOf, openNumbers, sentences, toggle, withLine } from "./answer";

const question = (id: string, kind: StudentExamQuestion["kind"]): StudentExamQuestion => ({
  id,
  kind,
  points: 1,
  passage: "",
  text: "Soal",
  options: [],
  matches: [],
  answer: "",
});

it("sends several letters in one order, and none after the last is taken back", () => {
  expect(toggle(toggle("", "C"), "A")).toBe("AC");
  expect(toggle("AC", "A")).toBe("C");
  expect(toggle("C", "C")).toBe("");
});

it("fills one line and leaves the others open", () => {
  const first = withLine("", 3, 1, "S");
  expect(first).toBe("-S-");
  expect(lineOf(first, 0)).toBe("");
  expect(withLine(withLine(first, 3, 0, "B"), 3, 2, "B")).toBe("BSB");
});

it("calls a question complete only when every line is filled in", () => {
  expect(isComplete({ kind: "statement" }, "B-S")).toBe(false);
  expect(isComplete({ kind: "statement" }, "BBS")).toBe(true);
  expect(isComplete({ kind: "essay" }, "A - B")).toBe(true);
  expect(isComplete({ kind: "short" }, "  ")).toBe(false);
});

it("names what is still open by the numbers on the screen", () => {
  const questions = [question("x", "choice"), question("y", "match"), question("z", "essay")];
  expect(openNumbers(questions, { x: "B", y: "A-" })).toEqual([2, 3]);
});

it("splits a line into sentences without losing a sign", () => {
  const line = "Ani membeli 1.500 gram beras. Berapa sisanya? Budi pergi.";
  const parts = sentences(line);
  expect(parts).toHaveLength(3);
  expect(parts.map(({ text }) => text).join("")).toBe(line);
  expect(parts.map(({ at, text }) => line.slice(at, at + text.length))).toEqual(
    parts.map(({ text }) => text),
  );
});

it("splits Arabic at its own question mark", () => {
  expect(sentences("أين الكتاب؟ الكتاب على المكتب.")).toHaveLength(2);
});

it("keeps a mark that runs over two sentences in one piece", () => {
  expect(sentences("**Ani pergi. Budi pulang**. Ibu memasak.").map(({ text }) => text)).toEqual([
    "**Ani pergi. Budi pulang**. ",
    "Ibu memasak.",
  ]);
});
