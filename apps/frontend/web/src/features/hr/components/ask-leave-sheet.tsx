import type { StaffLeave } from "@cendekia/api-client/hr";
import { m } from "@cendekia/i18n/messages";
import { DatePicker } from "@cendekia/ui/components/date-picker";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { SearchSelect } from "@cendekia/ui/components/search-select";
import { Select } from "@cendekia/ui/components/select";
import { Textarea } from "@cendekia/ui/components/textarea";
import { useQuery } from "@tanstack/react-query";
import { useState } from "react";

import { errorMessage, FormError } from "~/api/errors";
import { Facts } from "~/components/display/fact-list";
import { FormDialog } from "~/components/forms/form-sheet";
import { formText } from "~/lib/form-text";

import { hrApi, keys } from "../hooks/hr-api";
import { positionsOf } from "../model/employee";
import { daysText, kindLabel, kinds, type LeaveKind } from "../model/leave";

/** Asks for leave, or records it for a colleague. */
export function AskLeaveSheet({
  unit,
  forOthers,
  onSaved,
  onClose,
}: {
  unit: string;
  /** The office names who is away. */
  forOthers: boolean;
  onSaved: (leave: StaffLeave) => void;
  onClose: () => void;
}) {
  const [staffId, pick] = useState("");
  const [kind, setKind] = useState<LeaveKind>("annual");
  const [first, setFirst] = useState("");
  const [last, setLast] = useState("");
  const people = useQuery({
    queryKey: keys.employees(unit),
    queryFn: () => hrApi.employees(unit),
    enabled: forOthers,
  });
  return (
    <FormDialog
      title={m.hr_ask_leave()}
      submit={m.hr_ask_leave()}
      send={async (key, form) => {
        if (forOthers && !staffId) throw new FormError(m.hr_pick_person());
        return hrApi.ask(unit, key, {
          kind,
          startsOn: first,
          endsOn: last,
          reason: formText(form, "reason"),
          substitute: formText(form, "substitute"),
          ...(staffId ? { staffId } : {}),
        });
      }}
      onSaved={onSaved}
      onClose={onClose}
    >
      {(errors, changed) => {
        /** Takes a value of a control that is no native input. */
        const take =
          <T,>(set: (value: T) => void) =>
          (value: T) => {
            changed();
            set(value);
          };
        return (
          <>
            {forOthers && (
              <Field
                label={m.hr_person()}
                error={people.error ? errorMessage(people.error) : undefined}
              >
                <SearchSelect
                  placeholder={m.hr_pick_person()}
                  value={staffId}
                  onValueChange={take(pick)}
                  options={(people.data?.items ?? []).map((one) => ({
                    value: one.staffId,
                    label: one.name,
                    hint: positionsOf(one),
                  }))}
                />
              </Field>
            )}
            <Field label={m.hr_kind()} hint={kind === "birth" ? m.hr_kind_birth_hint() : undefined}>
              <Select
                value={kind}
                onValueChange={(next) =>
                  take(setKind)(kinds.find((known) => known === next) ?? kind)
                }
                options={kinds.map((value) => ({ value, label: kindLabel[value]() }))}
              />
            </Field>
            <div className="grid gap-5 sm:grid-cols-2">
              <Field label={m.hr_first_day()} error={errors.first}>
                <DatePicker
                  name="first"
                  required
                  value={first}
                  onChange={(next) => {
                    take(setFirst)(next);
                    if (!last || last < next) setLast(next);
                  }}
                />
              </Field>
              <Field label={m.hr_last_day()} error={errors.last}>
                <DatePicker
                  name="last"
                  required
                  min={first || undefined}
                  value={last}
                  onChange={take(setLast)}
                />
              </Field>
            </div>
            {first && last >= first && <Length {...{ unit, first, last }} />}
            <Field label={m.hr_reason()} error={errors.reason}>
              <Textarea
                name="reason"
                required
                rows={3}
                maxLength={500}
                placeholder={m.hr_reason_example()}
              />
            </Field>
            <Field label={m.hr_substitute()} hint={m.hr_substitute_hint()}>
              <Input name="substitute" maxLength={150} />
            </Field>
          </>
        );
      }}
    </FormDialog>
  );
}

/** How many school days the dates take. The server says so again when it records them. */
function Length({ unit, first, last }: { unit: string; first: string; last: string }) {
  const { data, error } = useQuery({
    queryKey: keys.days(unit, first, last),
    queryFn: () => hrApi.days(unit, first, last),
  });
  if (error)
    return (
      <p role="alert" className="text-sm text-destructive-ink">
        {errorMessage(error)}
      </p>
    );
  return (
    <div className="flex flex-col gap-1">
      <Facts
        className="border-y"
        items={[{ label: m.hr_length(), value: data ? daysText(data.days) : "–", strong: true }]}
      />
      {data && !data.calendarKnown && (
        <p className="text-sm text-muted-foreground">{m.hr_days_guess()}</p>
      )}
    </div>
  );
}
