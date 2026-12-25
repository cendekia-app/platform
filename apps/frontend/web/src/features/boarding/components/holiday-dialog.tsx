import type { Holiday } from "@cendekia/api-client/boarding";
import { formatIsoDate, formatTime } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { DatePicker } from "@cendekia/ui/components/date-picker";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { Textarea } from "@cendekia/ui/components/textarea";
import { useQuery } from "@tanstack/react-query";
import { useState } from "react";

import { errorMessage, FormError } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";
import { CheckList } from "~/components/forms/check-list";
import { FormDialog } from "~/components/forms/form-sheet";
import { momentOf } from "~/lib/boarding-leave";
import { formText } from "~/lib/form-text";
import { addDays } from "~/lib/week";

import { boardingApi, keys } from "../hooks/boarding-api";

/** The server's own limits (0063 BR-008). */
const daysAhead = 400;
const longestHoliday = 120;

const dayOf = (moment: string) => formatIsoDate(new Date(moment));
/** "08:00", as a time field wants it. */
const timeOf = (moment: string) => formatTime(new Date(moment)).slice(0, 5).replace(".", ":");

/** Lets the residents of some dormitories go home, or changes when they do (0063 FR-019, FR-023). */
export function HolidayDialog({
  unit,
  today,
  holiday,
  onSaved,
  onClose,
}: {
  unit: string;
  today: string;
  holiday?: Holiday | undefined;
  onSaved: () => void;
  onClose: () => void;
}) {
  const dormitories = useQuery({
    queryKey: keys.dormitories(unit),
    queryFn: () => boardingApi.dormitories(unit),
  });
  const [picked, pick] = useState<string[] | undefined>(holiday?.dormitoryIds);
  const [first, setFirst] = useState(holiday ? dayOf(holiday.from) : today);
  const all = dormitories.data?.items ?? [];
  const going = picked ?? all.map(({ id }) => id);
  return (
    <FormDialog
      title={holiday ? m.hol_change() : m.hol_new()}
      description={holiday ? m.hol_change_hint() : m.hol_new_hint()}
      submit={m.hol_save()}
      send={async (_, form) => {
        if (going.length === 0) throw new FormError(m.hol_dormitories_none());
        return boardingApi.saveHoliday(
          unit,
          {
            name: formText(form, "name"),
            message: formText(form, "message"),
            dormitoryIds: going,
            from: momentOf(form, "fromDay", "fromTime"),
            dueAt: momentOf(form, "dueDay", "dueTime"),
          },
          holiday,
        );
      }}
      onSaved={onSaved}
      onClose={onClose}
    >
      {(errors, changed) => (
        <ListState query={dormitories} explain={errorMessage}>
          {() => (
            <>
              <Field label={m.hol_name()} error={errors.name}>
                <Input
                  name="name"
                  required
                  maxLength={100}
                  pattern=".*\S.*"
                  title={m.form_required()}
                  placeholder={m.hol_name_example()}
                  defaultValue={holiday?.name}
                />
              </Field>
              <CheckList
                label={m.hol_dormitories()}
                options={all.map(({ id, name }) => ({ value: id, label: name }))}
                value={going}
                onChange={(ids) => {
                  pick(ids);
                  changed();
                }}
              />
              <div className="grid gap-5 sm:grid-cols-[1fr_8rem] sm:gap-3">
                <Field label={m.hol_from_day()} error={errors.fromDay}>
                  <DatePicker
                    name="fromDay"
                    required
                    value={first}
                    today={today}
                    min={first < today ? first : today}
                    max={addDays(today, daysAhead)}
                    onChange={(day) => {
                      setFirst(day);
                      changed();
                    }}
                  />
                </Field>
                <Field label={m.hol_from_time()} error={errors.fromTime}>
                  <Input
                    name="fromTime"
                    type="time"
                    required
                    defaultValue={holiday ? timeOf(holiday.from) : "08:00"}
                  />
                </Field>
                <Field label={m.brd_due_day()} error={errors.dueDay}>
                  <DatePicker
                    // A later start also moves the end, so the two never cross.
                    key={first}
                    name="dueDay"
                    required
                    defaultValue={
                      holiday && dayOf(holiday.dueAt) >= first ? dayOf(holiday.dueAt) : undefined
                    }
                    today={today}
                    min={first}
                    max={addDays(first, longestHoliday)}
                    onChange={changed}
                  />
                </Field>
                <Field label={m.brd_due_time()} error={errors.dueTime}>
                  <Input
                    name="dueTime"
                    type="time"
                    required
                    defaultValue={holiday ? timeOf(holiday.dueAt) : "17:00"}
                  />
                </Field>
              </div>
              <Field label={m.hol_message()} optional error={errors.message}>
                <Textarea
                  name="message"
                  rows={2}
                  maxLength={500}
                  placeholder={m.hol_message_example()}
                  defaultValue={holiday?.message}
                />
              </Field>
            </>
          )}
        </ListState>
      )}
    </FormDialog>
  );
}
