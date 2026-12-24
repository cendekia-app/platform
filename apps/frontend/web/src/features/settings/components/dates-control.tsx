import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { DatePicker } from "@cendekia/ui/components/date-picker";
import { Field } from "@cendekia/ui/components/field";
import { XMarkIcon } from "@heroicons/react/20/solid";
import { useId, useState } from "react";

import { dateRanges, daysBetween } from "~/lib/day-ranges";

import { rangeText } from "../model/policy-text";
import type { PolicyValue } from "../model/settings-repository";

/** A list of days, added one day or one break at a time and read back as ranges. */
export function DatesControl({
  draft,
  onChange,
  error,
  disabled,
}: {
  draft: PolicyValue;
  onChange: (value: PolicyValue) => void;
  error?: string;
  disabled: boolean;
}) {
  const id = useId();
  const [from, setFrom] = useState("");
  const [through, setThrough] = useState("");
  const chosen = draft.dates ?? [];
  const last = through < from ? from : through;
  return (
    <fieldset aria-describedby={error ? `${id}-error` : undefined} className="min-w-0">
      <legend className="mb-1.5 text-sm font-semibold">{m.policy_attendance_holidays()}</legend>
      {chosen.length > 0 ? (
        <ul className="mb-3 flex flex-col divide-y divide-border rounded-lg px-3 ring-hairline">
          {dateRanges(chosen).map((range) => (
            <li key={range.from} className="flex items-center gap-2 py-1.5 text-sm">
              <span className="flex-1 tabular">{rangeText(range)}</span>
              <Button
                size="icon"
                variant="ghost"
                aria-label={m.policy_date_remove({ range: rangeText(range) })}
                disabled={disabled}
                onClick={() =>
                  onChange({
                    dates: chosen.filter((day) => day < range.from || day > range.through),
                  })
                }
              >
                <XMarkIcon />
              </Button>
            </li>
          ))}
        </ul>
      ) : (
        <p className="mb-3 text-sm text-muted-foreground">{m.policy_no_dates()}</p>
      )}
      <div className="grid gap-3 sm:grid-cols-2">
        <Field label={m.policy_date_from()}>
          <DatePicker
            label={m.policy_date_from()}
            value={from}
            onChange={setFrom}
            disabled={disabled}
          />
        </Field>
        <Field label={m.policy_date_through()} hint={m.policy_date_through_hint()}>
          <DatePicker
            label={m.policy_date_through()}
            value={through}
            min={from || undefined}
            onChange={setThrough}
            disabled={disabled}
            clearable
          />
        </Field>
      </div>
      <Button
        className="mt-3"
        disabled={disabled || !from}
        onClick={() => {
          onChange({ dates: [...new Set([...chosen, ...daysBetween(from, last)])].toSorted() });
          setFrom("");
          setThrough("");
        }}
      >
        {m.policy_date_add()}
      </Button>
      {error && (
        <p id={`${id}-error`} role="alert" className="mt-2 text-sm text-destructive-ink">
          {error}
        </p>
      )}
    </fieldset>
  );
}
