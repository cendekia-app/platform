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

/** The day, the description and the proof. Only days of an open month can be chosen. */
export function EntryTextFields({
  books: { calendar, today },
  errors,
  changed,
}: {
  books: OpenBooks;
  errors: Readonly<Record<string, string>>;
  changed: () => void;
}) {
  const [day, setDay] = useState(today);
  return (
    <>
      <Field label={m.acc_day()} error={errors.day}>
        <DatePicker
          name="day"
          required
          value={day}
          min={calendar.closedThrough ? addDays(calendar.closedThrough, 1) : calendar.since}
          max={today}
          today={today}
          onChange={(next) => {
            changed();
            setDay(next);
          }}
        />
      </Field>
      <Field label={m.acc_memo()} error={errors.memo}>
        <Input
          name="memo"
          required
          maxLength={200}
          pattern=".*\S.*"
          placeholder={m.acc_memo_example()}
        />
      </Field>
      <Field label={m.acc_proof()} hint={m.acc_proof_hint()}>
        <Input name="proof" maxLength={100} />
      </Field>
    </>
  );
}
