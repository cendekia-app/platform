import {
  agreeOwnStatements,
  answerOwnOffer,
  getAdmissionPage,
  getOwnApplication,
  putOwnDocument,
  removeOwnDocument,
  saveOwnAnswers,
  sendOwnApplication,
  submitApplication,
  updateOwnApplication,
  type AdmissionPage,
  type ApplicationReceipt,
  type IntakeDocumentsItem,
  type NewSubmission,
  type OwnAnswerAnswer,
  type OwnApplication,
  type OwnDetails,
  type PartAnswers,
} from "@cendekia/api-client/admission";

import { ok } from "~/api/desk-requests";
import { photoText } from "~/lib/form-photo";

const fresh = { cache: "no-store" as const };
/** The code travels in a header and lives in this page only; nothing here stores or logs it. */
const holding = (code: string) => ({ ...fresh, headers: { "X-Application-Code": code } });

/** What a family does without an account (spec 0039). */
export const ownApplicationApi = {
  page: (address: string) => ok<AdmissionPage>(getAdmissionPage(address, fresh)),
  start: (address: string, key: string, form: NewSubmission) =>
    ok<ApplicationReceipt>(
      submitApplication(address, form, { ...fresh, headers: { "Idempotency-Key": key } }),
    ),
  read: (code: string) => ok<OwnApplication>(getOwnApplication(holding(code))),
  correct: (code: string, form: OwnDetails) =>
    ok<OwnApplication>(updateOwnApplication(form, holding(code))),
  saveAnswers: (code: string, part: string, body: PartAnswers) =>
    ok<OwnApplication>(saveOwnAnswers(part, body, holding(code))),
  send: (code: string) => ok<OwnApplication>(sendOwnApplication(holding(code))),
  putPhoto: async (code: string, document: IntakeDocumentsItem, file: File) =>
    ok<OwnApplication>(putOwnDocument(document, { data: await photoText(file) }, holding(code))),
  removePhoto: (code: string, document: IntakeDocumentsItem) =>
    ok<OwnApplication>(removeOwnDocument(document, holding(code))),
  agree: (code: string, statements: number[]) =>
    ok<OwnApplication>(agreeOwnStatements({ statements }, holding(code))),
  answer: (code: string, answer: OwnAnswerAnswer) =>
    ok<OwnApplication>(answerOwnOffer({ answer }, holding(code))),
};
