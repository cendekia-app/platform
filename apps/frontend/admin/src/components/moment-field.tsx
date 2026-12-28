import { formatIsoDate, formatTime } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { DatePicker } from "@cendekia/ui/components/date-picker";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { useState } from "react";

import type { FormErrors } from "./form-dialog";

/** A day and a time in Jakarta, filled with now since most records are written as things happen. */
export function MomentField({
  label,
  name,
  errors,
  min,
}: {
  label: string;
  name: string;
  errors: FormErrors;
  min?: string;
}) {
  const [now] = useState(() => new Date());
  const today = formatIsoDate(now);
  return (
    <div className="grid grid-cols-[1fr_7rem] items-start gap-3">
      <Field label={label} error={errors[`${name}Date`]}>
        <DatePicker name={`${name}Date`} required defaultValue={today} min={min} max={today} />
      </Field>
      <Field label={m.console_time()} error={errors[`${name}Time`]}>
        <Input
          name={`${name}Time`}
          required
          inputMode="numeric"
          className="tabular"
          defaultValue={formatTime(now).slice(0, 5)}
          pattern="([01][0-9]|2[0-3])[.:][0-5][0-9]"
          title={m.console_time_format()}
        />
      </Field>
    </div>
  );
}

/** The moment a MomentField holds, with Jakarta's offset, as the API takes it. */
export function moment(form: FormData, name: string) {
  const part = (key: string) => {
    const value = form.get(key);
    return typeof value === "string" ? value : "";
  };
  return `${part(`${name}Date`)}T${part(`${name}Time`).replace(".", ":")}:00+07:00`;
}
