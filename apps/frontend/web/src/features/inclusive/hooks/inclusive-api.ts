import {
  type AccommodationList,
  endPlan,
  getStudentPlans,
  type GoalProgressForm,
  listAccommodations,
  listPlanPupils,
  listSupportTeachers,
  type PlanAnswerForm,
  type PlanDraftForm,
  type PlanPupils,
  recordGoalProgress,
  recordPlanAnswer,
  savePlanDraft,
  setSupportTeachers,
  sharePlan,
  type StudentPlan,
  type StudentPlans,
  type SupportTeachers,
  voidGoalProgress,
} from "@cendekia/api-client/inclusive";
import { listStaff, type StaffSummary } from "@cendekia/api-client/people";

import { json, ok } from "~/api/desk-requests";
import { readAll } from "~/api/savings-accounts";

/** Nothing about a pupil may stay in the browser's cache. */
const read = (unit: string) => ({ ...json(unit), cache: "no-store" as const });
const at = (unit: string, version: number) => ({
  headers: { ...json(unit).headers, "If-Match": `"${version}"` },
});

export const keys = {
  all: (unit: string) => ["inclusive", unit],
  pupils: (unit: string) => ["inclusive", unit, "pupils"],
  plans: (unit: string, student: string) => ["inclusive", unit, "plans", student],
  helps: (unit: string) => ["inclusive", unit, "accommodations"],
  teachers: (unit: string) => ["inclusive", unit, "support-teachers"],
};

export const inclusiveApi = {
  teachers: (unit: string) => ok<SupportTeachers>(listSupportTeachers(json(unit))),
  setTeachers: (unit: string, staffIds: string[]) => setSupportTeachers({ staffIds }, json(unit)),
  staff: (unit: string) =>
    readAll<StaffSummary>((page) =>
      listStaff({ limit: 100, includeEnded: false, ...page }, json(unit)),
    ),
  helps: (unit: string) => ok<AccommodationList>(listAccommodations(read(unit))),
  pupils: (unit: string) => ok<PlanPupils>(listPlanPupils(read(unit))),
  plans: (unit: string, student: string) => ok<StudentPlans>(getStudentPlans(student, read(unit))),
  /** Version 0 begins a draft. */
  save: (unit: string, student: string, version: number, draft: PlanDraftForm) =>
    savePlanDraft(student, draft, at(unit, version)),
  share: (unit: string, { id, version }: StudentPlan) => sharePlan(id, at(unit, version)),
  answer: (unit: string, plan: string, answer: PlanAnswerForm) =>
    recordPlanAnswer(plan, answer, json(unit)),
  end: (unit: string, plan: string, reason: string) => endPlan(plan, { reason }, json(unit)),
  note: (unit: string, plan: string, key: string, note: GoalProgressForm) =>
    recordGoalProgress(plan, note, { headers: { ...json(unit).headers, "Idempotency-Key": key } }),
  voidNote: (unit: string, note: string, reason: string) =>
    voidGoalProgress(note, { reason }, json(unit)),
};
