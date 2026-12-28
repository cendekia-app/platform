import { listStaff, type StaffSummary } from "@cendekia/api-client/people";
import {
  createHalaqah,
  type Deposit,
  type DepositForm,
  getStudentTahfizh,
  type Goal,
  type Halaqah,
  type HalaqahForm,
  type Halaqahs,
  type JuzExam,
  type JuzExamForm,
  listHalaqahs,
  listTahfizhProgress,
  recordDeposit,
  recordJuzExam,
  setTahfizhGoal,
  type StudentTahfizh,
  type TahfizhProgress,
  updateHalaqah,
  voidDeposit,
  voidJuzExam,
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
  classes: (unit: string) => ["tahfizh", unit, "classes"],
  members: (unit: string, group: string) => ["tahfizh", unit, "members", group],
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
  examine: (unit: string, key: string, exam: JuzExamForm) =>
    ok<JuzExam>(recordJuzExam(exam, once(unit, key))),
  voidExam: (unit: string, id: string, reason: string) => voidJuzExam(id, { reason }, json(unit)),
  aim: (unit: string, student: string, goal?: Goal) =>
    setTahfizhGoal(student, goal ? { goal } : {}, json(unit)),
  staff: (unit: string) =>
    readAll<StaffSummary>((page) =>
      listStaff({ limit: 100, includeEnded: false, ...page }, json(unit)),
    ),
};
