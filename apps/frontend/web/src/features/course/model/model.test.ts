import type {
  CourseAgendaItem,
  CourseCertificate,
  CourseLearner,
  CourseSessionPage,
} from "@cendekia/api-client/course";
import { expect, test } from "vitest";

import { attendedText, loadText, meetingTime } from "~/lib/course";

import { completeMarks, marksOf, materialRows, materialsOf, restPresent, scoresOf } from "./forms";
import { agendaOf, cohortStanding, isReady, learnerStanding } from "./standing";

const today = "2027-02-10";
const skill = { kind: "skill" } as const;
const learner = (change: Partial<CourseLearner> = {}): CourseLearner => ({
  id: "l1",
  studentId: "s1",
  name: "Peserta",
  joined: "2027-01-04",
  version: 1,
  progress: { held: 4, attended: 4 },
  scores: [],
  attendedEnough: true,
  passedAll: true,
  certificates: [],
  ...change,
});
const certificate = (cancelReason?: string) =>
  ({ id: "c1", ...(cancelReason && { cancelReason }) }) as CourseCertificate;
const word = (one: CourseLearner, programme: Parameters<typeof learnerStanding>[1] = skill) =>
  learnerStanding(one, programme, today).name();

test("a certificate is offered once, only when everything is met, and never for Paket", () => {
  expect(isReady(learner(), skill)).toBe(true);
  expect(isReady(learner({ passedAll: false }), skill)).toBe(false);
  expect(isReady(learner({ attendedEnough: false }), skill)).toBe(false);
  expect(isReady(learner(), { kind: "paket_b" })).toBe(false);
  expect(isReady(learner({ certificates: [certificate()] }), skill)).toBe(false);
  expect(isReady(learner({ certificates: [certificate("Salah nama")] }), skill)).toBe(true);
});

test("a learner's standing says the one thing that matters now", () => {
  expect(word(learner({ certificates: [certificate()], left: "2027-02-01" }))).toBe(
    "Bersertifikat",
  );
  expect(word(learner())).toBe("Siap sertifikat");
  expect(word(learner(), { kind: "paket_b" })).toBe("Tuntas");
  expect(word(learner({ passedAll: false }))).toBe("Belajar");
  expect(word(learner({ passedAll: false, left: today }))).toBe("Keluar");
  expect(word(learner({ passedAll: false, left: "2027-02-11" }))).toBe("Belajar");
  expect(word(learner({ passedAll: false, joined: "2027-02-11" }))).toBe("Belum mulai");
});

test("a group runs through its last day, or without one", () => {
  const named = (starts: string, ends?: string) => cohortStanding({ starts, ends }, today).name();
  expect(named("2027-02-11")).toBe("Belum mulai");
  expect(named("2027-01-01")).toBe("Berjalan");
  expect(named("2027-01-01", today)).toBe("Berjalan");
  expect(named("2027-01-01", "2027-02-09")).toBe("Selesai");
});

const agendaItem = (id: string, day: string, needsAttendance = false, cancelReason?: string) =>
  ({ id, day, needsAttendance, cancelReason }) as CourseAgendaItem;

test("missing attendance comes before today and the coming days; cancelled sessions are left out", () => {
  const agenda = agendaOf(
    [
      agendaItem("old", "2027-02-03", true),
      agendaItem("begun", today, true),
      agendaItem("later", today),
      agendaItem("off", today, false, "Tutor sakit"),
      agendaItem("next", "2027-02-17"),
    ],
    today,
  );
  expect(Object.values(agenda).map((part) => part.map(({ id }) => id))).toEqual([
    ["old", "begun"],
    ["later"],
    ["next"],
  ]);
});

test("everybody present leaves the exceptions and completes the list", () => {
  const session = {
    learners: [
      { learnerId: "a", name: "A" },
      { learnerId: "b", name: "B", status: "excused" },
    ],
  } as CourseSessionPage;
  const marks = marksOf(session);
  expect(completeMarks(session, marks)).toBeUndefined();
  expect(completeMarks(session, restPresent(session, marks))).toEqual([
    { learnerId: "a", status: "present" },
    { learnerId: "b", status: "excused" },
  ]);
});

test("materials keep their id, and an empty score is taken away", () => {
  const materials = [
    { id: "m1", name: "Pola" },
    { id: "m2", name: "Jahit" },
  ];
  const [kept] = materialRows({ materials } as Parameters<typeof materialRows>[0]);
  expect(materialsOf([kept!, { key: "x", name: " Obras " }, { key: "y", name: " " }])).toEqual([
    { id: "m1", name: "Pola" },
    { name: "Obras" },
  ]);
  const form = new FormData();
  form.set("m1", "0");
  form.set("m2", "");
  expect(scoresOf(form, materials)).toEqual([{ materialId: "m1", score: 0 }, { materialId: "m2" }]);
});

test("times, attendance and credits read as people say them", () => {
  expect(meetingTime({ begins: "08:00", minutes: 90 })).toBe("08.00–09.30");
  expect(meetingTime({ begins: "23:30", minutes: 45 })).toBe("23.30–00.15");
  expect(attendedText({ held: 0, attended: 0 })).toBe("Belum ada sesi");
  expect(attendedText({ held: 10, attended: 8 })).toBe("8 dari 10 sesi");
  const load = { creditTenths: 5, hourTenths: 180 };
  expect(loadText(load)).toBe("0,5 SKK (18 jam pelajaran)");
  expect(loadText({ ...load, credits: 115 })).toBe("0,5 dari 115 SKK (18 jam pelajaran)");
});
