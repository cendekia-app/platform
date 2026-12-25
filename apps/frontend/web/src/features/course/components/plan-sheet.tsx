import type { CourseCohort, CourseSessionMode } from "@cendekia/api-client/course";
import { m } from "@cendekia/i18n/messages";
import { DatePicker } from "@cendekia/ui/components/date-picker";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { SearchSelect } from "@cendekia/ui/components/search-select";
import { useQuery } from "@tanstack/react-query";
import { useState } from "react";

import { errorMessage, FormError } from "~/api/errors";
import { FormDialog } from "~/components/forms/form-sheet";
import { TapChoice } from "~/components/forms/tap-choice";
import { meetingModes } from "~/lib/course";
import { formText } from "~/lib/form-text";

import { courseApi, keys } from "../hooks/course-api";
import { wholeNumber } from "../model/forms";

const modes = (Object.keys(meetingModes) as CourseSessionMode[]).map((value) => ({
  value,
  label: meetingModes[value](),
}));

/** Plans one session, or the same one every week (0065 FR-006). */
export function PlanSheet({
  unit,
  cohort,
  today,
  onSaved,
  onClose,
}: {
  unit: string;
  cohort: CourseCohort;
  today: string;
  onSaved: () => void;
  onClose: () => void;
}) {
  const staff = useQuery({ queryKey: keys.staff(unit), queryFn: () => courseApi.staff(unit) });
  const [mode, setMode] = useState<CourseSessionMode | undefined>("face_to_face");
  return (
    <FormDialog
      title={m.crs_plan()}
      description={cohort.name}
      submit={m.crs_plan()}
      send={(_, form) => {
        if (!mode) throw new FormError(m.crs_mode_pick());
        return courseApi.plan(unit, cohort.id, {
          day: formText(form, "day"),
          begins: formText(form, "begins"),
          minutes: wholeNumber(form, "minutes"),
          weeks: wholeNumber(form, "weeks"),
          mode,
          tutorId: formText(form, "tutorId"),
          topic: formText(form, "topic"),
          place: formText(form, "place"),
        });
      }}
      onSaved={onSaved}
      onClose={onClose}
    >
      {(errors, changed) => (
        <>
          <Field
            label={m.crs_tutor()}
            error={errors.tutorId ?? (staff.error ? errorMessage(staff.error) : undefined)}
          >
            <SearchSelect
              name="tutorId"
              required
              disabled={!staff.data}
              placeholder={m.crs_tutor_pick()}
              onValueChange={changed}
              options={(staff.data ?? []).map(({ id, fullName }) => ({
                value: id,
                label: fullName,
              }))}
            />
          </Field>
          <Field label={m.crs_first_day()} error={errors.day}>
            <DatePicker
              name="day"
              required
              today={today}
              min={cohort.starts}
              max={cohort.ends}
              onChange={changed}
            />
          </Field>
          <div className="grid grid-cols-2 gap-5">
            <Field label={m.crs_begins()} error={errors.begins}>
              <Input name="begins" type="time" required defaultValue="08:00" />
            </Field>
            <Field label={m.crs_minutes()} error={errors.minutes}>
              <Input
                name="minutes"
                type="number"
                inputMode="numeric"
                required
                min={10}
                max={600}
                title={m.crs_minutes_invalid()}
                defaultValue={90}
              />
            </Field>
          </div>
          <Field label={m.crs_weeks()} hint={m.crs_weeks_hint()} error={errors.weeks}>
            <Input
              name="weeks"
              type="number"
              inputMode="numeric"
              required
              min={1}
              max={26}
              title={m.crs_weeks_invalid()}
              className="w-28"
              defaultValue={1}
            />
          </Field>
          <TapChoice
            label={m.crs_mode()}
            options={modes}
            value={mode}
            onChange={(next) => {
              setMode(next);
              changed();
            }}
          />
          <Field label={m.crs_topic()} error={errors.topic}>
            <Input name="topic" maxLength={200} placeholder={m.crs_topic_example()} />
          </Field>
          <Field label={m.crs_place()} error={errors.place}>
            <Input name="place" maxLength={120} placeholder={m.crs_place_example()} />
          </Field>
        </>
      )}
    </FormDialog>
  );
}
