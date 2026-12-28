import {
  acceptApplication,
  approveSelection,
  closeIntake,
  createApplication,
  createIntake,
  declineApplication,
  enrolApplications,
  getApplication,
  getApplicationAnswers,
  getFormCatalogue,
  getIntake,
  getSelection,
  listApplications,
  listIntakes,
  moveSeats,
  offerNextReserve,
  openIntake,
  proposeSelection,
  recordReRegistration,
  rejectSelection,
  saveApplicationAnswers,
  updateApplication,
  updateIntake,
  withdrawApplication,
  type AdmitRequest,
  type AdmittedResult,
  type Application,
  type ApplicationForm,
  type ApplicationPage,
  type ApplicationRow,
  type DeskReRegistration,
  type FormAnswers,
  type FormCatalogue,
  type Intake,
  type IntakePlan,
  type Intakes,
  type NewApplication,
  type OfferResult,
  type PartAnswers,
  type Selection,
  type SeatMoveRequest,
  type SelectionPlan,
} from "@cendekia/api-client/admission";
import {
  listGradeLevels,
  listSchoolYears,
  type GradeLevel,
  type SchoolYear,
} from "@cendekia/api-client/roster";

import { json, ok } from "~/api/desk-requests";
import { readAll } from "~/api/savings-accounts";

import { filters, type Filter } from "../model/intake";

export const at = (unit: string, row: { version: number }) => ({
  headers: { "X-Unit-ID": unit, "If-Match": `"${row.version}"` },
});
const once = (unit: string, key: string) => ({
  headers: { "X-Unit-ID": unit, "Idempotency-Key": key },
});

export const keys = {
  waves: (unit: string) => ["admission", unit, "waves"],
  wave: (unit: string, id: string) => ["admission", unit, "wave", id],
  /** Everything read from inside one wave. */
  inside: (unit: string, id: string) => ["admission", unit, "inside", id],
};

export const admissionApi = {
  waves: async (unit: string) => (await ok<Intakes>(listIntakes(json(unit)))).items,
  wave: (unit: string, id: string) => ok<Intake>(getIntake(id, json(unit))),
  /** The years that have not ended, the coming one first, and the grade levels in use. */
  async choices(unit: string) {
    const [years, grades] = await Promise.all([
      readAll<SchoolYear>((page) => listSchoolYears({ limit: 100, ...page }, json(unit))),
      readAll<GradeLevel>((page) => listGradeLevels({ limit: 100, ...page }, json(unit))),
    ]);
    return {
      years: years
        .filter(({ status }) => status !== "closed")
        .toSorted((a, b) => b.startsOn.localeCompare(a.startsOn)),
      grades: grades
        .filter(({ archived }) => !archived)
        .toSorted((a, b) => a.position - b.position),
    };
  },
  /** Every question a wave may ask, and the usual forms per kind of school. */
  catalogue: (unit: string) => ok<FormCatalogue>(getFormCatalogue(json(unit))),
  prepare: (unit: string, key: string, plan: IntakePlan) =>
    ok<Intake>(createIntake(plan, once(unit, key))),
  change: (unit: string, wave: Intake, plan: IntakePlan) =>
    ok<Intake>(updateIntake(wave.id, plan, at(unit, wave))),
  open: (unit: string, wave: Intake) => ok<Intake>(openIntake(wave.id, at(unit, wave))),
  moveSeats: (unit: string, wave: Intake, move: SeatMoveRequest) =>
    ok<Intake>(moveSeats(wave.id, move, at(unit, wave))),
  close: (unit: string, wave: Intake) => ok<Intake>(closeIntake(wave.id, at(unit, wave))),

  applications: (
    unit: string,
    wave: string,
    page: { filter: Filter; term: string; cursor?: string },
  ) => {
    const status = filters[page.filter];
    return ok<ApplicationPage>(
      listApplications(
        wave,
        {
          limit: 50,
          ...(status ? { status: [...status] } : {}),
          ...(page.term ? { q: page.term } : {}),
          ...(page.cursor ? { cursor: page.cursor } : {}),
        },
        json(unit),
      ),
    );
  },
  /** Everyone of one status, for a step that needs all of them. */
  everyone: (unit: string, wave: string, status: "registered" | "accepted") =>
    readAll<ApplicationRow>((page) =>
      listApplications(wave, { limit: 200, status: [status], ...page }, json(unit)),
    ),
  application: (unit: string, id: string) => ok<Application>(getApplication(id, json(unit))),
  register: (unit: string, key: string, wave: string, body: NewApplication) =>
    ok<Application>(createApplication(wave, body, once(unit, key))),
  correct: (unit: string, row: Application, body: ApplicationForm) =>
    ok<Application>(updateApplication(row.id, body, at(unit, row))),
  answers: (unit: string, id: string, sensitive = false) =>
    ok<FormAnswers>(getApplicationAnswers(id, { sensitive }, json(unit))),
  saveAnswers: (
    unit: string,
    row: { id: string; version: number },
    part: string,
    body: PartAnswers,
  ) => ok<FormAnswers>(saveApplicationAnswers(row.id, part, body, at(unit, row))),
  accept: (unit: string, row: Application) =>
    ok<Application>(acceptApplication(row.id, at(unit, row))),
  /** The papers and statements of a child who has the seat. */
  reRegister: (unit: string, row: Application, body: DeskReRegistration) =>
    ok<Application>(recordReRegistration(row.id, body, at(unit, row))),
  withdraw: (unit: string, row: Application, reason: string) =>
    ok<Application>(withdrawApplication(row.id, { reason }, at(unit, row))),
  decline: (unit: string, row: Application, reason: string) =>
    ok<Application>(declineApplication(row.id, { reason }, at(unit, row))),

  selection: (unit: string, wave: string) => ok<Selection>(getSelection(wave, json(unit))),
  propose: (unit: string, wave: Intake, plan: SelectionPlan) =>
    ok<Intake>(proposeSelection(wave.id, plan, at(unit, wave))),
  approve: (unit: string, wave: string, selection: Selection) =>
    ok<Intake>(approveSelection(wave, at(unit, selection))),
  sendBack: (unit: string, wave: string, selection: Selection, reason: string) =>
    ok<Intake>(rejectSelection(wave, { reason }, at(unit, selection))),
  offer: (unit: string, wave: Intake, offerUntil: string) =>
    ok<OfferResult>(offerNextReserve(wave.id, { offerUntil }, at(unit, wave))),
  enrol: (unit: string, wave: Intake, body: AdmitRequest) =>
    ok<AdmittedResult>(enrolApplications(wave.id, body, at(unit, wave))),
};

/** Waves whose proposed selection waits for a decision. */
export const toSelect = async (unit: string) => ({
  items: (await admissionApi.waves(unit)).filter(({ waitingSelection }) => waitingSelection),
});
/** Waves with applicants who took their seat and are not a student yet. */
export const toEnrol = async (unit: string) => ({
  items: (await admissionApi.waves(unit)).filter(({ counts }) => counts.accepted > 0),
});
