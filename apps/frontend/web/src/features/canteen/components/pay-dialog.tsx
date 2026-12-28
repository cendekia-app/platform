import type { CanteenStall, StallPaymentForm } from "@cendekia/api-client/canteen";
import { formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Field } from "@cendekia/ui/components/field";
import { RupiahInput } from "@cendekia/ui/components/rupiah-input";
import { useState } from "react";

import { FormError } from "~/api/errors";
import { FormDialog } from "~/components/forms/form-sheet";
import { ViaField } from "~/components/forms/via-field";

import { canteenApi } from "../hooks/canteen-api";

/** Records that the school paid a stall what it sold (0070 FR-014). */
export function PayDialog({
  unit,
  stall: { id, name, owed },
  onSaved,
  onClose,
}: {
  unit: string;
  stall: CanteenStall;
  onSaved: (text: string) => void;
  onClose: () => void;
}) {
  const [via, setVia] = useState<StallPaymentForm["via"]>("cash");
  const [amount, setAmount] = useState(owed);
  return (
    <FormDialog
      title={m.cnt_pay_to({ name })}
      submit={m.cnt_pay_record()}
      send={async (key) => {
        if (amount <= 0) throw new FormError(m.cnt_amount_first());
        await canteenApi.pay(unit, key, id, { via, amount });
      }}
      onSaved={() => onSaved(m.cnt_pay_done({ name, amount: formatRupiah(amount) }))}
      onClose={onClose}
    >
      {(_, changed) => (
        <>
          <ViaField
            label={m.cnt_via_out()}
            value={via}
            onChange={(next) => {
              setVia(next);
              changed();
            }}
          />
          <Field label={m.cnt_amount()} hint={m.cnt_pay_owed({ amount: formatRupiah(owed) })}>
            <RupiahInput
              value={amount}
              onValueChange={(next) => {
                setAmount(next);
                changed();
              }}
            />
          </Field>
        </>
      )}
    </FormDialog>
  );
}
