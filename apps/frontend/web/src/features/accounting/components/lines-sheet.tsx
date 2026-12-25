import type { BookEntry } from "@cendekia/api-client/accounting";
import { formatDate, formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { PlusIcon } from "@phosphor-icons/react";
import { useState } from "react";

import { FormError } from "~/api/errors";
import { FormSheet } from "~/components/forms/form-sheet";
import { formText } from "~/lib/form-text";
import { addDays } from "~/lib/week";

import { booksApi } from "../hooks/books-api";
import {
  draftLines,
  emptyLine,
  forOpening,
  generalFund,
  isComplete,
  sides,
  usable,
  type DraftLine,
} from "../model/entry";
import { EntryTextFields } from "./entry-fields";
import { LineFields } from "./line-fields";
import type { OpenBooks } from "./with-books";

/** An entry with free lines: the general entry, or the opening balance that closes itself. */
export function LinesSheet({
  unit,
  books,
  opening,
  onSaved,
  onClose,
}: {
  unit: string;
  books: OpenBooks;
  opening: boolean;
  onSaved: (entry: BookEntry) => void;
  onClose: () => void;
}) {
  const fund = generalFund(books.funds);
  const accounts = opening ? forOpening(books.accounts) : usable(books.accounts);
  const [lines, setLines] = useState<DraftLine[]>(() =>
    opening ? [emptyLine(fund, "debit")] : [emptyLine(fund, "debit"), emptyLine(fund, "credit")],
  );
  const sum = sides(draftLines(lines));
  const gap = sum.debit - sum.credit;
  const openingDay = addDays(books.calendar.since, -1);
  return (
    <FormSheet
      wide
      title={opening ? m.acc_opening() : m.acc_general()}
      description={
        opening
          ? m.acc_opening_about({ day: formatDate(new Date(openingDay)) })
          : m.acc_general_about()
      }
      submit={m.acc_save()}
      send={(key, form) => {
        if (!lines.every(isComplete)) throw new FormError(m.acc_line_incomplete());
        if (!opening && gap) throw new FormError(m.acc_unbalanced());
        return booksApi.record(unit, key, {
          ...(opening
            ? { day: openingDay, memo: m.acc_opening(), proof: "" }
            : {
                day: formText(form, "day"),
                memo: formText(form, "memo"),
                proof: formText(form, "proof"),
              }),
          opening,
          lines: draftLines(lines),
        });
      }}
      onSaved={onSaved}
      onClose={onClose}
    >
      {(errors, changed) => {
        const change = (next: DraftLine[]) => {
          changed();
          setLines(next);
        };
        return (
          <>
            {!opening && <EntryTextFields {...{ books, errors, changed }} />}
            <ul className="flex flex-col gap-3">
              {lines.map((line, index) => (
                <LineFields
                  key={line.key}
                  {...{ line, accounts, opening }}
                  number={index + 1}
                  funds={books.funds}
                  onChange={(next) =>
                    change(lines.map((one) => (one.key === next.key ? next : one)))
                  }
                  onRemove={
                    lines.length > (opening ? 1 : 2)
                      ? () => change(lines.filter(({ key }) => key !== line.key))
                      : undefined
                  }
                />
              ))}
            </ul>
            <Button
              className="self-start"
              onClick={() => change([...lines, emptyLine(fund, gap > 0 ? "credit" : "debit")])}
            >
              <PlusIcon aria-hidden />
              {m.acc_line_add()}
            </Button>
            {!opening && (
              <output className="flex flex-wrap justify-between gap-x-6 gap-y-1 rounded-lg bg-subtle px-4 py-3 text-sm tabular">
                <span>{m.acc_debit_sum({ amount: formatRupiah(sum.debit) })}</span>
                <span>{m.acc_credit_sum({ amount: formatRupiah(sum.credit) })}</span>
                <span className={gap ? "font-medium text-warning-ink" : "text-success-ink"}>
                  {gap ? m.acc_gap({ amount: formatRupiah(Math.abs(gap)) }) : m.acc_balanced()}
                </span>
              </output>
            )}
          </>
        );
      }}
    </FormSheet>
  );
}
