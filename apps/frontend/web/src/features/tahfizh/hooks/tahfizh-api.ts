import { listStaff, type StaffSummary } from "@cendekia/api-client/people";
import {
  createHalaqah,
  type Deposit,
  type DepositForm,
  getStudentTahfizh,
  type GoalText,
  type Halaqah,
  type HalaqahForm,
  type Halaqahs,
  listHalaqahs,
  listTahfizhProgress,
  recordDeposit,
  type ReadingBooksForm,
  recordTahfizhExam,
  setReadingBooks,
  setTahfizhGoals,
  type StudentTahfizh,
  type TahfizhExam,
  type TahfizhExamForm,
  type TahfizhProgress,
  updateHalaqah,
  voidDeposit,
  voidTahfizhExam,
} from "@cendekia/api-client/tahfizh";

import { json, ok } from "~/api/desk-requests";
import { readAll } from "~/api/savings-accounts";

import type { Group } from "../model/groups";

/** Nothing about a pupil may stay in the browser's cache. */
const read = (unit: string) => ({ ...json(unit), cache: "no-store" as const });
const once = (unit: string, key: string) => ({
  headers: { ...json(unit).headers, "Idempotency-Key": key },
});

export const keys = {
  halaqahs: (unit: string) => ["tahfizh", unit, "halaqahs"],
  progress: (unit: string) => ["tahfizh", unit, "progress"],
  group: (unit: string, group: string) => [...keys.progress(unit), "group", group],
  student: (unit: string, student: string) => [...keys.progress(unit), "student", student],
  staff: (unit: string) => ["tahfizh", unit, "staff"],
};

export const tahfizhApi = {
  halaqahs: (unit: string) => ok<Halaqahs>(listHalaqahs(read(unit))),
  save: (unit: string, key: string, form: HalaqahForm, halaqah?: Halaqah) =>
    ok<Halaqah>(
      halaqah
        ? updateHalaqah(
            halaqah.id,
            { ...form, archived: false },
            { headers: { ...json(unit).headers, "If-Match": `"${halaqah.version}"` } },
          )
        : createHalaqah(form, once(unit, key)),
    ),
  close: (unit: string, { id, name, staffId, version }: Halaqah) =>
    ok<Halaqah>(
      updateHalaqah(
        id,
        { name, staffId, studentIds: [], archived: true },
        { headers: { ...json(unit).headers, "If-Match": `"${version}"` } },
      ),
    ),
  group: (unit: string, { kind, id }: Group) =>
    ok<TahfizhProgress>(
      listTahfizhProgress(
        kind === "halaqah" ? { halaqahId: id } : { classGroupId: id },
        read(unit),
      ),
    ),
  student: (unit: string, student: string) =>
    ok<StudentTahfizh>(getStudentTahfizh(student, read(unit))),
  record: (unit: string, key: string, deposit: DepositForm) =>
    ok<Deposit>(recordDeposit(deposit, once(unit, key))),
  voidDeposit: (unit: string, id: string, reason: string) =>
    voidDeposit(id, { reason }, json(unit)),
  examine: (unit: string, key: string, exam: TahfizhExamForm) =>
    ok<TahfizhExam>(recordTahfizhExam(exam, once(unit, key))),
  voidExam: (unit: string, id: string, reason: string) =>
    voidTahfizhExam(id, { reason }, json(unit)),
  aim: (unit: string, studentIds: string[], goal?: GoalText) =>
    setTahfizhGoals(goal ? { studentIds, goal } : { studentIds }, json(unit)),
  setBooks: (unit: string, form: ReadingBooksForm) => setReadingBooks(form, json(unit)),
  staff: (unit: string) =>
    readAll<StaffSummary>((page) =>
      listStaff({ limit: 100, includeEnded: false, ...page }, json(unit)),
    ),
};
