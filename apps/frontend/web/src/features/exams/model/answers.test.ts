import type { ExamItem, ExamPupil } from "@cendekia/api-client/exam";
import { expect, test } from "vitest";

import {
  invalidCount,
  isFull,
  judgeCell,
  markAbsent,
  missingCount,
  readAnswer,
  readTable,
  shown,
  toChanges,
  typeCell,
  withoutLevels,
} from "./answers";
import type { Kind } from "./question";

const item = (number: number, kind: Kind, lines: number, maxPoints = 1) =>
  ({
    number,
    points: 1,
    maxPoints,
    question: { kind, options: Array.from({ length: lines }, () => ({})) },
  }) as unknown as ExamItem;
const items = [
  item(1, "choice", 4),
  item(2, "multiple", 4),
  item(3, "statement", 3),
  item(4, "match", 3),
  item(5, "essay", 0, 10),
];
const [choice, multiple, statement, match, essay] = items as [
  ExamItem,
  ExamItem,
  ExamItem,
  ExamItem,
  ExamItem,
];
const ayu = {
  studentId: "a",
  name: "Ayu Contoh",
  nis: "1001",
  absent: false,
  complete: false,
  answers: [{ number: 1, answer: "B", points: 1 }],
} as ExamPupil;
const budi = {
  ...ayu,
  studentId: "b",
  name: "Budi Contoh",
  nis: "1002",
  absent: true,
  answers: [],
};

test.each([
  [choice, "b", "B"],
  [choice, "-", "-"],
  [choice, "E", undefined],
  [choice, "AB", undefined],
  [multiple, "c, a", "AC"],
  [multiple, "AA", undefined],
  [statement, "bsb", "BSB"],
  [statement, "BS", undefined],
  [match, "c-a", "C-A"],
  [match, "CAD", undefined],
  [essay, "07", "7"],
  [essay, "11", undefined],
  [essay, "-", undefined],
])("reads what is typed for a question", (question, typed, expected) => {
  expect(readAnswer(question, typed)).toBe(expected);
});

test("typing goes on by itself only when nothing can be added", () => {
  expect(isFull(choice, "a")).toBe(true);
  expect(isFull(choice, "z")).toBe(false);
  expect(isFull(multiple, "A")).toBe(false);
  expect(isFull(statement, "BS")).toBe(false);
  expect(isFull(statement, "BSB")).toBe(true);
  expect(isFull(essay, "10")).toBe(false);
});

test("only what differs from the saved answers is sent", () => {
  let drafts = typeCell({}, ayu, choice, "C");
  expect(shown(choice, ayu, drafts.a)).toBe("C");
  drafts = typeCell(drafts, ayu, choice, "B");
  expect(drafts).toEqual({});
  drafts = typeCell(
    typeCell(typeCell(drafts, ayu, choice, ""), ayu, multiple, "ca"),
    ayu,
    essay,
    "8",
  );
  expect(missingCount(items, ayu, drafts.a)).toBe(3);
  expect(toChanges(items, [ayu, budi], drafts)).toEqual({
    items: [
      {
        studentId: "a",
        absent: false,
        answers: [{ number: 1 }, { number: 2, answer: "AC" }, { number: 5, points: 8 }],
      },
    ],
  });
});

test("an absent pupil keeps no typed answers and misses none", () => {
  const drafts = markAbsent(typeCell({}, ayu, multiple, "A"), ayu, true);
  expect(drafts).toEqual({ a: { absent: true, cells: {} } });
  expect(missingCount(items, ayu, drafts.a)).toBe(0);
  expect(markAbsent(drafts, ayu, false)).toEqual({});
});

test("a wrong answer is counted before it is sent", () => {
  expect(invalidCount(items, typeCell({}, ayu, choice, "Z"))).toBe(1);
});

test("answers come in from a spreadsheet by NIS", () => {
  const found = readTable(
    "Kelas 4A\nNIS\tNama\t1\t2\t5\n1001\tAyu\tc\tA,D\t12\n1002\tBudi\ta\t\t7\n999\tLain\tA\tA\t1\n",
    items,
    [ayu, budi],
  );
  expect(found).toMatchObject({ pupils: 2, unknown: ["999"], invalid: 1, columns: 3 });
  expect(found.drafts).toEqual({
    a: { cells: { 1: "C", 2: "AD" } },
    b: { absent: false, cells: { 1: "A", 5: "7" } },
  });
});

test("a table without NIS and question numbers brings nothing", () => {
  expect(readTable("Nama;1\nAyu;A", items, [ayu])).toEqual({
    drafts: {},
    pupils: 0,
    unknown: [],
    invalid: 0,
  });
  expect(readTable("nis;1\n1001;D", items, [ayu]).drafts).toEqual({ a: { cells: { 1: "D" } } });
});

test("a row without answers or without NIS changes nobody", () => {
  const unnumbered = { ...ayu, nis: "" };
  const found = readTable("NIS\tNama\t1\n1002\tBudi\t\n\tAyu\tA\n", items, [unnumbered, budi]);
  expect(found.drafts).toEqual({});
  expect(found.unknown).toEqual([]);
});

const level = (points: number) => ({ name: String(points), description: "", points });

test("the levels of an essay rubric are sent in place of its points", () => {
  const judged = {
    ...essay,
    rubric: [
      { name: "A", levels: [level(2), level(5)] },
      { name: "B", levels: [level(2), level(5)] },
    ],
  };
  const drafts = judgeCell({}, ayu, judged, [1, 0]);
  expect(shown(judged, ayu, drafts.a)).toBe("7");
  expect(toChanges([judged], [ayu], drafts).items[0]?.answers).toEqual([
    { number: 5, levels: [1, 0] },
  ]);
  expect(judgeCell(drafts, ayu, judged, undefined)).toEqual({});
  // Another wording of the rubric: what was picked on the old one goes.
  expect(withoutLevels(drafts, [ayu])).toEqual({});
  expect(markAbsent(drafts, ayu, true).a).toEqual({ absent: true, cells: {} });
});
