import { m } from "@cendekia/i18n/messages";
import type { ComponentProps } from "react";

import { isDate, toIso, typedDate } from "../lib/calendar";
import { Input } from "./input";

type DateInputProps = Omit<
  ComponentProps<typeof Input>,
  "value" | "onChange" | "type" | "defaultValue"
> & {
  /** ISO "YYYY-MM-DD", or the unfinished text the person has typed so far. */
  value: string;
  onChange: (value: string) => void;
};

/**
 * A date people know by heart, such as a birth date: typing 02042016 is faster than leafing back through a calendar.
 * `onChange` gives ISO once the date is complete and real, and the text as typed before that. For a date someone
 * chooses, use DatePicker.
 */
export function DateInput({ value, onChange, ...props }: DateInputProps) {
  return (
    <Input
      inputMode="numeric"
      autoComplete="off"
      placeholder={m.date_input_format()}
      {...props}
      value={isDate(value) ? value.split("-").toReversed().join("/") : value}
      onChange={(event) => {
        const { value: text, selectionStart } = event.target;
        // Slashes are only added at the end of the text; adding them mid-text would throw the caret to the end.
        const atEnd = selectionStart === null || selectionStart === text.length;
        const kept = text.replace(/[^\d/]/g, "").slice(0, 10);
        onChange(atEnd ? typedDate(text) : (toIso(kept) ?? kept));
      }}
      onBlur={(event) => {
        if (value && !isDate(value)) onChange(typedDate(value));
        props.onBlur?.(event);
      }}
    />
  );
}
