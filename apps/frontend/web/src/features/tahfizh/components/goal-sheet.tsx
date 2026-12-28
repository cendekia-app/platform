import type { StudentTahfizh } from "@cendekia/api-client/tahfizh";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { DatePicker } from "@cendekia/ui/components/date-picker";
import { Field } from "@cendekia/ui/components/field";
import { NumberInput } from "@cendekia/ui/components/number-input";
import { useState } from "react";

import { AskDialog } from "~/components/forms/ask-dialog";
import { FormDialog } from "~/components/forms/form-sheet";
import { formText } from "~/lib/form-text";

import { tahfizhApi } from "../hooks/tahfizh-api";

/** What a pupil aims for: a number of juz and a last day (0061 FR-007). */
export function GoalSheet({
  unit,
  pupil,
  onSaved,
  onClose,
}: {
  unit: string;
  pupil: StudentTahfizh;
  onSaved: (text: string) => void;
  onClose: () => void;
}) {
  const { goal, completeJuz, studentId, today } = pupil;
  const [juz, setJuz] = useState(goal?.juz ?? Math.min(completeJuz + 1, 30));
  const [removing, remove] = useState(false);
  return (
    <FormDialog
      title={m.thf_goal_set()}
      description={pupil.studentName}
      submit={m.thf_goal_set()}
      send={(_, form) => tahfizhApi.aim(unit, studentId, { juz, by: formText(form, "by") })}
      onSaved={() => onSaved(m.thf_goal_saved())}
      onClose={onClose}
    >
      {(errors, changed) => (
        <>
          <Field label={m.thf_goal_juz()}>
            <NumberInput
              min={1}
              max={30}
              value={juz}
              onValueChange={(next) => {
                setJuz(next);
                changed();
              }}
            />
          </Field>
          <Field label={m.thf_goal_by()} error={errors.by}>
            <DatePicker
              name="by"
              required
              defaultValue={goal?.by}
              today={today}
              min={today}
              onChange={changed}
            />
          </Field>
          {goal && (
            <Button
              variant="ghost"
              className="self-start pointer-coarse:min-h-11"
              onClick={() => remove(true)}
            >
              {m.thf_goal_remove()}
            </Button>
          )}
          {removing && (
            <AskDialog
              title={m.thf_goal_remove()}
              about={pupil.studentName}
              action={m.thf_goal_remove()}
              send={() => tahfizhApi.aim(unit, studentId)}
              onDone={() => onSaved(m.thf_goal_removed())}
              onClose={() => remove(false)}
            />
          )}
        </>
      )}
    </FormDialog>
  );
}
