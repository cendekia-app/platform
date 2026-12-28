import {
  approveGrant,
  createGrant,
  createGrantRecord,
  createImprovement,
  finishEvaluation,
  getEvaluation,
  getGrant,
  listEvaluations,
  listGrants,
  recordGrantReport,
  reopenEvaluation,
  reopenGrant,
  reverseGrantRecord,
  saveEvaluationItem,
  saveGrantItems,
  updateGrant,
  updateImprovement,
  type Evaluation,
  type EvaluationItem,
  type EvaluationItemForm,
  type EvaluationYearList,
  type Grant,
  type GrantAmounts,
  type GrantApproval,
  type GrantForm,
  type GrantItemForm,
  type GrantList,
  type GrantRecordForm,
  type GrantReportForm,
  type Improvement,
  type ImprovementForm,
} from "@cendekia/api-client/quality";

import { json, ok } from "~/api/desk-requests";

export type Ref = { id: string; version: number };

const at = (unit: string, version: number) => ({
  headers: { "X-Unit-ID": unit, "If-Match": `"${version}"` },
});
/** A retry after a lost answer carries the same key, so nothing is recorded twice. */
const once = (unit: string, key: string) => ({
  headers: { "X-Unit-ID": unit, "Idempotency-Key": key },
});

export const keys = {
  years: (unit: string) => ["quality", unit, "years"],
  evaluation: (unit: string, year: number) => ["quality", unit, "evaluation", year],
  grants: (unit: string) => ["quality", unit, "grants"],
  grant: (unit: string, id: string) => ["quality", unit, "grant", id],
};

export const evaluationApi = {
  years: (unit: string) => ok<EvaluationYearList>(listEvaluations(json(unit))),
  one: (unit: string, year: number) => ok<Evaluation>(getEvaluation(year, json(unit))),
  judge: (unit: string, year: number, item: EvaluationItem, body: EvaluationItemForm) =>
    ok<EvaluationItem>(saveEvaluationItem(year, item.number, body, at(unit, item.version))),
  finish: (unit: string, year: number, version: number) =>
    ok<Evaluation>(finishEvaluation(year, at(unit, version))),
  reopen: (unit: string, year: number, version: number) =>
    ok<Evaluation>(reopenEvaluation(year, at(unit, version))),
  improve: (unit: string, year: number, key: string, body: ImprovementForm) =>
    ok<Improvement>(createImprovement(year, body, once(unit, key))),
  saveImprovement: (unit: string, one: Ref, body: ImprovementForm) =>
    ok<Improvement>(updateImprovement(one.id, body, at(unit, one.version))),
};

export const grantApi = {
  list: (unit: string) => ok<GrantList>(listGrants(json(unit))),
  one: (unit: string, id: string) => ok<Grant>(getGrant(id, json(unit))),
  add: (unit: string, key: string, body: GrantForm) =>
    ok<Grant>(createGrant(body, once(unit, key))),
  save: (unit: string, one: Ref, body: GrantAmounts) =>
    ok<Grant>(updateGrant(one.id, body, at(unit, one.version))),
  plan: (unit: string, one: Ref, items: GrantItemForm[]) =>
    ok<Grant>(saveGrantItems(one.id, { items }, at(unit, one.version))),
  approve: (unit: string, one: Ref, body: GrantApproval) =>
    ok<Grant>(approveGrant(one.id, body, at(unit, one.version))),
  reopen: (unit: string, one: Ref) => ok<Grant>(reopenGrant(one.id, at(unit, one.version))),
  report: (unit: string, one: Ref, body: GrantReportForm) =>
    ok<Grant>(recordGrantReport(one.id, body, at(unit, one.version))),
  record: (unit: string, id: string, key: string, body: GrantRecordForm) =>
    ok<Grant>(createGrantRecord(id, body, once(unit, key))),
  cancel: (unit: string, id: string, record: string, key: string, reason: string) =>
    ok<Grant>(reverseGrantRecord(id, record, { reason }, once(unit, key))),
};
