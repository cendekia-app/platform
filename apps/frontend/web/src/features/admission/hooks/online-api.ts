import {
  getAdmissionPortal,
  getSubmission,
  getSubmissionAnswers,
  listSubmissions,
  refuseSubmission,
  renewSubmissionCode,
  returnSubmission,
  saveAdmissionPortal,
  takeSubmission,
  type AdmissionPortal,
  type FormAnswers,
  type IntakeDocumentsItem,
  type OnlineForm,
  type OnlineForms,
  type RenewedCode,
} from "@cendekia/api-client/admission";

import { json, ok } from "~/api/desk-requests";
import { atVersion } from "~/api/unit-requests";

import { keys } from "./admission-api";

export const onlineKeys = {
  portal: (unit: string) => ["admission", unit, "portal"],
  /** Inside the wave, so a change in the wave reads the forms again. */
  forms: (unit: string, wave: string) => [...keys.inside(unit, wave), "online"],
};

/** The office's side of online applications (spec 0039). */
export const onlineApi = {
  portal: (unit: string) => ok<AdmissionPortal>(getAdmissionPortal(json(unit))),
  savePortal: (unit: string, portal: AdmissionPortal) =>
    ok<AdmissionPortal>(saveAdmissionPortal(portal, json(unit))),
  forms: async (unit: string, wave: string) =>
    (await ok<OnlineForms>(listSubmissions(wave, json(unit)))).items,
  form: (unit: string, id: string) => ok<OnlineForm>(getSubmission(id, json(unit))),
  answers: (unit: string, id: string, sensitive = false) =>
    ok<FormAnswers>(getSubmissionAnswers(id, { sensitive }, json(unit))),
  take: (unit: string, form: OnlineForm, documentsSeen: IntakeDocumentsItem[]) =>
    ok<OnlineForm>(takeSubmission(form.id, { documentsSeen }, atVersion(unit, form.version))),
  sendBack: (unit: string, form: OnlineForm, reason: string) =>
    ok<OnlineForm>(returnSubmission(form.id, { reason }, atVersion(unit, form.version))),
  refuse: (unit: string, form: OnlineForm, reason: string) =>
    ok<OnlineForm>(refuseSubmission(form.id, { reason }, atVersion(unit, form.version))),
  renewCode: async (unit: string, form: OnlineForm) =>
    (await ok<RenewedCode>(renewSubmissionCode(form.id, atVersion(unit, form.version)))).code,
};
