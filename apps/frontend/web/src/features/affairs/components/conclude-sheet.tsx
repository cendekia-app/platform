import {
  ConductConclusionOutcome,
  type ConductConclusion,
  type ConductReport,
} from "@cendekia/api-client/affairs";
import { m } from "@cendekia/i18n/messages";
import { ChoiceGroup, ChoiceItem } from "@cendekia/ui/components/choice-group";
import { Field } from "@cendekia/ui/components/field";
import { Textarea } from "@cendekia/ui/components/textarea";
import { useState } from "react";

import { FormError } from "~/api/errors";
import { FormSheet } from "~/components/forms/form-sheet";
import { formText } from "~/lib/form-text";

import { affairsApi } from "../hooks/affairs-api";

type Outcome = ConductConclusion["outcome"];

const labels: Record<Outcome, () => string> = {
  confirmed: m.aff_outcome_confirmed_long,
  unfounded: m.aff_outcome_unfounded_long,
  referred: m.aff_outcome_referred_long,
};

/** What the school found and agreed with the pupil. Until then a report counts for nothing. */
export function ConcludeSheet({
  unit,
  report,
  onSaved,
  onClose,
}: {
  unit: string;
  report: ConductReport;
  onSaved: (saved: ConductReport) => void;
  onClose: () => void;
}) {
  const [outcome, choose] = useState<Outcome | undefined>(report.outcome);
  return (
    <FormSheet
      title={m.aff_conduct_conclude()}
      submit={m.aff_conduct_conclude_save()}
      send={async (_, form) => {
        if (!outcome) throw new FormError(m.aff_conduct_choose());
        return affairsApi.conclude(unit, report, {
          outcome,
          guidance: formText(form, "guidance"),
        });
      }}
      onSaved={onSaved}
      onClose={onClose}
    >
      {(errors, changed) => (
        <>
          <Field label={m.aff_conduct_outcome()}>
            <ChoiceGroup
              value={outcome ?? ""}
              onValueChange={(value) => {
                changed();
                choose(Object.values(ConductConclusionOutcome).find((one) => one === value));
              }}
            >
              {Object.values(ConductConclusionOutcome)
                .filter((one) => one !== "referred" || report.canRefer)
                .map((one) => (
                  <ChoiceItem key={one} value={one}>
                    {labels[one]()}
                  </ChoiceItem>
                ))}
            </ChoiceGroup>
          </Field>
          <Field label={m.aff_guidance()} hint={m.aff_guidance_hint()} error={errors.guidance}>
            <Textarea
              name="guidance"
              required={outcome === "confirmed"}
              title={m.aff_guidance_missing()}
              maxLength={2000}
              defaultValue={report.guidance}
            />
          </Field>
        </>
      )}
    </FormSheet>
  );
}
