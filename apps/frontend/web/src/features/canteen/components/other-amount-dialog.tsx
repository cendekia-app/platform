import { m } from "@cendekia/i18n/messages";
import { Field } from "@cendekia/ui/components/field";
import { RupiahInput } from "@cendekia/ui/components/rupiah-input";
import { useState } from "react";

import { FormError } from "~/api/errors";
import { FormDialog } from "~/components/forms/form-sheet";

/** The most the school accepts for something that is not on the menu. */
const most = 10_000_000;

/** An amount for something that is not on the menu. It counts for the limit of the day (0070 FR-011). */
export function OtherAmountDialog({
  amount: before,
  onSaved,
  onClose,
}: {
  amount: number;
  onSaved: (amount: number) => void;
  onClose: () => void;
}) {
  const [amount, setAmount] = useState(before);
  return (
    <FormDialog
      title={m.cnt_other_amount()}
      submit={m.cnt_other_add()}
      send={async () => {
        if (amount <= 0) throw new FormError(m.cnt_amount_first());
      }}
      onSaved={() => onSaved(amount)}
      onClose={onClose}
    >
      {(_, changed) => (
        <Field label={m.cnt_amount()}>
          <RupiahInput
            value={amount}
            onValueChange={(next) => {
              setAmount(Math.min(next, most));
              changed();
            }}
          />
        </Field>
      )}
    </FormDialog>
  );
}
