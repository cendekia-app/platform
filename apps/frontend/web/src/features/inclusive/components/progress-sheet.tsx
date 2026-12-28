import type { GoalProgressForm, PlanGoal } from "@cendekia/api-client/inclusive";
import { m } from "@cendekia/i18n/messages";
import { ChoiceGroup, ChoiceItem } from "@cendekia/ui/components/choice-group";
import { Field } from "@cendekia/ui/components/field";
import { Textarea } from "@cendekia/ui/components/textarea";
import { useState } from "react";

import { FormDialog } from "~/components/forms/form-sheet";
import { formText } from "~/lib/form-text";
import { goalLevels } from "~/lib/learning-plan";

import { inclusiveApi } from "../hooks/inclusive-api";

/** Notes how far the pupil is with one goal (0064 FR-007). */
export function ProgressSheet({
  unit,
  plan,
  goal,
  onSaved,
  onClose,
}: {
  unit: string;
  plan: string;
  goal: PlanGoal;
  onSaved: () => void;
  onClose: () => void;
}) {
  const [level, setLevel] = useState<GoalProgressForm["level"]>("partly");
  return (
    <FormDialog
      title={m.inc_note()}
      description={goal.aim}
      submit={m.inc_note()}
      send={(key, form) =>
        inclusiveApi.note(unit, plan, key, { goalId: goal.id, level, note: formText(form, "note") })
      }
      onSaved={onSaved}
      onClose={onClose}
    >
      {(errors, changed) => (
        <>
          <Field label={m.inc_note_level()}>
            <ChoiceGroup
              value={level}
              onValueChange={(next) => {
                setLevel(next as GoalProgressForm["level"]);
                changed();
              }}
            >
              {Object.entries(goalLevels).map(([value, { name }]) => (
                <ChoiceItem key={value} value={value}>
                  {name()}
                </ChoiceItem>
              ))}
            </ChoiceGroup>
          </Field>
          <Field label={m.inc_note_text()} hint={m.inc_note_hint()} error={errors.note}>
            <Textarea name="note" maxLength={500} placeholder={m.inc_note_example()} />
          </Field>
        </>
      )}
    </FormDialog>
  );
}
