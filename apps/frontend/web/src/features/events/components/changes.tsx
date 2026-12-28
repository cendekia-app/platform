import type { ProgrammeDesk, ProgrammeSeat } from "@cendekia/api-client/events";
import { formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { RupiahInput } from "@cendekia/ui/components/rupiah-input";
import { useState } from "react";

import { FormDialog, type FormErrors } from "~/components/forms/form-sheet";

import { events } from "../api/plans";
import { Attest, Permit } from "./permission";

const labels = {
  approve: m.evs_approve,
  cancel: m.evs_cancel,
  guest: m.evs_guest,
  pupil: m.evs_permit,
  withdraw: m.evs_withdraw,
  report: m.evs_report_save,
};
const messages = {
  approve: m.evs_approved,
  cancel: m.evs_stopped,
  guest: m.evs_enrolled,
  pupil: m.evs_enrolled,
  withdraw: m.evs_removed,
  report: m.evs_reported_saved,
};
export type Change =
  | { kind: Exclude<keyof typeof labels, "withdraw"> }
  | { kind: "withdraw"; seat: ProgrammeSeat };
export const participant = (seat: ProgrammeSeat) => seat.ticket ?? seat.pupil ?? m.evs_missing();
function Final({ errors }: { errors: FormErrors }) {
  const [spent, set] = useState(0);
  return (
    <>
      <p className="text-sm">{m.evs_report_hint()}</p>
      <Field label={m.evs_spent()} hint={m.evs_zero()} error={errors.spent}>
        <RupiahInput name="spent" value={spent} onValueChange={set} />
      </Field>
      <Field label={m.evs_evidence()} hint={m.evs_missing_ref()} error={errors.evidence}>
        <Input name="evidence" required maxLength={100} />
      </Field>
      <Field label={m.evs_results()} error={errors.results}>
        <Input name="results" required maxLength={600} />
      </Field>
      <Field label={m.evs_obstacles()} error={errors.obstacles}>
        <Input name="obstacles" required maxLength={400} />
      </Field>
      <Field label={m.evs_next()} error={errors.next}>
        <Input name="next" required maxLength={400} />
      </Field>
    </>
  );
}
export function Changes({
  action,
  desk,
  unit,
  close,
  saved,
}: {
  action: Change;
  desk: ProgrammeDesk;
  unit: string;
  close: () => void;
  saved: (msg: string) => void;
}) {
  const kind = action.kind;
  const done = () => saved(messages[kind]());
  if (kind === "pupil")
    return (
      <Permit unit={unit} head={desk.head} today={desk.today} onClose={close} onSaved={done} />
    );
  return (
    <FormDialog
      title={labels[kind]()}
      submit={labels[kind]()}
      onClose={close}
      onSaved={done}
      send={(key, form) =>
        events(unit).save(
          desk.head,
          key,
          action.kind === "withdraw" ? action : { kind: action.kind, form },
        )
      }
    >
      {(errors, changed) => (
        <>
          <strong className="wrap-anywhere">{desk.head.title}</strong>
          {action.kind === "withdraw" && (
            <>
              <p className="wrap-anywhere">{participant(action.seat)}</p>
              <p>{m.evs_withdraw_hint()}</p>
            </>
          )}
          {kind === "guest" && (
            <Field label={m.evs_ticket()} hint={m.evs_ticket_hint()} error={errors.ticket}>
              <Input name="ticket" maxLength={60} required />
            </Field>
          )}
          {kind === "cancel" && (
            <Field label={m.evs_reason()} hint={m.evs_cancel_hint()} error={errors.reason}>
              <Input name="reason" maxLength={300} required />
            </Field>
          )}
          {kind === "approve" && (
            <>
              <p className="wrap-anywhere tabular-nums">
                {desk.plan.proposal} / {formatRupiah(desk.plan.budget)}
              </p>
              <Attest text={m.evs_approve_hint()} error={errors.confirm} change={changed} />
            </>
          )}
          {kind === "report" && (
            <>
              <p className="text-sm tabular-nums">
                {m.evs_budget()} {formatRupiah(desk.plan.budget)}
              </p>
              <Final errors={errors} />
            </>
          )}
        </>
      )}
    </FormDialog>
  );
}
