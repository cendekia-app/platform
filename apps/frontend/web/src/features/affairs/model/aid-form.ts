import type { AidProposal, AidRecord } from "@cendekia/api-client/affairs";
import { CreateAidRecordBody, UpdateAidRecordBody } from "@cendekia/contracts/affairs";
import { m } from "@cendekia/i18n/messages";

import { FormError } from "~/api/errors";
import { formText } from "~/lib/form-text";

export type AidFields = Pick<AidProposal, "studentId" | "source" | "proposedOn" | "decision"> & {
  amount: number;
};

export function initialAid(one: AidRecord | undefined, today: string): AidFields {
  return {
    studentId: one?.studentId ?? "",
    source: one?.source ?? "kemendikdasmen",
    proposedOn: one?.proposedOn ?? today,
    decision: one?.decision ?? "pending",
    amount: one?.amount ?? 0,
  };
}

export function aidSubmission(form: FormData, fields: AidFields, one?: AidRecord) {
  const { studentId, source, proposedOn, decision, amount } = fields;
  if (!studentId) throw new FormError(m.aff_aid_pick_pupil());
  if (decision === "awarded" && !amount) throw new FormError(m.aff_aid_need_amount());
  const decidedOn = formText(form, "decidedOn");
  const activeOn = formText(form, "activeOn");
  const receivedOn = formText(form, "receivedOn");
  const progress = {
    ground: formText(form, "ground"),
    proposedOn,
    decision,
    ...(decidedOn ? { decidedOn } : {}),
    ...(decision === "awarded" ? { amount } : {}),
    ...(activeOn ? { activeOn } : {}),
    ...(receivedOn ? { receivedOn } : {}),
  };
  if (one) {
    if (!UpdateAidRecordBody.safeParse(progress).success) throw new FormError(m.form_invalid());
    return { one, progress };
  }
  const proposal = { ...progress, studentId, source, period: formText(form, "period") };
  if (!CreateAidRecordBody.safeParse(proposal).success) throw new FormError(m.form_invalid());
  return { proposal };
}
