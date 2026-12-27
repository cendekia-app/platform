import type { FeePlan, FeeRelief, FeeReliefRevokeCreate } from "@cendekia/api-client/finance";
import { formatIsoDate } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Field } from "@cendekia/ui/components/field";
import { Select } from "@cendekia/ui/components/select";
import { useState } from "react";
import { toast } from "sonner";

import { FormDialog } from "~/components/forms/form-sheet";

import { askToStop } from "../hooks/fees-api";
import { reference } from "../model/payment";
import { periodsOf, periodText } from "../model/periods";
import { options, stopReasons } from "../model/words";
import { EvidenceField } from "./evidence-field";

/** Asks to end a relief from a later bill on. Bills already issued keep what they were given. */
export function StopReliefSheet({
  unit,
  relief,
  plan,
  onSent,
  onClose,
}: {
  unit: string;
  relief: FeeRelief;
  plan: FeePlan;
  onSent: () => void;
  onClose: () => void;
}) {
  const [month] = useState(() => formatIsoDate(new Date()).slice(0, 7));
  const all = periodsOf(plan);
  const periods = all.slice(
    all.indexOf(relief.fromOccurrence),
    all.indexOf(relief.throughOccurrence) + 1,
  );
  const next = periods.find((period) => period > month) ?? periods.at(-1);
  return (
    <FormDialog
      title={m.fee_relief_stop_title()}
      description={relief.studentDisplay}
      submit={m.fee_send()}
      onClose={onClose}
      onSaved={() => {
        toast.success(m.fee_relief_stop_asked());
        onSent();
      }}
      send={(key, form) =>
        askToStop(unit, key, relief, {
          effectiveFromOccurrence: form.get("from") as string,
          reason: form.get("reason") as FeeReliefRevokeCreate["reason"],
          evidenceReference: reference(form.get("evidence") as string),
        })
      }
    >
      {(errors) => (
        <>
          <Field label={m.fee_relief_stop_from()} error={errors.from}>
            <Select
              name="from"
              required
              defaultValue={next}
              options={periods.map((value) => ({ value, label: periodText(value) }))}
            />
          </Field>
          <Field label={m.fee_relief_stop_reason()} error={errors.reason}>
            <Select
              name="reason"
              required
              placeholder={m.search_select_prompt()}
              options={options(stopReasons)}
            />
          </Field>
          <EvidenceField error={errors.evidence} />
        </>
      )}
    </FormDialog>
  );
}
