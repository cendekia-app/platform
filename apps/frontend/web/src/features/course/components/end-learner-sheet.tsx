import type { CourseLearner } from "@cendekia/api-client/course";
import { m } from "@cendekia/i18n/messages";
import { DatePicker } from "@cendekia/ui/components/date-picker";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";

import { FormDialog } from "~/components/forms/form-sheet";
import { formText } from "~/lib/form-text";

import { courseApi } from "../hooks/course-api";

/** Takes a learner out of the group; their record stays (0065 FR-005). */
export function EndLearnerSheet({
  unit,
  learner,
  today,
  onSaved,
  onClose,
}: {
  unit: string;
  learner: CourseLearner;
  today: string;
  onSaved: () => void;
  onClose: () => void;
}) {
  return (
    <FormDialog
      title={m.crs_learner_end()}
      description={learner.name}
      submit={m.crs_learner_end()}
      send={(_, form) =>
        courseApi.endLearner(unit, learner.id, {
          left: formText(form, "left"),
          reason: formText(form, "reason"),
        })
      }
      onSaved={onSaved}
      onClose={onClose}
    >
      {(errors, changed) => (
        <>
          <Field label={m.crs_left_on()} hint={m.crs_left_hint()} error={errors.left}>
            <DatePicker
              name="left"
              required
              today={today}
              defaultValue={learner.joined > today ? learner.joined : today}
              min={learner.joined}
              onChange={changed}
            />
          </Field>
          <Field label={m.grd_reason()} error={errors.reason}>
            <Input
              name="reason"
              required
              maxLength={300}
              pattern=".*\S.*"
              placeholder={m.crs_left_example()}
            />
          </Field>
        </>
      )}
    </FormDialog>
  );
}
