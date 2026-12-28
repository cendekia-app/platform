import type { VocationalPlacementPage } from "@cendekia/api-client/vocational";
import { formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { DatePicker } from "@cendekia/ui/components/date-picker";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { Textarea } from "@cendekia/ui/components/textarea";
import { useState } from "react";

import { StepDialog } from "~/components/forms/step-dialog";
import { shortPlainDay } from "~/lib/day-text";
import { formText } from "~/lib/form-text";
import { daysOffText } from "~/lib/vocational";

import { vocationalApi } from "../hooks/vocational-api";
import { GoalFields, goalsOf, markedGoals } from "./goal-fields";

/** Copies the mark sheet the mentor signed (0066 FR-009). */
export function AssessmentSheet({
  unit,
  placement,
  onSaved,
  onClose,
}: {
  unit: string;
  placement: VocationalPlacementPage;
  onSaved: () => void;
  onClose: () => void;
}) {
  const { assessment: now, starts, today, name, mentor, journal } = placement;
  const [goals, setGoals] = useState(() => goalsOf(placement));
  const read = (form: FormData) => ({
    goals: markedGoals(goals, form),
    absent: Number(formText(form, "absent")),
    mentor: formText(form, "mentor"),
    on: formText(form, "on"),
    certificate: formText(form, "certificate"),
    note: formText(form, "note"),
  });
  return (
    <StepDialog
      title={m.voc_assess()}
      description={m.voc_assess_hint({ name })}
      submit={m.voc_assess_save()}
      steps={[
        {
          key: "goals",
          label: m.voc_step_goals(),
          fields: (errors, changed) => (
            <GoalFields
              goals={goals}
              errors={errors}
              onChange={(next) => {
                setGoals(next);
                changed();
              }}
            />
          ),
        },
        {
          key: "assessor",
          label: m.voc_step_assessor(),
          fields: (errors, changed) => (
            <>
              <Field label={m.pkl_assessor()} error={errors.mentor}>
                <Input
                  name="mentor"
                  required
                  maxLength={120}
                  pattern=".*\S.*"
                  defaultValue={now?.mentor ?? mentor}
                />
              </Field>
              <div className="grid items-start gap-5 sm:grid-cols-2">
                <Field label={m.pkl_assessed_on()} error={errors.on}>
                  <DatePicker
                    name="on"
                    required
                    today={today}
                    defaultValue={now?.on ?? today}
                    min={starts}
                    max={today}
                    onChange={changed}
                  />
                </Field>
                <Field label={m.voc_absent()} hint={m.voc_absent_hint()} error={errors.absent}>
                  <Input
                    name="absent"
                    type="number"
                    inputMode="numeric"
                    required
                    min={0}
                    max={400}
                    title={m.voc_absent_invalid()}
                    defaultValue={now?.absent}
                  />
                </Field>
              </div>
              <Field
                label={m.pkl_certificate()}
                optional
                hint={m.voc_certificate_hint()}
                error={errors.certificate}
              >
                <Input name="certificate" maxLength={100} defaultValue={now?.certificate} />
              </Field>
              <Field
                label={m.pkl_note()}
                optional
                hint={m.voc_assess_note_hint()}
                error={errors.note}
              >
                <Textarea name="note" maxLength={1000} defaultValue={now?.note} />
              </Field>
            </>
          ),
        },
      ]}
      review={(form) => {
        const answers = read(form);
        return [
          ...answers.goals.map(({ text, score }) => ({ label: text, value: formatNumber(score) })),
          { label: m.pkl_assessor(), value: answers.mentor },
          { label: m.pkl_assessed_on(), value: shortPlainDay(answers.on) },
          { label: m.pkl_days_off(), value: daysOffText(journal, answers.absent) },
          { label: m.pkl_certificate(), value: answers.certificate },
        ].filter(({ value }) => value !== "");
      }}
      send={(_, form) => vocationalApi.assess(unit, placement, read(form))}
      onSaved={onSaved}
      onClose={onClose}
    />
  );
}
