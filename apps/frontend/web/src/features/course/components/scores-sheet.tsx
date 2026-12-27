import type { CourseLearner, CourseProgramme } from "@cendekia/api-client/course";
import { formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";

import { FormDialog } from "~/components/forms/form-sheet";

import { courseApi } from "../hooks/course-api";
import { scoresOf } from "../model/forms";

/** One final score per material (0065 FR-010). */
export function ScoresSheet({
  unit,
  learner,
  programme,
  onSaved,
  onClose,
}: {
  unit: string;
  learner: CourseLearner;
  programme: CourseProgramme;
  onSaved: () => void;
  onClose: () => void;
}) {
  const now = new Map(learner.scores.map(({ materialId, score }) => [materialId, score]));
  return (
    <FormDialog
      title={m.crs_scores_set()}
      description={`${learner.name}. ${m.crs_scores_hint({ pass: formatNumber(programme.pass) })}`}
      submit={m.crs_scores_save()}
      send={(_, form) => courseApi.setScores(unit, learner, scoresOf(form, programme.materials))}
      onSaved={onSaved}
      onClose={onClose}
    >
      {(errors) =>
        programme.materials.map(({ id, name }) => (
          <Field key={id} label={name} error={errors[id]}>
            <Input
              name={id}
              type="number"
              inputMode="numeric"
              min={0}
              max={100}
              title={m.thf_exam_mark_invalid()}
              className="w-28"
              defaultValue={now.get(id)}
            />
          </Field>
        ))
      }
    </FormDialog>
  );
}
