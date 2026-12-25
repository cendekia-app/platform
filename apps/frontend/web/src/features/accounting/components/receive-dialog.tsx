import type { UnitTransfer } from "@cendekia/api-client/accounting";
import { formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";

import { FormDialog } from "~/components/forms/form-sheet";
import { formText } from "~/lib/form-text";

import { transfersApi } from "../hooks/transfers-api";
import { DayField } from "./entry-fields";
import { PurseFields, usePurse } from "./purse-fields";
import type { OpenBooks } from "./with-books";

/** Puts money of another unit in the books, on the day and the account it came to. */
export function ReceiveDialog({
  unit,
  books,
  transfer,
  onSaved,
  onClose,
}: {
  unit: string;
  books: OpenBooks;
  transfer: UnitTransfer;
  onSaved: (transfer: UnitTransfer) => void;
  onClose: () => void;
}) {
  const purse = usePurse(books);
  const { calendar, today } = books;
  return (
    <FormDialog
      title={m.acc_move_receive_title({
        amount: formatRupiah(transfer.amount),
        name: transfer.other.name,
      })}
      description={m.acc_move_receive_about()}
      submit={m.acc_move_receive()}
      send={(_key, form) =>
        transfersApi.receive(unit, transfer, {
          day: formText(form, "day"),
          accountId: purse.accountId,
          fundId: purse.fundId,
        })
      }
      onSaved={onSaved}
      onClose={onClose}
    >
      {(errors, changed) => (
        <>
          <PurseFields label={m.acc_move_enters()} {...{ books, purse, errors, changed }} />
          <DayField from={transfer.day} {...{ calendar, today, errors, changed }} />
        </>
      )}
    </FormDialog>
  );
}
