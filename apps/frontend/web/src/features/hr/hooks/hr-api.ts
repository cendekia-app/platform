import {
  getStaffChart,
  getStaffCredentials,
  readStaffNumber,
  saveStaffCredential,
  type StaffChart,
  type StaffCredentials,
  type StaffCredentialForm,
  type StaffCredential,
  type StaffNumber,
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
import { atVersion, idempotent } from "~/api/unit-requests";

type Ref = { id: string; version: number };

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
  chart: (unit: string, on: string) => ok<StaffChart>(getStaffChart({ on }, json(unit))),
  credentials: (unit: string, staffId?: string) =>
    ok<StaffCredentials>(getStaffCredentials(staffId ? { staffId } : undefined, json(unit))),
  number: (unit: string, id: string) => ok<StaffNumber>(readStaffNumber(id, json(unit))),
  saveCredential: (unit: string, id: string, version: number, body: StaffCredentialForm) =>
    ok<StaffCredential>(saveStaffCredential(id, body, atVersion(unit, version))),
  employees: (unit: string) => ok<EmployeeList>(listEmployees(json(unit))),
  employee: (unit: string, id: string) => ok<Employee>(getEmployee(id, json(unit))),
  saveTerms: (unit: string, { staffId, version }: Employee, body: EmploymentForm) =>
    ok<Employee>(saveEmployment(staffId, body, atVersion(unit, version))),
  addPaper: (unit: string, key: string, staffId: string, body: StaffContractForm) =>
    ok<Employee>(createStaffContract({ staffId, ...body }, idempotent(unit, key))),
  savePaper: (unit: string, paper: Ref, body: StaffContractForm) =>
    ok<Employee>(updateStaffContract(paper.id, body, atVersion(unit, paper.version))),
  endPaper: (unit: string, paper: Ref, body: StaffContractEnd) =>
    ok<Employee>(endStaffContract(paper.id, body, atVersion(unit, paper.version))),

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
    ok<StaffLeave>(createStaffLeave(body, idempotent(unit, key))),
  decide: (unit: string, leave: Ref, state: StaffLeaveDecision["state"], note = "") =>
    ok<StaffLeave>(decideStaffLeave(leave.id, { state, note }, atVersion(unit, leave.version))),
  withdraw: (unit: string, leave: Ref) =>
    ok<StaffLeave>(withdrawStaffLeave(leave.id, atVersion(unit, leave.version))),
  rules: (unit: string) => ok<StaffLeaveRules>(getLeaveRules(json(unit))),
  saveRules: (unit: string, version: number, body: StaffLeaveRulesForm) =>
    ok<StaffLeaveRules>(saveLeaveRules(body, atVersion(unit, version))),
};
