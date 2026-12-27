import type { Correction } from "@cendekia/api-client/attendance";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Select } from "@cendekia/ui/components/select";
import type { ReactNode } from "react";

import { errorMessage } from "~/api/errors";

import type { useRegister } from "../hooks/use-register";
import { choiceLabel, choices, type Choice } from "../model/marks";

const reasons: { value: Correction["reason"]; label: () => string }[] = [
  { value: "entry_error", label: m.presence_reason_entry_error },
  { value: "guardian_confirmation", label: m.presence_reason_guardian_confirmation },
  { value: "reviewed_evidence", label: m.presence_reason_reviewed_evidence },
];

/** The totals to check before sending, and the one action; it stays in reach while the class scrolls. */
export function RegisterBar({
  register,
  counts,
  open,
  correction,
  onSubmit,
}: {
  register: ReturnType<typeof useRegister>;
  counts: Record<Choice, number>;
  open: number;
  correction: boolean;
  onSubmit: () => void;
}) {
  const { sending, unanswered, problem } = register;
  return (
    <div className="sticky bottom-0 z-20 flex flex-col gap-3 rounded-xl bg-card px-4 pt-3 pb-[max(0.75rem,env(safe-area-inset-bottom))] shadow-overlay sm:px-5">
      <Message register={register} open={open} />
      <div className="flex flex-col gap-3 @3xl:flex-row @3xl:items-center">
        <dl aria-live="polite" className="grid flex-1 grid-cols-6 gap-2 @3xl:flex @3xl:gap-6">
          {choices.map((choice) => (
            <Figure key={choice} label={choiceLabel[choice]()} value={counts[choice]} />
          ))}
          <Figure label={m.presence_open_short()} value={open} warn={open > 0} />
        </dl>
        {correction && (
          <Select
            aria-label={m.presence_reason()}
            className="@3xl:w-52"
            placeholder={m.presence_reason_pick()}
            invalid={problem === "reason"}
            value={register.reason ?? ""}
            disabled={register.locked}
            options={reasons.map(({ value, label }) => ({ value, label: label() }))}
            onValueChange={(value) => register.pickReason(value as Correction["reason"])}
          />
        )}
        <div className="flex gap-2 *:flex-1 @3xl:*:flex-none">
          {correction && (
            <Button onClick={register.cancel} disabled={register.locked}>
              {m.presence_cancel()}
            </Button>
          )}
          <Button
            variant="primary"
            aria-disabled={sending}
            onClick={unanswered ? register.resend : onSubmit}
          >
            {actionLabel(sending, unanswered, correction)}
          </Button>
        </div>
      </div>
    </div>
  );
}

function actionLabel(sending: boolean, unanswered: boolean, correction: boolean) {
  if (sending) return m.presence_sending();
  if (unanswered) return m.presence_resend();
  return correction ? m.presence_save() : m.presence_send();
}

function Figure({ label, value, warn }: { label: string; value: number; warn?: boolean }) {
  return (
    <div className="flex min-w-0 flex-col-reverse">
      <dt className="truncate text-xs text-muted-foreground">{label}</dt>
      <dd className={warn ? "font-semibold text-warning-ink tabular" : "font-semibold tabular"}>
        {value}
      </dd>
    </div>
  );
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
