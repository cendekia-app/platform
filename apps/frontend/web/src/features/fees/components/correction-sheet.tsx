import type { FeeCorrectionCreate } from "@cendekia/api-client/finance";
import { formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Field } from "@cendekia/ui/components/field";
import { RupiahInput } from "@cendekia/ui/components/rupiah-input";
import { Select } from "@cendekia/ui/components/select";
import { useState } from "react";
import { toast } from "sonner";

import { FormError } from "~/api/errors";
import { FormSheet } from "~/components/forms/form-sheet";

import { proposeCorrection } from "../hooks/fees-api";
import { reference } from "../model/payment";
import { correctionKinds, options, reasonsFor, reasonWords } from "../model/words";
import { EvidenceField } from "./evidence-field";

export type CorrectionTarget = {
  kind: FeeCorrectionCreate["kind"];
  id: string;
  /** What is corrected, in the reader's words: a bill's title or a receipt's number. */
  label: string;
  /** The most a bill may come down by. */
  balance?: number;
};

/** Asks the principal to correct a bill or take back a payment. Nothing changes until they agree. */
export function CorrectionSheet({
  unit,
  target,
  onSent,
  onClose,
}: {
  unit: string;
  target: CorrectionTarget;
  onSent: () => void;
  onClose: () => void;
}) {
  const [amount, setAmount] = useState(target.balance ?? 0);
  const credit = target.kind === "invoice_credit";
  return (
    <FormSheet
      title={correctionKinds[target.kind]()}
      description={target.label}
      submit={m.fee_send()}
      onClose={onClose}
      onSaved={() => {
        toast.success(m.fee_sent());
        onSent();
      }}
      send={async (key, form) => {
        if (credit && amount > (target.balance ?? 0)) throw new FormError(m.fee_correct_over());
        return proposeCorrection(unit, key, {
          kind: target.kind,
          targetId: target.id,
          amount: credit ? amount : undefined,
          reason: form.get("reason") as FeeCorrectionCreate["reason"],
          evidenceReference: reference(form.get("evidence") as string),
        });
      }}
    >
      {(errors) => (
        <>
          <p className="text-sm text-muted-foreground">
            {credit
              ? m.fee_correction_effect_credit({ amount: formatRupiah(amount) })
              : target.kind === "payment_session_reversal"
                ? m.fee_correct_session_note()
                : target.kind === "payment_reversal" && m.fee_correction_effect_reversal()}
          </p>
          {credit && (
            <Field label={m.fee_correct_amount()} error={errors.amount}>
              <RupiahInput name="amount" required value={amount} onValueChange={setAmount} />
            </Field>
          )}
          <Field label={m.fee_correct_reason()} error={errors.reason}>
            <Select
              name="reason"
              required
              placeholder={m.search_select_prompt()}
              options={options(reasonWords, reasonsFor[target.kind])}
            />
          </Field>
          <EvidenceField error={errors.evidence} />
        </>
      )}
    </FormSheet>
  );
}
