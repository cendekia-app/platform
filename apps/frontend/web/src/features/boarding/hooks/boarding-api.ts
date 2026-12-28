import {
  cancelLeave,
  createDormitory,
  createLeave,
  decideLeave,
  type Dormitories,
  type Dormitory,
  type DormitoryForm,
  getLeaveOptions,
  getStudentHealth,
  type HealthKeepers,
  type HealthVisitForm,
  type HealthVisits,
  type LeaveForm,
  type LeaveOptions,
  type LeaveRecord,
  listDormitories,
  listHealthKeepers,
  listHealthVisits,
  listLeaves,
  recordHealthVisit,
  recordLeaveDeparture,
  recordLeaveReturn,
  type ResidentLeaves,
  setHealthKeepers,
  setResidentRoom,
  setStudentHealthNote,
  type StudentHealth,
  updateDormitory,
  voidHealthVisit,
} from "@cendekia/api-client/boarding";
import { listStaff, type StaffSummary } from "@cendekia/api-client/people";

import { json, ok } from "~/api/desk-requests";
import { readAll } from "~/api/savings-accounts";

/** Nothing about a pupil may stay in the browser's cache. */
const read = (unit: string) => ({ ...json(unit), cache: "no-store" as const });
const once = (unit: string, key: string) => ({
  headers: { ...json(unit).headers, "Idempotency-Key": key },
});
const at = (unit: string, version: number) => ({
  headers: { ...json(unit).headers, "If-Match": `"${version}"` },
});

export const keys = {
  all: (unit: string) => ["boarding", unit],
  dormitories: (unit: string) => ["boarding", unit, "dormitories"],
  leaves: (unit: string) => ["boarding", unit, "leaves"],
  options: (unit: string, student: string) => ["boarding", unit, "leave-options", student],
  keepers: (unit: string) => ["boarding", unit, "keepers"],
  visits: (unit: string) => ["boarding", unit, "visits"],
  health: (unit: string, student: string) => ["boarding", unit, "health", student],
  staff: (unit: string) => ["boarding", unit, "staff"],
  classes: (unit: string) => ["boarding", unit, "classes"],
  members: (unit: string, group: string) => ["boarding", unit, "members", group],
};

export const boardingApi = {
  dormitories: (unit: string) => ok<Dormitories>(listDormitories(read(unit))),
  save: (unit: string, form: DormitoryForm, dormitory?: Dormitory) =>
    ok(
      dormitory
        ? updateDormitory(dormitory.id, { ...form, archived: false }, at(unit, dormitory.version))
        : createDormitory(form, json(unit)),
    ),
  close: (unit: string, { id, name, gender, staffId, rooms, version }: Dormitory) =>
    ok(
      updateDormitory(
        id,
        {
          name,
          gender,
          staffId,
          rooms: rooms.map((room) => ({ id: room.id, name: room.name, beds: room.beds })),
          archived: true,
        },
        at(unit, version),
      ),
    ),
  setRoom: (unit: string, student: string, roomId?: string) =>
    setResidentRoom(student, roomId ? { roomId } : {}, json(unit)),
  leaves: (unit: string) => ok<ResidentLeaves>(listLeaves(read(unit))),
  options: (unit: string, student: string) =>
    ok<LeaveOptions>(getLeaveOptions(student, read(unit))),
  ask: (unit: string, key: string, leave: LeaveForm) =>
    ok<LeaveRecord>(createLeave(leave, once(unit, key))),
  decide: (unit: string, id: string, approved: boolean, note = "") =>
    decideLeave(id, { approved, note }, json(unit)),
  go: (unit: string, id: string, identityChecked: boolean) =>
    recordLeaveDeparture(id, { identityChecked }, json(unit)),
  back: (unit: string, id: string) => recordLeaveReturn(id, json(unit)),
  cancel: (unit: string, id: string) => cancelLeave(id, json(unit)),
  keepers: (unit: string) => ok<HealthKeepers>(listHealthKeepers(json(unit))),
  setKeepers: (unit: string, staffIds: string[]) => setHealthKeepers({ staffIds }, json(unit)),
  visits: (unit: string) => ok<HealthVisits>(listHealthVisits(read(unit))),
  health: (unit: string, student: string) =>
    ok<StudentHealth>(getStudentHealth(student, read(unit))),
  setNote: (unit: string, student: string, note: string, version: number) =>
    setStudentHealthNote(student, { note }, at(unit, version)),
  visit: (unit: string, key: string, visit: HealthVisitForm) =>
    ok(recordHealthVisit(visit, once(unit, key))),
  voidVisit: (unit: string, id: string, reason: string) =>
    voidHealthVisit(id, { reason }, json(unit)),
  staff: (unit: string) =>
    readAll<StaffSummary>((page) =>
      listStaff({ limit: 100, includeEnded: false, ...page }, json(unit)),
    ),
};
