import {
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
  submitClassReport,
  submitGradebook,
  type ClassReport,
  type ClassReportList,
  type Gradebook,
  type GradebookList,
  type GradebookPlan,
  type ReportCards,
  type ReportEntry,
  type ScoreChanges,
} from "@cendekia/api-client/grading";
import { listSchoolYears, type SchoolYear } from "@cendekia/api-client/roster";
import { formatIsoDate } from "@cendekia/i18n";

import { json, ok } from "~/api/desk-requests";
import { readAll } from "~/api/savings-accounts";

import { semestersOf } from "../model/semester";

const at = (unit: string, version: number) => ({
  headers: { "X-Unit-ID": unit, "If-Match": `"${version}"` },
});

type BookRef = Pick<Gradebook, "teachingId" | "semesterId" | "version">;
type ClassRef = Pick<ClassReport, "classGroupId" | "semesterId" | "version">;

export const keys = {
  all: (unit: string) => ["grading", unit],
  semesters: (unit: string) => ["grading", unit, "semesters"],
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
  semesters: async (unit: string) =>
    semestersOf(
      await readAll<SchoolYear>((page) => listSchoolYears({ limit: 100, ...page }, json(unit))),
      formatIsoDate(new Date()),
    ),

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
    ok<Gradebook>(saveGradebookPlan(b.teachingId, b.semesterId, body, at(unit, b.version))),
  saveScores: (unit: string, b: BookRef, body: ScoreChanges) =>
    ok<Gradebook>(saveScores(b.teachingId, b.semesterId, body, at(unit, b.version))),
  handIn: (unit: string, b: BookRef) =>
    ok<Gradebook>(submitGradebook(b.teachingId, b.semesterId, at(unit, b.version))),
  giveBack: (unit: string, b: BookRef, reason: string) =>
    ok<Gradebook>(returnGradebook(b.teachingId, b.semesterId, { reason }, at(unit, b.version))),

  reports: async (unit: string, semesterId: string) =>
    (await ok<ClassReportList>(listClassReports({ semesterId }, json(unit)))).items,
  report: (unit: string, semester: string, classGroup: string) =>
    ok<ClassReport>(getClassReport(classGroup, semester, json(unit))),
  saveEntries: (unit: string, r: ClassRef, items: ReportEntry[]) =>
    ok<ClassReport>(saveClassReport(r.classGroupId, r.semesterId, { items }, at(unit, r.version))),
  submit: (unit: string, r: ClassRef) =>
    ok<ClassReport>(submitClassReport(r.classGroupId, r.semesterId, at(unit, r.version))),
  publish: (unit: string, r: ClassRef) =>
    ok<ClassReport>(publishClassReport(r.classGroupId, r.semesterId, at(unit, r.version))),
  reopen: (unit: string, r: ClassRef, reason: string) =>
    ok<ClassReport>(
      returnClassReport(r.classGroupId, r.semesterId, { reason }, at(unit, r.version)),
    ),
  cards: async (unit: string, semester: string, classGroup: string) =>
    (await ok<ReportCards>(listClassCards(classGroup, semester, json(unit)))).items,
  /** Every card a pupil was issued, newest semester first. */
  pupilCards: async (unit: string, studentId: string) =>
    (await ok<ReportCards>(listPupilCards({ studentId }, json(unit)))).items,
};
