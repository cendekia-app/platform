import type { Correction, Pupil } from "@cendekia/api-client/attendance";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Select } from "@cendekia/ui/components/select";
import type { ReactNode } from "react";

import { errorMessage } from "~/api/errors";

import type { useRegister } from "../hooks/use-register";
import { choiceLabel, choices, tally } from "../model/marks";

const reasons: { value: Correction["reason"]; label: () => string }[] = [
  { value: "entry_error", label: m.presence_reason_entry_error },
  { value: "guardian_confirmation", label: m.presence_reason_guardian_confirmation },
  { value: "reviewed_evidence", label: m.presence_reason_reviewed_evidence },
];

/** The totals of the class in one line and the one action; always in reach. */
export function RegisterBar({
  register,
  pupils,
  open,
  correction,
  onSubmit,
}: {
  register: ReturnType<typeof useRegister>;
  pupils: readonly Pupil[];
  open: number;
  correction: boolean;
  onSubmit: () => void;
}) {
  const { sending, unanswered, problem, shown } = register;
  const counts = tally(pupils, shown);
  const totals = choices.flatMap((choice) =>
    counts[choice] ? [`${counts[choice]} ${choiceLabel[choice]().toLocaleLowerCase("id")}`] : [],
  );
  const absent = counts.sakit + counts.izin + counts.alpa;
  return (
    <div
      data-register-bar
      className="sticky bottom-0 z-20 flex flex-col gap-2 rounded-xl bg-card px-3 pt-2 pb-safe shadow-overlay has-[[data-totals]:not(:empty)]:max-sm:pt-1 sm:px-5 sm:pt-3"
    >
      <Message register={register} open={open} />
      <div className="flex flex-col gap-x-6 gap-y-2 max-sm:gap-y-1 @4xl:flex-row @4xl:items-center">
        <p
          data-totals
          className="min-w-0 flex-1 text-sm text-muted-foreground tabular empty:hidden max-sm:text-xs @4xl:empty:block"
        >
          {counts.hadir < pupils.length && totals.join(", ")}
        </p>
        <div className="flex flex-col gap-2 @4xl:flex-row @4xl:justify-end">
          {correction && (
            <Select
              aria-label={m.presence_reason()}
              className="@4xl:w-52"
              placeholder={m.presence_reason_pick()}
              invalid={problem === "reason"}
              value={register.reason ?? ""}
              disabled={register.locked}
              options={reasons.map(({ value, label }) => ({ value, label: label() }))}
              onValueChange={(value) => register.pickReason(value as Correction["reason"])}
            />
          )}
          <div className="flex items-center gap-2 *:min-h-11 *:flex-1 @4xl:*:flex-none">
            {correction ? (
              <Button onClick={register.cancel} disabled={register.locked}>
                {m.presence_cancel()}
              </Button>
            ) : (
              register.changed && (
                <Button onClick={register.reset} disabled={register.locked}>
                  {pupils.some(({ leave }) => leave) ? m.presence_rest_present() : m.presence_all()}
                </Button>
              )
            )}
            <Button
              variant="primary"
              loading={sending}
              onClick={unanswered ? register.resend : onSubmit}
            >
              {actionLabel(register, correction, absent)}
            </Button>
          </div>
        </div>
      </div>
    </div>
  );
}

function actionLabel(
  { sending, unanswered }: ReturnType<typeof useRegister>,
  correction: boolean,
  absent: number,
) {
  if (sending) return m.presence_sending();
  if (unanswered) return m.presence_resend();
  if (correction) return m.presence_save();
  return absent ? m.presence_send_absent({ count: absent }) : m.presence_send_all();
}

/** What stands between the person and a recorded class, in one line. */
function Message({
  register,
  open,
}: {
  register: ReturnType<typeof useRegister>;
  open: number;
}): ReactNode {
  const { problem, refusal, unanswered } = register;
  if (unanswered)
    return (
      <output className="text-sm text-warning-ink">
        {navigator.onLine ? m.presence_unsure() : m.presence_waiting()}
      </output>
    );
  if (refusal) {
    const status = "status" in refusal ? refusal.status : 0;
    const conflict = status === 409 || status === 412;
    return (
      <div role="alert" className="flex flex-wrap items-center gap-x-3 gap-y-2 text-sm">
        <p className="min-w-52 flex-1 text-destructive-ink">
          {errorMessage(refusal)}. {conflict && m.presence_conflict()}
        </p>
        {conflict && <Button onClick={() => void register.reload()}>{m.presence_reload()}</Button>}
      </div>
    );
  }
  const words = {
    missing: m.presence_missing({ count: open }),
    reason: m.presence_reason_needed(),
    unchanged: m.presence_unchanged(),
  };
  return (
    problem && (
      <p role="alert" className="text-sm text-destructive-ink">
        {words[problem]}
      </p>
    )
  );
}
