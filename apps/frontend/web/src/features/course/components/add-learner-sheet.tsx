import type { CourseCohort } from "@cendekia/api-client/course";
import { m } from "@cendekia/i18n/messages";
import { DatePicker } from "@cendekia/ui/components/date-picker";
import { Field } from "@cendekia/ui/components/field";
import { useState } from "react";

import { type Found, PersonPicker } from "~/components/directory/person-picker";
import { FormDialog } from "~/components/forms/form-sheet";
import { formText } from "~/lib/form-text";

import { courseApi } from "../hooks/course-api";

/** Adds a learner on any day the group is open (0065 FR-004). */
export function AddLearnerSheet({
  unit,
  cohort,
  today,
  onSaved,
  onClose,
}: {
  unit: string;
  cohort: CourseCohort;
  today: string;
  onSaved: (text: string) => void;
  onClose: () => void;
}) {
  const [person, pick] = useState<Found>();
  const first = cohort.starts > today ? cohort.starts : today;
  return (
    <FormDialog
      title={m.crs_learner_add()}
      description={m.crs_learner_add_hint()}
      submit={m.crs_learner_add()}
      send={async (_, form) => {
        if (!person) return "";
        await courseApi.addLearner(unit, cohort.id, {
          studentId: person.id,
          joined: formText(form, "joined"),
        });
        return person.name;
      }}
      onSaved={(name) => onSaved(m.crs_learner_added({ name }))}
      onClose={onClose}
    >
      {(errors, changed) => (
        <>
          <PersonPicker
            source={["course", unit]}
            find={(term) => courseApi.findStudents(unit, term)}
            label={m.crs_learner()}
            placeholder={m.enrol_search()}
            picked={person}
            onPick={(next) => {
              pick(next);
              changed();
            }}
            error={errors.subject}
          />
          <Field label={m.crs_joined()} hint={m.crs_joined_hint()} error={errors.joined}>
            <DatePicker
              name="joined"
              required
              today={today}
              defaultValue={cohort.ends && first > cohort.ends ? cohort.ends : first}
              min={cohort.starts}
              max={cohort.ends}
              onChange={changed}
            />
          </Field>
        </>
      )}
    </FormDialog>
  );
}
