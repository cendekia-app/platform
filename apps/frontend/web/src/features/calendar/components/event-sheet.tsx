import type { SchoolEvent } from "@cendekia/api-client/roster";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { DatePicker } from "@cendekia/ui/components/date-picker";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { Segmented } from "@cendekia/ui/components/segmented";
import { useState } from "react";

import { FormError } from "~/api/errors";
import { AskDialog } from "~/components/forms/ask-dialog";
import { FormDialog } from "~/components/forms/form-sheet";
import { formText } from "~/lib/form-text";

import { calendarApi } from "../hooks/calendar-api";
import { kindName } from "../model/school-calendar";

const kinds = ["activity", "exam", "meeting"] as const;

/** Writes a new event or changes one; an event that is off can be removed from here. */
export function EventSheet({
  unit,
  event,
  day,
  onSaved,
  onRemoved,
  onClose,
}: {
  unit: string;
  /** The event to change; without one a new one starts on `day`. */
  event?: SchoolEvent;
  day: string;
  onSaved: (saved: SchoolEvent) => void;
  onRemoved: () => void;
  onClose: () => void;
}) {
  const [kind, pickKind] = useState<SchoolEvent["kind"]>(event?.kind ?? "activity");
  const [asking, ask] = useState(false);
  if (event && asking)
    return (
      <AskDialog
        title={m.cal_remove_ask({ title: event.title })}
        about={m.cal_remove_about()}
        action={m.cal_remove()}
        send={() => calendarApi.remove(unit, event)}
        onDone={onRemoved}
        onClose={() => ask(false)}
      />
    );
  return (
    <FormDialog
      title={event ? m.cal_edit() : m.cal_add()}
      submit={m.cal_save()}
      send={(key, form) => {
        const startsOn = formText(form, "startsOn");
        const endsOn = formText(form, "endsOn") || startsOn;
        if (endsOn < startsOn) throw new FormError(m.cal_through_early());
        const details = {
          title: formText(form, "title"),
          kind,
          startsOn,
          endsOn,
          note: formText(form, "note"),
        };
        return calendarApi.save(unit, key, details, event);
      }}
      onSaved={onSaved}
      onClose={onClose}
    >
      {(errors, changed) => (
        <>
          <Field label={m.cal_title()} error={errors.title}>
            <Input
              name="title"
              required
              maxLength={120}
              placeholder={m.cal_title_example()}
              defaultValue={event?.title}
            />
          </Field>
          <div className="flex flex-col gap-2">
            <span aria-hidden className="text-sm font-semibold">
              {m.cal_kind()}
            </span>
            <Segmented
              label={m.cal_kind()}
              value={kind}
              onChange={(value) => {
                changed();
                pickKind(value);
              }}
              options={kinds.map((value) => ({ value, label: kindName[value]() }))}
            />
          </div>
          <div className="grid gap-5 sm:grid-cols-2 sm:gap-3">
            <Field label={m.cal_from()} error={errors.startsOn}>
              <DatePicker
                name="startsOn"
                required
                defaultValue={event?.startsOn ?? day}
                onChange={changed}
              />
            </Field>
            <Field label={m.cal_through()} hint={m.cal_through_hint()} error={errors.endsOn}>
              <DatePicker
                name="endsOn"
                clearable
                defaultValue={event && event.endsOn !== event.startsOn ? event.endsOn : ""}
                onChange={changed}
              />
            </Field>
          </div>
          <Field label={m.cal_note()} hint={m.cal_note_hint()} error={errors.note}>
            <Input name="note" maxLength={300} defaultValue={event?.note} />
          </Field>
          {event && (
            <Button
              variant="ghost"
              className="self-start text-destructive-ink"
              onClick={() => ask(true)}
            >
              {m.cal_remove()}
            </Button>
          )}
        </>
      )}
    </FormDialog>
  );
}
