import {
  createAssignments,
  createLessonPlan,
  discardAssignment,
  getAssignment,
  getLessonPlan,
  listAssignments,
  listLessonPlans,
  listLessonSchedule,
  planLessons,
  saveAssignmentWork,
  sendAssignmentScores,
  setAssignmentRubric,
  updateAssignment,
  updateLessonPlan,
  type Assignment,
  type AssignmentForm,
  type AssignmentPage,
  type AssignmentSendForm,
  type AssignmentSent,
  type AssignmentText,
  type AssignmentWork,
  type LessonMeeting,
  type LessonPlan,
  type LessonPlanForm,
  type LessonPlanPage,
  type LessonPlanUpdate,
  type LessonSchedule,
  type ListLessonPlansParams,
} from "@cendekia/api-client/learning";

import { json, ok } from "~/api/desk-requests";
import { atVersion, idempotent } from "~/api/unit-requests";

type Ref = { id: string; version: number };

const after = (cursor: string | undefined) => (cursor ? { cursor } : {});

export type PlanFilter = Pick<ListLessonPlansParams, "subjectId" | "q" | "mine" | "archived">;

export const keys = {
  plans: (unit: string) => ["learning", unit, "plans"],
  plan: (unit: string, id: string) => ["learning", unit, "plan", id],
  schedule: (unit: string) => ["learning", unit, "schedule"],
  assignments: (unit: string) => ["learning", unit, "assignments"],
  assignment: (unit: string, id: string) => ["learning", unit, "assignment", id],
};

export const learningApi = {
  plans: (unit: string, filter: PlanFilter, cursor?: string) =>
    ok<LessonPlanPage>(listLessonPlans({ ...filter, limit: 50, ...after(cursor) }, json(unit))),
  plan: (unit: string, id: string) => ok<LessonPlan>(getLessonPlan(id, json(unit))),
  addPlan: (unit: string, key: string, body: LessonPlanForm) =>
    ok<LessonPlan>(createLessonPlan(body, idempotent(unit, key))),
  savePlan: (unit: string, plan: Ref, body: LessonPlanUpdate) =>
    ok<LessonPlan>(updateLessonPlan(plan.id, body, atVersion(unit, plan.version))),
  schedule: async (unit: string, from: string, to: string) =>
    (await ok<LessonSchedule>(listLessonSchedule({ from, to }, json(unit)))).items,
  /** Without a plan the meetings are cleared. */
  setPlan: (unit: string, key: string, meetings: LessonMeeting[], planId?: string) =>
    planLessons({ meetings, ...(planId ? { planId } : {}) }, idempotent(unit, key)),

  assignments: (unit: string, semesterId: string, cursor?: string) =>
    ok<AssignmentPage>(listAssignments({ semesterId, limit: 50, ...after(cursor) }, json(unit))),
  give: async (unit: string, key: string, body: AssignmentForm) =>
    (await ok<AssignmentPage>(createAssignments(body, idempotent(unit, key)))).items,
  assignment: (unit: string, id: string) => ok<Assignment>(getAssignment(id, json(unit))),
  saveAssignment: (unit: string, one: Ref, body: AssignmentText) =>
    ok<Assignment>(updateAssignment(one.id, body, atVersion(unit, one.version))),
  discard: (unit: string, one: Ref) => discardAssignment(one.id, atVersion(unit, one.version)),
  saveWork: (unit: string, one: Ref, body: AssignmentWork) =>
    ok<Assignment>(saveAssignmentWork(one.id, body, atVersion(unit, one.version))),
  setRubric: (unit: string, one: Ref, rubricId: string | undefined) =>
    ok<Assignment>(
      setAssignmentRubric(one.id, rubricId ? { rubricId } : {}, atVersion(unit, one.version)),
    ),
  send: (unit: string, one: Ref, body: AssignmentSendForm) =>
    ok<AssignmentSent>(sendAssignmentScores(one.id, body, atVersion(unit, one.version))),
};
