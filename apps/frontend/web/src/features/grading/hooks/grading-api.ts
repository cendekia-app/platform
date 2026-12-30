import {
  createRubric,
  getClassReport,
  getGradebook,
  listClassCards,
  listPupilCards,
  listClassReports,
  listGradebooks,
  publishClassReport,
  returnClassReport,
  returnGradebook,
  saveClassReport,
  saveGradebookPlan,
  saveScores,
  setAssessmentRubric,
  submitClassReport,
  submitGradebook,
  updateRubric,
  type ClassReport,
  type ClassReportList,
  type Gradebook,
  type GradebookList,
  type GradebookPlan,
  type ReportCards,
  type ReportEntry,
  type Rubric,
  type RubricForm,
  type RubricUpdate,
  type ScoreChanges,
} from "@cendekia/api-client/grading";

import { json, ok } from "~/api/desk-requests";
import { atVersion, idempotent } from "~/api/unit-requests";

type BookRef = Pick<Gradebook, "teachingId" | "semesterId" | "version">;
type ClassRef = Pick<ClassReport, "classGroupId" | "semesterId" | "version">;

export const keys = {
  all: (unit: string) => ["grading", unit],
  books: (unit: string, semester: string, classGroup?: string) => [
    "grading",
    unit,
    "books",
    semester,
    classGroup,
  ],
  book: (unit: string, semester: string, teaching: string) => [
    "grading",
    unit,
    "book",
    semester,
    teaching,
  ],
  reports: (unit: string, semester: string) => ["grading", unit, "reports", semester],
  report: (unit: string, semester: string, classGroup: string) => [
    "grading",
    unit,
    "report",
    semester,
    classGroup,
  ],
  cards: (unit: string, semester: string, classGroup: string) => [
    "grading",
    unit,
    "cards",
    semester,
    classGroup,
  ],
};

export const gradingApi = {
  /** The subjects of one class, or without a class those the person teaches. */
  books: async (unit: string, semesterId: string, classGroupId?: string) =>
    (
      await ok<GradebookList>(
        listGradebooks({ semesterId, ...(classGroupId ? { classGroupId } : {}) }, json(unit)),
      )
    ).items,
  book: (unit: string, semester: string, teaching: string) =>
    ok<Gradebook>(getGradebook(teaching, semester, json(unit))),
  savePlan: (unit: string, b: BookRef, body: GradebookPlan) =>
    ok<Gradebook>(saveGradebookPlan(b.teachingId, b.semesterId, body, atVersion(unit, b.version))),
  saveScores: (unit: string, b: BookRef, body: ScoreChanges) =>
    ok<Gradebook>(saveScores(b.teachingId, b.semesterId, body, atVersion(unit, b.version))),
  setRubric: (unit: string, b: BookRef, assessment: string, rubricId: string | undefined) =>
    ok<Gradebook>(
      setAssessmentRubric(
        b.teachingId,
        b.semesterId,
        assessment,
        rubricId ? { rubricId } : {},
        atVersion(unit, b.version),
      ),
    ),
  addRubric: (unit: string, key: string, body: RubricForm) =>
    ok<Rubric>(createRubric(body, idempotent(unit, key))),
  saveRubric: (unit: string, rubric: Rubric, body: RubricUpdate) =>
    ok<Rubric>(updateRubric(rubric.id, body, atVersion(unit, rubric.version))),
  handIn: (unit: string, b: BookRef) =>
    ok<Gradebook>(submitGradebook(b.teachingId, b.semesterId, atVersion(unit, b.version))),
  giveBack: (unit: string, b: BookRef, reason: string) =>
    ok<Gradebook>(
      returnGradebook(b.teachingId, b.semesterId, { reason }, atVersion(unit, b.version)),
    ),

  reports: async (unit: string, semesterId: string) =>
    (await ok<ClassReportList>(listClassReports({ semesterId }, json(unit)))).items,
  report: (unit: string, semester: string, classGroup: string) =>
    ok<ClassReport>(getClassReport(classGroup, semester, json(unit))),
  saveEntries: (unit: string, r: ClassRef, items: ReportEntry[]) =>
    ok<ClassReport>(
      saveClassReport(r.classGroupId, r.semesterId, { items }, atVersion(unit, r.version)),
    ),
  submit: (unit: string, r: ClassRef) =>
    ok<ClassReport>(submitClassReport(r.classGroupId, r.semesterId, atVersion(unit, r.version))),
  publish: (unit: string, r: ClassRef) =>
    ok<ClassReport>(publishClassReport(r.classGroupId, r.semesterId, atVersion(unit, r.version))),
  reopen: (unit: string, r: ClassRef, reason: string) =>
    ok<ClassReport>(
      returnClassReport(r.classGroupId, r.semesterId, { reason }, atVersion(unit, r.version)),
    ),
  cards: async (unit: string, semester: string, classGroup: string) =>
    (await ok<ReportCards>(listClassCards(classGroup, semester, json(unit)))).items,
  /** Every card a pupil was issued, newest semester first. */
  pupilCards: async (unit: string, studentId: string) =>
    (await ok<ReportCards>(listPupilCards({ studentId }, json(unit)))).items,
};
