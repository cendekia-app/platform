import {
  createStaffContract,
  createStaffLeave,
  decideStaffLeave,
  endStaffContract,
  getEmployee,
  getLeaveRules,
  getMyLeave,
  listEmployees,
  listStaffLeaves,
  measureLeave,
  saveEmployment,
  saveLeaveRules,
  updateStaffContract,
  withdrawStaffLeave,
  type Employee,
  type EmployeeList,
  type EmploymentForm,
  type OwnStaffLeave,
  type StaffContractEnd,
  type StaffContractForm,
  type StaffLeave,
  type StaffLeaveDays,
  type StaffLeaveDecision,
  type StaffLeaveForm,
  type StaffLeavePage,
  type StaffLeaveRules,
  type StaffLeaveRulesForm,
} from "@cendekia/api-client/hr";

import { json, ok } from "~/api/desk-requests";

type Ref = { id: string; version: number };

const at = (unit: string, version: number) => ({
  headers: { "X-Unit-ID": unit, "If-Match": `"${version}"` },
});
/** A retry after a lost answer carries the same key, so nothing is recorded twice. */
const once = (unit: string, key: string) => ({
  headers: { "X-Unit-ID": unit, "Idempotency-Key": key },
});

export const keys = {
  all: (unit: string) => ["hr", unit],
  employees: (unit: string) => ["hr", unit, "employees"],
  employee: (unit: string, id: string) => ["hr", unit, "employee", id],
  leaves: (unit: string) => ["hr", unit, "leaves"],
  mine: (unit: string) => ["hr", unit, "mine"],
  days: (unit: string, first: string, last: string) => ["hr", unit, "days", first, last],
  rules: (unit: string) => ["hr", unit, "rules"],
};

export const hrApi = {
  employees: (unit: string) => ok<EmployeeList>(listEmployees(json(unit))),
  employee: (unit: string, id: string) => ok<Employee>(getEmployee(id, json(unit))),
  saveTerms: (unit: string, { staffId, version }: Employee, body: EmploymentForm) =>
    ok<Employee>(saveEmployment(staffId, body, at(unit, version))),
  addPaper: (unit: string, key: string, staffId: string, body: StaffContractForm) =>
    ok<Employee>(createStaffContract({ staffId, ...body }, once(unit, key))),
  savePaper: (unit: string, paper: Ref, body: StaffContractForm) =>
    ok<Employee>(updateStaffContract(paper.id, body, at(unit, paper.version))),
  endPaper: (unit: string, paper: Ref, body: StaffContractEnd) =>
    ok<Employee>(endStaffContract(paper.id, body, at(unit, paper.version))),

  leaves: (unit: string, state?: StaffLeave["state"], cursor?: string) =>
    ok<StaffLeavePage>(
      listStaffLeaves(
        { limit: 50, ...(state ? { state } : {}), ...(cursor ? { cursor } : {}) },
        json(unit),
      ),
    ),
  mine: (unit: string) => ok<OwnStaffLeave>(getMyLeave(json(unit))),
  days: (unit: string, startsOn: string, endsOn: string) =>
    ok<StaffLeaveDays>(measureLeave({ startsOn, endsOn }, json(unit))),
  ask: (unit: string, key: string, body: StaffLeaveForm) =>
    ok<StaffLeave>(createStaffLeave(body, once(unit, key))),
  decide: (unit: string, leave: Ref, state: StaffLeaveDecision["state"], note = "") =>
    ok<StaffLeave>(decideStaffLeave(leave.id, { state, note }, at(unit, leave.version))),
  withdraw: (unit: string, leave: Ref) =>
    ok<StaffLeave>(withdrawStaffLeave(leave.id, at(unit, leave.version))),
  rules: (unit: string) => ok<StaffLeaveRules>(getLeaveRules(json(unit))),
  saveRules: (unit: string, version: number, body: StaffLeaveRulesForm) =>
    ok<StaffLeaveRules>(saveLeaveRules(body, at(unit, version))),
};
