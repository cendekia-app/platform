import type { CompetencyTestPage, CompetencyTestPattern } from "@cendekia/api-client/vocational";
import { m } from "@cendekia/i18n/messages";
import { DatePicker } from "@cendekia/ui/components/date-picker";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { Select } from "@cendekia/ui/components/select";
import { useState } from "react";

import { type FormStep, StepDialog } from "~/components/forms/step-dialog";
import { shortPlainDay } from "~/lib/day-text";
import { formText } from "~/lib/form-text";
import { testPatterns } from "~/lib/vocational";

import { vocationalApi } from "../hooks/vocational-api";
import { namesOf, pickedFrom } from "../model/picked";
import { PupilsField, sendPupils } from "./pupils-field";

const patterns = Object.entries(testPatterns).map(([value, label]) => ({ value, label: label() }));

/** Plans a competency test, or changes one that has no results yet (0066 FR-011). */
export function TestSheet({
  unit,
  test,
  today,
  onSaved,
  onClose,
}: {
  unit: string;
  test?: CompetencyTestPage;
  today: string;
  onSaved: (id: string) => void;
  onClose: () => void;
}) {
  const [picked, pick] = useState(() => pickedFrom(test?.sitters));
  const steps: FormStep[] = [
    {
      key: "test",
      label: m.voc_test(),
      fields: (errors, changed) => (
        <>
          <Field label={m.voc_scheme()} error={errors.scheme}>
            <Input
              name="scheme"
              required
              maxLength={160}
              pattern=".*\S.*"
              placeholder={m.voc_scheme_example()}
              defaultValue={test?.scheme}
            />
          </Field>
          <div className="grid items-start gap-5 sm:grid-cols-2">
            <Field label={m.pkl_pattern()} error={errors.pattern}>
              <Select
                name="pattern"
                required
                defaultValue={test?.pattern ?? "lsp"}
                options={patterns}
                onValueChange={changed}
              />
            </Field>
            <Field label={m.voc_test_day()} error={errors.on}>
              <DatePicker
                name="on"
                required
                today={today}
                defaultValue={test?.on}
                onChange={changed}
              />
            </Field>
          </div>
          <Field label={m.pkl_test_body()} hint={m.voc_test_body_hint()} error={errors.body}>
            <Input
              name="body"
              required
              maxLength={160}
              pattern=".*\S.*"
              defaultValue={test?.body}
            />
          </Field>
          <Field label={m.voc_examiner()} hint={m.voc_examiner_hint()} error={errors.examiner}>
            <Input
              name="examiner"
              required
              maxLength={120}
              pattern=".*\S.*"
              defaultValue={test?.examiner}
            />
          </Field>
          <Field label={m.pkl_test_place()} error={errors.place}>
            <Input name="place" maxLength={160} defaultValue={test?.place} />
          </Field>
        </>
      ),
    },
    {
      key: "sitters",
      label: m.voc_sitters(),
      missing: () => (picked.ids.length === 0 ? m.aff_choose_some() : undefined),
      fields: (_, changed) => (
        <PupilsField
          {...{ unit, today, picked }}
          onPick={(next) => {
            pick(next);
            changed();
          }}
        />
      ),
    },
  ];
  return (
    <StepDialog
      title={test ? m.voc_test_change() : m.voc_test_add()}
      submit={m.voc_test_save()}
      steps={steps}
      review={(form) => [
        { label: m.voc_scheme(), value: formText(form, "scheme") },
        {
          label: m.pkl_pattern(),
          value: testPatterns[formText(form, "pattern") as CompetencyTestPattern](),
        },
        { label: m.voc_test_day(), value: shortPlainDay(formText(form, "on")) },
        { label: m.pkl_test_body(), value: formText(form, "body") },
        { label: m.voc_examiner(), value: formText(form, "examiner") },
        ...(formText(form, "place")
          ? [{ label: m.pkl_test_place(), value: formText(form, "place") }]
          : []),
        { label: m.voc_sitters(), value: namesOf(picked) },
      ]}
      send={(_, form) =>
        sendPupils(picked, (studentIds) =>
          vocationalApi.saveTest(
            unit,
            {
              scheme: formText(form, "scheme"),
              pattern: formText(form, "pattern") as CompetencyTestPattern,
              body: formText(form, "body"),
              examiner: formText(form, "examiner"),
              place: formText(form, "place"),
              on: formText(form, "on"),
              studentIds,
            },
            test,
          ),
        )
      }
      onSaved={onSaved}
      onClose={onClose}
    />
  );
}
