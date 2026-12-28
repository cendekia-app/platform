import {
  createPayComponent,
  createPayRun,
  decidePayRun,
  getPayRates,
  getPayRun,
  getPaySetup,
  listMyPayslips,
  listPayComponents,
  listPayRuns,
  listPaySetups,
  payPayRun,
  rebuildPayRun,
  savePayRates,
  savePaySetup,
  savePaySlip,
  submitPayRun,
  updatePayComponent,
  type NewPayComponent,
  type OwnPayslips,
  type PayComponent,
  type PayComponentForm,
  type PayComponentList,
  type PayRates,
  type PayRun,
  type PayRunDecision,
  type PayRunList,
  type PaySetup,
  type PaySetupForm,
  type PaySetupList,
  type PaySlipForm,
  type SchoolPayRates,
  type SchoolPayRatesForm,
} from "@cendekia/api-client/payroll";

import { json, ok } from "~/api/desk-requests";

type Ref = { id: string; version: number };

const at = (unit: string, version: number) => ({
  headers: { "X-Unit-ID": unit, "If-Match": `"${version}"` },
});
/** A retry after a lost answer carries the same key, so nothing is made twice. */
const once = (unit: string, key: string) => ({
  headers: { "X-Unit-ID": unit, "Idempotency-Key": key },
});

export const keys = {
  all: (unit: string) => ["payroll", unit],
  components: (unit: string) => ["payroll", unit, "components"],
  people: (unit: string) => ["payroll", unit, "people"],
  person: (unit: string, id: string) => ["payroll", unit, "person", id],
  rates: (unit: string) => ["payroll", unit, "rates"],
  runs: (unit: string) => ["payroll", unit, "runs"],
  run: (unit: string, id: string) => ["payroll", unit, "run", id],
  mine: (unit: string) => ["payroll", unit, "mine"],
};

export const payApi = {
  components: (unit: string) => ok<PayComponentList>(listPayComponents(json(unit))),
  addComponent: (unit: string, key: string, body: NewPayComponent) =>
    ok<PayComponent>(createPayComponent(body, once(unit, key))),
  saveComponent: (unit: string, { id, version }: Ref, body: PayComponentForm) =>
    ok<PayComponent>(updatePayComponent(id, body, at(unit, version))),
  people: (unit: string) => ok<PaySetupList>(listPaySetups(json(unit))),
  person: (unit: string, id: string) => ok<PaySetup>(getPaySetup(id, json(unit))),
  savePerson: (unit: string, { staffId, version }: PaySetup, body: PaySetupForm) =>
    ok<PaySetup>(savePaySetup(staffId, body, at(unit, version))),
  rates: (unit: string) => ok<PayRates>(getPayRates(json(unit))),
  saveRates: (
    unit: string,
    { month, version }: Pick<SchoolPayRates, "month" | "version">,
    body: SchoolPayRatesForm,
  ) => ok<PayRates>(savePayRates(month, body, at(unit, version))),

  runs: (unit: string) => ok<PayRunList>(listPayRuns(json(unit))),
  run: (unit: string, id: string) => ok<PayRun>(getPayRun(id, json(unit))),
  open: (unit: string, key: string, month: string) =>
    ok<PayRun>(createPayRun({ month }, once(unit, key))),
  rebuild: (unit: string, run: Ref) => ok<PayRun>(rebuildPayRun(run.id, at(unit, run.version))),
  saveSlip: (unit: string, run: Ref, staffId: string, body: PaySlipForm) =>
    ok<PayRun>(savePaySlip(run.id, staffId, body, at(unit, run.version))),
  submit: (unit: string, run: Ref) => ok<PayRun>(submitPayRun(run.id, at(unit, run.version))),
  decide: (unit: string, run: Ref, decision: PayRunDecision["decision"], note = "") =>
    ok<PayRun>(decidePayRun(run.id, { decision, note }, at(unit, run.version))),
  pay: (unit: string, run: Ref, paidOn: string) =>
    ok<PayRun>(payPayRun(run.id, { paidOn }, at(unit, run.version))),
  mine: (unit: string) => ok<OwnPayslips>(listMyPayslips(json(unit))),
};
