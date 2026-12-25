import { expect, test } from "vitest";

import { readQuestions } from "./paste";
import { contentIssue } from "./question";

test("reads options, key, explanation and indicator the way teachers type them", () => {
  const [one, two, three] = readQuestions(`Soal Ulangan Pecahan

1. Hasil dari 1/2 + 1/4 adalah ....
A. 1/6
B. 3/4
C. 2/6
D. 3/8
Kunci: B
Pembahasan: Samakan penyebutnya.
Indikator: Murid menjumlahkan pecahan

2) Manakah yang senilai dengan 1/2?
a. 2/4\tb. 3/5\tc. 5/10
Kunci jawaban: A dan C
3. Jelaskan langkah
membandingkan 2/3 dan 3/4.`);
  expect(one).toEqual({
    number: 1,
    kind: "choice",
    passage: "",
    text: "Hasil dari 1/2 + 1/4 adalah ....",
    options: [
      { text: "1/6", correct: false },
      { text: "3/4", correct: true },
      { text: "2/6", correct: false },
      { text: "3/8", correct: false },
    ],
    guide: "Samakan penyebutnya.",
    indicator: "Murid menjumlahkan pecahan",
  });
  expect(two).toMatchObject({ kind: "multiple" });
  expect(two?.options.map(({ text, correct }) => `${text} ${correct}`)).toEqual([
    "2/4 true",
    "3/5 false",
    "5/10 true",
  ]);
  expect(three).toMatchObject({
    kind: "essay",
    text: "Jelaskan langkah\nmembandingkan 2/3 dan 3/4.",
  });
});

test("a question with a key and no options is a short answer", () => {
  expect(readQuestions("7. Ibu kota Jawa Barat adalah\nKunci: Bandung")).toMatchObject([
    { number: 7, kind: "short", guide: "Bandung" },
  ]);
});

test("a numbered list inside a question does not start a new one", () => {
  const found = readQuestions(
    "4. Perhatikan pernyataan berikut.\n1) Air mengalir\n2) Batu jatuh\nYang benar adalah\nA. 1\nB. 2\nKunci: A\n5. Berikutnya",
  );
  expect(found.map(({ number }) => number)).toEqual([4, 5]);
  expect(found[0]?.text).toContain("2) Batu jatuh");
});

test("an option goes on over the next line and short options share one", () => {
  const [q] = readQuestions("1. Pilih  A. satu  B. dua\nbaris  \nKunci: b.");
  expect(q?.options).toEqual([
    { text: "satu", correct: false },
    { text: "dua\nbaris", correct: true },
  ]);
});

test.each([
  ["B", "B"],
  ["AC", "AC"],
  ["(d)", "D"],
  ["A; C & D", "ACD"],
  ["B. Bandung", "B"],
  ["Bandung", ""],
  ["", ""],
])("the key %s names %s", (key, letters) => {
  const [q] = readQuestions(`1. x\nA. a\nB. b\nC. c\nD. d\nKunci: ${key}`);
  const right = q?.options.flatMap(({ correct }, i) => (correct ? "ABCD".charAt(i) : []));
  expect(right?.join("")).toBe(letters);
});

test("a question whose key is missing says so", () => {
  const issues = readQuestions("1. x\nA. a\nB. b\n2. y\nA. a\nB. b\nKunci: A").map(contentIssue);
  expect(issues).toEqual(["Tandai jawaban yang benar", undefined]);
});

test("text without numbers holds no question", () => {
  expect(readQuestions("Kerjakan dengan jujur.\nA. ya")).toEqual([]);
});

it("reads an Arabic exam with its own numbers and letters", () => {
  const [first, second] = readQuestions(
    [
      "١. أين الكتاب؟",
      "أ. في البيت",
      "ب. على المكتب",
      "Kunci: ب",
      "٢. ما هذا؟",
      "أ. قلم  ب. كتاب",
    ].join("\n"),
  );
  expect(first).toMatchObject({
    kind: "choice",
    text: "أين الكتاب؟",
    options: [
      { text: "في البيت", correct: false },
      { text: "على المكتب", correct: true },
    ],
  });
  expect(second).toMatchObject({ options: [{ text: "قلم" }, { text: "كتاب" }] });
});

it("keeps marks, formulas and tables of pasted questions", () => {
  const [one] = readQuestions("1. **Hitung** \\(\\frac{1}{2}\\)\nx\ty\n1\t2\nKunci: 3");
  expect(one?.text).toBe("**Hitung** \\(\\frac{1}{2}\\)\nx\ty\n1\t2");
});
