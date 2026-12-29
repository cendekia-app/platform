import type { AuditFinding } from "@cendekia/api-client/consolidation";
import { formatShortDate } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { DatePicker } from "@cendekia/ui/components/date-picker";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { Segmented } from "@cendekia/ui/components/segmented";
import { Textarea } from "@cendekia/ui/components/textarea";
import { useState } from "react";

import type { FormErrors } from "~/components/forms/form-sheet";
import { StepDialog } from "~/components/forms/step-dialog";
import { formText } from "~/lib/form-text";

import { governanceApi } from "../hooks/governance-api";
import { weights } from "../model/audit";

type Weight = AuditFinding["weight"];

/** Writes a finding in the words of a school: what was found, then how it is fixed (spec 0055, UX-003). */
export function FindingForm({
  unit,
  today,
  audit,
  finding,
  onSaved,
  onClose,
}: {
  unit: string;
  today: string;
  audit: string;
  finding?: AuditFinding;
  onSaved: () => void;
  onClose: () => void;
}) {
  const [weight, setWeight] = useState<Weight>(finding?.weight ?? "medium");
  return (
    <StepDialog
      title={finding ? m.gov_finding_change() : m.gov_finding_add()}
      description={m.gov_finding_no_names()}
      submit={m.gov_save_draft()}
      steps={[
        {
          key: "found",
          label: m.gov_finding_step_found(),
          fields: (errors) => <FoundFields {...{ finding, errors }} />,
        },
        {
          key: "fix",
          label: m.gov_finding_step_fix(),
          fields: (errors, changed) => (
            <>
              <Words
                {...{ finding, errors }}
                name="recommendation"
                label={m.gov_finding_fix()}
                required
                example={m.gov_finding_fix_example()}
              />
              <Segmented<Weight>
                fill
                label={m.gov_finding_weight()}
                value={weight}
                onChange={(next) => {
                  changed();
                  setWeight(next);
                }}
                options={(["high", "medium", "low"] as const).map((value) => ({
                  value,
                  label: weights[value](),
                }))}
              />
              <Field
                label={m.gov_finding_due_label()}
                hint={m.gov_finding_due_hint()}
                error={errors.dueOn}
              >
                <DatePicker
                  name="dueOn"
                  required
                  min={today}
                  today={today}
                  defaultValue={finding?.dueOn}
                  onChange={changed}
                />
              </Field>
            </>
          ),
        },
      ]}
      review={(form) => [
        { label: m.gov_finding_title(), value: formText(form, "title") },
        { label: m.gov_finding_condition(), value: formText(form, "condition") },
        { label: m.gov_finding_criterion(), value: formText(form, "criterion") },
        { label: m.gov_finding_fix(), value: formText(form, "recommendation") },
        { label: m.gov_finding_weight(), value: weights[weight]() },
        { label: m.gov_finding_due_label(), value: formatShortDate(formText(form, "dueOn")) },
      ]}
      send={(key, form) => {
        const body = {
          title: formText(form, "title"),
          condition: formText(form, "condition"),
          criterion: formText(form, "criterion"),
          cause: formText(form, "cause"),
          effect: formText(form, "effect"),
          recommendation: formText(form, "recommendation"),
          weight,
          dueOn: formText(form, "dueOn"),
        };
        return finding
          ? governanceApi.changeFinding(unit, finding, body)
          : governanceApi.addFinding(unit, key, audit, body);
      }}
      onSaved={onSaved}
      onClose={onClose}
    />
  );
}

function FoundFields({ finding, errors }: { finding?: AuditFinding; errors: FormErrors }) {
  return (
    <>
      <Field label={m.gov_finding_title()} error={errors.title}>
        <Input
          name="title"
          required
          maxLength={200}
          pattern=".*\S.*"
          defaultValue={finding?.title}
          placeholder={m.gov_finding_title_example()}
        />
      </Field>
      <Words
        {...{ finding, errors }}
        name="condition"
        label={m.gov_finding_condition()}
        required
        example={m.gov_finding_condition_example()}
      />
      <Words
        {...{ finding, errors }}
        name="criterion"
        label={m.gov_finding_criterion()}
        required
        example={m.gov_finding_criterion_example()}
      />
      <div className="grid gap-5 sm:grid-cols-2">
        <Words {...{ finding, errors }} name="cause" label={m.gov_finding_cause()} />
        <Words {...{ finding, errors }} name="effect" label={m.gov_finding_effect()} />
      </div>
    </>
  );
}

type Part = "condition" | "criterion" | "cause" | "effect" | "recommendation";

function Words({
  finding,
  errors,
  name,
  label,
  required = false,
  example,
}: {
  finding?: AuditFinding;
  errors: FormErrors;
  name: Part;
  label: string;
  required?: boolean;
  example?: string;
}) {
  return (
    <Field label={label} hint={required ? undefined : m.gov_optional()} error={errors[name]}>
      <Textarea
        name={name}
        required={required}
        maxLength={3000}
        defaultValue={finding?.[name]}
        placeholder={example}
      />
    </Field>
  );
}
