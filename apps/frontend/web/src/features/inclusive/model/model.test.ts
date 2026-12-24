import type { PlanPupil, StudentPlan } from "@cendekia/api-client/inclusive";
import { expect, it } from "vitest";

import { draftOf, newGoal, newHelp, startOf } from "./draft";
import { byClass, plannedOf, planStanding, sorted } from "./standing";

const pupil = (studentName: string, more: Partial<PlanPupil> = {}): PlanPupil => ({
  studentId: studentName,
  studentName,
  className: "4A",
  reviewDue: false,
  ...more,
});

it("lists the pupils with a plan, those who need work first", () => {
  const planned = plannedOf([
    pupil("Tanpa rencana"),
    pupil("Dipakai", { review: "2027-06-01" }),
    pupil("Draf", { making: "draft" }),
    pupil("Lewat", { review: "2027-01-01", reviewDue: true }),
    pupil("Diganti", { review: "2027-01-01", reviewDue: true, making: "shared" }),
    pupil("Kembali", { making: "returned" }),
  ]);
  expect(planned.map(({ studentName, standing }) => [studentName, standing])).toEqual([
    ["Lewat", "review"],
    ["Kembali", "returned"],
    ["Diganti", "shared"],
    ["Draf", "draft"],
    ["Dipakai", "used"],
  ]);
});

const plan = (state: StudentPlan["state"], more: Partial<StudentPlan> = {}): StudentPlan => ({
  id: state,
  state,
  version: 1,
  assessedOn: "2027-01-04",
  strengths: "Lancar berhitung",
  barriers: "",
  needs: "Teks besar",
  begins: "2027-01-11",
  review: "2027-06-11",
  goals: [{ id: "g1", aim: "Membaca", steps: "", measure: "" }],
  accommodations: [{ kind: "time", detail: "Tambah 15 menit" }],
  answerNote: "",
  endReason: "",
  reviewDue: false,
  progress: [],
  ...more,
});

it("tells plans apart by what one does with them", () => {
  const { making, used, ended } = sorted([plan("shared"), plan("agreed"), plan("ended")]);
  expect([making?.id, used?.id, ended.length]).toEqual(["shared", "agreed", 1]);
  expect(planStanding(plan("draft", { answerNote: "Boleh bicara?" }))).toBe("returned");
  expect(planStanding(plan("agreed", { reviewDue: true }))).toBe("review");
});

it("starts a new plan as a copy with new days and an open day of assessment", () => {
  const start = startOf("2027-06-10", undefined, plan("agreed"));
  expect(start).toMatchObject({ strengths: "Lancar berhitung", begins: "2027-06-10" });
  expect(start.assessedOn).toBeUndefined();
  expect(start.goals.map(({ aim }) => aim)).toEqual(["Membaca"]);
  expect(startOf("2027-06-10", plan("draft"))).toMatchObject({
    assessedOn: "2027-01-04",
    begins: "2027-01-11",
  });
});

it("leaves out rows that nobody filled in, and keeps a goal that lacks its aim for the server to refuse", () => {
  const form = new FormData();
  form.set("needs", " Teks besar ");
  const draft = draftOf(
    form,
    [newGoal(), { ...newGoal(), steps: "Satu kalimat" }],
    [newHelp(), { ...newHelp(), detail: "Duduk di depan" }],
  );
  expect(draft.needs).toBe("Teks besar");
  expect(draft.goals).toEqual([{ aim: "", steps: "Satu kalimat", measure: "" }]);
  expect(draft.accommodations).toEqual([{ kind: "method", detail: "Duduk di depan" }]);
});

it("groups accommodations by class", () => {
  const help = (studentId: string, className: string) => ({
    studentId,
    studentName: studentId,
    className,
    accommodations: [],
    review: "2027-06-11",
  });
  const classes = byClass([help("Ani", "4A"), help("Budi", "4B"), help("Citra", "4A")]);
  expect(classes.map(([name, pupils]) => [name, pupils.length])).toEqual([
    ["4A", 2],
    ["4B", 1],
  ]);
});
