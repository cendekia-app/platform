import {
  addLearner,
  cancelCertificate,
  cancelCourseSession,
  type CourseAccreditation,
  type CourseAccreditationForm,
  type CourseAgenda,
  type CourseCohort,
  type CourseCohortChange,
  type CourseCohortForm,
  type CourseCohortPage,
  type CourseCohortRef,
  type CourseCohorts,
  type CourseLearner,
  type CourseLearnerForm,
  type CourseLeaveForm,
  type CourseMark,
  type CourseProgramme,
  type CourseProgrammeForm,
  type CourseProgrammes,
  type CourseScoreForm,
  type CourseSessionPage,
  type CourseSessionsForm,
  createCohort,
  createProgramme,
  endLearner,
  getCohort,
  getCourseSession,
  issueCertificate,
  listCohorts,
  listCourseSessions,
  listProgrammes,
  planSessions,
  recordCourseAttendance,
  setAccreditation,
  setLearnerScores,
  updateCohort,
  updateProgramme,
} from "@cendekia/api-client/course";
import {
  listStaff,
  listStudents,
  type StaffSummary,
  type StudentSummary,
} from "@cendekia/api-client/people";

import { json, ok } from "~/api/desk-requests";
import { readAll } from "~/api/savings-accounts";

/** Nothing about a learner may stay in the browser's cache. */
const read = (unit: string) => ({ ...json(unit), cache: "no-store" as const });
const at = (unit: string, version = 0) => ({
  headers: { ...json(unit).headers, "If-Match": `"${version}"` },
});

export const keys = {
  all: (unit: string) => ["course", unit],
  programmes: (unit: string) => ["course", unit, "programmes"],
  cohorts: (unit: string) => ["course", unit, "cohorts"],
  cohort: (unit: string, id: string) => ["course", unit, "cohort", id],
  agenda: (unit: string) => ["course", unit, "agenda"],
  session: (unit: string, id: string) => ["course", unit, "session", id],
  staff: (unit: string) => ["course", unit, "staff"],
};

export const courseApi = {
  programmes: (unit: string) => ok<CourseProgrammes>(listProgrammes(json(unit))),
  saveProgramme: (unit: string, form: CourseProgrammeForm, programme?: CourseProgramme) =>
    ok(
      programme
        ? updateProgramme(programme.id, form, at(unit, programme.version))
        : createProgramme(form, json(unit)),
    ),
  /** Version 0 records the first one. */
  accredit: (unit: string, form: CourseAccreditationForm, now?: CourseAccreditation) =>
    setAccreditation(form, at(unit, now?.version)),
  cohorts: (unit: string) => ok<CourseCohorts>(listCohorts(json(unit))),
  cohort: (unit: string, id: string) => ok<CourseCohortPage>(getCohort(id, read(unit))),
  openCohort: (unit: string, form: CourseCohortForm) =>
    ok<CourseCohortRef>(createCohort(form, json(unit))),
  changeCohort: (unit: string, { id, version }: CourseCohort, form: CourseCohortChange) =>
    updateCohort(id, form, at(unit, version)),
  addLearner: (unit: string, cohort: string, form: CourseLearnerForm) =>
    addLearner(cohort, form, json(unit)),
  endLearner: (unit: string, learner: string, form: CourseLeaveForm) =>
    endLearner(learner, form, json(unit)),
  setScores: (unit: string, { id, version }: CourseLearner, items: CourseScoreForm[]) =>
    setLearnerScores(id, { items }, at(unit, version)),
  plan: (unit: string, cohort: string, form: CourseSessionsForm) =>
    planSessions(cohort, form, json(unit)),
  agenda: (unit: string) => ok<CourseAgenda>(listCourseSessions(json(unit))),
  session: (unit: string, id: string) => ok<CourseSessionPage>(getCourseSession(id, read(unit))),
  attend: (unit: string, { id, version }: CourseSessionPage, items: CourseMark[]) =>
    recordCourseAttendance(id, { items }, at(unit, version)),
  cancelSession: (unit: string, id: string, reason: string) =>
    cancelCourseSession(id, { reason }, json(unit)),
  certify: (unit: string, learner: string) => issueCertificate(learner, json(unit)),
  cancelCertificate: (unit: string, id: string, reason: string) =>
    cancelCertificate(id, { reason }, json(unit)),
  staff: (unit: string) =>
    readAll<StaffSummary>((page) =>
      listStaff({ limit: 100, includeEnded: false, ...page }, json(unit)),
    ),
  findStudents: async (unit: string, q: string) => {
    const { items } = await ok<{ items: StudentSummary[] }>(
      listStudents({ q, status: "active", limit: 10 }, read(unit)),
    );
    return items.map(({ id, fullName, nis }) => ({ id, name: fullName, note: nis }));
  },
};
