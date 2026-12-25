import type { Grant } from "@cendekia/api-client/quality";
import { m } from "@cendekia/i18n/messages";
import { DatePicker } from "@cendekia/ui/components/date-picker";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { RupiahInput } from "@cendekia/ui/components/rupiah-input";
import { Segmented } from "@cendekia/ui/components/segmented";
import { useState } from "react";

import { FormDialog } from "~/components/forms/form-sheet";
import { formText } from "~/lib/form-text";

import { grantApi } from "../hooks/quality-api";
import { nextStage, recordDays } from "../model/grant";

/** Records a payment of the grant. */
export function IncomeDialog({
  unit,
  grant,
  onSaved,
  onClose,
}: {
  unit: string;
  grant: Grant;
  onSaved: (saved: Grant) => void;
  onClose: () => void;
}) {
  const days = recordDays(grant);
  const [day, setDay] = useState(days.start);
  const [amount, setAmount] = useState(0);
  const [stage, setStage] = useState(() => nextStage(grant));
  return (
    <FormDialog
      title={m.bos_income()}
      submit={m.acc_save()}
      send={(key, form) =>
        grantApi.record(unit, grant.id, key, {
          day,
          amount,
          stage: Number(stage),
          proof: formText(form, "proof"),
        })
      }
      onSaved={onSaved}
      onClose={onClose}
    >
      {(errors, changed) => (
        <>
          <Field label={m.bos_stage()}>
            <Segmented
              fill
              label={m.bos_stage()}
              value={stage}
              onChange={(next) => {
                changed();
                setStage(next);
              }}
              options={[
                { value: "1", label: m.bos_stage_1() },
                { value: "2", label: m.bos_stage_2() },
                { value: "0", label: m.bos_stage_0() },
              ]}
            />
          </Field>
          <Field label={m.acc_amount()} error={errors.amount}>
            <RupiahInput
              name="amount"
              required
              value={amount}
              onValueChange={(next) => {
                changed();
                setAmount(next);
              }}
            />
          </Field>
          <Field label={m.acc_day()} error={errors.day}>
            <DatePicker
              name="day"
              required
              today={grant.today}
              min={days.min}
              max={days.max}
              value={day}
              onChange={(next) => {
                changed();
                setDay(next);
              }}
            />
          </Field>
          <Field label={m.acc_proof()}>
            <Input name="proof" maxLength={100} />
          </Field>
        </>
      )}
    </FormDialog>
  );
}
