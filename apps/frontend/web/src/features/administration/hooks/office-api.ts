import {
  averageReportCards,
  createGraduation,
  createIncomingLetter,
  createLetter,
  discardLetter,
  getGraduation,
  getLetter,
  getPupilGraduation,
  issueGraduation,
  issueLetter,
  listGraduations,
  listIncomingLetters,
  listLetters,
  returnGraduation,
  returnLetter,
  saveDiplomaNumbers,
  submitGraduation,
  submitLetter,
  updateGraduation,
  updateIncomingLetter,
  updateLetter,
  voidLetter,
  type DiplomaNumber,
  type Graduation,
  type GraduationForm,
  type GraduationList,
  type IncomingLetter,
  type IncomingLetterForm,
  type IncomingLetterList,
  type Letter,
  type LetterForm,
  type LetterLine,
  type LetterList,
  type PupilGraduation,
  type ReportAverages,
} from "@cendekia/api-client/administration";
import { listPupilCards, type ReportCards } from "@cendekia/api-client/grading";
import {
  getStudent,
  getStudentBiodata,
  listStudentGuardians,
  listStudents,
  listStudentStatusHistory,
  updateStudent,
  type GuardianLink,
  type StatusEntry,
  type Student,
  type StudentBiodata,
  type StudentStatus,
  type StudentSummary,
  type UpdateStudentRequest,
} from "@cendekia/api-client/people";
import {
  listClassGroups,
  listGradeLevels,
  listStudentClassHistory,
  type ClassGroup,
  type ClassPlacement,
  type GradeLevel,
} from "@cendekia/api-client/roster";

import { json, ok } from "~/api/desk-requests";
import { readAll } from "~/api/savings-accounts";

import { lastGradeFirst } from "../model/graduation";

type Ref = { id: string; version: number };
type Page<T> = { items: T[]; nextCursor?: string };

const at = (unit: string, version: number) => ({
  headers: { "X-Unit-ID": unit, "If-Match": `"${version}"` },
});
/** A retry after a lost answer carries the same key, so nothing is added twice. */
const once = (unit: string, key: string) => ({
  headers: { "X-Unit-ID": unit, "Idempotency-Key": key },
});
const after = (cursor: string | undefined) => (cursor ? { cursor } : {});
const about = (q: string) => (q ? { q } : {});

export type LetterState = LetterLine["state"];

export const keys = {
  /** The counts of what waits for the principal, on every page that shows them. */
  waiting: (unit: string) => ["office", unit, "waiting"],
  letters: (unit: string) => ["office", unit, "letters"],
  letter: (unit: string, id: string) => ["office", unit, "letter", id],
  incoming: (unit: string) => ["office", unit, "incoming"],
  graduations: (unit: string) => ["office", unit, "graduations"],
  graduation: (unit: string, id: string) => ["office", unit, "graduation", id],
  averages: (unit: string, id: string) => ["office", unit, "graduation", id, "averages"],
  classes: (unit: string, year: string) => ["office", unit, "classes", year],
  pupils: (unit: string) => ["office", unit, "pupils"],
  register: (unit: string, id: string, biodata: boolean) => [
    "office",
    unit,
    "register",
    id,
    biodata,
  ],
};

