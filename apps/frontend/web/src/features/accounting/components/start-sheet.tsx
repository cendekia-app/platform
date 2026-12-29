import type { Books, BooksForm } from "@cendekia/api-client/accounting";
import { formatCalendarMonth } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Field } from "@cendekia/ui/components/field";
import { Segmented } from "@cendekia/ui/components/segmented";
import { Select } from "@cendekia/ui/components/select";
import { useState } from "react";

import { FormDialog } from "~/components/forms/form-sheet";

import { booksApi } from "../hooks/books-api";
import { bookYearOf, monthOf, monthsBetween, moveMonth } from "../model/months";

type FirstMonth = BooksForm["firstMonth"];
const firstMonths: { value: `${FirstMonth}`; label: () => string }[] = [
  { value: "7", label: m.acc_from_july },
  { value: "1", label: m.acc_from_january },
];

/** Asks for the year of the books and their first month. The first day of the current year is the usual choice. */
export function StartSheet({
  unit,
  today,
  onOpened,
  onClose,
}: {
  unit: string;
  today: string;
  onOpened: (books: Books) => void;
  onClose: () => void;
}) {
  const [firstMonth, setFirst] = useState<FirstMonth>(7);
  const [picked, pick] = useState<string>();
  const thisMonth = monthOf(today);
  const yearStart = `${bookYearOf({ firstMonth, since: today }, today)}-0${firstMonth}`;
  const month = picked ?? yearStart;
  return (
    <FormDialog
      title={m.acc_open()}
      description={m.acc_open_about()}
      submit={m.acc_open()}
      send={(key) => booksApi.open(unit, key, { firstMonth, since: `${month}-01` })}
      onSaved={onOpened}
      onClose={onClose}
    >
      {(errors, changed) => (
        <>
          <Field label={m.acc_book_year()} hint={m.acc_book_year_hint()}>
            <Segmented
              fill
              label={m.acc_book_year()}
              value={`${firstMonth}`}
              onChange={(value) => {
                changed();
                setFirst(value === "1" ? 1 : 7);
              }}
              options={firstMonths.map(({ value, label }) => ({ value, label: label() }))}
            />
          </Field>
          <Field label={m.acc_since()} hint={m.acc_since_hint()} error={errors.since}>
            <Select
              value={month}
              onValueChange={(value) => {
                changed();
                pick(value);
              }}
              options={monthsBetween(moveMonth(thisMonth, -23), thisMonth)
                .toReversed()
                .map((value) => ({ value, label: formatCalendarMonth(value) }))}
            />
          </Field>
        </>
      )}
    </FormDialog>
  );
}
