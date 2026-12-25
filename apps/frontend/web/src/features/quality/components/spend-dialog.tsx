import type { Grant, GrantItem } from "@cendekia/api-client/quality";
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
import { recordDays, spendingRoom } from "../model/grant";

/** Records what one need cost, and shows what is left of it while typing (UX-003). */
export function SpendDialog({
  unit,
  grant,
  item,
  onSaved,
  onClose,
}: {
  unit: string;
  grant: Grant;
  item: GrantItem;
  onSaved: (saved: Grant) => void;
  onClose: () => void;
}) {
  const days = recordDays(grant);
  const [day, setDay] = useState(days.start);
  const [amount, setAmount] = useState(0);
  const [cash, setCash] = useState(false);
  const room = spendingRoom(grant, item, amount);
  return (
    <FormDialog
      title={m.bos_spend()}
      description={item.name}
      submit={m.acc_save()}
      send={(key, form) =>
        grantApi.record(unit, grant.id, key, {
          day,
          amount,
          cash,
          itemId: item.id,
          party: formText(form, "party"),
          proof: formText(form, "proof"),
        })
      }
      onSaved={onSaved}
      onClose={onClose}
    >
      {(errors, changed) => (
        <>
          <Field
            label={m.acc_amount()}
            hint={room.fits ? room.text : undefined}
            error={errors.amount ?? (room.fits ? undefined : room.text)}
          >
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
          <Field label={m.bos_party()} error={errors.party}>
            <Input
              name="party"
              required
              maxLength={150}
              pattern=".*\S.*"
              placeholder={m.bos_party_example()}
            />
          </Field>
          <Field label={m.acc_proof()} error={errors.proof}>
            <Input
              name="proof"
              required
              maxLength={100}
              pattern=".*\S.*"
              placeholder={m.bos_proof_example()}
            />
          </Field>
          <Field label={m.bos_paid_by()}>
            <Segmented
              fill
              label={m.bos_paid_by()}
              value={cash ? "cash" : "bank"}
              onChange={(next) => {
                changed();
                setCash(next === "cash");
              }}
              options={[
                { value: "bank", label: m.bos_bank() },
                { value: "cash", label: m.bos_cash() },
              ]}
            />
          </Field>
        </>
      )}
    </FormDialog>
  );
}
