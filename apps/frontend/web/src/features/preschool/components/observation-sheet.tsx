import type { Observation, ObservationText, ObservedPupil } from "@cendekia/api-client/preschool";
import { m } from "@cendekia/i18n/messages";
import { DatePicker } from "@cendekia/ui/components/date-picker";
import { Field } from "@cendekia/ui/components/field";
import { Select } from "@cendekia/ui/components/select";
import { Textarea } from "@cendekia/ui/components/textarea";
import { useState } from "react";

import { FormError } from "~/api/errors";
import { CheckList } from "~/components/forms/check-list";
import { FormSheet } from "~/components/forms/form-sheet";
import { formText } from "~/lib/form-text";

import { preschoolApi } from "../hooks/preschool-api";
import { type Aspect, aspects } from "../model/aspects";

/** Records what a child did or said, or changes the writer's own words. It offers no score (0060 BR-008). */
export function ObservationSheet({
  unit,
  pupils,
  today,
  written,
  onSaved,
  onClose,
}: {
  unit: string;
  /** Whom it can be about; one child needs no choice. */
  pupils: readonly Pick<ObservedPupil, "studentId" | "studentName">[];
  today: string;
  written?: Observation;
  onSaved: () => void;
  onClose: () => void;
}) {
  const [picked, pick] = useState<readonly Aspect[]>(written?.aspects ?? []);
  const only = pupils.length === 1 ? pupils[0] : undefined;
  const send = async (key: string, form: FormData) => {
    if (picked.length === 0) throw new FormError(m.obs_aspects_needed());
    const text: ObservationText = {
      observedOn: formText(form, "observedOn"),
      aspects: [...picked],
      text: formText(form, "text"),
    };
    await (written
      ? preschoolApi.revise(unit, written, text)
      : preschoolApi.observe(unit, key, {
          ...text,
          studentId: only?.studentId ?? formText(form, "studentId"),
        }));
  };
  return (
    <FormSheet
      title={written ? m.obs_change() : m.obs_record()}
      description={only ? `${only.studentName}. ${m.obs_record_hint()}` : m.obs_record_hint()}
      submit={written ? m.obs_change() : m.obs_record()}
      send={send}
      onSaved={onSaved}
      onClose={onClose}
    >
      {(errors, changed) => (
        <>
          {!only && (
            <Field label={m.obs_child()} error={errors.studentId}>
              <Select
                name="studentId"
                required
                placeholder={m.obs_child_pick()}
                onValueChange={changed}
                options={pupils.map(({ studentId, studentName }) => ({
                  value: studentId,
                  label: studentName,
                }))}
              />
            </Field>
          )}
          <Field label={m.gate_day()} error={errors.observedOn}>
            <DatePicker
              name="observedOn"
              required
              defaultValue={written?.observedOn ?? today}
              today={today}
              max={today}
              onChange={changed}
            />
          </Field>
          <Field label={m.obs_text()} error={errors.text}>
            <Textarea
              name="text"
              required
              maxLength={2000}
              className="min-h-32"
              placeholder={m.obs_text_example()}
              defaultValue={written?.text}
            />
          </Field>
          <CheckList
            label={m.obs_aspects()}
            options={aspects.map(({ key, name }) => ({ value: key, label: name() }))}
            value={picked}
            onChange={(next) => {
              pick(aspects.map(({ key }) => key).filter((key) => next.includes(key)));
              changed();
            }}
          />
        </>
      )}
    </FormSheet>
  );
}
