import type { VocationalPlacementPage } from "@cendekia/api-client/vocational";
import { m } from "@cendekia/i18n/messages";
import { DatePicker } from "@cendekia/ui/components/date-picker";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { Textarea } from "@cendekia/ui/components/textarea";

import { FormDialog } from "~/components/forms/form-sheet";
import { formText } from "~/lib/form-text";

import { vocationalApi } from "../hooks/vocational-api";

const scores = [
  { name: "attitude", label: m.pkl_attitude },
  { name: "knowledge", label: m.pkl_knowledge },
  { name: "skill", label: m.pkl_skill },
] as const;

/** Copies the mentor's signed assessment (0066 FR-009). */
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
  const { assessment: now, starts, today, name, mentor } = placement;
  const number = (form: FormData, field: string) => Number(formText(form, field));
  return (
    <FormDialog
      title={m.voc_assess()}
      description={m.voc_assess_hint({ name })}
      submit={m.voc_assess_save()}
      send={(_, form) =>
        vocationalApi.assess(unit, placement, {
          attitude: number(form, "attitude"),
          knowledge: number(form, "knowledge"),
          skill: number(form, "skill"),
          mentor: formText(form, "mentor"),
          on: formText(form, "on"),
          certificate: formText(form, "certificate"),
          note: formText(form, "note"),
        })
      }
      onSaved={onSaved}
      onClose={onClose}
    >
      {(errors, changed) => (
        <>
          <div className="grid items-start gap-5 sm:grid-cols-3">
            {scores.map((score) => (
              <Field key={score.name} label={score.label()} error={errors[score.name]}>
                <Input
                  name={score.name}
                  type="number"
                  inputMode="numeric"
                  required
                  min={0}
                  max={100}
                  title={m.thf_exam_mark_invalid()}
                  defaultValue={now?.[score.name]}
                />
              </Field>
            ))}
          </div>
          <Field label={m.pkl_assessor()} error={errors.mentor}>
            <Input
              name="mentor"
              required
              maxLength={120}
              pattern=".*\S.*"
              defaultValue={now?.mentor ?? mentor}
            />
          </Field>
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
          <Field
            label={m.pkl_certificate()}
            hint={m.voc_certificate_hint()}
            error={errors.certificate}
          >
            <Input name="certificate" maxLength={100} defaultValue={now?.certificate} />
          </Field>
          <Field label={m.pkl_note()} hint={m.voc_assess_note_hint()} error={errors.note}>
            <Textarea name="note" maxLength={1000} defaultValue={now?.note} />
          </Field>
        </>
      )}
    </FormDialog>
  );
}