export const officeApi = {
  letters: (unit: string, q: string, state?: LetterState, cursor?: string) =>
    ok<LetterList>(
      listLetters(
        { limit: 50, ...about(q), ...(state ? { state } : {}), ...after(cursor) },
        json(unit),
      ),
    ),
  letter: (unit: string, id: string) => ok<Letter>(getLetter(id, json(unit))),
  addLetter: (unit: string, key: string, body: LetterForm) =>
    ok<Letter>(createLetter(body, once(unit, key))),
  saveLetter: (unit: string, one: Ref, body: LetterForm) =>
    ok<Letter>(updateLetter(one.id, body, at(unit, one.version))),
  submitLetter: (unit: string, one: Ref) => ok<Letter>(submitLetter(one.id, at(unit, one.version))),
  returnLetter: (unit: string, one: Ref, reason: string) =>
    ok<Letter>(returnLetter(one.id, { reason }, at(unit, one.version))),
  issueLetter: (unit: string, one: Ref) => ok<Letter>(issueLetter(one.id, at(unit, one.version))),
  voidLetter: (unit: string, one: Ref, reason: string) =>
    ok<Letter>(voidLetter(one.id, { reason }, at(unit, one.version))),
  discardLetter: (unit: string, one: Ref) => discardLetter(one.id, at(unit, one.version)),

  incoming: (unit: string, q: string, cursor?: string) =>
    ok<IncomingLetterList>(
      listIncomingLetters({ limit: 50, ...about(q), ...after(cursor) }, json(unit)),
    ),
  addIncoming: (unit: string, key: string, body: IncomingLetterForm) =>
    ok<IncomingLetter>(createIncomingLetter(body, once(unit, key))),
  saveIncoming: (unit: string, one: Ref, body: IncomingLetterForm) =>
    ok<IncomingLetter>(updateIncomingLetter(one.id, body, at(unit, one.version))),

  graduations: async (unit: string) =>
    (await ok<GraduationList>(listGraduations(json(unit)))).items,
  graduation: (unit: string, id: string) => ok<Graduation>(getGraduation(id, json(unit))),
  addGraduation: (unit: string, key: string, body: GraduationForm) =>
    ok<Graduation>(createGraduation(body, once(unit, key))),
  saveGraduation: (unit: string, one: Ref, body: GraduationForm) =>
    ok<Graduation>(updateGraduation(one.id, body, at(unit, one.version))),
  averages: (unit: string, id: string) => ok<ReportAverages>(averageReportCards(id, json(unit))),
  submitGraduation: (unit: string, one: Ref) =>
    ok<Graduation>(submitGraduation(one.id, at(unit, one.version))),
  returnGraduation: (unit: string, one: Ref, reason: string) =>
    ok<Graduation>(returnGraduation(one.id, { reason }, at(unit, one.version))),
  issueGraduation: (unit: string, one: Ref) =>
    ok<Graduation>(issueGraduation(one.id, at(unit, one.version))),
  saveDiplomas: (unit: string, one: Ref, numbers: DiplomaNumber[]) =>
    ok<Graduation>(saveDiplomaNumbers(one.id, { numbers }, at(unit, one.version))),

  /** The classes of a school year, those of the last grade first. */
  classes: async (unit: string, schoolYearId: string) => {
    const [groups, grades] = await Promise.all([
      readAll<ClassGroup>((page) =>
        listClassGroups({ limit: 100, schoolYearId, ...page }, json(unit)),
      ),
      readAll<GradeLevel>((page) => listGradeLevels({ limit: 100, ...page }, json(unit))),
    ]);
    return lastGradeFirst(groups, grades);
  },
  pupils: (unit: string, q: string, status: StudentStatus, cursor?: string) =>
    ok<Page<StudentSummary>>(
      listStudents({ limit: 20, status, ...about(q), ...after(cursor) }, json(unit)),
    ),
  /** Writes what a document needs on the pupil's own record, at the version it has now. */
  completePupil: async (unit: string, id: string, body: UpdateStudentRequest) => {
    const { version } = await ok<Student>(getStudent(id, json(unit)));
    return ok<Student>(updateStudent(id, body, at(unit, version)));
  },
  /** Everything the master register prints about one pupil, from the modules that own it. */
  register: async (unit: string, id: string, withBiodata: boolean) => {
    const [pupil, guardians, statuses, classes, cards, graduated, biodata] = await Promise.all([
      ok<Student>(getStudent(id, json(unit))),
      readAll<GuardianLink>((page) => listStudentGuardians(id, page, json(unit))),
      readAll<StatusEntry>((page) =>
        listStudentStatusHistory(id, { limit: 100, ...page }, json(unit)),
      ),
      readAll<ClassPlacement>((page) =>
        listStudentClassHistory(id, { limit: 100, ...page }, json(unit)),
      ),
      ok<ReportCards>(listPupilCards({ studentId: id }, json(unit))),
      ok<PupilGraduation>(getPupilGraduation(id, json(unit))),
      withBiodata ? ok<StudentBiodata>(getStudentBiodata(id, json(unit))) : undefined,
    ]);
    return {
      pupil,
      guardians,
      statuses,
      classes,
      cards: cards.items,
      graduation: graduated.graduation,
      biodata: biodata?.parts ?? [],
    };
  },
};

export type RegisterRecord = Awaited<ReturnType<typeof officeApi.register>>;
