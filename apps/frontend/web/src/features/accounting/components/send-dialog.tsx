import type { UnitOfFoundation, UnitTransfer } from "@cendekia/api-client/accounting";
import { formatCalendarMonth } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Field } from "@cendekia/ui/components/field";
import { RupiahInput } from "@cendekia/ui/components/rupiah-input";
import { SearchSelect } from "@cendekia/ui/components/search-select";
import { useState } from "react";

import { FormError } from "~/api/errors";
import { FormDialog } from "~/components/forms/form-sheet";
import { formText } from "~/lib/form-text";

import { transfersApi } from "../hooks/transfers-api";
import { monthOf } from "../model/months";
import { left, type Owed } from "../model/transfers";
import { EntryTextFields } from "./entry-fields";
import { PurseFields, usePurse } from "./purse-fields";
import type { OpenBooks } from "./with-books";

/** Records money that left for another unit. A month of a contribution fills in whom, how much and what for. */
export function SendDialog({
  unit,
  books,
  units,
  owed,
  onSaved,
  onClose,
}: {
  unit: string;
  books: OpenBooks;
  units: readonly UnitOfFoundation[];
  owed?: Owed;
  onSaved: (transfer: UnitTransfer) => void;
  onClose: () => void;
}) {
  const [amount, setAmount] = useState(owed ? left(owed.month) : 0);
  const purse = usePurse(books);
  const memo =
    owed &&
    m.acc_due_memo({
      name: owed.contribution.name,
      month: formatCalendarMonth(monthOf(owed.month.month)),
    });
  return (
    <FormDialog
      title={memo ?? m.acc_move_send()}
      description={m.acc_move_about()}
      submit={m.acc_move_send()}
      send={(key, form) => {
        if (!amount) throw new FormError(m.acc_no_amount());
        return transfersApi.send(unit, key, {
          toUnitId: owed?.contribution.other.id ?? formText(form, "toUnitId"),
          day: formText(form, "day"),
          amount,
          memo: formText(form, "memo"),
          proof: formText(form, "proof"),
          accountId: purse.accountId,
          fundId: purse.fundId,
          ...(owed && {
            pays: { contributionId: owed.contribution.id, month: owed.month.month },
          }),
        });
      }}
      onSaved={onSaved}
      onClose={onClose}
    >
      {(errors, changed) => (
        <>
          {!owed && (
            <Field label={m.acc_move_to()} error={errors.toUnitId}>
              <SearchSelect
                name="toUnitId"
                required
                placeholder={m.acc_move_pick()}
                options={units.map(({ id, name }) => ({ value: id, label: name }))}
              />
            </Field>
          )}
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
          <PurseFields label={m.acc_move_leaves()} {...{ books, purse, errors, changed }} />
          <EntryTextFields
            {...{ books, errors, changed, memo }}
            example={m.acc_move_memo_example()}
          />
        </>
      )}
    </FormDialog>
  );
}
