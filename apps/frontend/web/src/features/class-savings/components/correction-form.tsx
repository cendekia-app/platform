import { formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { ChoiceGroup, ChoiceItem } from "@cendekia/ui/components/choice-group";
import { Field } from "@cendekia/ui/components/field";
import { RupiahInput } from "@cendekia/ui/components/rupiah-input";
import { Textarea } from "@cendekia/ui/components/textarea";
import { useRef, useState } from "react";

import { FlowTrail } from "~/components/flow/flow-trail";
import { CashWriteState } from "~/components/states/cash-write-state";
import { useCashWrite } from "~/hooks/use-cash-write";

import {
  correctionProblem,
  maxLine,
  reasonLength,
  type Correction,
  type CorrectionDraft,
  type CorrectionField,
  type DepositHistoryRepository,
  type DepositLine,
} from "../model/deposit-history";

const blank: CorrectionDraft = { kind: "amount", amount: 0, reason: "" };

export function useCorrectionForm(
  unit: string,
  repository: DepositHistoryRepository,
  line: DepositLine | null,
) {
  const [draft, setDraft] = useState(blank);
  const [tried, setTried] = useState(false);
  const [saved, setSaved] = useState<Correction | null>(null);
  const fields = useRef<HTMLFieldSetElement>(null);
  const write = useCashWrite<Correction>(unit, setSaved);
  const problem = line && correctionProblem(draft, line.amount);
  return {
    draft,
    change: (patch: Partial<CorrectionDraft>) => setDraft((value) => ({ ...value, ...patch })),
    // A wrong amount shows at once; a missing answer only after the person tried to send.
    problem:
      problem && (tried || problem.code === "same" || problem.code === "exceeds") ? problem : null,
    dirty: !saved && (draft.kind === "cancel" || draft.amount > 0 || draft.reason !== ""),
    saved,
    fields,
    write,
    reset: () => {
      setDraft(blank);
      setTried(false);
      setSaved(null);
    },
    submit: () => {
      setTried(true);
      if (!line) return;
      if (problem) {
        fields.current
          ?.querySelector<HTMLElement>(`[data-field="${problem.field}"] :is(input,textarea)`)
          ?.focus();
        return;
      }
      const reason = draft.reason.trim();
      write.send((headers) =>
        repository.correct(
          {
            depositLineId: line.id,
            reason,
            ...(draft.kind === "amount" && { correctedAmount: draft.amount }),
          },
          headers,
        ),
      );
    },
  };
}

type FormState = ReturnType<typeof useCorrectionForm>;

/** What the deposit should have been and why. The principal decides; nothing changes until then. */
export function CorrectionForm({ line, form }: { line: DepositLine; form: FormState }) {
  const { draft, problem, change } = form;
  if (form.saved)
    return <FlowTrail done={m.correction_sent()} next={m.correction_next_pending()} />;
  const errorOf = (field: CorrectionField) => {
    if (problem?.field !== field) return undefined;
    if (field === "reason") return m.approval_reason_short();
    if (problem.code === "same") return m.correction_err_same();
    if (problem.code === "exceeds") return m.correction_err_exceeds({ max: formatRupiah(maxLine) });
    return m.withdrawal_need_amount();
  };
  return (
    <div className="flex flex-col gap-4">
      <dl className="grid grid-cols-2 gap-2 rounded-lg bg-subtle p-4 text-sm">
        <div className="min-w-0">
          <dt className="text-xs text-muted-foreground">{line.receiptNumber}</dt>
          <dd className="font-medium">{line.student ?? "-"}</dd>
        </div>
        <div>
          <dt className="text-xs text-muted-foreground">{m.approval_before()}</dt>
          <dd className="font-semibold tabular">{formatRupiah(line.amount)}</dd>
        </div>
      </dl>
      <fieldset
        ref={form.fields}
        disabled={form.write.busy}
        className="flex min-w-0 flex-col gap-4"
      >
        <Field label={m.correction_kind()}>
          <ChoiceGroup
            value={draft.kind}
            onValueChange={(kind) =>
              change({ kind: kind === "cancel" ? "cancel" : "amount", amount: 0 })
            }
          >
            <ChoiceItem value="amount">{m.correction_kind_amount()}</ChoiceItem>
            <ChoiceItem value="cancel">{m.correction_kind_cancel()}</ChoiceItem>
          </ChoiceGroup>
        </Field>
        {draft.kind === "amount" ? (
          <div data-field="amount">
            <Field label={m.correction_amount()} error={errorOf("amount")}>
              <RupiahInput value={draft.amount} onValueChange={(amount) => change({ amount })} />
            </Field>
          </div>
        ) : (
          <p className="text-sm text-muted-foreground">{m.correction_cancel_effect()}</p>
        )}
        <div data-field="reason">
          <Field
            label={m.approvals_fact_reason()}
            hint={m.correction_reason_hint()}
            error={errorOf("reason")}
          >
            <Textarea
              value={draft.reason}
              maxLength={reasonLength.max}
              onChange={(event) => change({ reason: event.target.value })}
            />
          </Field>
        </div>
      </fieldset>
      <CashWriteState write={form.write} />
    </div>
  );
}
