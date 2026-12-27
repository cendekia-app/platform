import type { BookFund } from "@cendekia/api-client/accounting";
import { m } from "@cendekia/i18n/messages";
import { DatePicker } from "@cendekia/ui/components/date-picker";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { Select } from "@cendekia/ui/components/select";
import { useState } from "react";

import { addDays } from "~/lib/week";

import type { OpenBooks } from "./with-books";

export const fundOptions = (funds: readonly BookFund[]) =>
  funds
    .filter(({ archived }) => !archived)
    .map(({ id, name, restricted }) => ({
      value: id,
      label: restricted ? m.acc_fund_restricted({ name }) : name,
    }));

export const FundField = ({
  funds,
  value,
  onChange,
}: {
  funds: readonly BookFund[];
  value: string;
  onChange: (id: string) => void;
}) => (
  <Field label={m.acc_fund()} hint={m.acc_fund_hint()}>
    <Select options={fundOptions(funds)} value={value} onValueChange={onChange} />
  </Field>
);

/** A day of an open month, not before `from`. */
export function DayField({
  calendar,
  today,
  from = calendar.since,
  errors,
  changed,
}: Pick<OpenBooks, "calendar" | "today"> & {
  from?: string;
  errors: Readonly<Record<string, string>>;
  changed: () => void;
}) {
  const [day, setDay] = useState(today);
  const open = calendar.closedThrough ? addDays(calendar.closedThrough, 1) : calendar.since;
  return (
    <Field label={m.acc_day()} error={errors.day}>
      <DatePicker
        name="day"
        required
        value={day}
        min={from > open ? from : open}
        max={today}
        today={today}
        onChange={(next) => {
          changed();
          setDay(next);
        }}
      />
    </Field>
  );
}

/** The day, the description and the proof. */
export function EntryTextFields({
  books: { calendar, today },
  errors,
  changed,
  memo,
  example = m.acc_memo_example(),
}: {
  books: OpenBooks;
  errors: Readonly<Record<string, string>>;
  changed: () => void;
  /** Fills in the description, which stays free to change. */
  memo?: string;
  example?: string;
}) {
  return (
    <>
      <DayField {...{ calendar, today, errors, changed }} />
      <Field label={m.acc_memo()} error={errors.memo}>
        <Input
          name="memo"
          required
          maxLength={200}
          pattern=".*\S.*"
          defaultValue={memo}
          placeholder={example}
        />
      </Field>
      <Field label={m.acc_proof()} hint={m.acc_proof_hint()}>
        <Input name="proof" maxLength={100} />
      </Field>
    </>
  );
}
