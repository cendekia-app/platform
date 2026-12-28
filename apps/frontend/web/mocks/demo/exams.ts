import type {
  ExamAnalysis,
  ExamItem,
  ExamPaper,
  ExamPupil,
  ExamQuestion,
  ExamSitting,
  ExamSittingLine,
} from "@cendekia/api-client/exam";
import { http, HttpResponse } from "msw";

import { demoClassPupils } from "./grading";

// Synthetic questions and one exam that a class has taken, to look around in mock mode. The server keeps the rules.
const base = "*/api/v1/exam";
const subjectId = "demo-subject-mtk";

type Seed = Pick<ExamQuestion, "kind" | "text" | "topic" | "key" | "guide"> & { options: string[] };
const seeds: Seed[] = [
  {
    kind: "choice",
    text: "Pecahan yang senilai dengan 1/2 adalah ....",
    topic: "pecahan senilai",
    key: "A",
    guide: "Pembilang dan penyebut 1/2 sama-sama dikali 2.",
    options: ["2/4", "2/3", "3/4", "1/4"],
  },
  {
    kind: "multiple",
    text: "Manakah yang lebih besar dari 1/2?",
    topic: "membandingkan pecahan",
    key: "AC",
    guide: "",
    options: ["3/4", "1/3", "2/3", "1/4"],
  },
  {
    kind: "statement",
    text: "Tentukan benar atau salah setiap pernyataan.",
    topic: "membandingkan pecahan",
    key: "BSB",
    guide: "",
    options: ["1/2 = 2/4", "1/3 lebih besar dari 1/2", "3/4 lebih besar dari 2/3"],
  },
  {
    kind: "essay",
    text: "Jelaskan cara membandingkan 2/3 dan 3/4.",
    topic: "membandingkan pecahan",
    key: "",
    guide: "Skor 4 bila menyamakan penyebut dan menyimpulkan dengan benar.",
    options: [],
  },
];
const isRight = ({ kind, key }: Seed, i: number) =>
  kind === "statement" ? key.charAt(i) === "B" : key.includes("ABCD".charAt(i));

const questions = seeds.map((seed, n): ExamQuestion => ({
  kind: seed.kind,
  text: seed.text,
  topic: seed.topic,
  key: seed.key,
  guide: seed.guide,
  id: `demo-question-${n + 1}`,
  subjectId,
  grade: "Kelas 4",
  indicator: `Murid memahami ${seed.topic}`,
  passage: "",
  options: seed.options.map((text, i) => ({ text, correct: isRight(seed, i) })),
  shared: true,
  archived: false,
  mine: false,
  authorName: "Dedi Kurniawan",
  version: 1,
}));
const items = questions.map((question, n): ExamItem => {
  const lines = question.kind === "statement" ? question.options.length : 1;
  const points = question.kind === "essay" ? 4 : 1;
  return { number: n + 1, points, maxPoints: points * lines, question };
});
const maxPoints = items.reduce((sum, item) => sum + item.maxPoints, 0);

const firstAnswers = "ABAAAC";
const pupils = demoClassPupils()
  .filter(({ classGroupId }) => classGroupId === "demo-class-4a")
  .map(({ studentId, name, nis }, i): ExamPupil => {
    const away = i === 5;
    const one = firstAnswers.charAt(i % 6);
    const two = i % 3 ? "AC" : "A";
    const essay = 1 + (i % 4);
    const given = [
      { number: 1, answer: one, points: Number(one === "A") },
      { number: 2, answer: two, points: Number(two === "AC") },
      { number: 3, answer: i % 2 ? "BSB" : "BBB", points: i % 2 ? 3 : 2 },
      { number: 4, answer: "", points: essay },
    ];
    const earned = given.reduce((sum, { points }) => sum + points, 0);
    const pupil = { studentId, name, nis, absent: away, complete: true };
    if (away) return Object.assign(pupil, { answers: [] });
    return Object.assign(pupil, {
      answers: given,
      mark: Math.round((earned / maxPoints) * 100),
    });
  });
const marked = pupils.filter((pupil) => pupil.mark !== undefined);
const marks = marked.map(({ mark = 0 }) => mark);

const line: ExamSittingLine = {
  id: "demo-sitting",
  classGroupId: "demo-class-4a",
  classGroupName: "4A",
  semesterId: "demo-term-1",
  heldOn: "2026-10-08",
  started: pupils.length,
  mine: false,
  sentAt: "2026-10-09T03:00:00Z",
  sentCurrent: true,
  version: 2,
};
const paper: ExamPaper = {
  id: "demo-paper",
  title: "Ulangan Harian Pecahan",
  subjectId,
  grade: "Kelas 4",
  minutes: 60,
  instructions: "Baca setiap soal dengan teliti sebelum menjawab.",
  shared: true,
  status: "final",
  mine: false,
  authorName: "Dedi Kurniawan",
  createdAt: "2026-10-05T03:00:00Z",
  items,
  maxPoints,
  sittings: [line],
  version: 2,
};
const sitting: ExamSitting = { ...line, paper, items: pupils };

const chose = (number: number, letter: string) =>
  marked.filter((pupil) => pupil.answers[number - 1]?.answer.includes(letter)).length;
const analysis: ExamAnalysis = {
  classes: 1,
  pupils: marked.length,
  average: Math.round(marks.reduce((sum, mark) => sum + mark, 0) / marks.length),
  highest: Math.max(...marks),
  lowest: Math.min(...marks),
  items: items.map(({ number, maxPoints: most, question }) => {
    const points = marked.reduce((sum, pupil) => sum + (pupil.answers[number - 1]?.points ?? 0), 0);
    const earned = Math.round((points / (most * marked.length)) * 100);
    return {
      number,
      earned,
      level: earned > 70 ? "easy" : earned < 30 ? "hard" : "medium",
      weak: false,
      blank: 0,
      options:
        question.kind === "choice" || question.kind === "multiple"
          ? question.options.map(({ correct }, i) => {
              const letter = "ABCD".charAt(i);
              return { letter, correct, idle: false, pupils: chose(number, letter) };
            })
          : [],
    };
  }),
};

export const demoExamHandlers = [
  http.get(`${base}/questions`, ({ request }) => {
    const asked = new URL(request.url).searchParams;
    const kind = asked.get("kind");
    const q = asked.get("q")?.toLowerCase() ?? "";
    const none = asked.has("mine") || asked.has("archived");
    return HttpResponse.json({
      items: questions.filter(
        (one) =>
          !none &&
          (!kind || one.kind === kind) &&
          `${one.text} ${one.topic}`.toLowerCase().includes(q),
      ),
    });
  }),
  http.get(`${base}/papers`, () => {
    const { items: _items, maxPoints: _points, ...rest } = paper;
    return HttpResponse.json({ items: [rest] });
  }),
  http.get(`${base}/papers/:id`, () => HttpResponse.json(paper)),
  http.get(`${base}/papers/:id/analysis`, () => HttpResponse.json(analysis)),
  http.get(`${base}/sittings/:id`, () => HttpResponse.json(sitting)),
];
