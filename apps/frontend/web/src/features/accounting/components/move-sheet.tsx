import type { BookEntry } from "@cendekia/api-client/accounting";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Field } from "@cendekia/ui/components/field";
import { RupiahInput } from "@cendekia/ui/components/rupiah-input";
import { SearchSelect } from "@cendekia/ui/components/search-select";
import { Segmented } from "@cendekia/ui/components/segmented";
import { useState } from "react";

import { FormError } from "~/api/errors";
import { FormDialog } from "~/components/forms/form-sheet";
import { formText } from "~/lib/form-text";

import { booksApi } from "../hooks/books-api";
import {
  accountOptions,
  generalFund,
  moveKinds,
  moveLines,
  moves,
  usable,
  type Move,
} from "../model/entry";
import { EntryTextFields, FundField } from "./entry-fields";
import type { OpenBooks } from "./with-books";

/** Records money spent, received or moved, in the words of a treasurer. Debit and credit stay out of it (UX-001). */
export function MoveSheet({
  unit,
  books,
  onGeneral,
  onSaved,
  onClose,
}: {
  unit: string;
  books: OpenBooks;
  /** Leaves for the entry with free lines. */
  onGeneral: () => void;
  onSaved: (entry: BookEntry) => void;
  onClose: () => void;
}) {
  const [kind, setKind] = useState<Move>("expense");
  const [amount, setAmount] = useState(0);
  const [fund, setFund] = useState(() => generalFund(books.funds));
  const move = moves[kind];
  const accounts = usable(books.accounts);
  return (
    <FormDialog
      title={m.acc_record()}
      submit={m.acc_save()}
      send={(key, form) => {
        const [to, from] = [formText(form, "to"), formText(form, "from")];
        if (to === from) throw new FormError(m.acc_same_account());
        if (!amount) throw new FormError(m.acc_no_amount());
        return booksApi.record(unit, key, {
          day: formText(form, "day"),
          memo: formText(form, "memo"),
          proof: formText(form, "proof"),
          opening: false,
          lines: moveLines(to, from, fund, amount),
        });
      }}
      onSaved={onSaved}
      onClose={onClose}
    >
      {(errors, changed) => (
        <>
          <Segmented<Move>
            fill
            label={m.acc_what()}
            value={kind}
            onChange={(next) => {
              changed();
              setKind(next);
            }}
            options={moveKinds.map((value) => ({ value, label: moves[value].label() }))}
          />
          {/* Another kind asks for other accounts, so its choices start empty. */}
          <div key={kind} className="contents">
            {(
              [kind === "transfer" ? "from" : "to", kind === "transfer" ? "to" : "from"] as const
            ).map((side) => (
              <Field key={side} label={move[side].label()} error={errors[side]}>
                <SearchSelect
                  name={side}
                  required
                  placeholder={m.acc_pick_account()}
                  options={accountOptions(accounts.filter(move[side].takes))}
                />
              </Field>
            ))}
          </div>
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
          <FundField
            funds={books.funds}
            value={fund}
            onChange={(next) => {
              changed();
              setFund(next);
            }}
          />
          <EntryTextFields {...{ books, errors, changed }} />
          <Button variant="ghost" className="self-start" onClick={onGeneral}>
            {m.acc_to_general()}
          </Button>
        </>
      )}
    </FormDialog>
  );
}
