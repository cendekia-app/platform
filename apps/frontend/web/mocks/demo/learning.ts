import type {
  Assignment,
  AssignmentLine,
  AssignmentPupil,
  LessonPlan,
  PlannedMeeting,
} from "@cendekia/api-client/learning";
import { http, HttpResponse } from "msw";

import { demoClassPupils } from "./grading";
import { demoWeek } from "./timetable";

// Synthetic plans and assignments to look around in mock mode. The server keeps the rules.
const base = "*/api/v1/learning";
const subjectId = "demo-subject-mtk";

const shared = {
  subjectId,
  grade: "Kelas 4",
  shared: true,
  archived: false,
  mine: false,
  authorName: "Dedi Kurniawan",
  version: 1,
};
const plans: LessonPlan[] = [
  {
    ...shared,
    id: "demo-plan-1",
    title: "Pecahan senilai",
    meetings: 3,
    goals: "Murid menemukan pecahan yang senilai dan menjelaskan alasannya dengan gambar.",
    steps:
      "Awal: murid melipat kertas menjadi dua dan empat bagian.\nInti: kelompok membandingkan bagian yang diwarnai, lalu menulis pecahannya.\nPenutup: tiap kelompok menunjukkan satu pasangan pecahan senilai.",
    assessment: "Lembar kerja kelompok dan tiga soal di akhir pertemuan.",
    materials: [
      {
        title: "Lembar kerja pecahan",
        text: "1. Lipat kertas menjadi dua bagian sama besar. Warnai satu bagian.\n2. Lipat sekali lagi. Berapa bagian yang berwarna sekarang?\n3. Tulis kedua pecahannya.",
        link: "",
      },
    ],
    complete: true,
  },
  {
    ...shared,
    id: "demo-plan-2",
    title: "Membandingkan pecahan",
    meetings: 2,
    goals: "Murid membandingkan dua pecahan berpenyebut beda.",
    steps: "",
    assessment: "",
    materials: [],
    complete: false,
  },
];

const schedule = (request: Request): PlannedMeeting[] =>
  demoWeek(request)
    .items.filter(({ subjectName }) => subjectName === "Matematika")
    .flatMap(({ teachingId, day }, i) => {
      const plan = plans[i % 3];
      return plan
        ? [{ teachingId, day, planId: plan.id, planTitle: plan.title, complete: plan.complete }]
        : [];
    });

const pupils = demoClassPupils()
  .filter(({ classGroupId }) => classGroupId === "demo-class-4a")
  .map(({ studentId, name, nis }, i): AssignmentPupil => {
    const pupil = { studentId, name, nis };
    if (i % 9 === 4) return { ...pupil, state: "missing", done: true };
    if (i % 7 === 5) return { ...pupil, state: "handed_in", done: false };
    return {
      ...pupil,
      state: i % 5 ? "handed_in" : "late",
      score: 70 + ((i * 7) % 30),
      done: true,
    };
  });
const missing = pupils.filter(({ state }) => state === "missing").length;
const line: AssignmentLine = {
  id: "demo-assignment",
  title: "Latihan pecahan 1",
  topic: "pecahan senilai",
  instructions: "Kerjakan halaman 24 nomor 1 sampai 10 di buku tulis.",
  givenOn: "2026-10-05",
  dueOn: "2026-10-12",
  scored: true,
  semesterId: "demo-term-1",
  subjectId,
  classGroupName: "4A",
  staffName: "Dedi Kurniawan",
  mine: false,
  handedIn: pupils.length - missing,
  missing,
  unscored: pupils.filter(({ done }) => !done).length,
  sentCurrent: false,
  version: 2,
};
const assignment: Assignment = { ...line, items: pupils };

export const demoLearningHandlers = [
  http.get(`${base}/plans`, ({ request }) => {
    const asked = new URL(request.url).searchParams;
    const q = asked.get("q")?.toLowerCase() ?? "";
    const none = asked.has("mine") || asked.has("archived");
    return HttpResponse.json({
      items: plans.filter(({ title }) => !none && title.toLowerCase().includes(q)),
    });
  }),
  http.get(`${base}/plans/:id`, ({ params }) =>
    HttpResponse.json(plans.find(({ id }) => id === params.id) ?? plans[0]),
  ),
  http.get(`${base}/schedule`, ({ request }) => HttpResponse.json({ items: schedule(request) })),
  http.get(`${base}/assignments`, ({ request }) => {
    const semester = new URL(request.url).searchParams.get("semesterId");
    return HttpResponse.json({ items: semester === line.semesterId ? [line] : [] });
  }),
  http.get(`${base}/assignments/:id`, () => HttpResponse.json(assignment)),
];
