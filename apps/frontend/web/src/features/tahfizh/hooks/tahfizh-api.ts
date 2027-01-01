import { listStaff, type StaffSummary } from "@cendekia/api-client/people";
import {
  createHalaqah,
  cancelSyahadah,
  findSyahadah,
  issueSyahadah,
  reviewSyahadah,
  type Syahadah,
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
import { uncachedJson, idempotentJson } from "~/api/unit-requests";

import type { Group } from "../model/groups";

export const keys = {
  halaqahs: (unit: string) => ["tahfizh", unit, "halaqahs"],
  progress: (unit: string) => ["tahfizh", unit, "progress"],
  group: (unit: string, group: string) => [...keys.progress(unit), "group", group],
  student: (unit: string, student: string) => [...keys.progress(unit), "student", student],
  staff: (unit: string) => ["tahfizh", unit, "staff"],
};

export const tahfizhApi = {
  review: (unit: string, exam: string) => ok<Syahadah>(reviewSyahadah(exam, uncachedJson(unit))),
  find: (unit: string, number: string) =>
    ok<Syahadah>(findSyahadah({ number }, uncachedJson(unit))),
  issue: (unit: string, exam: string, review: string, key: string) =>
    ok<Syahadah>(issueSyahadah(exam, { review }, idempotentJson(unit, key))),
  cancel: (unit: string, id: string, reason: string, key: string) =>
    cancelSyahadah(id, { reason }, idempotentJson(unit, key)),
  halaqahs: (unit: string) => ok<Halaqahs>(listHalaqahs(uncachedJson(unit))),
  save: (unit: string, key: string, form: HalaqahForm, halaqah?: Halaqah) =>
    ok<Halaqah>(
      halaqah
        ? updateHalaqah(
            halaqah.id,
            { ...form, archived: false },
            { headers: { ...json(unit).headers, "If-Match": `"${halaqah.version}"` } },
          )
        : createHalaqah(form, idempotentJson(unit, key)),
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
        uncachedJson(unit),
      ),
    ),
  student: (unit: string, student: string) =>
    ok<StudentTahfizh>(getStudentTahfizh(student, uncachedJson(unit))),
  record: (unit: string, key: string, deposit: DepositForm) =>
    ok<Deposit>(recordDeposit(deposit, idempotentJson(unit, key))),
  voidDeposit: (unit: string, id: string, reason: string) =>
    voidDeposit(id, { reason }, json(unit)),
  examine: (unit: string, key: string, exam: TahfizhExamForm) =>
    ok<TahfizhExam>(recordTahfizhExam(exam, idempotentJson(unit, key))),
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
